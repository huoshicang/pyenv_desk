package pyenv

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"pyenv-desk/internal/execx"
	"pyenv-desk/internal/progress"
)

func TestParseSourcePackage(t *testing.T) {
	content := `
if has_tar_xz_support; then
    install_package "Python-3.12.12" "https://www.python.org/ftp/python/3.12.12/Python-3.12.12.tar.xz#ABCDEF" standard
else
    install_package "Python-3.12.12" "https://www.python.org/ftp/python/3.12.12/Python-3.12.12.tgz#1234" standard
fi
`
	pkg, ok := parseSourcePackage(content, true)
	if !ok {
		t.Fatalf("expected xz package")
	}
	if pkg.file != "Python-3.12.12.tar.xz" || pkg.checksum != "abcdef" || !strings.HasSuffix(pkg.url, ".tar.xz") {
		t.Fatalf("unexpected xz package: %+v", pkg)
	}
	pkg, ok = parseSourcePackage(content, false)
	if !ok {
		t.Fatalf("expected tgz package")
	}
	if pkg.file != "Python-3.12.12.tar.gz" || !strings.HasSuffix(pkg.url, ".tgz") {
		t.Fatalf("unexpected tgz package: %+v", pkg)
	}
	if _, ok := parseSourcePackage(`install_package "openssl-3.5.1" "https://example.com/openssl.tar.gz"`, true); ok {
		t.Fatalf("non-Python package should be ignored")
	}
}

type installRunner struct {
	out        map[string]execx.Result
	streamSpec execx.Spec
	streamArgs []string
}

func (r *installRunner) Run(_ context.Context, _ execx.Spec, _ string, args ...string) execx.Result {
	if res, ok := r.out[strings.Join(args, " ")]; ok {
		return res
	}
	return execx.Result{Code: 0}
}

func (r *installRunner) Stream(_ context.Context, spec execx.Spec, _ string, args []string, _ func(string)) execx.Result {
	r.streamSpec = spec
	r.streamArgs = args
	return execx.Result{Code: 0}
}

func newSourceServer(t *testing.T, payload []byte) (*httptest.Server, string) {
	t.Helper()
	sum := sha256.Sum256(payload)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", strconv.Itoa(len(payload)))
		_, _ = w.Write(payload)
	}))
	t.Cleanup(server.Close)
	return server, hex.EncodeToString(sum[:])
}

func writeDefinition(t *testing.T, root, version, body string) {
	t.Helper()
	dir := filepath.Join(root, "plugins", "python-build", "share", "python-build")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, version), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestPrefetchSourceDownloadsAndCaches(t *testing.T) {
	payload := []byte(strings.Repeat("python-source-", 4096))
	server, checksum := newSourceServer(t, payload)
	root := t.TempDir()
	writeDefinition(t, root, "3.15.0", fmt.Sprintf(
		`install_package "Python-3.15.0" "%s/Python-3.15.0.tar.xz#%s" standard`,
		server.URL, checksum,
	))
	tarKey := strings.Join([]string{"Jcf", os.DevNull, os.DevNull}, " ")
	r := &installRunner{out: map[string]execx.Result{tarKey: {Code: 0}}}
	c := &Client{Runner: r, Bin: "pyenv", Root: root}

	var updates []progress.Update
	cacheDir, ok := c.prefetchSource(context.Background(), "3.15.0", nil, func(u progress.Update) {
		updates = append(updates, u)
	})
	if !ok {
		t.Fatalf("prefetchSource failed")
	}
	if cacheDir != filepath.Join(root, "cache") {
		t.Fatalf("cacheDir = %q", cacheDir)
	}
	got, err := os.ReadFile(filepath.Join(cacheDir, "Python-3.15.0.tar.xz"))
	if err != nil {
		t.Fatalf("read cached tarball: %v", err)
	}
	if string(got) != string(payload) {
		t.Fatalf("cached tarball content mismatch")
	}
	if len(updates) == 0 {
		t.Fatalf("expected progress updates")
	}
	last := updates[len(updates)-1]
	if last.Indeterminate || last.Percent != 100 || last.Total != int64(len(payload)) {
		t.Fatalf("unexpected final progress: %+v", last)
	}

	// A second call must reuse the verified cache without downloading again.
	if _, ok := c.prefetchSource(context.Background(), "3.15.0", nil, nil); !ok {
		t.Fatalf("second prefetchSource should reuse cache")
	}
}

func TestPrefetchSourceUsesMirror(t *testing.T) {
	payload := []byte(strings.Repeat("mirror-source-", 1024))
	server, checksum := newSourceServer(t, payload)
	root := t.TempDir()
	writeDefinition(t, root, "3.15.2", fmt.Sprintf(
		`install_package "Python-3.15.2" "https://www.python.org/ftp/python/3.15.2/Python-3.15.2.tar.xz#%s" standard`,
		checksum,
	))
	tarKey := strings.Join([]string{"Jcf", os.DevNull, os.DevNull}, " ")
	r := &installRunner{out: map[string]execx.Result{tarKey: {Code: 0}}}
	c := &Client{
		Runner:      r,
		Bin:         "pyenv",
		Root:        root,
		BuildMirror: server.URL,
	}

	var updates []progress.Update
	cacheDir, ok := c.prefetchSource(context.Background(), "3.15.2", nil, func(u progress.Update) {
		updates = append(updates, u)
	})
	if !ok {
		t.Fatalf("prefetchSource via mirror failed")
	}
	got, err := os.ReadFile(filepath.Join(cacheDir, "Python-3.15.2.tar.xz"))
	if err != nil {
		t.Fatalf("read cached tarball: %v", err)
	}
	if string(got) != string(payload) {
		t.Fatalf("cached tarball content mismatch")
	}
	if len(updates) == 0 || updates[len(updates)-1].Percent != 100 {
		t.Fatalf("unexpected progress updates: %+v", updates)
	}
}

func TestInstallPrefetchesAndReportsBuildPhase(t *testing.T) {
	payload := []byte(strings.Repeat("python-source-", 2048))
	server, checksum := newSourceServer(t, payload)
	root := t.TempDir()
	writeDefinition(t, root, "3.15.1", fmt.Sprintf(
		`install_package "Python-3.15.1" "%s/Python-3.15.1.tar.xz#%s" standard`,
		server.URL, checksum,
	))
	tarKey := strings.Join([]string{"Jcf", os.DevNull, os.DevNull}, " ")
	r := &installRunner{out: map[string]execx.Result{tarKey: {Code: 0}}}
	c := &Client{Runner: r, Bin: "pyenv", Root: root}

	var updates []progress.Update
	if err := c.Install(context.Background(), "3.15.1", nil, func(u progress.Update) {
		updates = append(updates, u)
	}); err != nil {
		t.Fatalf("Install: %v", err)
	}
	if strings.Join(r.streamArgs, " ") != "install -s 3.15.1" {
		t.Fatalf("stream args = %v", r.streamArgs)
	}
	joinedEnv := strings.Join(r.streamSpec.Env, "\n")
	wantCache := "PYTHON_BUILD_CACHE_PATH=" + filepath.Join(root, "cache")
	if !strings.Contains(joinedEnv, wantCache) {
		t.Fatalf("env missing %q", wantCache)
	}
	if len(updates) < 2 {
		t.Fatalf("expected download and build progress updates, got %+v", updates)
	}
	var sawDownload, sawBuild bool
	for _, u := range updates {
		if !u.Indeterminate && u.Percent == 100 {
			sawDownload = true
		}
		if u.Indeterminate && strings.Contains(u.Label, "编译") {
			sawBuild = true
		}
	}
	if !sawDownload || !sawBuild {
		t.Fatalf("missing expected progress phases: %+v", updates)
	}
}
