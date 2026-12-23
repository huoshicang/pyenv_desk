package venv

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"pyenv-desk/internal/execx"
	"pyenv-desk/internal/platform"
)

type pythonEntryBackup struct {
	path       string
	existed    bool
	isSymlink  bool
	linkTarget string
	data       []byte
	mode       os.FileMode
}

// SwitchBase switches an existing virtualenv's base interpreter to another
// installed pyenv version of the same major.minor series, keeping installed
// packages intact.
func (m *Manager) SwitchBase(ctx context.Context, path, version string) error {
	if path == "" || version == "" {
		return fmt.Errorf("环境路径和目标版本不能为空")
	}
	if strings.ContainsAny(version, `/\`) || version == "." || version == ".." {
		return fmt.Errorf("无效的 Python 版本：%s", version)
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	if info, err := os.Stat(abs); err != nil || !info.IsDir() {
		return fmt.Errorf("虚拟环境不存在：%s", path)
	}
	if !fileExists(filepath.Join(abs, "pyvenv.cfg")) {
		if info, err := os.Stat(filepath.Join(abs, "conda-meta")); err == nil && info.IsDir() {
			return fmt.Errorf("暂不支持切换 conda 环境")
		}
		return fmt.Errorf("不是虚拟环境目录：%s", path)
	}
	targetPython := platform.PythonPath(m.PyenvRoot, version)
	if !fileExists(targetPython) {
		return fmt.Errorf("找不到已安装的 Python %s", version)
	}
	currentMinor := envMinor(abs)
	if currentMinor == "" {
		return fmt.Errorf("无法识别当前虚拟环境的基础 Python 版本")
	}
	targetMinor := minorVersion(version)
	if targetMinor == "" || targetMinor != currentMinor {
		return fmt.Errorf("当前环境属于 Python %s 系列，只能切换到 %s.x 版本；跨系列请新建虚拟环境", currentMinor, currentMinor)
	}

	executable := targetPython
	if resolved, err := filepath.EvalSymlinks(targetPython); err == nil {
		executable = resolved
	}
	home := filepath.Dir(targetPython)

	cfgPath := filepath.Join(abs, "pyvenv.cfg")
	origCfg, err := os.ReadFile(cfgPath)
	if err != nil {
		return err
	}
	newCfg := updatePyvenvConfig(string(origCfg), home, version, executable)

	binDir := filepath.Dir(platform.VenvPython(abs))
	backups, err := backupPythonEntries(binDir)
	if err != nil {
		return err
	}
	if len(backups) == 0 {
		backups = append(backups, pythonEntryBackup{path: platform.VenvPython(abs)})
	}

	if err := os.WriteFile(cfgPath, []byte(newCfg), 0o644); err != nil {
		return err
	}
	if err := replacePythonEntries(binDir, platform.VenvPython(abs), executable); err != nil {
		restoreSwitch(cfgPath, origCfg, backups)
		return err
	}
	if m.Runner != nil {
		res := m.Runner.Run(ctx, execx.Spec{}, platform.VenvPython(abs), "-I", "-c", "import sys")
		if !res.OK() {
			restoreSwitch(cfgPath, origCfg, backups)
			return fmt.Errorf("切换后解释器无法运行：%s", firstNonEmpty(res.Stderr, res.Err))
		}
	}
	return nil
}

func restoreSwitch(cfgPath string, origCfg []byte, backups []pythonEntryBackup) {
	_ = os.WriteFile(cfgPath, origCfg, 0o644)
	for _, b := range backups {
		_ = os.Remove(b.path)
		if !b.existed {
			continue
		}
		if b.isSymlink {
			_ = os.Symlink(b.linkTarget, b.path)
			continue
		}
		_ = os.WriteFile(b.path, b.data, b.mode)
	}
}

func envMinor(path string) string {
	if data, err := os.ReadFile(filepath.Join(path, "pyvenv.cfg")); err == nil {
		for _, line := range strings.Split(string(data), "\n") {
			k, val, ok := strings.Cut(line, "=")
			if ok && strings.EqualFold(strings.TrimSpace(k), "version") {
				if m := minorVersion(strings.TrimSpace(val)); m != "" {
					return m
				}
			}
		}
	}
	if v := detectBaseVersion(path); v != "" {
		return minorVersion(v)
	}
	return ""
}

func minorVersion(v string) string {
	v = strings.TrimSpace(strings.TrimPrefix(v, "v"))
	parts := strings.Split(v, ".")
	if len(parts) < 2 {
		return ""
	}
	major := leadingDigits(parts[0])
	minor := leadingDigits(parts[1])
	if major == "" || minor == "" {
		return ""
	}
	return major + "." + minor
}

func leadingDigits(s string) string {
	end := 0
	for end < len(s) && s[end] >= '0' && s[end] <= '9' {
		end++
	}
	return s[:end]
}

func updatePyvenvConfig(raw, home, version, executable string) string {
	values := map[string]string{
		"home":       home,
		"version":    version,
		"executable": executable,
	}
	oldRoot := ""
	if oldHome := configValue(raw, "home"); oldHome != "" {
		oldRoot = filepath.Dir(oldHome)
	}
	newRoot := filepath.Dir(home)
	seen := map[string]bool{}
	lines := strings.Split(strings.TrimRight(raw, "\n"), "\n")
	out := make([]string, 0, len(lines)+3)
	for _, line := range lines {
		key, _, ok := strings.Cut(line, "=")
		if !ok {
			out = append(out, line)
			continue
		}
		k := strings.ToLower(strings.TrimSpace(key))
		if val, want := values[k]; want {
			out = append(out, fmt.Sprintf("%s = %s", strings.TrimSpace(key), val))
			seen[k] = true
			continue
		}
		if k == "command" && oldRoot != "" && newRoot != "" && oldRoot != newRoot {
			line = strings.ReplaceAll(line, oldRoot, newRoot)
		}
		out = append(out, line)
	}
	for _, k := range []string{"home", "version", "executable"} {
		if !seen[k] {
			out = append(out, fmt.Sprintf("%s = %s", k, values[k]))
		}
	}
	return strings.Join(out, "\n") + "\n"
}

func configValue(raw, key string) string {
	for _, line := range strings.Split(raw, "\n") {
		k, val, ok := strings.Cut(line, "=")
		if ok && strings.EqualFold(strings.TrimSpace(k), key) {
			return strings.TrimSpace(val)
		}
	}
	return ""
}

func isPythonEntry(name string) bool {
	lower := strings.ToLower(name)
	if platform.IsWindows() {
		lower = strings.TrimSuffix(lower, ".exe")
	}
	if lower == "python" || lower == "python3" {
		return true
	}
	rest := strings.TrimPrefix(lower, "python3.")
	if rest == lower || rest == "" {
		return false
	}
	for _, r := range rest {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func backupPythonEntries(dir string) ([]pythonEntryBackup, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	out := make([]pythonEntryBackup, 0, 4)
	for _, e := range entries {
		if !isPythonEntry(e.Name()) {
			continue
		}
		p := filepath.Join(dir, e.Name())
		info, err := os.Lstat(p)
		if err != nil {
			return nil, err
		}
		b := pythonEntryBackup{path: p, existed: true, mode: info.Mode().Perm()}
		if info.Mode()&os.ModeSymlink != 0 {
			b.isSymlink = true
			b.linkTarget, err = os.Readlink(p)
			if err != nil {
				return nil, err
			}
		} else {
			b.data, err = os.ReadFile(p)
			if err != nil {
				return nil, err
			}
		}
		out = append(out, b)
	}
	return out, nil
}

func replacePythonEntries(dir, mainPython, target string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	replaced := 0
	for _, e := range entries {
		if !isPythonEntry(e.Name()) {
			continue
		}
		if err := replacePythonEntry(filepath.Join(dir, e.Name()), target); err != nil {
			return err
		}
		replaced++
	}
	if replaced == 0 {
		return replacePythonEntry(mainPython, target)
	}
	return nil
}

func replacePythonEntry(path, target string) error {
	if info, err := os.Lstat(path); err == nil && info.Mode()&os.ModeSymlink != 0 {
		if err := os.Remove(path); err != nil {
			return err
		}
		return os.Symlink(target, path)
	}
	return copyExecutable(target, path)
}

func copyExecutable(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	tmp, err := os.CreateTemp(filepath.Dir(dst), ".python-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	ok := false
	defer func() {
		_ = tmp.Close()
		if !ok {
			_ = os.Remove(tmpName)
		}
	}()
	if _, err := io.Copy(tmp, in); err != nil {
		return err
	}
	if err := tmp.Chmod(0o755); err != nil {
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Remove(dst); err != nil && !os.IsNotExist(err) {
		return err
	}
	if err := os.Rename(tmpName, dst); err != nil {
		return err
	}
	ok = true
	return nil
}
