package pyenv

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"pyenv-desk/internal/execx"
	"pyenv-desk/internal/platform"
)

// ManageInfo describes how pyenv is installed on this machine.
type ManageInfo struct {
	Kind string `json:"kind"` // "brew" or "git"
	Root string `json:"root"`
}

// DetectManageInfo reports whether pyenv came from Homebrew or a git checkout.
func DetectManageInfo() ManageInfo {
	root := platform.DefaultPyenvRoot()
	if _, err := os.Stat(filepath.Join(root, ".git")); err == nil {
		return ManageInfo{Kind: "git", Root: root}
	}
	if brew := platform.BrewPath(); brew != "" {
		if exec.Command(brew, "list", "--versions", "pyenv").Run() == nil {
			return ManageInfo{Kind: "brew", Root: root}
		}
	}
	for _, bin := range platform.PyenvCandidates(root) {
		if !strings.Contains(bin, "Cellar") && !strings.Contains(bin, "homebrew") {
			continue
		}
		if info, err := os.Stat(bin); err == nil && !info.IsDir() {
			return ManageInfo{Kind: "brew", Root: root}
		}
	}
	return ManageInfo{Kind: "git", Root: root}
}

// Update upgrades pyenv (brew upgrade or git pull).
func Update(ctx context.Context, r execx.Runner, onLine func(string)) error {
	info := DetectManageInfo()
	if info.Kind == "brew" {
		brew := platform.BrewPath()
		if brew == "" {
			return fmt.Errorf("未找到 Homebrew")
		}
		if onLine != nil {
			onLine("运行: " + brew + " upgrade pyenv")
		}
		res := r.Stream(ctx, execx.Spec{}, brew, []string{"upgrade", "pyenv"}, onLine)
		if !res.OK() {
			return fmt.Errorf("brew upgrade pyenv failed: %s", firstLine(res.Stderr, res.Err))
		}
		return nil
	}
	if _, err := os.Stat(filepath.Join(info.Root, ".git")); err != nil {
		return fmt.Errorf("找不到 pyenv 的 git 仓库：%s", info.Root)
	}
	if onLine != nil {
		onLine("运行: git -C " + info.Root + " pull --ff-only")
	}
	res := r.Stream(ctx, execx.Spec{}, "git", []string{"-C", info.Root, "pull", "--ff-only"}, onLine)
	if !res.OK() {
		return fmt.Errorf("git pull failed: %s", firstLine(res.Stderr, res.Err))
	}
	return nil
}

// Uninstall removes pyenv. A git install removes the whole root directory, which
// also removes every Python version installed there.
func Uninstall(ctx context.Context, r execx.Runner, onLine func(string)) error {
	info := DetectManageInfo()
	if info.Kind == "brew" {
		brew := platform.BrewPath()
		if brew == "" {
			return fmt.Errorf("未找到 Homebrew")
		}
		if onLine != nil {
			onLine("运行: " + brew + " uninstall pyenv")
		}
		res := r.Stream(ctx, execx.Spec{}, brew, []string{"uninstall", "pyenv"}, onLine)
		if !res.OK() {
			return fmt.Errorf("brew uninstall pyenv failed: %s", firstLine(res.Stderr, res.Err))
		}
		return nil
	}
	if onLine != nil {
		onLine("将删除目录: " + info.Root)
	}
	versions := filepath.Join(info.Root, "versions")
	if hasInstalledVersions(info.Root) {
		return fmt.Errorf("检测到 %s 下还有已安装的 Python 版本，已取消卸载以避免误删。请先备份或手动处理该目录", versions)
	}
	return os.RemoveAll(info.Root)
}

func hasInstalledVersions(root string) bool {
	entries, err := os.ReadDir(filepath.Join(root, "versions"))
	return err == nil && len(entries) > 0
}
