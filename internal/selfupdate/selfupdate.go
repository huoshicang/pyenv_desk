package selfupdate

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// ErrUnsupported is returned on platforms without an installer.
var ErrUnsupported = errors.New("当前平台暂不支持一键安装，请使用“仅下载”")

// AppBundleFromExecutable extracts the .app bundle containing exe.
func AppBundleFromExecutable(exe string) (string, error) {
	exe = filepath.Clean(exe)
	if !filepath.IsAbs(exe) {
		return "", fmt.Errorf("路径必须是绝对路径")
	}
	parts := strings.Split(exe, string(filepath.Separator))
	for i := len(parts) - 1; i >= 0; i-- {
		if strings.HasSuffix(parts[i], ".app") {
			bundle := strings.Join(parts[:i+1], string(filepath.Separator))
			if bundle == "" {
				bundle = string(filepath.Separator) + parts[i]
			}
			return bundle, nil
		}
	}
	return "", fmt.Errorf("当前不是 .app 包运行，无法自动更新")
}

// CurrentAppBundle returns the .app bundle of the running process.
func CurrentAppBundle() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		exe = resolved
	}
	return AppBundleFromExecutable(exe)
}

// IsTranslocated reports whether the app runs from an App Translocation path.
func IsTranslocated(path string) bool {
	return strings.Contains(path, "/AppTranslocation/")
}
