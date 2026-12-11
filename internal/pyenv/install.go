package pyenv

import (
	"context"
	"fmt"
	"os"
	goruntime "runtime"

	"pyenv-desk/internal/execx"
	"pyenv-desk/internal/platform"
)

// InstallMethod describes how pyenv would be installed on this machine.
type InstallMethod struct {
	Kind    string `json:"kind"`
	Label   string `json:"label"`
	Command string `json:"command"`
}

// DetectInstallMethod picks Homebrew when available, otherwise the official
// git repository (pyenv-win on Windows).
func DetectInstallMethod() InstallMethod {
	root := platform.DefaultPyenvRoot()
	if goruntime.GOOS == "windows" {
		url := "https://github.com/pyenv-win/pyenv-win.git"
		return InstallMethod{Kind: "git", Label: "git clone pyenv-win", Command: "git clone " + url + " " + root}
	}
	if brew := platform.BrewPath(); brew != "" {
		return InstallMethod{Kind: "brew", Label: "Homebrew", Command: brew + " install pyenv"}
	}
	url := "https://github.com/pyenv/pyenv.git"
	return InstallMethod{Kind: "git", Label: "git clone 官方仓库", Command: "git clone " + url + " " + root}
}

// Install installs pyenv, streaming progress to onLine.
func Install(ctx context.Context, r execx.Runner, onLine func(string)) error {
	m := DetectInstallMethod()
	switch m.Kind {
	case "brew":
		brew := platform.BrewPath()
		if brew == "" {
			return fmt.Errorf("未找到 Homebrew")
		}
		if onLine != nil {
			onLine("运行: " + brew + " install pyenv")
		}
		res := r.Stream(ctx, execx.Spec{}, brew, []string{"install", "pyenv"}, onLine)
		if !res.OK() {
			return fmt.Errorf("brew install pyenv failed: %s", firstLine(res.Stderr, res.Err))
		}
		return nil
	case "git":
		root := platform.DefaultPyenvRoot()
		if entries, err := os.ReadDir(root); err == nil && len(entries) > 0 {
			return fmt.Errorf("%s 已存在且非空。若这是已有的 pyenv，请在“设置”中把根目录设为 %s；否则先移走该目录再安装", root, root)
		}
		url := "https://github.com/pyenv/pyenv.git"
		if goruntime.GOOS == "windows" {
			url = "https://github.com/pyenv-win/pyenv-win.git"
		}
		if onLine != nil {
			onLine("运行: git clone " + url + " " + root)
		}
		res := r.Stream(ctx, execx.Spec{}, "git", []string{"clone", "--depth", "1", url, root}, onLine)
		if !res.OK() {
			return fmt.Errorf("git clone failed: %s", firstLine(res.Stderr, res.Err))
		}
		return nil
	default:
		return fmt.Errorf("unsupported install method: %s", m.Kind)
	}
}
