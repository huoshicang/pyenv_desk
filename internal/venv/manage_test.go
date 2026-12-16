package venv

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"pyenv-desk/internal/execx"
	"pyenv-desk/internal/platform"
)

type cloneRunner struct{}

func (cloneRunner) Run(context.Context, execx.Spec, string, ...string) execx.Result {
	return execx.Result{Code: 0}
}

func (cloneRunner) Stream(_ context.Context, _ execx.Spec, name string, args []string, _ func(string)) execx.Result {
	if len(args) >= 3 && args[0] == "-m" && args[1] == "venv" {
		target := args[2]
		sp := filepath.Join(target, "lib", "python3.12", "site-packages")
		if err := os.MkdirAll(sp, 0o755); err != nil {
			return execx.Result{Code: 1, Err: err}
		}
		_ = os.WriteFile(filepath.Join(target, "pyvenv.cfg"), []byte("version = 3.12.0\n"), 0o644)
		py := platform.VenvPython(target)
		_ = os.MkdirAll(filepath.Dir(py), 0o755)
		_ = os.WriteFile(py, nil, 0o755)
		return execx.Result{Code: 0}
	}
	return execx.Result{Code: 1, Err: fmt.Errorf("unexpected command")}
}

func TestCloneVenvCopiesPackages(t *testing.T) {
	src := makeEnv(t)
	srcSP := filepath.Join(src, "lib", "python3.12", "site-packages")
	if err := os.MkdirAll(filepath.Join(srcSP, "demo"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(srcSP, "demo", "__init__.py"), []byte("x = 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	real := t.TempDir()
	if err := os.WriteFile(filepath.Join(real, "mod.py"), []byte("y = 2\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(real, filepath.Join(srcSP, "linked")); err != nil {
		t.Fatal(err)
	}

	m := &Manager{Runner: cloneRunner{}}
	target := filepath.Join(t.TempDir(), "copy-env")
	if err := m.Clone(context.Background(), src, target, nil); err != nil {
		t.Fatalf("Clone: %v", err)
	}
	dstSP := filepath.Join(target, "lib", "python3.12", "site-packages")
	data, err := os.ReadFile(filepath.Join(dstSP, "demo", "__init__.py"))
	if err != nil || string(data) != "x = 1\n" {
		t.Fatalf("demo package not copied: %q, %v", string(data), err)
	}
	info, err := os.Lstat(filepath.Join(dstSP, "linked"))
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode()&os.ModeSymlink != 0 {
		t.Fatalf("clone should copy linked package contents, not symlink it")
	}
	if _, err := os.Stat(filepath.Join(dstSP, "linked", "mod.py")); err != nil {
		t.Fatal(err)
	}

	if err := m.Clone(context.Background(), src, target, nil); err == nil {
		t.Fatalf("expected error when target exists")
	}
	if err := m.Clone(context.Background(), src, filepath.Join(src, "nested"), nil); err == nil {
		t.Fatalf("expected error when target is inside source")
	}
}

func TestRenameVenvRewritesScripts(t *testing.T) {
	root := t.TempDir()
	src := filepath.Join(root, "old-env")
	binDir := filepath.Join(src, "bin")
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		t.Fatal(err)
	}
	activate := filepath.Join(binDir, "activate")
	script := "VIRTUAL_ENV=\"" + src + "\"\nexport PATH=\"" + src + "/bin:$PATH\"\n"
	if err := os.WriteFile(activate, []byte(script), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, "pyvenv.cfg"), []byte("version = 3.12.0\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	py := platform.VenvPython(src)
	if err := os.WriteFile(py, nil, 0o755); err != nil {
		t.Fatal(err)
	}

	m := &Manager{}
	dst, err := m.Rename(src, "new-env")
	if err != nil {
		t.Fatalf("Rename: %v", err)
	}
	want := filepath.Join(root, "new-env")
	if dst != want {
		t.Fatalf("dst = %q, want %q", dst, want)
	}
	data, err := os.ReadFile(filepath.Join(want, "bin", "activate"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), want) || strings.Contains(string(data), src) {
		t.Fatalf("activate script not rewritten: %q", string(data))
	}
	if _, err := os.Stat(src); !os.IsNotExist(err) {
		t.Fatalf("old directory should be gone")
	}

	taken := filepath.Join(root, "taken")
	if err := os.MkdirAll(taken, 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := m.Rename(want, "taken"); err == nil {
		t.Fatalf("expected error for existing target")
	}
	if _, err := m.Rename(want, "../escape"); err == nil {
		t.Fatalf("expected error for path-like name")
	}
}
