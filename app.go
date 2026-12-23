package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	goruntime "runtime"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"pyenv-desk/internal/download"
	"pyenv-desk/internal/execx"
	"pyenv-desk/internal/platform"
	"pyenv-desk/internal/progress"
	"pyenv-desk/internal/pyenv"
	"pyenv-desk/internal/selfupdate"
	"pyenv-desk/internal/settings"
	"pyenv-desk/internal/shell"
	"pyenv-desk/internal/update"
	"pyenv-desk/internal/venv"
	"pyenv-desk/internal/versionsguard"

	wruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

// Version is the application version, overridable with -ldflags "-X main.Version=...".
var Version = "0.2.14"

// Status describes the detected environment.
type Status struct {
	PyenvFound    bool   `json:"pyenvFound"`
	PyenvBin      string `json:"pyenvBin"`
	PyenvRoot     string `json:"pyenvRoot"`
	PyenvVersion  string `json:"pyenvVersion"`
	GlobalVersion string `json:"globalVersion"`
	Platform      string `json:"platform"`
	Arch          string `json:"arch"`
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

// ProjectVersionInfo describes the .python-version affecting a project folder.
type ProjectVersionInfo struct {
	Dir     string `json:"dir"`
	File    string `json:"file"`
	Version string `json:"version"`
	Exists  bool   `json:"exists"`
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

type jobProgress struct {
	JobID         string  `json:"jobId"`
	Percent       float64 `json:"percent"`
	Label         string  `json:"label,omitempty"`
	Written       int64   `json:"written,omitempty"`
	Total         int64   `json:"total,omitempty"`
	Indeterminate bool    `json:"indeterminate,omitempty"`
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
	jobMu    sync.Mutex
	jobs     map[string]context.CancelFunc

	noticeMu    sync.Mutex
	guardNotice string
}

// NewApp builds the application and detects pyenv.
func NewApp() *App {
	a := &App{
		runner:   execx.OS{},
		settings: settings.Load(),
		jobs:     map[string]context.CancelFunc{},
	}
	a.configure()
	return a
}

func (a *App) configure() {
	c, err := pyenv.Detect(a.runner, a.settings.PyenvRoot)
	if err != nil {
		a.client = nil
		a.initErr = err.Error()
	} else {
		c.BuildMirror = a.settings.PythonBuildMirror
		a.client = c
		a.initErr = ""
	}
	root := a.settings.PyenvRoot
	if a.client != nil {
		root = a.client.Root
	}
	a.venvs = &venv.Manager{
		Runner:      a.runner,
		PyenvRoot:   root,
		VenvsDir:    a.settings.VenvsDir,
		Imported:    a.settings.ImportedVenvs,
		PipIndexURL: a.settings.PipIndexURL,
	}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	notice, err := versionsguard.RecoverPending(a.backupRoot(), versionsguard.OSTreeCopy, nil)
	if err == nil && notice == "" {
		notice, err = versionsguard.RecoverLatest(a.pyenvRoot(), a.backupRoot(), versionsguard.OSTreeCopy, nil)
	}
	if err == nil && notice != "" {
		a.noticeMu.Lock()
		a.guardNotice = notice
		a.noticeMu.Unlock()
	}
	go func() {
		_, _ = versionsguard.EnsureRecent(a.pyenvRoot(), a.backupRoot(), 24*time.Hour, versionsguard.OSTreeCopy, nil)
	}()
}

// GuardNotice returns and clears the pending update-recovery notice.
func (a *App) GuardNotice() string {
	a.noticeMu.Lock()
	defer a.noticeMu.Unlock()
	n := a.guardNotice
	a.guardNotice = ""
	return n
}

func (a *App) pyenvRoot() string {
	if a.client != nil {
		return a.client.Root
	}
	return a.settings.PyenvRoot
}

func (a *App) backupRoot() string {
	if dir, err := os.UserConfigDir(); err == nil {
		return filepath.Join(dir, "PythonVersionBackup")
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".python-version-backup")
}

func (a *App) snapshotVersions(emit func(string)) {
	if _, err := versionsguard.Prepare(a.pyenvRoot(), a.backupRoot(), versionsguard.OSTreeCopy, emit); err != nil && emit != nil {
		emit("备份已安装版本失败：" + err.Error())
	}
}

func (a *App) bg() context.Context {
	if a.ctx != nil {
		return a.ctx
	}
	return context.Background()
}

func (a *App) startJob(kind string, fn func(ctx context.Context, emit func(string), report progress.Reporter) error) (string, error) {
	if a.ctx == nil {
		return "", fmt.Errorf("application is not ready")
	}
	id := fmt.Sprintf("%s-%d", kind, atomic.AddInt64(&a.jobSeq, 1))
	parent := a.ctx
	ctx, cancel := context.WithCancel(parent)
	a.jobMu.Lock()
	if a.jobs == nil {
		a.jobs = map[string]context.CancelFunc{}
	}
	a.jobs[id] = cancel
	a.jobMu.Unlock()
	go func() {
		defer func() {
			a.jobMu.Lock()
			delete(a.jobs, id)
			a.jobMu.Unlock()
			cancel()
		}()
		emit := func(line string) {
			wruntime.EventsEmit(parent, "job:log", jobLog{JobID: id, Line: line})
		}
		report := progress.Reporter(func(u progress.Update) {
			wruntime.EventsEmit(parent, "job:progress", jobProgress{
				JobID:         id,
				Percent:       u.Percent,
				Label:         u.Label,
				Written:       u.Written,
				Total:         u.Total,
				Indeterminate: u.Indeterminate,
			})
		})
		err := fn(ctx, emit, report)
		done := jobDone{JobID: id, OK: err == nil}
		if err != nil {
			if errors.Is(ctx.Err(), context.Canceled) {
				done.Error = "已取消"
			} else {
				done.Error = err.Error()
			}
		}
		wruntime.EventsEmit(parent, "job:done", done)
	}()
	return id, nil
}

// CancelJob cancels a running background job by id.
func (a *App) CancelJob(id string) error {
	a.jobMu.Lock()
	cancel, ok := a.jobs[id]
	a.jobMu.Unlock()
	if !ok {
		return fmt.Errorf("任务不存在或已结束")
	}
	cancel()
	return nil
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
		Arch:      goruntime.GOARCH,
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
	return a.startJob("install", func(ctx context.Context, emit func(string), report progress.Reporter) error {
		if err := a.client.Install(ctx, version, emit, report); err != nil {
			return err
		}
		a.snapshotVersions(emit)
		return nil
	})
}

// UninstallPython removes a version as a background job.
func (a *App) UninstallPython(version string) (string, error) {
	if err := a.requireClient(); err != nil {
		return "", err
	}
	return a.startJob("uninstall", func(ctx context.Context, emit func(string), _ progress.Reporter) error {
		if err := a.client.Uninstall(ctx, version); err != nil {
			return err
		}
		a.snapshotVersions(emit)
		return nil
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

// ClearLocal removes the .python-version file from dir.
func (a *App) ClearLocal(dir string) error {
	if err := a.requireClient(); err != nil {
		return err
	}
	if dir == "" {
		return fmt.Errorf("目录不能为空")
	}
	return a.client.UnsetLocal(a.bg(), dir)
}

// ProjectVersion reads the .python-version affecting dir (searching upwards).
func (a *App) ProjectVersion(dir string) (ProjectVersionInfo, error) {
	if dir == "" {
		return ProjectVersionInfo{}, fmt.Errorf("目录不能为空")
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return ProjectVersionInfo{}, err
	}
	info := ProjectVersionInfo{Dir: abs}
	cur := abs
	for {
		p := filepath.Join(cur, ".python-version")
		if data, err := os.ReadFile(p); err == nil {
			info.File = p
			for _, line := range strings.Split(string(data), "\n") {
				if t := strings.TrimSpace(line); t != "" && !strings.HasPrefix(t, "#") {
					info.Version = t
					break
				}
			}
			break
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			break
		}
		cur = parent
	}
	if info.Version == "" || info.Version == "system" {
		info.Exists = info.Version == "system"
		return info, nil
	}
	if strings.ContainsAny(info.Version, `/\`) {
		p := info.Version
		if !filepath.IsAbs(p) {
			p = filepath.Join(abs, p)
		}
		if _, err := os.Stat(platform.VenvPython(p)); err == nil {
			info.Exists = true
		}
		return info, nil
	}
	if a.client != nil {
		if list, err := a.client.Installed(a.bg()); err == nil {
			for _, v := range list {
				if v.Name == info.Version {
					info.Exists = true
					break
				}
			}
		}
	}
	return info, nil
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
	return a.startJob("venv", func(ctx context.Context, emit func(string), _ progress.Reporter) error {
		_, err := a.venvs.Create(ctx, venv.CreateOptions{
			Base:     req.BaseVersion,
			Target:   req.Target,
			Packages: req.Packages,
		}, emit)
		return err
	})
}

// DeleteVenv removes a virtualenv directory and drops it from imported paths.
func (a *App) DeleteVenv(path string) error {
	if err := a.venvs.Delete(path); err != nil {
		return err
	}
	a.dropImported(path)
	return nil
}

// SwitchVenvBase switches a virtualenv's base Python to another installed
// pyenv version of the same minor series.
func (a *App) SwitchVenvBase(path, version string) error {
	if a.venvs == nil {
		return fmt.Errorf("虚拟环境管理器未就绪")
	}
	return a.venvs.SwitchBase(a.bg(), path, version)
}

// CloneVenv copies a virtualenv to a new independent directory as a job.
func (a *App) CloneVenv(path, target string) (string, error) {
	if path == "" || target == "" {
		return "", fmt.Errorf("源环境和目标路径不能为空")
	}
	return a.startJob("clone", func(ctx context.Context, emit func(string), _ progress.Reporter) error {
		return a.venvs.Clone(ctx, path, target, emit)
	})
}

// RenameVenv moves a virtualenv to a new sibling name and rewrites its scripts.
func (a *App) RenameVenv(path, newName string) (string, error) {
	if path == "" {
		return "", fmt.Errorf("环境路径不能为空")
	}
	oldAbs, _ := filepath.Abs(path)
	newPath, err := a.venvs.Rename(path, newName)
	if err != nil {
		return "", err
	}
	if a.renameImported(oldAbs, newPath) {
		if err := settings.Save(a.settings); err != nil {
			return newPath, err
		}
	}
	return newPath, nil
}

func (a *App) renameImported(oldPath, newPath string) bool {
	changed := false
	for i, p := range a.settings.ImportedVenvs {
		abs, _ := filepath.Abs(p)
		if p == oldPath || abs == oldPath {
			if p != newPath {
				a.settings.ImportedVenvs[i] = newPath
				changed = true
			}
		}
	}
	if changed {
		a.venvs.Imported = a.settings.ImportedVenvs
	}
	return changed
}

// ImportVenv adds an existing virtualenv folder to the managed list.
func (a *App) ImportVenv(path string) error {
	resolved, err := venv.ResolveEnvDir(path)
	if err != nil {
		return err
	}
	for _, p := range a.settings.ImportedVenvs {
		if p == resolved {
			return nil
		}
	}
	a.settings.ImportedVenvs = append(a.settings.ImportedVenvs, resolved)
	if err := settings.Save(a.settings); err != nil {
		return err
	}
	a.venvs.Imported = a.settings.ImportedVenvs
	return nil
}

// RemoveVenv forgets an imported virtualenv without deleting it from disk.
func (a *App) RemoveVenv(path string) error {
	if !a.dropImported(path) {
		return fmt.Errorf("该环境不在导入列表中")
	}
	return nil
}

func (a *App) dropImported(path string) bool {
	abs, _ := filepath.Abs(path)
	next := make([]string, 0, len(a.settings.ImportedVenvs))
	removed := false
	for _, p := range a.settings.ImportedVenvs {
		if p == path || p == abs {
			removed = true
			continue
		}
		next = append(next, p)
	}
	if removed {
		a.settings.ImportedVenvs = next
		a.venvs.Imported = next
		_ = settings.Save(a.settings)
	}
	return removed
}

// EnvPackages lists the distributions installed in a virtualenv.
func (a *App) EnvPackages(path string) ([]venv.Package, error) {
	if path == "" {
		return []venv.Package{}, nil
	}
	return a.venvs.EnvPackages(path)
}

// InstallPackages installs packages into a virtualenv as a background job.
func (a *App) InstallPackages(path string, specs []string) (string, error) {
	if path == "" {
		return "", fmt.Errorf("环境路径不能为空")
	}
	return a.startJob("pip", func(ctx context.Context, emit func(string), _ progress.Reporter) error {
		return a.venvs.InstallPackages(ctx, path, specs, emit)
	})
}

// UninstallPackage removes a package from a virtualenv as a background job.
func (a *App) UninstallPackage(path, name string) (string, error) {
	if path == "" {
		return "", fmt.Errorf("环境路径不能为空")
	}
	return a.startJob("pip", func(ctx context.Context, emit func(string), _ progress.Reporter) error {
		return a.venvs.UninstallPackage(ctx, path, name, emit)
	})
}

// InstallRequirements installs a requirements file into a virtualenv.
func (a *App) InstallRequirements(path, file string) (string, error) {
	if path == "" {
		return "", fmt.Errorf("环境路径不能为空")
	}
	return a.startJob("pip", func(ctx context.Context, emit func(string), _ progress.Reporter) error {
		return a.venvs.InstallRequirements(ctx, path, file, emit)
	})
}

// ExportRequirements writes pip freeze output for a virtualenv to dest.
func (a *App) ExportRequirements(path, dest string) (string, error) {
	if path == "" {
		return "", fmt.Errorf("环境路径不能为空")
	}
	return a.venvs.ExportRequirements(path, dest)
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
	if info, err := os.Stat(s.PyenvRoot); err == nil && info.IsDir() && !platform.LooksLikePyenvRoot(s.PyenvRoot) {
		return fmt.Errorf("pyenv 根目录无效：请选择 pyenv 根目录（通常是 ~/.pyenv），而不是 versions 子目录")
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
	root := a.settings.PyenvRoot
	bin := platform.PyenvBin(root)
	if a.client != nil {
		root = a.client.Root
		bin = a.client.Bin
	}
	rc, snippet := shell.InitSnippet(root, bin)
	return ShellInitInfo{RCPath: rc, Snippet: snippet, Applied: shell.HasSnippet(rc)}
}

// ApplyShellInit appends the snippet to the rc file.
func (a *App) ApplyShellInit() (string, error) {
	root := a.settings.PyenvRoot
	bin := platform.PyenvBin(root)
	if a.client != nil {
		root = a.client.Root
		bin = a.client.Bin
	}
	rc, snippet := shell.InitSnippet(root, bin)
	if err := shell.AppendIfMissing(rc, snippet); err != nil {
		return rc, err
	}
	return rc, nil
}

// RemoveShellInit removes the snippet from the rc file.
func (a *App) RemoveShellInit() (string, error) {
	root := a.settings.PyenvRoot
	bin := platform.PyenvBin(root)
	if a.client != nil {
		root = a.client.Root
		bin = a.client.Bin
	}
	rc, snippet := shell.InitSnippet(root, bin)
	if err := shell.RemoveSnippet(rc, snippet); err != nil {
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

// ChooseFile opens a native file picker for requirements files.
func (a *App) ChooseFile(title string) (string, error) {
	if title == "" {
		title = "选择文件"
	}
	return wruntime.OpenFileDialog(a.ctx, wruntime.OpenDialogOptions{
		Title: title,
		Filters: []wruntime.FileFilter{
			{DisplayName: "requirements.txt", Pattern: "*.txt"},
			{DisplayName: "所有文件", Pattern: "*"},
		},
	})
}

// ChooseSaveFile opens a native save dialog with a default filename.
func (a *App) ChooseSaveFile(title, defaultName string) (string, error) {
	if title == "" {
		title = "保存文件"
	}
	if defaultName == "" {
		defaultName = "requirements.txt"
	}
	return wruntime.SaveFileDialog(a.ctx, wruntime.SaveDialogOptions{
		Title:           title,
		DefaultFilename: defaultName,
		Filters: []wruntime.FileFilter{
			{DisplayName: "requirements.txt", Pattern: "*.txt"},
			{DisplayName: "所有文件", Pattern: "*"},
		},
	})
}

// CopyText writes text to the clipboard.
func (a *App) CopyText(text string) {
	wruntime.ClipboardSetText(a.ctx, text)
}

// InstallPyenv installs pyenv as a background job, then re-detects it.
func (a *App) InstallPyenv() (string, error) {
	return a.startJob("pyenv", func(ctx context.Context, emit func(string), _ progress.Reporter) error {
		if err := pyenv.Install(ctx, a.runner, emit); err != nil {
			return err
		}
		a.configure()
		return nil
	})
}

// PyenvInstallMethod reports how pyenv would be installed here.
func (a *App) PyenvInstallMethod() pyenv.InstallMethod {
	return pyenv.DetectInstallMethod()
}

// PyenvManageInfo reports how pyenv is installed here.
func (a *App) PyenvManageInfo() pyenv.ManageInfo {
	return pyenv.DetectManageInfo()
}

// UpdatePyenv updates pyenv as a background job, backing up installed Python
// versions first and restoring any that go missing.
func (a *App) UpdatePyenv() (string, error) {
	return a.startJob("pyenv-update", func(ctx context.Context, emit func(string), _ progress.Reporter) error {
		snap, err := versionsguard.Prepare(a.pyenvRoot(), a.backupRoot(), versionsguard.OSTreeCopy, emit)
		if err != nil {
			return fmt.Errorf("更新前备份已安装版本失败，已取消更新：%w", err)
		}
		updateErr := pyenv.Update(ctx, a.runner, emit)
		if snap != nil {
			missing := snap.Missing()
			if len(missing) > 0 {
				emit("更新后发现缺失的版本：" + strings.Join(missing, "、"))
			}
			if err := snap.RestoreMissing(emit); err != nil {
				if updateErr != nil {
					return fmt.Errorf("%v；恢复失败：%w", updateErr, err)
				}
				return fmt.Errorf("更新后恢复 Python 版本失败：%w", err)
			}
			if updateErr == nil && len(missing) == 0 {
				emit("已安装的 Python 版本完好，无需恢复")
			}
		}
		if updateErr != nil {
			return updateErr
		}
		a.configure()
		return nil
	})
}

// UninstallPyenv removes pyenv as a background job.
func (a *App) UninstallPyenv() (string, error) {
	return a.startJob("pyenv-uninstall", func(ctx context.Context, emit func(string), _ progress.Reporter) error {
		if err := pyenv.Uninstall(ctx, a.runner, emit); err != nil {
			return err
		}
		a.configure()
		return nil
	})
}

// AppVersion returns the running application version.
func (a *App) AppVersion() string {
	return Version
}

// CheckForUpdate checks the given update feed (or the saved one when empty).
func (a *App) CheckForUpdate(feed string) (update.Info, error) {
	if feed == "" {
		feed = a.settings.UpdateFeed
	}
	return update.Check(Version, feed)
}

// DownloadUpdate downloads a release asset into ~/Downloads and reveals it.
func (a *App) DownloadUpdate(rawURL string) (string, error) {
	return a.startJob("download", func(ctx context.Context, emit func(string), report progress.Reporter) error {
		home, _ := os.UserHomeDir()
		dest, err := download.Fetch(ctx, rawURL, filepath.Join(home, "Downloads"), emit, report)
		if err != nil {
			return err
		}
		emit("已保存到 " + dest)
		download.Reveal(dest)
		return nil
	})
}

// InstallUpdate downloads and installs a new version, then relaunches the app.
func (a *App) InstallUpdate(rawURL string) (string, error) {
	if goruntime.GOOS != "darwin" {
		return "", fmt.Errorf("当前平台暂不支持一键安装，请使用“仅下载”")
	}
	return a.startJob("update", func(ctx context.Context, emit func(string), report progress.Reporter) error {
		work, err := os.MkdirTemp("", "pyenv-desk-update-")
		if err != nil {
			return err
		}
		fail := func(err error) error {
			_ = os.RemoveAll(work)
			return err
		}
		dmg, err := download.Fetch(ctx, rawURL, work, emit, report)
		if err != nil {
			return fail(err)
		}
		report(progress.Update{Indeterminate: true, Label: "正在安装新版本…"})
		newApp, err := selfupdate.ExtractApp(ctx, dmg, work, emit)
		if err != nil {
			return fail(err)
		}
		appBundle, err := selfupdate.CurrentAppBundle()
		if err != nil {
			return fail(err)
		}
		if selfupdate.IsTranslocated(appBundle) {
			return fail(fmt.Errorf("应用正在 App Translocation 中运行，请先把它拖到“应用程序”后再更新"))
		}
		if strings.Contains(appBundle, "/build/bin/") {
			return fail(fmt.Errorf("这是开发构建，请在终端用 make build 更新"))
		}
		if !dirWritable(filepath.Dir(appBundle)) {
			return fail(fmt.Errorf("没有写入 %s 的权限，请使用“仅下载”或手动安装", filepath.Dir(appBundle)))
		}
		snap, err := versionsguard.Prepare(a.pyenvRoot(), a.backupRoot(), versionsguard.OSTreeCopy, emit)
		if err != nil {
			return fail(fmt.Errorf("更新前备份已安装版本失败，已取消更新：%w", err))
		}
		if snap != nil {
			if err := snap.MarkPending(a.backupRoot()); err != nil {
				return fail(fmt.Errorf("写入更新恢复标记失败：%w", err))
			}
		}
		if err := selfupdate.LaunchReplacer(appBundle, newApp, os.Getpid()); err != nil {
			if snap != nil {
				_ = snap.ClearPending(a.backupRoot())
			}
			return fail(fmt.Errorf("启动更新失败: %w", err))
		}
		emit("即将重启并完成更新…")
		go func() {
			time.Sleep(800 * time.Millisecond)
			wruntime.Quit(a.ctx)
		}()
		return nil
	})
}

func dirWritable(dir string) bool {
	f, err := os.CreateTemp(dir, ".pyenv-desk-write-")
	if err != nil {
		return false
	}
	name := f.Name()
	_ = f.Close()
	_ = os.Remove(name)
	return true
}

// OpenURL opens a URL in the default browser.
func (a *App) OpenURL(url string) {
	if a.ctx != nil && url != "" {
		wruntime.BrowserOpenURL(a.ctx, url)
	}
}

// IsFullscreen reports whether the window is currently fullscreen.
func (a *App) IsFullscreen() bool {
	if a.ctx == nil {
		return false
	}
	return wruntime.WindowIsFullscreen(a.ctx)
}

// ToggleFullscreen enters or exits fullscreen and returns the target state.
func (a *App) ToggleFullscreen() bool {
	if a.ctx == nil {
		return false
	}
	if wruntime.WindowIsFullscreen(a.ctx) {
		wruntime.WindowUnfullscreen(a.ctx)
		return false
	}
	wruntime.WindowFullscreen(a.ctx)
	return true
}

func (a *App) minimise() {
	if a.ctx != nil {
		wruntime.WindowMinimise(a.ctx)
	}
}

func (a *App) toggleMaximise() {
	if a.ctx != nil {
		wruntime.WindowToggleMaximise(a.ctx)
	}
}
