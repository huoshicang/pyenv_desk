package venv

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"pyenv-desk/internal/execx"
	"pyenv-desk/internal/platform"
)

// Clone creates an independent copy of a virtualenv at target.
func (m *Manager) Clone(ctx context.Context, src, target string, onLine func(string)) error {
	if resolved, err := ResolveEnvDir(src); err == nil {
		src = resolved
	} else {
		return err
	}
	py, err := m.envPython(src)
	if err != nil {
		return err
	}
	if target == "" {
		return fmt.Errorf("目标路径不能为空")
	}
	absTarget, err := filepath.Abs(target)
	if err != nil {
		return err
	}
	if absTarget == src || strings.HasPrefix(absTarget, src+string(filepath.Separator)) {
		return fmt.Errorf("目标不能位于源环境目录内")
	}
	if _, err := os.Lstat(absTarget); err == nil {
		return fmt.Errorf("目标已存在：%s", absTarget)
	}
	if err := os.MkdirAll(filepath.Dir(absTarget), 0o755); err != nil {
		return err
	}
	res := m.Runner.Stream(ctx, execx.Spec{}, py, []string{"-m", "venv", absTarget}, onLine)
	if !res.OK() {
		return fmt.Errorf("venv creation failed: %s", firstNonEmpty(res.Stderr, res.Err))
	}
	srcSP, err := findSitePackages(src)
	if err != nil {
		return err
	}
	dstSP, err := findSitePackages(absTarget)
	if err != nil {
		return err
	}
	entries, err := os.ReadDir(srcSP)
	if err != nil {
		return err
	}
	copied := 0
	for _, e := range entries {
		if e.Name() == "__pycache__" {
			continue
		}
		if err := copyEntry(filepath.Join(srcSP, e.Name()), filepath.Join(dstSP, e.Name()), &copied); err != nil {
			return fmt.Errorf("复制包 %s 失败：%w", e.Name(), err)
		}
	}
	if onLine != nil {
		onLine(fmt.Sprintf("已复制 %d 个文件", copied))
	}
	return nil
}

func copyEntry(src, dst string, copied *int) error {
	info, err := os.Stat(src)
	if err != nil {
		return err
	}
	if info.IsDir() {
		if err := os.MkdirAll(dst, 0o755); err != nil {
			return err
		}
		entries, err := os.ReadDir(src)
		if err != nil {
			return err
		}
		for _, e := range entries {
			if err := copyEntry(filepath.Join(src, e.Name()), filepath.Join(dst, e.Name()), copied); err != nil {
				return err
			}
		}
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, info.Mode().Perm())
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	if err := out.Close(); err != nil {
		return err
	}
	*copied++
	return nil
}

// Rename moves a virtualenv to a sibling directory with a new name and rewrites
// path references in its activation scripts and entry-point scripts.
func (m *Manager) Rename(src, newName string) (string, error) {
	newName = strings.TrimSpace(newName)
	if newName == "" {
		return "", fmt.Errorf("新名称不能为空")
	}
	if newName == "." || newName == ".." || strings.ContainsAny(newName, `/\`) {
		return "", fmt.Errorf("名称不能包含路径分隔符")
	}
	abs, err := filepath.Abs(src)
	if err != nil {
		return "", err
	}
	if info, err := os.Stat(abs); err != nil || !info.IsDir() {
		return "", fmt.Errorf("虚拟环境不存在：%s", src)
	}
	if m.isPyenvInterpreter(abs) {
		return "", fmt.Errorf("这是 pyenv 解释器目录，不支持重命名：%s", abs)
	}
	if !IsEnvDir(abs) {
		return "", fmt.Errorf("不是虚拟环境目录，已拒绝重命名：%s", abs)
	}
	dst := filepath.Join(filepath.Dir(abs), newName)
	if dst == abs {
		return abs, nil
	}
	if _, err := os.Lstat(dst); err == nil {
		return "", fmt.Errorf("目标已存在：%s", dst)
	}
	if err := os.Rename(abs, dst); err != nil {
		return "", fmt.Errorf("重命名失败（目标需与当前环境在同一磁盘）：%w", err)
	}
	if err := rewriteEnvPaths(dst, abs, dst); err != nil {
		return dst, err
	}
	return dst, nil
}

func rewriteEnvPaths(root, oldRoot, newRoot string) error {
	binDir := filepath.Join(root, "bin")
	if platform.IsWindows() {
		binDir = filepath.Join(root, "Scripts")
	}
	entries, err := os.ReadDir(binDir)
	if err != nil {
		return nil
	}
	oldBytes := []byte(oldRoot)
	newBytes := []byte(newRoot)
	for _, e := range entries {
		if e.IsDir() || e.Type()&os.ModeSymlink != 0 {
			continue
		}
		info, err := e.Info()
		if err != nil || info.Size() > 2<<20 {
			continue
		}
		p := filepath.Join(binDir, e.Name())
		data, err := os.ReadFile(p)
		if err != nil || !bytes.Contains(data, oldBytes) || bytes.IndexByte(data, 0) >= 0 {
			continue
		}
		if err := os.WriteFile(p, bytes.ReplaceAll(data, oldBytes, newBytes), info.Mode().Perm()); err != nil {
			return fmt.Errorf("更新 %s 失败：%w", e.Name(), err)
		}
	}
	return nil
}
