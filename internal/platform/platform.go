package platform

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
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

// BrewPath returns the Homebrew executable, checking PATH and common prefixes.
// GUI apps launched from Finder do not get /opt/homebrew/bin on PATH.
func BrewPath() string {
	if p, err := exec.LookPath("brew"); err == nil {
		return p
	}
	for _, p := range []string{"/opt/homebrew/bin/brew", "/usr/local/bin/brew"} {
		if info, err := os.Stat(p); err == nil && !info.IsDir() {
			return p
		}
	}
	return ""
}

// PyenvCandidates lists plausible pyenv binaries for a root.
func PyenvCandidates(root string) []string {
	out := make([]string, 0, 4)
	if root != "" {
		out = append(out, PyenvBin(root))
	}
	if IsWindows() {
		return out
	}
	home, _ := os.UserHomeDir()
	out = append(out,
		"/opt/homebrew/bin/pyenv",
		"/usr/local/bin/pyenv",
		filepath.Join(home, ".pyenv", "bin", "pyenv"),
	)
	return out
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
