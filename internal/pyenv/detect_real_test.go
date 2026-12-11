package pyenv

import (
	"os"
	"path/filepath"
	"testing"

	"pyenv-desk/internal/execx"
)

// TestDetectRealWithMinimalPath runs Detect with a Finder-like PATH (no
// /opt/homebrew/bin) and with an invalid <root>/versions override.
func TestDetectRealWithMinimalPath(t *testing.T) {
	if os.Getenv("PYENVDESK_INTEGRATION") == "" {
		t.Skip("set PYENVDESK_INTEGRATION=1 to run against the real pyenv")
	}
	home, _ := os.UserHomeDir()
	overrides := []string{
		"",
		filepath.Join(home, ".pyenv"),
		filepath.Join(home, ".pyenv", "versions"),
	}
	for _, override := range overrides {
		c, err := Detect(execx.OS{}, override)
		if err != nil {
			t.Fatalf("override %q: %v", override, err)
		}
		if c.Bin == "" || c.Root == "" {
			t.Fatalf("override %q: empty bin/root", override)
		}
		if filepath.Base(c.Root) == "versions" {
			t.Fatalf("override %q resolved root to a versions dir: %s", override, c.Root)
		}
		t.Logf("override=%q bin=%s root=%s version=%s", override, c.Bin, c.Root, c.Version)
	}
}
