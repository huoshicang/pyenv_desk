package venv

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"

	"pyenv-desk/internal/execx"
	"pyenv-desk/internal/platform"
)

func (m *Manager) envPython(path string) (string, error) {
	py := platform.VenvPython(path)
	if !fileExists(py) {
		return "", fmt.Errorf("找不到虚拟环境解释器：%s", py)
	}
	return py, nil
}

// EnvPackages lists distributions installed in a virtualenv using its pip.
func (m *Manager) EnvPackages(path string) ([]Package, error) {
	py, err := m.envPython(path)
	if err != nil {
		return nil, err
	}
	if m.Runner != nil {
		res := m.Runner.Run(context.Background(), execx.Spec{}, py,
			"-m", "pip", "--disable-pip-version-check", "list", "--format=json")
		if res.OK() {
			var rows []struct {
				Name    string `json:"name"`
				Version string `json:"version"`
			}
			if json.Unmarshal([]byte(res.Stdout), &rows) == nil {
				out := make([]Package, 0, len(rows))
				for _, r := range rows {
					out = append(out, Package{Name: r.Name, Version: r.Version, Kind: "pip"})
				}
				sort.Slice(out, func(i, j int) bool {
					return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name)
				})
				return out, nil
			}
		}
	}
	sp, err := findSitePackages(path)
	if err != nil {
		return nil, err
	}
	return readPackages(sp)
}

// InstallPackages installs package specs into a virtualenv via pip.
func (m *Manager) InstallPackages(ctx context.Context, path string, specs []string, onLine func(string)) error {
	if len(specs) == 0 {
		return fmt.Errorf("请至少指定一个包")
	}
	args := []string{"install"}
	for _, s := range specs {
		s = strings.TrimSpace(s)
		if err := validatePipArg(s); err != nil {
			return err
		}
		args = append(args, s)
	}
	return m.runPip(ctx, path, m.withIndex(args), onLine)
}

// InstallRequirements installs packages listed in a requirements file.
func (m *Manager) InstallRequirements(ctx context.Context, path, file string, onLine func(string)) error {
	if file == "" {
		return fmt.Errorf("请选择 requirements 文件")
	}
	if info, err := os.Stat(file); err != nil || info.IsDir() {
		return fmt.Errorf("找不到 requirements 文件：%s", file)
	}
	return m.runPip(ctx, path, m.withIndex([]string{"install", "-r", file}), onLine)
}

func (m *Manager) withIndex(args []string) []string {
	if m.PipIndexURL == "" {
		return args
	}
	return append(args, "--index-url", m.PipIndexURL)
}

// UninstallPackage removes a distribution from a virtualenv via pip.
func (m *Manager) UninstallPackage(ctx context.Context, path, name string, onLine func(string)) error {
	name = strings.TrimSpace(name)
	if err := validatePipArg(name); err != nil {
		return err
	}
	return m.runPip(ctx, path, []string{"uninstall", "-y", name}, onLine)
}

// ExportRequirements writes `pip freeze` output to dest.
func (m *Manager) ExportRequirements(path, dest string) (string, error) {
	if dest == "" {
		return "", fmt.Errorf("请选择保存位置")
	}
	py, err := m.envPython(path)
	if err != nil {
		return "", err
	}
	res := m.Runner.Run(context.Background(), execx.Spec{}, py,
		"-m", "pip", "--disable-pip-version-check", "freeze")
	if !res.OK() {
		return "", fmt.Errorf("导出依赖失败：%s", firstNonEmpty(res.Stderr, res.Err))
	}
	if err := os.WriteFile(dest, []byte(res.Stdout), 0o644); err != nil {
		return "", err
	}
	return dest, nil
}

func (m *Manager) runPip(ctx context.Context, path string, args []string, onLine func(string)) error {
	py, err := m.envPython(path)
	if err != nil {
		return err
	}
	last := ""
	emit := func(line string) {
		if t := strings.TrimSpace(line); t != "" {
			last = t
		}
		if onLine != nil {
			onLine(line)
		}
	}
	full := append([]string{"-m", "pip", "--disable-pip-version-check"}, args...)
	res := m.Runner.Stream(ctx, execx.Spec{}, py, full, emit)
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if !res.OK() {
		msg := last
		if msg == "" {
			msg = firstNonEmpty(res.Stderr, res.Err)
		}
		return fmt.Errorf("pip 执行失败：%s", msg)
	}
	return nil
}

func validatePipArg(v string) error {
	if v == "" {
		return fmt.Errorf("包名不能为空")
	}
	if strings.HasPrefix(v, "-") {
		return fmt.Errorf("无效的包名：%s", v)
	}
	return nil
}
