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
	if _, err := exec.LookPath("brew"); err == nil {
		if exec.Command("brew", "list", "--versions", "pyenv").Run() == nil {
			return ManageInfo{Kind: "brew", Root: root}
		}
	}
	if bin, err := exec.LookPath("pyenv"); err == nil {
		if strings.Contains(bin, "Cellar") || strings.Contains(bin, "homebrew") {
			return ManageInfo{Kind: "brew", Root: root}
		}
	}
	return ManageInfo{Kind: "git", Root: root}
}

// Update upgrades pyenv (brew upgrade or git pull).
func Update(ctx context.Context, r execx.Runner, onLine func(string)) error {
	info := DetectManageInfo()
	if info.Kind == "brew" {
		if onLine != nil {
			onLine("运行: brew upgrade pyenv")
		}
		res := r.Stream(ctx, execx.Spec{}, "brew", []string{"upgrade", "pyenv"}, onLine)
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
		if onLine != nil {
			onLine("运行: brew uninstall pyenv")
		}
		res := r.Stream(ctx, execx.Spec{}, "brew", []string{"uninstall", "pyenv"}, onLine)
		if !res.OK() {
			return fmt.Errorf("brew uninstall pyenv failed: %s", firstLine(res.Stderr, res.Err))
		}
		return nil
	}
	if onLine != nil {
		onLine("将删除目录: " + info.Root)
	}
	return os.RemoveAll(info.Root)
}
