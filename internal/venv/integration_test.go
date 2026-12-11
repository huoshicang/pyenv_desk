package venv

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"pyenv-desk/internal/execx"
	"pyenv-desk/internal/platform"
	"pyenv-desk/internal/pyenv"
)

// TestRealCreate builds a real venv. Skipped unless PYENVDESK_INTEGRATION=1.
func TestRealCreate(t *testing.T) {
	if os.Getenv("PYENVDESK_INTEGRATION") == "" {
		t.Skip("set PYENVDESK_INTEGRATION=1 to run against the real pyenv")
	}
	ctx := context.Background()
	c, err := pyenv.Detect(execx.OS{}, "")
	if err != nil {
		t.Fatalf("detect: %v", err)
	}
	base := c.Global(ctx)
	if base == "" {
		t.Fatalf("no global version")
	}

	managed := t.TempDir()
	target := filepath.Join(managed, "demo")
	m := &Manager{Runner: execx.OS{}, PyenvRoot: c.Root, VenvsDir: managed}

	v, err := m.Create(ctx, CreateOptions{Base: base, Target: target}, nil)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	t.Logf("created %s", v.Path)

	list := m.List()
	if len(list) != 1 {
		t.Fatalf("want 1 venv, got %d", len(list))
	}
	if list[0].BaseVersion == "" {
		t.Fatalf("expected base version, got %+v", list[0])
	}
	t.Logf("listed %+v", list[0])

	if err := m.Delete(target); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := os.Stat(target); !os.IsNotExist(err) {
		t.Fatalf("expected target removed, stat err = %v", err)
	}
}

// TestResolveRealProject resolves a real project folder (e.g. PyCharm's
// ./<project> with .venv). Set PYENVDESK_PROJECT_DIR to run it.
func TestResolveRealProject(t *testing.T) {
	if os.Getenv("PYENVDESK_INTEGRATION") == "" {
		t.Skip("set PYENVDESK_INTEGRATION=1 to run")
	}
	project := os.Getenv("PYENVDESK_PROJECT_DIR")
	if project == "" {
		t.Skip("set PYENVDESK_PROJECT_DIR to a project folder")
	}
	got, err := ResolveEnvDir(project)
	if err != nil {
		t.Fatalf("ResolveEnvDir(%s): %v", project, err)
	}
	if !IsEnvDir(got) {
		t.Fatalf("resolved path is not an env: %s", got)
	}
	t.Logf("%s -> %s", project, got)
}

func TestRealSelectiveInheritance(t *testing.T) {
	if os.Getenv("PYENVDESK_INTEGRATION") == "" {
		t.Skip("set PYENVDESK_INTEGRATION=1 to run against the real pyenv")
	}
	ctx := context.Background()
	c, err := pyenv.Detect(execx.OS{}, "")
	if err != nil {
		t.Fatalf("detect: %v", err)
	}
	base := c.Global(ctx)

	manager := t.TempDir()
	m := &Manager{Runner: execx.OS{}, PyenvRoot: c.Root, VenvsDir: manager}

	pkgs, err := m.ListPackages(base)
	if err != nil {
		t.Fatalf("list packages: %v", err)
	}
	have := map[string]bool{}
	for _, p := range pkgs {
		have[p.Name] = true
	}
	for _, need := range []string{"click", "blinker", "cffi", "pycparser"} {
		if !have[need] {
			t.Skipf("base interpreter lacks %s; skipping", need)
		}
	}
	if !have["flask"] {
		t.Skip("base interpreter lacks flask; skipping negative check")
	}

	target := filepath.Join(manager, "inherit-demo")
	if _, err := m.Create(ctx, CreateOptions{
		Base:     base,
		Target:   target,
		Packages: []string{"click", "blinker", "cffi", "pycparser"},
	}, nil); err != nil {
		t.Fatalf("create: %v", err)
	}
	defer m.Delete(target)

	sp, err := findSitePackages(target)
	if err != nil {
		t.Fatalf("site-packages: %v", err)
	}
	for _, name := range []string{"click", "blinker", "cffi", "pycparser"} {
		info, err := os.Lstat(filepath.Join(sp, name))
		if err != nil || info.Mode()&os.ModeSymlink == 0 {
			t.Fatalf("%s should be a symlink (err=%v)", name, err)
		}
	}
	so, _ := filepath.Glob(filepath.Join(sp, "_cffi_backend*"))
	if len(so) == 0 {
		t.Fatalf("companion _cffi_backend extension was not linked")
	}
	if info, err := os.Lstat(so[0]); err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("_cffi_backend should be a symlink (err=%v)", err)
	}
	if _, err := os.Lstat(filepath.Join(sp, "flask")); !os.IsNotExist(err) {
		t.Fatalf("flask should not be inherited, lstat err = %v", err)
	}

	res := (execx.OS{}).Run(ctx, execx.Spec{}, platform.VenvPython(target), "-c", "import click, blinker, cffi; print('import-ok')")
	if !res.OK() {
		t.Fatalf("import failed: %s", res.Stderr)
	}
	t.Logf("inherited packages import fine: %s", res.Stdout)
}
