package platform

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLooksLikePyenvRoot(t *testing.T) {
	empty := t.TempDir()
	if LooksLikePyenvRoot(empty) {
		t.Fatalf("empty dir should not look like a pyenv root")
	}

	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "versions"), 0o755); err != nil {
		t.Fatal(err)
	}
	if !LooksLikePyenvRoot(root) {
		t.Fatalf("root with versions/ should be valid")
	}
	if LooksLikePyenvRoot(filepath.Join(root, "versions")) {
		t.Fatalf("root/versions should not be valid")
	}

	gitRoot := t.TempDir()
	bin := PyenvBin(gitRoot)
	if err := os.MkdirAll(filepath.Dir(bin), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(bin, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if !LooksLikePyenvRoot(gitRoot) {
		t.Fatalf("root with a pyenv binary should be valid")
	}
}
