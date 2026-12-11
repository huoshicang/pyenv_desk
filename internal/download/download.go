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
)

var allowedHosts = map[string]bool{
	"github.com":                    true,
	"objects.githubusercontent.com": true,
	"api.github.com":                true,
}

// Fetch downloads rawURL into destDir and returns the saved path.
func Fetch(ctx context.Context, rawURL, destDir string, onLine func(string)) (string, error) {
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

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "pyenv-desk")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("下载失败: HTTP %d", resp.StatusCode)
	}

	f, err := os.Create(dest)
	if err != nil {
		return "", err
	}
	ok := false
	defer func() {
		f.Close()
		if !ok {
			_ = os.Remove(dest)
		}
	}()

	total := resp.ContentLength
	var written int64
	buf := make([]byte, 64*1024)
	last := time.Now()
	if onLine != nil {
		onLine("开始下载 " + name)
	}
	for {
		n, rerr := resp.Body.Read(buf)
		if n > 0 {
			if _, werr := f.Write(buf[:n]); werr != nil {
				return "", werr
			}
			written += int64(n)
			if onLine != nil && time.Since(last) >= 400*time.Millisecond {
				onLine(formatProgress(written, total))
				last = time.Now()
			}
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			return "", rerr
		}
	}
	if onLine != nil {
		onLine(formatProgress(written, total))
	}
	ok = true
	return dest, nil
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
