package download

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"pyenv-desk/internal/progress"
)

var allowedHosts = map[string]bool{
	"github.com":                    true,
	"objects.githubusercontent.com": true,
	"api.github.com":                true,
}

// Fetch downloads rawURL into destDir and returns the saved path.
func Fetch(ctx context.Context, rawURL, destDir string, onLine func(string), onProgress progress.Reporter) (string, error) {
	_, name, err := validateURL(rawURL)
	if err != nil {
		return "", err
	}
	destDir, err = filepath.Abs(destDir)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(destDir, 0o755); err != nil {
		return "", err
	}
	dest := filepath.Join(destDir, name)
	if onLine != nil {
		onLine("开始下载 " + name)
	}
	if _, err := FetchTo(ctx, rawURL, dest, "正在下载 "+name, onLine, onProgress); err != nil {
		return "", err
	}
	return dest, nil
}

// FetchTo downloads rawURL to dest through a temporary file, reporting byte
// progress. When onProgress is nil, progress is emitted as text lines.
func FetchTo(ctx context.Context, rawURL, dest, label string, onLine func(string), onProgress progress.Reporter) (int64, error) {
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return 0, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return 0, err
	}
	req.Header.Set("User-Agent", "pyenv-desk")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("下载失败: HTTP %d", resp.StatusCode)
	}

	tmp, err := os.CreateTemp(filepath.Dir(dest), "."+filepath.Base(dest)+".*.part")
	if err != nil {
		return 0, err
	}
	tmpName := tmp.Name()
	ok := false
	defer func() {
		_ = tmp.Close()
		if !ok {
			_ = os.Remove(tmpName)
		}
	}()

	total := resp.ContentLength
	var written int64
	buf := make([]byte, 64*1024)
	last := time.Time{}
	interval := 150 * time.Millisecond
	if onProgress == nil {
		interval = 400 * time.Millisecond
	}
	report := func(force bool) {
		if !force && time.Since(last) < interval {
			return
		}
		last = time.Now()
		if onProgress != nil {
			onProgress(progress.Bytes(label, written, total))
			return
		}
		if onLine != nil {
			onLine(formatProgress(written, total))
		}
	}
	if onProgress != nil {
		report(true)
	}
	for {
		n, rerr := resp.Body.Read(buf)
		if n > 0 {
			if _, werr := tmp.Write(buf[:n]); werr != nil {
				return 0, werr
			}
			written += int64(n)
			report(false)
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			if ctx.Err() != nil {
				return 0, ctx.Err()
			}
			return 0, rerr
		}
	}
	if err := tmp.Close(); err != nil {
		return 0, err
	}
	if err := os.Rename(tmpName, dest); err != nil {
		if rmErr := os.Remove(dest); rmErr != nil && !os.IsNotExist(rmErr) {
			return 0, err
		}
		if err := os.Rename(tmpName, dest); err != nil {
			return 0, err
		}
	}
	ok = true
	if onProgress != nil {
		u := progress.Bytes(label, written, total)
		if total <= 0 {
			u.Percent = 100
			u.Indeterminate = false
		}
		onProgress(u)
	} else if onLine != nil {
		onLine(formatProgress(written, total))
	}
	return written, nil
}

func validateURL(rawURL string) (*url.URL, string, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return nil, "", err
	}
	if u.Scheme != "https" || !allowedHosts[u.Host] {
		return nil, "", fmt.Errorf("不支持的下载地址: %s", u.Host)
	}
	name := filepath.Base(u.Path)
	if name == "" || name == "." || name == "/" {
		return nil, "", fmt.Errorf("无效的下载文件名")
	}
	return u, name, nil
}

func formatProgress(written, total int64) string {
	if total > 0 {
		return fmt.Sprintf("已下载 %.1f / %.1f MB", float64(written)/(1<<20), float64(total)/(1<<20))
	}
	return fmt.Sprintf("已下载 %.1f MB", float64(written)/(1<<20))
}

// Reveal mounts the DMG on macOS or reveals the file in the file manager.
func Reveal(path string) {
	switch runtime.GOOS {
	case "darwin":
		if strings.HasSuffix(strings.ToLower(path), ".dmg") {
			_ = exec.Command("open", path).Start()
			return
		}
		_ = exec.Command("open", "-R", path).Start()
	case "windows":
		_ = exec.Command("explorer", "/select,", path).Start()
	default:
		_ = exec.Command("xdg-open", filepath.Dir(path)).Start()
	}
}
