package venv

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"pyenv-desk/internal/execx"
	"pyenv-desk/internal/platform"
)

var nameSep = regexp.MustCompile(`[-_.]+`)

// Venv describes a virtual environment.
type Venv struct {
	Name          string `json:"name"`
	Path          string `json:"path"`
	BaseVersion   string `json:"baseVersion"`
	SystemSite    bool   `json:"systemSite"`
	Linked        int    `json:"linked"`
	Imported      bool   `json:"imported"`
	PythonMissing bool   `json:"pythonMissing"`
	BaseMissing   bool   `json:"baseMissing"`
	BrokenLinks   int    `json:"brokenLinks"`
	Requirements  string `json:"requirements"`
}

// Package is a top-level entry in a site-packages directory.
type Package struct {
	Name     string `json:"name"`
	Version  string `json:"version"`
	Kind     string `json:"kind"`
	DistInfo string `json:"distInfo"`
}

// CreateOptions describes a new virtualenv. Base is either a pyenv version
// name or the path of an existing virtualenv whose interpreter is reused.
type CreateOptions struct {
	Base     string
	Target   string
	Packages []string
}

// Manager creates and discovers virtual environments.
type Manager struct {
	Runner      execx.Runner
	PyenvRoot   string
	VenvsDir    string
	Imported    []string
	PipIndexURL string
}

// Create builds a venv and symlinks the selected packages from the base.
func (m *Manager) Create(ctx context.Context, opts CreateOptions, onLine func(string)) (Venv, error) {
	py, err := m.basePython(opts.Base)
	if err != nil {
		return Venv{}, err
	}
	res := m.Runner.Stream(ctx, execx.Spec{}, py, []string{"-m", "venv", opts.Target}, onLine)
	if !res.OK() {
		return Venv{}, fmt.Errorf("venv creation failed: %s", firstNonEmpty(res.Stderr, res.Err))
	}
	if len(opts.Packages) > 0 {
		src, err := m.baseSitePackages(opts.Base)
		if err != nil {
			return Venv{}, err
		}
		dst, err := findSitePackages(opts.Target)
		if err != nil {
			return Venv{}, err
		}
		if err := linkPackages(src, dst, opts.Packages); err != nil {
			return Venv{}, fmt.Errorf("symlink packages failed: %w", err)
		}
		if onLine != nil {
			onLine(fmt.Sprintf("已通过软连接继承 %d 个包", len(opts.Packages)))
		}
	}
	return read(opts.Target), nil
}

// ListPackages returns the top-level packages available in a base environment.
func (m *Manager) ListPackages(base string) ([]Package, error) {
	sp, err := m.baseSitePackages(base)
	if err != nil {
		return nil, err
	}
	return readPackages(sp)
}

func (m *Manager) basePython(base string) (string, error) {
	if isExistingVenv(base) {
		if py := platform.VenvPython(base); fileExists(py) {
			return py, nil
		}
	}
	if py := platform.PythonPath(m.PyenvRoot, base); fileExists(py) {
		return py, nil
	}
	return "", fmt.Errorf("找不到 %s 对应的 Python 解释器", base)
}

func (m *Manager) baseSitePackages(base string) (string, error) {
	root := filepath.Join(m.PyenvRoot, "versions", base)
	if isExistingVenv(base) {
		root = base
	}
	return findSitePackages(root)
}

// List discovers venvs in the managed directory, pyenv-virtualenv envs and
// user-imported environments.
func (m *Manager) List() []Venv {
	seen := map[string]bool{}
	importedSet := map[string]bool{}
	for _, p := range m.Imported {
		if p != "" {
			importedSet[p] = true
		}
	}
	out := make([]Venv, 0, 8)

	add := func(path string) {
		if seen[path] {
			return
		}
		if _, err := os.Lstat(platform.VenvPython(path)); err != nil &&
			!fileExists(filepath.Join(path, "pyvenv.cfg")) {
			return
		}
		seen[path] = true
		v := read(path)
		v.Imported = importedSet[path]
		out = append(out, v)
	}

	if entries, err := os.ReadDir(m.VenvsDir); err == nil {
		for _, e := range entries {
			if e.IsDir() {
				add(filepath.Join(m.VenvsDir, e.Name()))
			}
		}
	}

	versionsDir := filepath.Join(m.PyenvRoot, "versions")
	if entries, err := os.ReadDir(versionsDir); err == nil {
		for _, e := range entries {
			envs := filepath.Join(versionsDir, e.Name(), "envs")
			subs, err := os.ReadDir(envs)
			if err != nil {
				continue
			}
			for _, s := range subs {
				if s.IsDir() {
					add(filepath.Join(envs, s.Name()))
				}
			}
		}
	}

	for _, p := range m.Imported {
		if p != "" {
			add(p)
		}
	}
	return out
}

// Delete removes a virtualenv directory. It refuses anything that is not a real
// environment and never touches a pyenv interpreter directory.
func (m *Manager) Delete(path string) error {
	abs, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	info, err := os.Stat(abs)
	if err != nil || !info.IsDir() {
		return fmt.Errorf("virtualenv not found: %s", path)
	}
	if m.isPyenvInterpreter(abs) {
		return fmt.Errorf("这是 pyenv 解释器目录，已拒绝删除：%s", abs)
	}
	if !IsEnvDir(abs) {
		return fmt.Errorf("不是虚拟环境目录，已拒绝删除：%s", abs)
	}
	return os.RemoveAll(abs)
}

func (m *Manager) isPyenvInterpreter(path string) bool {
	if m.PyenvRoot == "" {
		return false
	}
	versions := filepath.Join(m.PyenvRoot, "versions")
	return filepath.Clean(filepath.Dir(path)) == filepath.Clean(versions)
}

// ActivateCommand returns the shell command that activates the venv.
func (m *Manager) ActivateCommand(path string) string {
	activate := filepath.Join(path, "bin", "activate")
	if platform.IsWindows() {
		activate = filepath.Join(path, "Scripts", "activate.bat")
	}
	if !fileExists(activate) {
		if info, err := os.Stat(filepath.Join(path, "conda-meta")); err == nil && info.IsDir() {
			if platform.IsWindows() {
				return `conda activate "` + path + `"`
			}
			return "conda activate " + quote(path)
		}
	}
	return platform.ActivateCommand(path)
}

// IsEnvDir reports whether path is a virtualenv or conda environment root.
func IsEnvDir(path string) bool {
	info, err := os.Stat(path)
	if err != nil || !info.IsDir() {
		return false
	}
	if fileExists(filepath.Join(path, "pyvenv.cfg")) {
		return true
	}
	if info, err := os.Stat(filepath.Join(path, "conda-meta")); err == nil && info.IsDir() {
		return true
	}
	return false
}

// ResolveEnvDir finds the actual environment root when the user picks a project
// folder (with .venv/venv), a bin/ directory, or the environment itself.
func ResolveEnvDir(path string) (string, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	if IsEnvDir(abs) {
		return abs, nil
	}
	for _, name := range []string{".venv", "venv", "env", ".env", "virtualenv"} {
		child := filepath.Join(abs, name)
		if info, err := os.Stat(child); err == nil && info.IsDir() && IsEnvDir(child) {
			return child, nil
		}
	}
	p := abs
	for i := 0; i < 4; i++ {
		parent := filepath.Dir(p)
		if parent == p {
			break
		}
		if IsEnvDir(parent) {
			return parent, nil
		}
		p = parent
	}
	return "", fmt.Errorf("不是虚拟环境目录（没有找到 pyvenv.cfg 或 conda-meta）。如果你选的是项目根目录，请选择其中的 .venv")
}

func quote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

func read(path string) Venv {
	v := Venv{Name: filepath.Base(path), Path: path}
	if req := findRequirements(path); req != "" {
		v.Requirements = req
	}
	home := ""
	if data, err := os.ReadFile(filepath.Join(path, "pyvenv.cfg")); err == nil {
		for _, line := range strings.Split(string(data), "\n") {
			k, val, ok := strings.Cut(line, "=")
			if !ok {
				continue
			}
			switch strings.ToLower(strings.TrimSpace(k)) {
			case "version":
				v.BaseVersion = strings.TrimSpace(val)
			case "home":
				home = strings.TrimSpace(val)
			case "include-system-site-packages":
				v.SystemSite = strings.EqualFold(strings.TrimSpace(val), "true")
			}
		}
	}
	if v.BaseVersion == "" {
		v.BaseVersion = detectBaseVersion(path)
	}
	if _, err := os.Stat(platform.VenvPython(path)); err != nil {
		v.PythonMissing = true
	}
	if home != "" {
		if _, err := os.Stat(home); err != nil {
			v.BaseMissing = true
		}
	}
	if sp, err := findSitePackages(path); err == nil {
		if entries, err := os.ReadDir(sp); err == nil {
			for _, e := range entries {
				if isMetaEntry(e.Name()) || e.Type()&os.ModeSymlink == 0 {
					continue
				}
				v.Linked++
				if _, err := os.Stat(filepath.Join(sp, e.Name())); err != nil {
					v.BrokenLinks++
				}
			}
		}
	}
	return v
}

// findRequirements returns the requirements.txt in the project directory that
// contains the virtualenv, or "" when there is none.
func findRequirements(envPath string) string {
	p := filepath.Join(filepath.Dir(envPath), "requirements.txt")
	if fileExists(p) {
		return p
	}
	return ""
}

// findSitePackages locates the site-packages directory inside an env root.
func findSitePackages(envRoot string) (string, error) {
	if platform.IsWindows() {
		p := filepath.Join(envRoot, "Lib", "site-packages")
		if fileExists(p) {
			return p, nil
		}
	}
	matches, _ := filepath.Glob(filepath.Join(envRoot, "lib", "python*", "site-packages"))
	dirs := make([]string, 0, len(matches))
	for _, p := range matches {
		if info, err := os.Stat(p); err == nil && info.IsDir() {
			dirs = append(dirs, p)
		}
	}
	if len(dirs) == 0 {
		return "", fmt.Errorf("找不到 site-packages：%s", envRoot)
	}
	sort.Strings(dirs)
	return dirs[len(dirs)-1], nil
}

// readPackages enumerates top-level entries in a site-packages directory.
func readPackages(sitePackages string) ([]Package, error) {
	entries, err := os.ReadDir(sitePackages)
	if err != nil {
		return nil, err
	}

	topMap := map[string]string{}
	versions := map[string]string{}

	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		name := e.Name()
		var base string
		switch {
		case strings.HasSuffix(name, ".dist-info"):
			base = strings.TrimSuffix(name, ".dist-info")
		case strings.HasSuffix(name, ".egg-info"):
			base = strings.TrimSuffix(name, ".egg-info")
		default:
			continue
		}
		distName, version := splitDist(base)
		versions[name] = version

		tops := topLevel(filepath.Join(sitePackages, name, "top_level.txt"))
		if len(tops) == 0 {
			tops = recordTops(filepath.Join(sitePackages, name, "RECORD"))
		}
		if len(tops) == 0 {
			tops = []string{distName}
		}
		for _, t := range tops {
			key := canon(t)
			if _, ok := topMap[key]; !ok {
				topMap[key] = name
			}
		}
		if _, ok := topMap[canon(distName)]; !ok {
			topMap[canon(distName)] = name
		}
	}

	out := make([]Package, 0, len(entries))
	for _, e := range entries {
		name := e.Name()
		if name == "__pycache__" || strings.HasPrefix(name, ".") {
			continue
		}
		if strings.HasSuffix(name, ".dist-info") || strings.HasSuffix(name, ".egg-info") {
			continue
		}
		if !e.IsDir() && isDocOrExt(name) {
			continue
		}
		kind := "file"
		if e.IsDir() {
			kind = "dir"
		}
		di := topMap[canon(name)]
		if di == "" {
			for distInfoName := range versions {
				base := strings.TrimSuffix(strings.TrimSuffix(distInfoName, ".dist-info"), ".egg-info")
				dn, _ := splitDist(base)
				if canon(dn) == canon(name) {
					di = distInfoName
					break
				}
			}
		}
		out = append(out, Package{Name: name, Version: versions[di], Kind: kind, DistInfo: di})
	}
	sort.Slice(out, func(i, j int) bool {
		return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name)
	})
	return out, nil
}

func linkPackages(sourceSP, targetSP string, selected []string) error {
	pkgs, err := readPackages(sourceSP)
	if err != nil {
		return err
	}
	index := make(map[string]Package, len(pkgs))
	for _, p := range pkgs {
		index[p.Name] = p
	}
	entries, err := os.ReadDir(sourceSP)
	if err != nil {
		return err
	}

	for _, name := range selected {
		p, ok := index[name]
		if !ok {
			return fmt.Errorf("源环境中找不到包 %s", name)
		}
		if err := linkEntry(sourceSP, targetSP, p.Name, p.Kind == "dir"); err != nil {
			return err
		}
		if p.DistInfo == "" {
			continue
		}
		if err := linkEntry(sourceSP, targetSP, p.DistInfo, true); err != nil {
			return err
		}
		// Link companion entries such as _cffi_backend.cpython-*.so.
		for _, top := range distTopLevels(sourceSP, p.DistInfo) {
			key := canon(moduleBase(top))
			for _, e := range entries {
				if e.Name() == p.Name || isMetaEntry(e.Name()) {
					continue
				}
				if canon(moduleBase(e.Name())) == key {
					if err := linkEntry(sourceSP, targetSP, e.Name(), e.IsDir()); err != nil {
						return err
					}
				}
			}
		}
	}
	return nil
}

func linkEntry(sourceSP, targetSP, name string, isDir bool) error {
	dst := filepath.Join(targetSP, name)
	if _, err := os.Lstat(dst); err == nil {
		return nil
	}
	return makeLink(filepath.Join(sourceSP, name), dst, isDir)
}

func distTopLevels(sourceSP, distInfo string) []string {
	dir := filepath.Join(sourceSP, distInfo)
	tops := topLevel(filepath.Join(dir, "top_level.txt"))
	if len(tops) == 0 {
		tops = recordTops(filepath.Join(dir, "RECORD"))
	}
	return tops
}

func moduleBase(name string) string {
	if i := strings.IndexByte(name, '.'); i > 0 {
		return name[:i]
	}
	return name
}

func isMetaEntry(name string) bool {
	return strings.HasSuffix(name, ".dist-info") || strings.HasSuffix(name, ".egg-info")
}

func isDocOrExt(name string) bool {
	lower := strings.ToLower(name)
	return strings.HasSuffix(lower, ".so") ||
		strings.HasSuffix(lower, ".pyd") ||
		strings.HasSuffix(lower, ".dylib") ||
		strings.HasSuffix(lower, ".txt") ||
		strings.HasSuffix(lower, ".md")
}

func detectBaseVersion(path string) string {
	matches, _ := filepath.Glob(filepath.Join(path, "lib", "python*"))
	sort.Strings(matches)
	for _, m := range matches {
		info, err := os.Stat(m)
		if err != nil || !info.IsDir() {
			continue
		}
		if v := strings.TrimPrefix(filepath.Base(m), "python"); v != "" {
			return v
		}
	}
	return ""
}

func makeLink(src, dst string, isDir bool) error {
	if platform.IsWindows() && isDir {
		if err := exec.Command("cmd", "/c", "mklink", "/J", dst, src).Run(); err == nil {
			return nil
		}
	}
	return os.Symlink(src, dst)
}

func topLevel(path string) []string {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	out := make([]string, 0, 4)
	for _, line := range strings.Split(string(data), "\n") {
		if t := strings.TrimSpace(line); t != "" {
			out = append(out, t)
		}
	}
	return out
}

func recordTops(path string) []string {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	seen := map[string]bool{}
	out := make([]string, 0, 4)
	for _, line := range strings.Split(string(data), "\n") {
		if line == "" {
			continue
		}
		p := line
		if i := strings.IndexByte(line, ','); i >= 0 {
			p = line[:i]
		}
		p = strings.Trim(p, "\"'")
		p = filepath.ToSlash(p)
		first := p
		if i := strings.IndexByte(p, '/'); i >= 0 {
			first = p[:i]
		}
		if first == "" || first == "__pycache__" ||
			strings.HasSuffix(first, ".dist-info") || strings.HasSuffix(first, ".egg-info") {
			continue
		}
		if !seen[first] {
			seen[first] = true
			out = append(out, first)
		}
	}
	return out
}

func splitDist(base string) (string, string) {
	if i := strings.LastIndex(base, "-"); i >= 0 {
		return base[:i], base[i+1:]
	}
	return base, ""
}

func canon(s string) string {
	return nameSep.ReplaceAllString(strings.ToLower(s), "-")
}

func isExistingVenv(path string) bool {
	return fileExists(filepath.Join(path, "pyvenv.cfg"))
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func firstNonEmpty(s string, err error) string {
	for _, line := range strings.Split(s, "\n") {
		if t := strings.TrimSpace(line); t != "" {
			return t
		}
	}
	if err != nil {
		return err.Error()
	}
	return "unknown error"
}
