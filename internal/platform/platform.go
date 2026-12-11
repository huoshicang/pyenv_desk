package platform

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// IsWindows reports whether the host is Windows.
func IsWindows() bool { return runtime.GOOS == "windows" }

// PythonPath returns the interpreter path for a pyenv-installed version.
func PythonPath(pyenvRoot, version string) string {
	if IsWindows() {
		return filepath.Join(pyenvRoot, "versions", version, "python.exe")
	}
	return filepath.Join(pyenvRoot, "versions", version, "bin", "python")
}

// VenvPython returns the interpreter path inside a virtualenv.
func VenvPython(venvPath string) string {
	if IsWindows() {
		return filepath.Join(venvPath, "Scripts", "python.exe")
	}
	return filepath.Join(venvPath, "bin", "python")
}

// ActivateCommand returns the shell command that activates a virtualenv.
func ActivateCommand(venvPath string) string {
	if IsWindows() {
		return `"` + filepath.Join(venvPath, "Scripts", "activate.bat") + `"`
	}
	return "source " + shellQuote(filepath.Join(venvPath, "bin", "activate"))
}

func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// DefaultPyenvRoot resolves the pyenv root, honoring PYENV_ROOT.
func DefaultPyenvRoot() string {
	if r := os.Getenv("PYENV_ROOT"); r != "" {
		return r
	}
	home, _ := os.UserHomeDir()
	if IsWindows() {
		return filepath.Join(home, ".pyenv", "pyenv-win")
	}
	return filepath.Join(home, ".pyenv")
}

// PyenvBin returns the pyenv executable path inside a root.
func PyenvBin(root string) string {
	if IsWindows() {
		return filepath.Join(root, "bin", "pyenv.bat")
	}
	return filepath.Join(root, "bin", "pyenv")
}

// DefaultVenvsDir is where venvs created by this app are stored.
func DefaultVenvsDir(home string) string {
	return filepath.Join(home, ".pyenv-desk", "venvs")
}

// ResolveExecutable finds a command via PATH, then via the user's login shell.
// The GUI app does not inherit the shell PATH, so `zsh -lc 'command -v …'`
// is the reliable command-line way to locate pyenv/brew.
func ResolveExecutable(name string) string {
	if p, err := exec.LookPath(name); err == nil {
		return p
	}
	return loginShellLookPath(name)
}

func loginShellLookPath(name string) string {
	if runtime.GOOS == "windows" {
		return ""
	}
	if name == "" || strings.ContainsAny(name, " \t;/|&$`\\\"'") {
		return ""
	}
	shell := os.Getenv("SHELL")
	if shell == "" {
		if runtime.GOOS == "darwin" {
			shell = "/bin/zsh"
		} else {
			shell = "/bin/bash"
		}
	}
	base := filepath.Base(shell)
	var script string
	switch {
	case strings.Contains(base, "zsh"):
		script = "whence -p " + name
	case strings.Contains(base, "bash"):
		script = "type -P " + name
	default:
		script = "command -v " + name
	}
	// -lc covers /etc/paths.d (Homebrew); -ilc also sources .zshrc for PATH.
	for _, flag := range []string{"-lc", "-ilc"} {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		out, err := exec.CommandContext(ctx, shell, flag, script).Output()
		cancel()
		if err != nil {
			continue
		}
		lines := strings.Split(strings.TrimSpace(string(out)), "\n")
		for i := len(lines) - 1; i >= 0; i-- {
			line := strings.TrimSpace(lines[i])
			if strings.HasPrefix(line, "/") {
				return line
			}
		}
	}
	return ""
}

// BrewPath returns the Homebrew executable.
func BrewPath() string {
	return ResolveExecutable("brew")
}

// LooksLikePyenvRoot reports whether p looks like a pyenv root rather than its
// "versions" subdirectory (a common mistake when picking the folder).
func LooksLikePyenvRoot(p string) bool {
	if p == "" {
		return false
	}
	info, err := os.Stat(p)
	if err != nil || !info.IsDir() {
		return false
	}
	if _, err := os.Stat(filepath.Join(p, "versions")); err == nil {
		return true
	}
	if _, err := os.Stat(filepath.Join(p, ".git")); err == nil {
		return true
	}
	if info, err := os.Stat(PyenvBin(p)); err == nil && !info.IsDir() {
		return true
	}
	return false
}
