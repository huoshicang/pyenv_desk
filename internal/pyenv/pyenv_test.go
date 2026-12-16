package pyenv

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"pyenv-desk/internal/execx"
	"pyenv-desk/internal/platform"
)

type fakeRunner struct {
	out map[string]execx.Result
}

var errUnknown = errors.New("unknown command")

func (f fakeRunner) Run(_ context.Context, _ execx.Spec, _ string, args ...string) execx.Result {
	if r, ok := f.out[strings.Join(args, " ")]; ok {
		return r
	}
	return execx.Result{Code: 1, Err: errUnknown}
}

func (f fakeRunner) Stream(ctx context.Context, spec execx.Spec, name string, args []string, _ func(string)) execx.Result {
	return f.Run(ctx, spec, name, args...)
}

func TestInstalledParsesVersionsAndGlobal(t *testing.T) {
	f := fakeRunner{out: map[string]execx.Result{
		"versions --bare": {Stdout: "3.10.4\n3.12.0\n3.14.0\nsystem\n", Code: 0},
		"global":          {Stdout: "3.12.0\n", Code: 0},
	}}
	c := &Client{Runner: f, Bin: "pyenv", Root: "/py"}

	got, err := c.Installed(context.Background())
	if err != nil {
		t.Fatalf("Installed: %v", err)
	}
	if len(got) != 3 {
		t.Fatalf("want 3 versions, got %d", len(got))
	}
	if got[1].Name != "3.12.0" || !got[1].Global {
		t.Fatalf("expected 3.12.0 global, got %+v", got[1])
	}
	if got[0].Global {
		t.Fatalf("3.10.4 should not be global")
	}
	if want := platform.PythonPath("/py", "3.10.4"); got[0].Path != want {
		t.Fatalf("path = %q, want %q", got[0].Path, want)
	}
}

func TestAvailableFiltersNonVersions(t *testing.T) {
	f := fakeRunner{out: map[string]execx.Result{
		"install --list": {Stdout: "Available versions:\n  3.10.4\n  3.12.0\n  pypy3.9-7.3.9\n  miniconda3-latest\n  3.13.0b1\n", Code: 0},
	}}
	c := &Client{Runner: f, Bin: "pyenv", Root: "/py"}

	got, err := c.Available(context.Background())
	if err != nil {
		t.Fatalf("Available: %v", err)
	}
	want := []string{"3.10.4", "3.12.0", "3.13.0b1"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("Available = %v, want %v", got, want)
	}
}

func TestDetectInstallMethod(t *testing.T) {
	m := DetectInstallMethod()
	if m.Kind == "" || m.Label == "" || m.Command == "" {
		t.Fatalf("unexpected install method: %+v", m)
	}
	t.Logf("install method: %+v", m)
}

func TestDetectManageInfo(t *testing.T) {
	info := DetectManageInfo()
	if info.Kind != "brew" && info.Kind != "git" {
		t.Fatalf("unexpected kind: %+v", info)
	}
	if info.Root == "" {
		t.Fatalf("root is empty: %+v", info)
	}
	t.Logf("manage info: %+v", info)
}

func TestHasInstalledVersions(t *testing.T) {
	root := t.TempDir()
	if hasInstalledVersions(root) {
		t.Fatalf("empty root should report no versions")
	}
	if err := os.MkdirAll(filepath.Join(root, "versions", "3.12.0"), 0o755); err != nil {
		t.Fatal(err)
	}
	if !hasInstalledVersions(root) {
		t.Fatalf("expected versions to be detected")
	}
}

func TestSpecIncludesBuildMirror(t *testing.T) {
	c := &Client{Root: "/py", BuildMirror: "https://mirrors.huaweicloud.com/python"}
	spec := c.spec()
	joined := strings.Join(spec.Env, "\n")
	if !strings.Contains(joined, "PYTHON_BUILD_MIRROR_URL=https://mirrors.huaweicloud.com/python") {
		t.Fatalf("spec env missing build mirror")
	}
	if !strings.Contains(joined, "PYENV_ROOT=/py") {
		t.Fatalf("spec env missing PYENV_ROOT")
	}
	plain := (&Client{Root: "/py"}).spec()
	if strings.Contains(strings.Join(plain.Env, "\n"), "PYTHON_BUILD_MIRROR_URL") {
		t.Fatalf("empty build mirror should not set env var")
	}
}

func TestInstalledToleratesNonZeroWithOutput(t *testing.T) {
	f := fakeRunner{out: map[string]execx.Result{
		"versions --bare": {Stdout: "3.12.0\n", Code: 1},
		"global":          {Stdout: "3.12.0\n", Code: 0},
	}}
	c := &Client{Runner: f, Bin: "pyenv", Root: "/py"}
	got, err := c.Installed(context.Background())
	if err != nil {
		t.Fatalf("Installed should parse output despite non-zero exit: %v", err)
	}
	if len(got) != 1 || got[0].Name != "3.12.0" {
		t.Fatalf("unexpected versions: %+v", got)
	}
}

func TestUninstallRefusesMultiGlobal(t *testing.T) {
	f := fakeRunner{out: map[string]execx.Result{
		"global": {Stdout: "3.12.0 3.14.7\n", Code: 0},
	}}
	c := &Client{Runner: f, Bin: "pyenv", Root: "/py"}
	err := c.Uninstall(context.Background(), "3.14.7")
	if err == nil || !strings.Contains(err.Error(), "global") {
		t.Fatalf("expected global guard error, got %v", err)
	}
}

func TestUnsetLocal(t *testing.T) {
	f := fakeRunner{out: map[string]execx.Result{
		"local --unset": {Code: 0},
	}}
	c := &Client{Runner: f, Bin: "pyenv", Root: "/py"}
	if err := c.UnsetLocal(context.Background(), "/proj"); err != nil {
		t.Fatalf("UnsetLocal: %v", err)
	}
	bad := fakeRunner{out: map[string]execx.Result{}}
	if err := (&Client{Runner: bad, Bin: "pyenv", Root: "/py"}).UnsetLocal(context.Background(), "/proj"); err == nil {
		t.Fatalf("expected error from failed pyenv local --unset")
	}
}

func TestUninstallRefusesGlobal(t *testing.T) {
	f := fakeRunner{out: map[string]execx.Result{
		"global": {Stdout: "3.12.0\n", Code: 0},
	}}
	c := &Client{Runner: f, Bin: "pyenv", Root: "/py"}

	err := c.Uninstall(context.Background(), "3.12.0")
	if err == nil || !strings.Contains(err.Error(), "global") {
		t.Fatalf("expected global guard error, got %v", err)
	}
}
