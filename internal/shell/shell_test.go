package shell

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestShellSnippetLifecycle(t *testing.T) {
	rc := filepath.Join(t.TempDir(), ".zshrc")
	original := "# existing\nexport FOO=1\n"
	if err := os.WriteFile(rc, []byte(original), 0o644); err != nil {
		t.Fatal(err)
	}
	snippet := "export PYENV_ROOT=\"/x\"\neval \"$(pyenv init -)\"\n"

	if HasSnippet(rc) {
		t.Fatalf("should not report snippet before append")
	}
	if err := AppendIfMissing(rc, snippet); err != nil {
		t.Fatalf("AppendIfMissing: %v", err)
	}
	if err := AppendIfMissing(rc, snippet); err != nil {
		t.Fatalf("second AppendIfMissing: %v", err)
	}
	data, err := os.ReadFile(rc)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(data), beginMarker) != 1 {
		t.Fatalf("snippet added more than once:\n%s", string(data))
	}
	if !HasSnippet(rc) {
		t.Fatalf("HasSnippet should be true after append")
	}

	if err := RemoveSnippet(rc, snippet); err != nil {
		t.Fatalf("RemoveSnippet: %v", err)
	}
	if HasSnippet(rc) {
		t.Fatalf("HasSnippet should be false after remove")
	}
	data, _ = os.ReadFile(rc)
	if !strings.Contains(string(data), "export FOO=1") {
		t.Fatalf("existing content was lost:\n%s", string(data))
	}
	if strings.Contains(string(data), "pyenv init -") {
		t.Fatalf("snippet lines were not removed:\n%s", string(data))
	}
}

func TestRemoveLegacySnippet(t *testing.T) {
	rc := filepath.Join(t.TempDir(), ".zshrc")
	snippet := "export PYENV_ROOT=\"/x\"\neval \"$(pyenv init -)\"\n"
	legacy := "export FOO=1\n\n" + beginMarker + "\n" + snippet
	if err := os.WriteFile(rc, []byte(legacy), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := RemoveSnippet(rc, snippet); err != nil {
		t.Fatalf("RemoveSnippet legacy: %v", err)
	}
	data, _ := os.ReadFile(rc)
	if strings.Contains(string(data), beginMarker) || strings.Contains(string(data), "pyenv init -") {
		t.Fatalf("legacy snippet not removed:\n%s", string(data))
	}
	if !strings.Contains(string(data), "export FOO=1") {
		t.Fatalf("existing content was lost:\n%s", string(data))
	}
}
