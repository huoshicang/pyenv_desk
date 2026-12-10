package main

import (
	"context"
	"fmt"
	goruntime "runtime"
	"sync/atomic"

	"pyenv-desk/internal/execx"
	"pyenv-desk/internal/platform"
	"pyenv-desk/internal/pyenv"
	"pyenv-desk/internal/settings"
	"pyenv-desk/internal/shell"
	"pyenv-desk/internal/venv"

	wruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

// Status describes the detected environment.
type Status struct {
	PyenvFound    bool   `json:"pyenvFound"`
	PyenvBin      string `json:"pyenvBin"`
	PyenvRoot     string `json:"pyenvRoot"`
	PyenvVersion  string `json:"pyenvVersion"`
	GlobalVersion string `json:"globalVersion"`
	Platform      string `json:"platform"`
	Error         string `json:"error"`
}

// ActivateInfo is the activation detail for a virtualenv.
type ActivateInfo struct {
	Command    string `json:"command"`
	VenvPython string `json:"venvPython"`
}

// ShellInitInfo describes the shell integration snippet.
type ShellInitInfo struct {
	RCPath  string `json:"rcPath"`
	Snippet string `json:"snippet"`
	Applied bool   `json:"applied"`
}

// VenvRequest asks the backend to create a virtualenv, optionally symlinking
// selected packages from the base environment.
type VenvRequest struct {
	BaseVersion string   `json:"baseVersion"`
	Target      string   `json:"target"`
	Packages    []string `json:"packages"`
}

type jobLog struct {
	JobID string `json:"jobId"`
	Line  string `json:"line"`
}

type jobDone struct {
	JobID string `json:"jobId"`
	OK    bool   `json:"ok"`
	Error string `json:"error,omitempty"`
}

// App is the Wails application backend.
type App struct {
	ctx      context.Context
	runner   execx.Runner
	settings settings.Settings
	client   *pyenv.Client
	venvs    *venv.Manager
	initErr  string
	jobSeq   int64
}

// NewApp builds the application and detects pyenv.
func NewApp() *App {
	a := &App{runner: execx.OS{}, settings: settings.Load()}
	a.configure()
	return a
}

func (a *App) configure() {
	c, err := pyenv.Detect(a.runner, a.settings.PyenvRoot)
	if err != nil {
		a.client = nil
		a.initErr = err.Error()
	} else {
		a.client = c
		a.initErr = ""
	}
	root := a.settings.PyenvRoot
	if a.client != nil {
		root = a.client.Root
	}
	a.venvs = &venv.Manager{Runner: a.runner, PyenvRoot: root, VenvsDir: a.settings.VenvsDir}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

func (a *App) bg() context.Context {
	if a.ctx != nil {
		return a.ctx
	}
	return context.Background()
}

func (a *App) startJob(kind string, fn func(ctx context.Context, emit func(string)) error) (string, error) {
	if a.ctx == nil {
		return "", fmt.Errorf("application is not ready")
	}
	id := fmt.Sprintf("%s-%d", kind, atomic.AddInt64(&a.jobSeq, 1))
	ctx := a.ctx
	go func() {
		emit := func(line string) {
			wruntime.EventsEmit(ctx, "job:log", jobLog{JobID: id, Line: line})
		}
		err := fn(ctx, emit)
		done := jobDone{JobID: id, OK: err == nil}
		if err != nil {
			done.Error = err.Error()
		}
		wruntime.EventsEmit(ctx, "job:done", done)
	}()
	return id, nil
}

func (a *App) requireClient() error {
	if a.client == nil {
		return fmt.Errorf("%s", a.initErr)
	}
	return nil
}

// Status returns the detected environment status.
func (a *App) Status() Status {
	st := Status{
		Platform:  goruntime.GOOS,
		PyenvRoot: a.settings.PyenvRoot,
		Error:     a.initErr,
	}
	if a.client != nil {
		st.PyenvFound = true
		st.PyenvBin = a.client.Bin
		st.PyenvRoot = a.client.Root
		st.PyenvVersion = a.client.Version
		st.GlobalVersion = a.client.Global(a.bg())
	}
	return st
}

// Installed lists installed Python versions.
func (a *App) Installed() ([]pyenv.Version, error) {
	if err := a.requireClient(); err != nil {
		return nil, err
	}
	return a.client.Installed(a.bg())
}

// Available lists installable Python versions.
func (a *App) Available() ([]string, error) {
	if err := a.requireClient(); err != nil {
		return nil, err
	}
	return a.client.Available(a.bg())
}

// InstallPython installs a version as a background job.
func (a *App) InstallPython(version string) (string, error) {
	if err := a.requireClient(); err != nil {
		return "", err
	}
	if version == "" {
		return "", fmt.Errorf("version is required")
	}
	return a.startJob("install", func(ctx context.Context, emit func(string)) error {
		return a.client.Install(ctx, version, emit)
	})
}

// UninstallPython removes a version as a background job.
func (a *App) UninstallPython(version string) (string, error) {
	if err := a.requireClient(); err != nil {
		return "", err
	}
	return a.startJob("uninstall", func(ctx context.Context, emit func(string)) error {
		return a.client.Uninstall(ctx, version)
	})
}

// SetGlobal switches the global Python version.
func (a *App) SetGlobal(version string) error {
	if err := a.requireClient(); err != nil {
		return err
	}
	return a.client.SetGlobal(a.bg(), version)
}

// SetLocal writes .python-version in dir.
func (a *App) SetLocal(dir, version string) error {
	if err := a.requireClient(); err != nil {
		return err
	}
	if dir == "" {
		return fmt.Errorf("directory is required")
	}
	return a.client.SetLocal(a.bg(), dir, version)
}

// Rehash refreshes pyenv shims.
func (a *App) Rehash() error {
	if err := a.requireClient(); err != nil {
		return err
	}
	return a.client.Rehash(a.bg())
}

// Venvs lists detected virtual environments.
func (a *App) Venvs() []venv.Venv {
	if a.venvs == nil {
		return []venv.Venv{}
	}
	return a.venvs.List()
}

// ListPackages lists top-level packages in a base environment (a pyenv version
// name or the path of an existing virtualenv).
func (a *App) ListPackages(base string) ([]venv.Package, error) {
	if base == "" {
		return []venv.Package{}, nil
	}
	return a.venvs.ListPackages(base)
}

// CreateVenv builds a virtualenv as a background job.
func (a *App) CreateVenv(req VenvRequest) (string, error) {
	if req.BaseVersion == "" || req.Target == "" {
		return "", fmt.Errorf("base version and target path are required")
	}
	return a.startJob("venv", func(ctx context.Context, emit func(string)) error {
		_, err := a.venvs.Create(ctx, venv.CreateOptions{
			Base:     req.BaseVersion,
			Target:   req.Target,
			Packages: req.Packages,
		}, emit)
		return err
	})
}

// DeleteVenv removes a virtualenv.
func (a *App) DeleteVenv(path string) error {
	return a.venvs.Delete(path)
}

// ActivateInfo returns the activation command for a virtualenv.
func (a *App) ActivateInfo(path string) ActivateInfo {
	return ActivateInfo{Command: a.venvs.ActivateCommand(path), VenvPython: platform.VenvPython(path)}
}

// OpenTerminal opens a terminal with the virtualenv activated.
func (a *App) OpenTerminal(path string) error {
	return shell.OpenTerminal(a.ctx, a.runner, path)
}

// GetSettings returns the current settings.
func (a *App) GetSettings() settings.Settings {
	return a.settings
}

// SaveSettings persists settings and re-detects pyenv.
func (a *App) SaveSettings(s settings.Settings) error {
	if s.Theme != "light" && s.Theme != "dark" && s.Theme != "system" {
		s.Theme = "system"
	}
	if s.PyenvRoot == "" || s.VenvsDir == "" {
		return fmt.Errorf("pyenv root and venvs directory cannot be empty")
	}
	if err := settings.Save(s); err != nil {
		return err
	}
	a.settings = s
	a.configure()
	return nil
}

// ShellInit returns the shell integration snippet.
func (a *App) ShellInit() ShellInitInfo {
	rc, snippet := shell.InitSnippet(a.settings.PyenvRoot)
	return ShellInitInfo{RCPath: rc, Snippet: snippet}
}

// ApplyShellInit appends the snippet to the rc file.
func (a *App) ApplyShellInit() (string, error) {
	rc, snippet := shell.InitSnippet(a.settings.PyenvRoot)
	if err := shell.AppendIfMissing(rc, snippet); err != nil {
		return rc, err
	}
	return rc, nil
}

// ChooseDirectory opens a native folder picker.
func (a *App) ChooseDirectory(title string) (string, error) {
	if title == "" {
		title = "Select folder"
	}
	return wruntime.OpenDirectoryDialog(a.ctx, wruntime.OpenDialogOptions{Title: title})
}

// CopyText writes text to the clipboard.
func (a *App) CopyText(text string) {
	wruntime.ClipboardSetText(a.ctx, text)
}
