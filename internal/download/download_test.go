package download

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"pyenv-desk/internal/progress"
)

func TestValidateURL(t *testing.T) {
	cases := []struct {
		raw  string
		name string
		ok   bool
	}{
		{
			"https://github.com/huoshicang/pyenv_desk/releases/download/v0.2.5/pyenv-desk-macos-arm64.dmg",
			"pyenv-desk-macos-arm64.dmg",
			true,
		},
		{
			"https://objects.githubusercontent.com/github-production-release-asset/123/pyenv-desk-macos-amd64.dmg",
			"pyenv-desk-macos-amd64.dmg",
			true,
		},
		{"https://evil.example.com/payload.dmg", "", false},
		{"http://github.com/x.dmg", "", false},
	}
	for _, c := range cases {
		_, name, err := validateURL(c.raw)
		if c.ok {
			if err != nil || name != c.name {
				t.Fatalf("%q -> name=%q err=%v", c.raw, name, err)
			}
		} else if err == nil {
			t.Fatalf("%q should be rejected", c.raw)
		}
	}
}

func TestFetchToReportsProgress(t *testing.T) {
	payload := bytes.Repeat([]byte("0123456789abcdef"), 32*1024)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", strconv.Itoa(len(payload)))
		_, _ = w.Write(payload)
	}))
	defer server.Close()

	dest := filepath.Join(t.TempDir(), "assets", "file.bin")
	var updates []progress.Update
	n, err := FetchTo(context.Background(), server.URL+"/file.bin", dest, "正在下载 test", nil, func(u progress.Update) {
		updates = append(updates, u)
	})
	if err != nil {
		t.Fatalf("FetchTo: %v", err)
	}
	if n != int64(len(payload)) {
		t.Fatalf("written = %d, want %d", n, len(payload))
	}
	data, err := os.ReadFile(dest)
	if err != nil {
		t.Fatalf("read dest: %v", err)
	}
	if !bytes.Equal(data, payload) {
		t.Fatalf("downloaded content mismatch")
	}
	if len(updates) == 0 {
		t.Fatalf("expected progress updates")
	}
	last := updates[len(updates)-1]
	if last.Indeterminate || last.Percent != 100 || last.Total != int64(len(payload)) || last.Written != int64(len(payload)) {
		t.Fatalf("unexpected final progress: %+v", last)
	}
	if last.Label != "正在下载 test" {
		t.Fatalf("label = %q", last.Label)
	}
}

func TestFetchToRemovesTempOnHTTPError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "missing", http.StatusNotFound)
	}))
	defer server.Close()

	dir := t.TempDir()
	dest := filepath.Join(dir, "file.bin")
	if _, err := FetchTo(context.Background(), server.URL+"/file.bin", dest, "下载", nil, nil); err == nil {
		t.Fatalf("expected HTTP error")
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("expected no leftover files, got %v", entries)
	}
}
