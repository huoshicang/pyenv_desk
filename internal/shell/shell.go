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
func InitSnippet(pyenvRoot, pyenvBin string) (rcPath, snippet string) {
	home, _ := os.UserHomeDir()
	shell := os.Getenv("SHELL")

	if platform.IsWindows() {
		rcPath = filepath.Join(home, "Documents", "PowerShell", "Microsoft.PowerShell_profile.ps1")
		snippet = fmt.Sprintf(
			"$env:PYENV_ROOT = %q\n"+
				"$env:Path = \"$env:PYENV_ROOT\\bin;$env:Path\"\n"+
				"& %q init - | Invoke-Expression\n",
			pyenvRoot, pyenvBin,
		)
		return rcPath, snippet
	}

	if strings.Contains(shell, "fish") {
		rcPath = filepath.Join(home, ".config", "fish", "config.fish")
		snippet = fmt.Sprintf("set -gx PYENV_ROOT %q\n%q init - | source\n", pyenvRoot, pyenvBin)
		return rcPath, snippet
	}

	rcPath = filepath.Join(home, ".zshrc")
	if strings.Contains(shell, "bash") {
		rcPath = filepath.Join(home, ".bashrc")
	}
	snippet = fmt.Sprintf(
		"export PYENV_ROOT=%q\n"+
			"export PATH=\"$PYENV_ROOT/bin:$PATH\"\n"+
			"eval \"$(%q init -)\"\n",
		pyenvRoot, pyenvBin,
	)
	return rcPath, snippet
}

const (
	beginMarker = "# --- pyenv-desk ---"
	endMarker   = "# --- /pyenv-desk ---"
)

// HasSnippet reports whether the shell integration block is present.
func HasSnippet(rcPath string) bool {
	data, err := os.ReadFile(rcPath)
	if err != nil {
		return false
	}
	return strings.Contains(string(data), beginMarker)
}

// AppendIfMissing appends the snippet to rcPath once, idempotently.
func AppendIfMissing(rcPath, snippet string) error {
	existing, _ := os.ReadFile(rcPath)
	if strings.Contains(string(existing), beginMarker) {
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
	if snippet != "" && !strings.HasSuffix(snippet, "\n") {
		snippet += "\n"
	}
	_, err = fmt.Fprintf(f, "\n%s\n%s%s\n", beginMarker, snippet, endMarker)
	return err
}

// RemoveSnippet removes the block added by AppendIfMissing (including blocks
// written by older versions that had no end marker).
func RemoveSnippet(rcPath, snippet string) error {
	data, err := os.ReadFile(rcPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	text := string(data)
	idx := strings.Index(text, beginMarker)
	if idx < 0 {
		return nil
	}
	removeEnd := len(text)
	rest := text[idx:]
	if endIdx := strings.Index(rest, endMarker); endIdx >= 0 {
		removeEnd = idx + endIdx + len(endMarker)
		if removeEnd < len(text) && text[removeEnd] == '\r' {
			removeEnd++
		}
		if removeEnd < len(text) && text[removeEnd] == '\n' {
			removeEnd++
		}
	} else {
		afterStart := idx + len(beginMarker)
		if nl := strings.IndexByte(text[afterStart:], '\n'); nl >= 0 {
			afterStart += nl + 1
		} else {
			afterStart = len(text)
		}
		sn := snippet
		if sn != "" && !strings.HasSuffix(sn, "\n") {
			sn += "\n"
		}
		if sn != "" && strings.HasPrefix(text[afterStart:], sn) {
			removeEnd = afterStart + len(sn)
		} else {
			removeEnd = afterStart
		}
	}
	updated := text[:idx] + text[removeEnd:]
	info, statErr := os.Stat(rcPath)
	mode := os.FileMode(0o644)
	if statErr == nil {
		mode = info.Mode().Perm()
	}
	return os.WriteFile(rcPath, []byte(updated), mode)
}

func appleQuote(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `"`, `\"`)
	return `"` + s + `"`
}
