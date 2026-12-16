package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestProjectVersionSearchesUpwards(t *testing.T) {
	root := t.TempDir()
	proj := filepath.Join(root, "proj")
	sub := filepath.Join(proj, "sub", "deep")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	versionFile := filepath.Join(proj, ".python-version")
	if err := os.WriteFile(versionFile, []byte("# comment\n3.12.0\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	a := &App{}
	info, err := a.ProjectVersion(sub)
	if err != nil {
		t.Fatalf("ProjectVersion: %v", err)
	}
	if info.Dir != sub || info.File != versionFile || info.Version != "3.12.0" || info.Exists {
		t.Fatalf("unexpected info: %+v", info)
	}

	sysDir := filepath.Join(root, "sys")
	if err := os.MkdirAll(sysDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sysDir, ".python-version"), []byte("system\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	info, err = a.ProjectVersion(sysDir)
	if err != nil || info.Version != "system" || !info.Exists {
		t.Fatalf("unexpected system info: %+v, err=%v", info, err)
	}

	emptyDir := filepath.Join(root, "empty")
	if err := os.MkdirAll(emptyDir, 0o755); err != nil {
		t.Fatal(err)
	}
	info, err = a.ProjectVersion(emptyDir)
	if err != nil {
		t.Fatalf("ProjectVersion empty: %v", err)
	}
	if info.File != "" || info.Version != "" {
		t.Fatalf("expected no version file, got %+v", info)
	}
}
