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

type stubRunner struct {
	runResult    execx.Result
	streamResult execx.Result
	streamLines  []string
	lastRun      []string
	lastStream   []string
}

func (s *stubRunner) Run(_ context.Context, _ execx.Spec, name string, args ...string) execx.Result {
	s.lastRun = append([]string{name}, args...)
	return s.runResult
}

func (s *stubRunner) Stream(_ context.Context, _ execx.Spec, name string, args []string, onLine func(string)) execx.Result {
	s.lastStream = append([]string{name}, args...)
	for _, l := range s.streamLines {
		if onLine != nil {
			onLine(l)
		}
	}
	return s.streamResult
}

func makeEnv(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	py := platform.VenvPython(dir)
	if err := os.MkdirAll(filepath.Dir(py), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(py, nil, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "pyvenv.cfg"), []byte("version = 3.12.0\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestEnvPackagesUsesPipJSON(t *testing.T) {
	env := makeEnv(t)
	r := &stubRunner{runResult: execx.Result{
		Stdout: `[{"name":"Flask","version":"3.0.0"},{"name":"requests","version":"2.32.0"}]`,
	}}
	m := &Manager{Runner: r}
	pkgs, err := m.EnvPackages(env)
	if err != nil {
		t.Fatalf("EnvPackages: %v", err)
	}
	if len(pkgs) != 2 || pkgs[0].Name != "Flask" || pkgs[1].Name != "requests" {
		t.Fatalf("unexpected packages: %+v", pkgs)
	}
	if pkgs[0].Version != "3.0.0" {
		t.Fatalf("version = %q", pkgs[0].Version)
	}
	if !strings.Contains(strings.Join(r.lastRun, " "), "list --format=json") {
		t.Fatalf("unexpected args: %v", r.lastRun)
	}
}

func TestEnvPackagesFallsBackToSitePackages(t *testing.T) {
	env := makeEnv(t)
	sp := filepath.Join(env, "lib", "python3.12", "site-packages")
	if err := os.MkdirAll(filepath.Join(sp, "demo"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(sp, "demo-1.0.dist-info"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sp, "demo-1.0.dist-info", "top_level.txt"), []byte("demo\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := &stubRunner{runResult: execx.Result{Code: 1}}
	m := &Manager{Runner: r}
	pkgs, err := m.EnvPackages(env)
	if err != nil {
		t.Fatalf("EnvPackages fallback: %v", err)
	}
	if len(pkgs) != 1 || pkgs[0].Name != "demo" {
		t.Fatalf("unexpected fallback packages: %+v", pkgs)
	}
}

func TestInstallPackagesRunsPip(t *testing.T) {
	env := makeEnv(t)
	r := &stubRunner{streamResult: execx.Result{Code: 0}}
	m := &Manager{Runner: r}
	var lines []string
	if err := m.InstallPackages(context.Background(), env, []string{"requests==2.32.0", "flask"}, func(l string) {
		lines = append(lines, l)
	}); err != nil {
		t.Fatalf("InstallPackages: %v", err)
	}
	joined := strings.Join(r.lastStream, " ")
	for _, want := range []string{"-m pip", "install", "requests==2.32.0", "flask"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("args %v missing %q", r.lastStream, want)
		}
	}
	if err := m.InstallPackages(context.Background(), env, []string{"-r", "x.txt"}, nil); err == nil {
		t.Fatalf("expected option-like spec to be rejected")
	}
}

func TestInstallUsesPipIndexURL(t *testing.T) {
	env := makeEnv(t)
	r := &stubRunner{streamResult: execx.Result{Code: 0}}
	m := &Manager{Runner: r, PipIndexURL: "https://pypi.tuna.tsinghua.edu.cn/simple"}
	if err := m.InstallPackages(context.Background(), env, []string{"flask"}, nil); err != nil {
		t.Fatalf("InstallPackages: %v", err)
	}
	joined := strings.Join(r.lastStream, " ")
	want := "--index-url https://pypi.tuna.tsinghua.edu.cn/simple"
	if !strings.Contains(joined, want) {
		t.Fatalf("args %v missing %q", r.lastStream, want)
	}
}

func TestUninstallPackage(t *testing.T) {
	env := makeEnv(t)
	r := &stubRunner{streamResult: execx.Result{Code: 0}}
	m := &Manager{Runner: r}
	if err := m.UninstallPackage(context.Background(), env, "Flask", nil); err != nil {
		t.Fatalf("UninstallPackage: %v", err)
	}
	joined := strings.Join(r.lastStream, " ")
	if !strings.Contains(joined, "uninstall -y Flask") {
		t.Fatalf("unexpected args: %v", r.lastStream)
	}
	if err := m.UninstallPackage(context.Background(), env, "--force", nil); err == nil {
		t.Fatalf("expected option-like name to be rejected")
	}
}

func TestInstallRequirementsMissingFile(t *testing.T) {
	env := makeEnv(t)
	m := &Manager{Runner: &stubRunner{}}
	if err := m.InstallRequirements(context.Background(), env, "/no/such/requirements.txt", nil); err == nil {
		t.Fatalf("expected an error for a missing requirements file")
	}
}

func TestExportRequirementsWritesFile(t *testing.T) {
	env := makeEnv(t)
	r := &stubRunner{runResult: execx.Result{Stdout: "flask==3.0.0\nrequests==2.32.0\n"}}
	m := &Manager{Runner: r}
	dest := filepath.Join(t.TempDir(), "requirements.txt")
	got, err := m.ExportRequirements(env, dest)
	if err != nil {
		t.Fatalf("ExportRequirements: %v", err)
	}
	if got != dest {
		t.Fatalf("dest = %q", got)
	}
	data, err := os.ReadFile(dest)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "flask==3.0.0") {
		t.Fatalf("unexpected content: %q", string(data))
	}
}
