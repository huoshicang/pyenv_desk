package venv

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"pyenv-desk/internal/execx"
	"pyenv-desk/internal/platform"
)

func writeBasePython(t *testing.T, root, version, content string) string {
	t.Helper()
	p := platform.PythonPath(root, version)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o755); err != nil {
		t.Fatal(err)
	}
	return p
}

func makeSwitchEnv(t *testing.T, root, version string, copyStyle bool) string {
	t.Helper()
	env := filepath.Join(t.TempDir(), "env")
	venvPy := platform.VenvPython(env)
	if err := os.MkdirAll(filepath.Dir(venvPy), 0o755); err != nil {
		t.Fatal(err)
	}
	base := platform.PythonPath(root, version)
	if copyStyle {
		if err := os.WriteFile(venvPy, []byte("old-python"), 0o755); err != nil {
			t.Fatal(err)
		}
	} else {
		if err := os.Symlink(base, venvPy); err != nil {
			t.Fatal(err)
		}
	}
	cfg := "home = " + filepath.Dir(base) + "\ninclude-system-site-packages = true\nversion = " + version + "\nexecutable = " + base + "\ncommand = " + base + " -m venv " + env + "\n"
	if err := os.WriteFile(filepath.Join(env, "pyvenv.cfg"), []byte(cfg), 0o644); err != nil {
		t.Fatal(err)
	}
	return env
}

func TestSwitchBaseCopiesInterpreterAndUpdatesConfig(t *testing.T) {
	root := t.TempDir()
	writeBasePython(t, root, "3.14.0", "old-python")
	newPy := writeBasePython(t, root, "3.14.7", "new-python")
	resolvedNew, err := filepath.EvalSymlinks(newPy)
	if err != nil {
		t.Fatal(err)
	}
	env := makeSwitchEnv(t, root, "3.14.0", true)

	r := &stubRunner{runResult: execx.Result{Code: 0}}
	m := &Manager{Runner: r, PyenvRoot: root}
	if err := m.SwitchBase(context.Background(), env, "3.14.7"); err != nil {
		t.Fatalf("SwitchBase: %v", err)
	}

	data, err := os.ReadFile(platform.VenvPython(env))
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "new-python" {
		t.Fatalf("interpreter not replaced: %q", string(data))
	}
	cfg, err := os.ReadFile(filepath.Join(env, "pyvenv.cfg"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(cfg)
	for _, want := range []string{
		"home = " + filepath.Dir(newPy),
		"version = 3.14.7",
		"executable = " + resolvedNew,
		"include-system-site-packages = true",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("pyvenv.cfg missing %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, "3.14.0") {
		t.Fatalf("pyvenv.cfg still references 3.14.0:\n%s", text)
	}
}

func TestSwitchBaseUpdatesSymlinks(t *testing.T) {
	root := t.TempDir()
	writeBasePython(t, root, "3.14.0", "old-python")
	newPy := writeBasePython(t, root, "3.14.7", "new-python")
	resolvedNew, err := filepath.EvalSymlinks(newPy)
	if err != nil {
		t.Fatal(err)
	}
	env := makeSwitchEnv(t, root, "3.14.0", false)

	m := &Manager{Runner: &stubRunner{runResult: execx.Result{Code: 0}}, PyenvRoot: root}
	if err := m.SwitchBase(context.Background(), env, "3.14.7"); err != nil {
		t.Fatalf("SwitchBase: %v", err)
	}
	target, err := os.Readlink(platform.VenvPython(env))
	if err != nil {
		t.Fatalf("expected symlink: %v", err)
	}
	if target != resolvedNew {
		t.Fatalf("symlink target = %q, want %q", target, resolvedNew)
	}
}

func TestSwitchBaseRejectsDifferentMinor(t *testing.T) {
	root := t.TempDir()
	writeBasePython(t, root, "3.12.0", "old-python")
	writeBasePython(t, root, "3.14.7", "new-python")
	env := makeSwitchEnv(t, root, "3.12.0", true)

	before, err := os.ReadFile(filepath.Join(env, "pyvenv.cfg"))
	if err != nil {
		t.Fatal(err)
	}
	m := &Manager{Runner: &stubRunner{runResult: execx.Result{Code: 0}}, PyenvRoot: root}
	err = m.SwitchBase(context.Background(), env, "3.14.7")
	if err == nil || !strings.Contains(err.Error(), "系列") {
		t.Fatalf("expected minor-series error, got %v", err)
	}
	after, err := os.ReadFile(filepath.Join(env, "pyvenv.cfg"))
	if err != nil {
		t.Fatal(err)
	}
	if string(before) != string(after) {
		t.Fatalf("config should be unchanged on rejected switch")
	}
}

func TestSwitchBaseRollsBackWhenInterpreterFails(t *testing.T) {
	root := t.TempDir()
	writeBasePython(t, root, "3.14.0", "old-python")
	writeBasePython(t, root, "3.14.7", "new-python")
	env := makeSwitchEnv(t, root, "3.14.0", true)

	beforeCfg, err := os.ReadFile(filepath.Join(env, "pyvenv.cfg"))
	if err != nil {
		t.Fatal(err)
	}
	m := &Manager{Runner: &stubRunner{runResult: execx.Result{Code: 1, Stderr: "broken"}}, PyenvRoot: root}
	if err := m.SwitchBase(context.Background(), env, "3.14.7"); err == nil {
		t.Fatalf("expected interpreter validation failure")
	}
	data, err := os.ReadFile(platform.VenvPython(env))
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "old-python" {
		t.Fatalf("interpreter should be restored, got %q", string(data))
	}
	afterCfg, err := os.ReadFile(filepath.Join(env, "pyvenv.cfg"))
	if err != nil {
		t.Fatal(err)
	}
	if string(afterCfg) != string(beforeCfg) {
		t.Fatalf("config should be restored")
	}
}

func TestMinorVersion(t *testing.T) {
	cases := map[string]string{
		"3.14.0":   "3.14",
		"v3.14.7":  "3.14",
		"3.14":     "3.14",
		"3.14-dev": "3.14",
		"":         "",
		"pypy":     "",
	}
	for in, want := range cases {
		if got := minorVersion(in); got != want {
			t.Fatalf("minorVersion(%q) = %q, want %q", in, got, want)
		}
	}
}
