package shell

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"pyenv-desk/internal/execx"
	"pyenv-desk/internal/platform"
)

// OpenTerminal launches the user's terminal with the virtualenv activated.
func OpenTerminal(_ context.Context, _ execx.Runner, venvPath string) error {
	cmd := platform.ActivateCommand(venvPath)
	switch runtime.GOOS {
	case "darwin":
		script := fmt.Sprintf(`tell application "Terminal" to do script %s`, appleQuote(cmd))
		return exec.Command("osascript", "-e", script).Start()
	case "windows":
		return exec.Command("cmd", "/c", "start", "", "cmd", "/k", cmd).Start()
	default:
		candidates := [][]string{
			{"x-terminal-emulator", "-e", "bash", "-c", cmd + "; exec bash"},
			{"gnome-terminal", "--", "bash", "-c", cmd + "; exec bash"},
			{"konsole", "-e", "bash", "-c", cmd + "; exec bash"},
			{"xterm", "-e", "bash", "-c", cmd + "; exec bash"},
		}
		for _, c := range candidates {
			if _, err := exec.LookPath(c[0]); err == nil {
				return exec.Command(c[0], c[1:]...).Start()
			}
		}
		return fmt.Errorf("no supported terminal emulator found")
	}
}

// InitSnippet returns the rc file to edit and the lines to add for pyenv.
func InitSnippet(pyenvRoot string) (rcPath, snippet string) {
	home, _ := os.UserHomeDir()
	shell := os.Getenv("SHELL")
	bin := platform.PyenvBin(pyenvRoot)

	if platform.IsWindows() {
		rcPath = filepath.Join(home, "Documents", "PowerShell", "Microsoft.PowerShell_profile.ps1")
		snippet = fmt.Sprintf(
			"$env:PYENV_ROOT = %q\n"+
				"$env:Path = \"$env:PYENV_ROOT\\bin;$env:Path\"\n"+
				"& %q init - | Invoke-Expression\n",
			pyenvRoot, bin,
		)
		return rcPath, snippet
	}

	if strings.Contains(shell, "fish") {
		rcPath = filepath.Join(home, ".config", "fish", "config.fish")
		snippet = fmt.Sprintf("set -gx PYENV_ROOT %q\n%s init - | source\n", pyenvRoot, bin)
		return rcPath, snippet
	}

	rcPath = filepath.Join(home, ".zshrc")
	if strings.Contains(shell, "bash") {
		rcPath = filepath.Join(home, ".bashrc")
	}
	snippet = fmt.Sprintf(
		"export PYENV_ROOT=%q\n"+
			"export PATH=\"$PYENV_ROOT/bin:$PATH\"\n"+
			"eval \"$(%s init -)\"\n",
		pyenvRoot, bin,
	)
	return rcPath, snippet
}

const marker = "# --- pyenv-desk ---"

// AppendIfMissing appends the snippet to rcPath once, idempotently.
func AppendIfMissing(rcPath, snippet string) error {
	existing, _ := os.ReadFile(rcPath)
	if strings.Contains(string(existing), marker) {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(rcPath), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(rcPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = fmt.Fprintf(f, "\n%s\n%s", marker, snippet)
	return err
}

func appleQuote(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `"`, `\"`)
	return `"` + s + `"`
}
