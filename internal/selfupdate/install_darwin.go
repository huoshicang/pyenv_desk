//go:build darwin

package selfupdate

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
)

// ExtractApp mounts a DMG and copies its .app bundle into workDir.
func ExtractApp(ctx context.Context, dmg, workDir string, onLine func(string)) (string, error) {
	mnt := filepath.Join(workDir, "mnt")
	if err := os.MkdirAll(mnt, 0o755); err != nil {
		return "", err
	}
	defer func() {
		_ = exec.Command("hdiutil", "detach", mnt, "-quiet", "-force").Run()
	}()

	if onLine != nil {
		onLine("挂载安装包…")
	}
	out, err := exec.CommandContext(ctx, "hdiutil", "attach", "-nobrowse", "-readonly", "-quiet", "-mountpoint", mnt, dmg).CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("挂载 DMG 失败: %s", strings.TrimSpace(string(out)))
	}

	entries, err := os.ReadDir(mnt)
	if err != nil {
		return "", err
	}
	var app string
	for _, e := range entries {
		if e.IsDir() && strings.HasSuffix(e.Name(), ".app") {
			app = filepath.Join(mnt, e.Name())
			break
		}
	}
	if app == "" {
		return "", fmt.Errorf("安装包里没有找到 .app")
	}

	dest := filepath.Join(workDir, "pyenv-desk-new.app")
	_ = os.RemoveAll(dest)
	if onLine != nil {
		onLine("复制新版本…")
	}
	if out, err := exec.CommandContext(ctx, "ditto", app, dest).CombinedOutput(); err != nil {
		return "", fmt.Errorf("复制新版本失败: %s", strings.TrimSpace(string(out)))
	}
	return dest, nil
}

// LaunchReplacer starts a detached script that waits for pid to exit, swaps
// appBundle with newApp, and reopens it.
func LaunchReplacer(appBundle, newApp string, pid int) error {
	script := filepath.Join(filepath.Dir(newApp), "replace.sh")
	body := `#!/bin/bash
set -e
APP="$1"; SRC="$2"; PID="$3"
for i in $(seq 1 120); do
  kill -0 "$PID" 2>/dev/null || break
  sleep 0.5
done
sleep 0.5
BACKUP="${APP}.bak.$$"
if [ -d "$APP" ]; then
  rm -rf "$BACKUP"
  mv "$APP" "$BACKUP"
fi
if ditto "$SRC" "$APP"; then
  xattr -dr com.apple.quarantine "$APP" 2>/dev/null || true
  rm -rf "$BACKUP"
else
  rm -rf "$APP"
  if [ -d "$BACKUP" ]; then mv "$BACKUP" "$APP"; fi
fi
open "$APP" 2>/dev/null || true
rm -rf "$(dirname "$SRC")"
`
	if err := os.WriteFile(script, []byte(body), 0o755); err != nil {
		return err
	}
	cmd := exec.Command("/bin/bash", script, appBundle, newApp, fmt.Sprint(pid))
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	return cmd.Start()
}
