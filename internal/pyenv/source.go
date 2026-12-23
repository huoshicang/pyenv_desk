package pyenv

import (
	"context"
	"crypto/md5"
	"crypto/sha256"
	"fmt"
	"hash"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"pyenv-desk/internal/download"
	"pyenv-desk/internal/progress"
)

type sourcePackage struct {
	name     string
	url      string
	checksum string
	file     string
}

var installPackageRe = regexp.MustCompile(`(?m)^\s*install_package\s+"([^"]+)"\s+"([^"]+)"`)

func parseSourcePackage(content string, xzSupported bool) (sourcePackage, bool) {
	matches := installPackageRe.FindAllStringSubmatch(content, -1)
	candidates := make([]sourcePackage, 0, len(matches))
	for _, m := range matches {
		name, raw := m[1], m[2]
		if !strings.HasPrefix(name, "Python-") {
			continue
		}
		url, checksum := raw, ""
		if i := strings.Index(raw, "#"); i >= 0 {
			url, checksum = raw[:i], raw[i+1:]
		}
		if !strings.HasPrefix(url, "http://") && !strings.HasPrefix(url, "https://") {
			continue
		}
		file := name + ".tar.gz"
		if strings.HasSuffix(url, "bz2") {
			file = name + ".tar.bz2"
		}
		if strings.HasSuffix(url, "xz") {
			file = name + ".tar.xz"
		}
		candidates = append(candidates, sourcePackage{
			name:     name,
			url:      url,
			checksum: strings.ToLower(strings.TrimSpace(checksum)),
			file:     file,
		})
	}
	if len(candidates) == 0 {
		return sourcePackage{}, false
	}
	if len(candidates) == 1 {
		return candidates[0], true
	}
	for _, c := range candidates {
		if xzSupported == strings.HasSuffix(c.file, ".tar.xz") {
			return c, true
		}
	}
	return candidates[0], true
}

func (c *Client) definitionPath(version string) string {
	if version == "" || strings.ContainsAny(version, `/\`) {
		return ""
	}
	candidates := make([]string, 0, 8)
	addAncestors := func(start string) {
		if start == "" {
			return
		}
		if abs, err := filepath.Abs(start); err == nil {
			start = abs
		}
		dir := start
		if info, err := os.Stat(dir); err == nil && !info.IsDir() {
			dir = filepath.Dir(dir)
		}
		for i := 0; i < 5; i++ {
			candidates = append(candidates,
				filepath.Join(dir, "plugins", "python-build", "share", "python-build", version),
				filepath.Join(dir, "share", "python-build", version),
			)
			parent := filepath.Dir(dir)
			if parent == dir {
				break
			}
			dir = parent
		}
	}
	if c.Bin != "" {
		if resolved, err := filepath.EvalSymlinks(c.Bin); err == nil {
			addAncestors(resolved)
		}
		addAncestors(c.Bin)
	}
	if c.Root != "" {
		candidates = append(candidates,
			filepath.Join(c.Root, "plugins", "python-build", "share", "python-build", version),
			filepath.Join(c.Root, "share", "python-build", version),
		)
	}
	for _, p := range candidates {
		if info, err := os.Stat(p); err == nil && !info.IsDir() {
			return p
		}
	}
	return ""
}

func (c *Client) resolveSource(ctx context.Context, version string) (sourcePackage, bool) {
	path := c.definitionPath(version)
	if path == "" {
		if res := c.run(ctx, "latest", "-f", "-k", version); res.OK() {
			if resolved := strings.TrimSpace(res.Stdout); resolved != "" && resolved != version {
				path = c.definitionPath(resolved)
			}
		}
	}
	if path == "" {
		return sourcePackage{}, false
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return sourcePackage{}, false
	}
	return parseSourcePackage(string(data), c.supportsTarXz(ctx))
}

func (c *Client) supportsTarXz(ctx context.Context) bool {
	return c.Runner.Run(ctx, c.spec(), "tar", "Jcf", os.DevNull, os.DevNull).OK()
}

// prefetchSource downloads the Python source tarball into pyenv's cache with
// byte progress so python-build can skip its own silent download.
func (c *Client) prefetchSource(ctx context.Context, version string, onLine func(string), onProgress progress.Reporter) (string, bool) {
	if c.Root == "" {
		return "", false
	}
	if info, err := os.Stat(filepath.Join(c.Root, "versions", version)); err == nil && info.IsDir() {
		return "", false
	}
	pkg, ok := c.resolveSource(ctx, version)
	if !ok {
		return "", false
	}
	cacheDir := filepath.Join(c.Root, "cache")
	if err := os.MkdirAll(cacheDir, 0o755); err != nil {
		return "", false
	}
	dest := filepath.Join(cacheDir, pkg.file)
	if info, err := os.Stat(dest); err == nil && info.Size() > 0 && verifyChecksum(dest, pkg.checksum) {
		if onLine != nil {
			onLine("使用已缓存的源码包 " + pkg.file)
		}
		return cacheDir, true
	} else if err == nil {
		_ = os.Remove(dest)
	}

	urls := make([]string, 0, 3)
	seen := map[string]bool{}
	addURL := func(u string) {
		if u == "" || seen[u] {
			return
		}
		seen[u] = true
		urls = append(urls, u)
	}
	if c.BuildMirror != "" {
		mirror := strings.TrimRight(c.BuildMirror, "/")
		addURL(mirror + "/" + version + "/" + filepath.Base(pkg.url))
		if pkg.checksum != "" {
			addURL(mirror + "/" + pkg.checksum)
		}
	}
	addURL(pkg.url)

	label := "正在下载 Python " + version + " 源码包"
	if onLine != nil {
		onLine("预先下载源码包 " + pkg.file)
	}
	var lastErr error
	for _, u := range urls {
		if ctx.Err() != nil {
			return "", false
		}
		tmp := dest + ".download"
		_ = os.Remove(tmp)
		if _, err := download.FetchTo(ctx, u, tmp, label, onLine, onProgress); err != nil {
			_ = os.Remove(tmp)
			if ctx.Err() != nil {
				return "", false
			}
			lastErr = err
			continue
		}
		if !verifyChecksum(tmp, pkg.checksum) {
			_ = os.Remove(tmp)
			lastErr = fmt.Errorf("校验失败")
			continue
		}
		if err := os.Rename(tmp, dest); err != nil {
			_ = os.Remove(dest)
			if err = os.Rename(tmp, dest); err != nil {
				_ = os.Remove(tmp)
				lastErr = err
				continue
			}
		}
		if onLine != nil {
			onLine("源码包已下载：" + pkg.file)
		}
		return cacheDir, true
	}
	if onLine != nil {
		if lastErr != nil {
			onLine("预下载源码失败，交由 pyenv 直接下载：" + lastErr.Error())
		} else {
			onLine("预下载源码失败，交由 pyenv 直接下载")
		}
	}
	return "", false
}

func verifyChecksum(path, checksum string) bool {
	checksum = strings.ToLower(strings.TrimSpace(checksum))
	if checksum == "" {
		return true
	}
	var h hash.Hash
	switch len(checksum) {
	case 64:
		h = sha256.New()
	case 32:
		h = md5.New()
	default:
		return true
	}
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	if _, err := io.Copy(h, f); err != nil {
		return false
	}
	return fmt.Sprintf("%x", h.Sum(nil)) == checksum
}

func withEnv(env []string, key, value string) []string {
	prefix := key + "="
	out := make([]string, 0, len(env)+1)
	for _, kv := range env {
		if strings.HasPrefix(kv, prefix) {
			continue
		}
		out = append(out, kv)
	}
	return append(out, prefix+value)
}
