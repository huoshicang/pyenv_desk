package venv

import (
	"os"
	"path/filepath"
	"testing"

	"pyenv-desk/internal/platform"
)

func TestReadVenvParsesConfig(t *testing.T) {
	dir := t.TempDir()
	cfg := "home = /base/bin\ninclude-system-site-packages = true\nversion = 3.12.0\n"
	if err := os.WriteFile(filepath.Join(dir, "pyvenv.cfg"), []byte(cfg), 0o644); err != nil {
		t.Fatal(err)
	}

	v := read(dir)
	if v.Name != filepath.Base(dir) {
		t.Fatalf("name = %q", v.Name)
	}
	if v.BaseVersion != "3.12.0" {
		t.Fatalf("baseVersion = %q", v.BaseVersion)
	}
	if !v.SystemSite {
		t.Fatalf("expected systemSite true")
	}
}

func TestReadPackagesAndLink(t *testing.T) {
	src := t.TempDir()
	if err := os.MkdirAll(filepath.Join(src, "demo"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src, "demo", "__init__.py"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	dist := filepath.Join(src, "demo-1.0.dist-info")
	if err := os.MkdirAll(dist, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dist, "top_level.txt"), []byte("demo\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	pkgs, err := readPackages(src)
	if err != nil {
		t.Fatalf("readPackages: %v", err)
	}
	if len(pkgs) != 1 {
		t.Fatalf("want 1 package, got %d", len(pkgs))
	}
	if pkgs[0].Name != "demo" || pkgs[0].Version != "1.0" || pkgs[0].DistInfo != "demo-1.0.dist-info" {
		t.Fatalf("unexpected package: %+v", pkgs[0])
	}

	dst := t.TempDir()
	if err := linkPackages(src, dst, []string{"demo"}); err != nil {
		t.Fatalf("linkPackages: %v", err)
	}
	info, err := os.Lstat(filepath.Join(dst, "demo"))
	if err != nil {
		t.Fatalf("linked package missing: %v", err)
	}
	if info.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("expected demo to be a symlink, mode=%v", info.Mode())
	}
	if _, err := os.Lstat(filepath.Join(dst, "demo-1.0.dist-info")); err != nil {
		t.Fatalf("dist-info symlink missing: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dst, "demo", "__init__.py")); err != nil {
		t.Fatalf("symlink target not readable: %v", err)
	}
}

func TestReadVenvDetectsProjectRequirements(t *testing.T) {
	root := t.TempDir()
	env := filepath.Join(root, ".venv")
	py := platform.VenvPython(env)
	if err := os.MkdirAll(filepath.Dir(py), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(py, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(env, "pyvenv.cfg"), []byte("version = 3.12.0\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if v := read(env); v.Requirements != "" {
		t.Fatalf("expected no requirements, got %q", v.Requirements)
	}

	req := filepath.Join(root, "requirements.txt")
	if err := os.WriteFile(req, []byte("flask\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if v := read(env); v.Requirements != req {
		t.Fatalf("requirements = %q, want %q", v.Requirements, req)
	}
}

func TestListIncludesImported(t *testing.T) {
	root := t.TempDir()
	ext := filepath.Join(root, "external", "env")
	py := platform.VenvPython(ext)
	if err := os.MkdirAll(filepath.Dir(py), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(py, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(ext, "pyvenv.cfg"), []byte("version = 3.12.0\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	m := &Manager{
		PyenvRoot: filepath.Join(root, "pyenv"),
		VenvsDir:  filepath.Join(root, "empty"),
		Imported:  []string{ext, filepath.Join(root, "missing")},
	}
	list := m.List()
	if len(list) != 1 {
		t.Fatalf("want 1 imported venv, got %d", len(list))
	}
	if !list[0].Imported || list[0].Path != ext {
		t.Fatalf("unexpected venv: %+v", list[0])
	}
}

func TestResolveEnvDir(t *testing.T) {
	root := t.TempDir()
	env := filepath.Join(root, ".venv")
	if err := os.MkdirAll(filepath.Join(env, "bin"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(env, "bin", "python"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(env, "pyvenv.cfg"), []byte("version = 3.12.0\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	if got, err := ResolveEnvDir(root); err != nil || got != env {
		t.Fatalf("project root -> %q, %v (want %q)", got, err, env)
	}
	if got, err := ResolveEnvDir(filepath.Join(env, "bin")); err != nil || got != env {
		t.Fatalf("bin dir -> %q, %v (want %q)", got, err, env)
	}

	conda := filepath.Join(root, "conda-env")
	if err := os.MkdirAll(filepath.Join(conda, "bin"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(conda, "bin", "python"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(conda, "conda-meta"), 0o755); err != nil {
		t.Fatal(err)
	}
	if !IsEnvDir(conda) {
		t.Fatalf("conda env should be recognized")
	}
	if got, err := ResolveEnvDir(conda); err != nil || got != conda {
		t.Fatalf("conda -> %q, %v (want %q)", got, err, conda)
	}

	if _, err := ResolveEnvDir(t.TempDir()); err == nil {
		t.Fatalf("expected an error for a non-env directory")
	}
}

func TestIsEnvDirRequiresMarker(t *testing.T) {
	dir := t.TempDir()
	py := platform.VenvPython(dir)
	if err := os.MkdirAll(filepath.Dir(py), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(py, nil, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "lib", "python3.12", "site-packages"), 0o755); err != nil {
		t.Fatal(err)
	}
	if IsEnvDir(dir) {
		t.Fatalf("a pyenv interpreter-like directory must not be treated as a venv")
	}
	if err := os.WriteFile(filepath.Join(dir, "pyvenv.cfg"), []byte("version = 3.12.0\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if !IsEnvDir(dir) {
		t.Fatalf("directory with pyvenv.cfg should be an env")
	}
}

func TestDeleteGuards(t *testing.T) {
	m := &Manager{PyenvRoot: filepath.Join(t.TempDir(), "pyenv")}

	interp := filepath.Join(m.PyenvRoot, "versions", "3.12.0")
	py := platform.VenvPython(interp)
	if err := os.MkdirAll(filepath.Dir(py), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(py, nil, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := m.Delete(interp); err == nil {
		t.Fatalf("must refuse to delete a pyenv interpreter directory")
	}
	if _, err := os.Stat(interp); err != nil {
		t.Fatalf("interpreter directory was deleted: %v", err)
	}

	env := makeEnv(t)
	if err := m.Delete(env); err != nil {
		t.Fatalf("Delete real env: %v", err)
	}
	if _, err := os.Stat(env); !os.IsNotExist(err) {
		t.Fatalf("env should be deleted")
	}

	plain := t.TempDir()
	if err := m.Delete(plain); err == nil {
		t.Fatalf("must refuse to delete a directory that is not an env")
	}
}

func TestVenvHealthFlags(t *testing.T) {
	root := t.TempDir()
	env := filepath.Join(root, "broken-env")
	sp := filepath.Join(env, "lib", "python3.12", "site-packages")
	if err := os.MkdirAll(sp, 0o755); err != nil {
		t.Fatal(err)
	}
	cfg := "home = /no/such/python/bin\nversion = 3.12.0\n"
	if err := os.WriteFile(filepath.Join(env, "pyvenv.cfg"), []byte(cfg), 0o644); err != nil {
		t.Fatal(err)
	}
	py := platform.VenvPython(env)
	if err := os.MkdirAll(filepath.Dir(py), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("/no/such/python", py); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("/no/such/pkg", filepath.Join(sp, "ghost")); err != nil {
		t.Fatal(err)
	}
	real := filepath.Join(root, "realpkg")
	if err := os.MkdirAll(real, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(real, filepath.Join(sp, "real")); err != nil {
		t.Fatal(err)
	}

	v := read(env)
	if !v.PythonMissing || !v.BaseMissing || v.BrokenLinks != 1 || v.Linked != 2 {
		t.Fatalf("unexpected health flags: %+v", v)
	}

	m := &Manager{PyenvRoot: filepath.Join(root, "pyenv"), VenvsDir: root}
	list := m.List()
	if len(list) != 1 || list[0].Name != "broken-env" || !list[0].PythonMissing {
		t.Fatalf("broken env should still be listed with warnings: %+v", list)
	}
}

func TestListFindsManagedVenv(t *testing.T) {
	root := t.TempDir()
	venvsDir := filepath.Join(root, "venvs")
	target := filepath.Join(venvsDir, "demo")
	py := platform.VenvPython(target)
	if err := os.MkdirAll(filepath.Dir(py), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(py, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	cfg := "version = 3.14.0\n"
	if err := os.WriteFile(filepath.Join(target, "pyvenv.cfg"), []byte(cfg), 0o644); err != nil {
		t.Fatal(err)
	}

	m := &Manager{PyenvRoot: filepath.Join(root, "pyenv"), VenvsDir: venvsDir}
	list := m.List()
	if len(list) != 1 {
		t.Fatalf("want 1 venv, got %d", len(list))
	}
	if list[0].Name != "demo" || list[0].BaseVersion != "3.14.0" {
		t.Fatalf("unexpected venv: %+v", list[0])
	}
}
