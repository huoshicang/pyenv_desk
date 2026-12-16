package versionsguard

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func makeRoot(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	for _, name := range []string{"3.12.0", "3.14.7"} {
		bin := filepath.Join(root, "versions", name, "bin")
		if err := os.MkdirAll(bin, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(bin, "python"), []byte("#!/bin/sh\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(root, "version"), []byte("3.14.7\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return root
}

func TestPrepareAndRestore(t *testing.T) {
	root := makeRoot(t)
	backupRoot := filepath.Join(t.TempDir(), "backups")

	snap, err := Prepare(root, backupRoot, copyTree, nil)
	if err != nil {
		t.Fatalf("Prepare: %v", err)
	}
	if snap == nil || len(snap.Manifest.Versions) != 2 {
		t.Fatalf("unexpected snapshot: %+v", snap)
	}
	if _, err := os.Stat(filepath.Join(snap.Dir, "manifest.json")); err != nil {
		t.Fatalf("manifest missing: %v", err)
	}

	if err := os.RemoveAll(filepath.Join(root, "versions", "3.14.7")); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(root, "version")); err != nil {
		t.Fatal(err)
	}
	missing := snap.Missing()
	if len(missing) != 1 || missing[0] != "3.14.7" {
		t.Fatalf("missing = %v", missing)
	}
	var lines []string
	if err := snap.RestoreMissing(func(line string) { lines = append(lines, line) }); err != nil {
		t.Fatalf("RestoreMissing: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "versions", "3.14.7", "bin", "python")); err != nil {
		t.Fatalf("version not restored: %v", err)
	}
	data, err := os.ReadFile(filepath.Join(root, "version"))
	if err != nil || strings.TrimSpace(string(data)) != "3.14.7" {
		t.Fatalf("global version not restored: %q, %v", string(data), err)
	}
	if len(snap.Missing()) != 0 {
		t.Fatalf("nothing should be missing after restore")
	}
	if len(lines) == 0 {
		t.Fatalf("expected progress output")
	}
}

func TestRecoverPending(t *testing.T) {
	root := makeRoot(t)
	backupRoot := filepath.Join(t.TempDir(), "backups")
	snap, err := Prepare(root, backupRoot, copyTree, nil)
	if err != nil || snap == nil {
		t.Fatalf("Prepare: %v", err)
	}
	if err := snap.MarkPending(backupRoot); err != nil {
		t.Fatalf("MarkPending: %v", err)
	}
	if err := os.RemoveAll(filepath.Join(root, "versions", "3.12.0")); err != nil {
		t.Fatal(err)
	}
	notice, err := RecoverPending(backupRoot, copyTree, nil)
	if err != nil {
		t.Fatalf("RecoverPending: %v", err)
	}
	if !strings.Contains(notice, "3.12.0") {
		t.Fatalf("notice = %q", notice)
	}
	if _, err := os.Stat(filepath.Join(root, "versions", "3.12.0", "bin", "python")); err != nil {
		t.Fatalf("version not restored: %v", err)
	}
	if _, err := os.Stat(filepath.Join(backupRoot, "pending.json")); !os.IsNotExist(err) {
		t.Fatalf("pending marker should be removed")
	}
	if notice, _ := RecoverPending(backupRoot, copyTree, nil); notice != "" {
		t.Fatalf("second recovery should be a no-op")
	}
}

func TestRecoverLatestAfterRootRemoved(t *testing.T) {
	root := makeRoot(t)
	backupRoot := filepath.Join(t.TempDir(), "backups")
	if _, err := Prepare(root, backupRoot, copyTree, nil); err != nil {
		t.Fatalf("Prepare: %v", err)
	}
	if err := os.RemoveAll(root); err != nil {
		t.Fatal(err)
	}
	notice, err := RecoverLatest(root, backupRoot, copyTree, nil)
	if err != nil {
		t.Fatalf("RecoverLatest: %v", err)
	}
	if !strings.Contains(notice, "3.14.7") || !strings.Contains(notice, "3.12.0") {
		t.Fatalf("notice = %q", notice)
	}
	if _, err := os.Stat(filepath.Join(root, "versions", "3.14.7", "bin", "python")); err != nil {
		t.Fatalf("version not restored: %v", err)
	}
	data, err := os.ReadFile(filepath.Join(root, "version"))
	if err != nil || strings.TrimSpace(string(data)) != "3.14.7" {
		t.Fatalf("global version not restored: %q, %v", string(data), err)
	}
}

func TestRecoverLatestSkipsIntactRoot(t *testing.T) {
	root := makeRoot(t)
	backupRoot := filepath.Join(t.TempDir(), "backups")
	if _, err := Prepare(root, backupRoot, copyTree, nil); err != nil {
		t.Fatalf("Prepare: %v", err)
	}
	notice, err := RecoverLatest(root, backupRoot, copyTree, nil)
	if err != nil || notice != "" {
		t.Fatalf("unexpected recovery on intact root: %q, %v", notice, err)
	}
}

func TestEnsureRecent(t *testing.T) {
	root := makeRoot(t)
	backupRoot := filepath.Join(t.TempDir(), "backups")
	snap, err := EnsureRecent(root, backupRoot, time.Hour, copyTree, nil)
	if err != nil || snap == nil {
		t.Fatalf("first EnsureRecent should create a snapshot: %v", err)
	}
	if snap, err := EnsureRecent(root, backupRoot, time.Hour, copyTree, nil); err != nil || snap != nil {
		t.Fatalf("recent unchanged versions should not be backed up again")
	}
	bin := filepath.Join(root, "versions", "3.13.0", "bin")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bin, "python"), nil, 0o755); err != nil {
		t.Fatal(err)
	}
	snap, err = EnsureRecent(root, backupRoot, time.Hour, copyTree, nil)
	if err != nil || snap == nil || len(snap.Manifest.Versions) != 3 {
		t.Fatalf("changed versions should trigger a new snapshot: %+v, %v", snap, err)
	}
}

func TestPrepareSkipsEmptyRoot(t *testing.T) {
	root := t.TempDir()
	snap, err := Prepare(root, filepath.Join(t.TempDir(), "backups"), copyTree, nil)
	if err != nil {
		t.Fatalf("Prepare: %v", err)
	}
	if snap != nil {
		t.Fatalf("expected no snapshot for an empty root")
	}
}
