package versionsguard

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"
)

// Manifest records the installed Python versions at backup time.
type Manifest struct {
	Root          string    `json:"root"`
	CreatedAt     time.Time `json:"createdAt"`
	Versions      []string  `json:"versions"`
	GlobalVersion string    `json:"globalVersion"`
}

// Snapshot is a point-in-time backup of a pyenv versions directory.
type Snapshot struct {
	Dir      string
	Manifest Manifest
	copy     CopyFunc
}

// CopyFunc copies the directory src to dst (which must not exist yet).
type CopyFunc func(src, dst string) error

// Prepare backs up every installed Python version before an update.
func Prepare(root, backupRoot string, copy CopyFunc, onLine func(string)) (*Snapshot, error) {
	versionsDir := filepath.Join(root, "versions")
	entries, err := os.ReadDir(versionsDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() {
			names = append(names, e.Name())
		}
	}
	if len(names) == 0 {
		return nil, nil
	}
	sort.Strings(names)

	stamp := time.Now().Format("20060102-150405")
	dir := filepath.Join(backupRoot, stamp)
	for i := 1; ; i++ {
		if _, err := os.Stat(dir); os.IsNotExist(err) {
			break
		}
		dir = filepath.Join(backupRoot, fmt.Sprintf("%s-%d", stamp, i))
	}
	if err := os.MkdirAll(filepath.Join(dir, "versions"), 0o755); err != nil {
		return nil, err
	}

	m := Manifest{Root: root, CreatedAt: time.Now(), Versions: names}
	if data, err := os.ReadFile(filepath.Join(root, "version")); err == nil {
		m.GlobalVersion = strings.TrimSpace(string(data))
	}
	for _, name := range names {
		if onLine != nil {
			onLine("备份 Python 版本 " + name + "…")
		}
		src := filepath.Join(versionsDir, name)
		dst := filepath.Join(dir, "versions", name)
		if err := copy(src, dst); err != nil {
			_ = os.RemoveAll(dir)
			return nil, fmt.Errorf("备份 %s 失败：%w", name, err)
		}
	}
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		_ = os.RemoveAll(dir)
		return nil, err
	}
	if err := os.WriteFile(filepath.Join(dir, "manifest.json"), data, 0o644); err != nil {
		_ = os.RemoveAll(dir)
		return nil, err
	}
	if onLine != nil {
		onLine(fmt.Sprintf("已备份 %d 个 Python 版本到 %s", len(names), dir))
	}
	prune(backupRoot, 3)
	return &Snapshot{Dir: dir, Manifest: m, copy: copy}, nil
}

// Missing lists versions recorded in the snapshot that are gone from disk.
func (s *Snapshot) Missing() []string {
	missing := make([]string, 0, len(s.Manifest.Versions))
	for _, name := range s.Manifest.Versions {
		info, err := os.Stat(filepath.Join(s.Manifest.Root, "versions", name))
		if err != nil || !info.IsDir() {
			missing = append(missing, name)
		}
	}
	return missing
}

// RestoreMissing copies missing versions back from the snapshot.
func (s *Snapshot) RestoreMissing(onLine func(string)) error {
	missing := s.Missing()
	if len(missing) == 0 {
		return nil
	}
	versionsDir := filepath.Join(s.Manifest.Root, "versions")
	if err := os.MkdirAll(versionsDir, 0o755); err != nil {
		return err
	}
	for _, name := range missing {
		if onLine != nil {
			onLine("正在恢复 Python 版本 " + name + "…")
		}
		src := filepath.Join(s.Dir, "versions", name)
		dst := filepath.Join(versionsDir, name)
		_ = os.RemoveAll(dst)
		if err := s.copy(src, dst); err != nil {
			return fmt.Errorf("恢复 %s 失败：%w", name, err)
		}
	}
	if s.Manifest.GlobalVersion != "" {
		p := filepath.Join(s.Manifest.Root, "version")
		if _, err := os.Stat(p); err != nil {
			if err := os.WriteFile(p, []byte(s.Manifest.GlobalVersion), 0o644); err != nil {
				return err
			}
		}
	}
	if onLine != nil {
		onLine("已恢复 " + strings.Join(missing, "、"))
	}
	return nil
}

// MarkPending leaves a marker so the next app start verifies and restores.
func (s *Snapshot) MarkPending(backupRoot string) error {
	data, err := json.Marshal(map[string]string{"snapshotDir": s.Dir})
	if err != nil {
		return err
	}
	if err := os.MkdirAll(backupRoot, 0o755); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(backupRoot, "pending.json"), data, 0o644)
}

// ClearPending removes the pending marker.
func (s *Snapshot) ClearPending(backupRoot string) error {
	err := os.Remove(filepath.Join(backupRoot, "pending.json"))
	if os.IsNotExist(err) {
		return nil
	}
	return err
}

// RecoverPending runs after an app update and restores missing versions.
func RecoverPending(backupRoot string, copy CopyFunc, onLine func(string)) (string, error) {
	data, err := os.ReadFile(filepath.Join(backupRoot, "pending.json"))
	if err != nil {
		if os.IsNotExist(err) {
			return "", nil
		}
		return "", err
	}
	var marker struct {
		SnapshotDir string `json:"snapshotDir"`
	}
	if err := json.Unmarshal(data, &marker); err != nil || marker.SnapshotDir == "" {
		_ = os.Remove(filepath.Join(backupRoot, "pending.json"))
		return "", nil
	}
	manifestData, err := os.ReadFile(filepath.Join(marker.SnapshotDir, "manifest.json"))
	if err != nil {
		_ = os.Remove(filepath.Join(backupRoot, "pending.json"))
		return "", nil
	}
	var m Manifest
	if err := json.Unmarshal(manifestData, &m); err != nil {
		return "", err
	}
	s := &Snapshot{Dir: marker.SnapshotDir, Manifest: m, copy: copy}
	missing := s.Missing()
	if len(missing) > 0 {
		if err := s.RestoreMissing(onLine); err != nil {
			return "", err
		}
	}
	_ = os.Remove(filepath.Join(backupRoot, "pending.json"))
	if len(missing) == 0 {
		return "", nil
	}
	return "更新后检测到 " + strings.Join(missing, "、") + " 丢失，已从备份自动恢复", nil
}

// RecoverLatest restores versions when an external tool wiped the pyenv root
// after a backup was taken.
func RecoverLatest(root, backupRoot string, copy CopyFunc, onLine func(string)) (string, error) {
	dirs := snapshotDirs(backupRoot)
	for i := len(dirs) - 1; i >= 0; i-- {
		s, err := loadSnapshot(dirs[i], copy)
		if err != nil || filepath.Clean(s.Manifest.Root) != filepath.Clean(root) {
			continue
		}
		versionsMissing := false
		if _, err := os.Stat(filepath.Join(root, "versions")); os.IsNotExist(err) {
			versionsMissing = true
		}
		global := ""
		if data, err := os.ReadFile(filepath.Join(root, "version")); err == nil {
			global = strings.TrimSpace(string(data))
		}
		missing := s.Missing()
		if len(missing) == 0 {
			return "", nil
		}
		globalBroken := global != "" && global != "system" &&
			contains(s.Manifest.Versions, global) && !contains(currentVersions(root), global)
		if !versionsMissing && !globalBroken {
			return "", nil
		}
		if err := s.RestoreMissing(onLine); err != nil {
			return "", err
		}
		return "检测到 Python 版本目录被外部删除，已从备份恢复：" + strings.Join(missing, "、"), nil
	}
	return "", nil
}

// EnsureRecent creates a backup when there is none newer than maxAge or when
// the installed version set changed (for example after installing a version).
func EnsureRecent(root, backupRoot string, maxAge time.Duration, copy CopyFunc, onLine func(string)) (*Snapshot, error) {
	current := currentVersions(root)
	if len(current) == 0 {
		return nil, nil
	}
	dirs := snapshotDirs(backupRoot)
	for i := len(dirs) - 1; i >= 0; i-- {
		s, err := loadSnapshot(dirs[i], copy)
		if err != nil || filepath.Clean(s.Manifest.Root) != filepath.Clean(root) {
			continue
		}
		recent := time.Since(s.Manifest.CreatedAt) < maxAge
		if recent && sameStrings(s.Manifest.Versions, current) {
			return nil, nil
		}
		break
	}
	return Prepare(root, backupRoot, copy, onLine)
}

func currentVersions(root string) []string {
	entries, err := os.ReadDir(filepath.Join(root, "versions"))
	if err != nil {
		return nil
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	return names
}

func snapshotDirs(backupRoot string) []string {
	entries, err := os.ReadDir(backupRoot)
	if err != nil {
		return nil
	}
	dirs := make([]string, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() && !strings.HasPrefix(e.Name(), ".") {
			dirs = append(dirs, filepath.Join(backupRoot, e.Name()))
		}
	}
	sort.Strings(dirs)
	return dirs
}

func loadSnapshot(dir string, copy CopyFunc) (*Snapshot, error) {
	data, err := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if err != nil {
		return nil, err
	}
	var m Manifest
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, err
	}
	return &Snapshot{Dir: dir, Manifest: m, copy: copy}, nil
}

func contains(list []string, value string) bool {
	for _, item := range list {
		if item == value {
			return true
		}
	}
	return false
}

func sameStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// OSTreeCopy clones a directory when the filesystem supports it, otherwise
// falls back to a regular recursive copy.
func OSTreeCopy(src, dst string) error {
	switch runtime.GOOS {
	case "darwin":
		if err := exec.Command("cp", "-c", "-R", src, dst).Run(); err == nil {
			return nil
		}
	case "linux":
		if err := exec.Command("cp", "-a", "--reflink=auto", src, dst).Run(); err == nil {
			return nil
		}
	}
	return copyTree(src, dst)
}

func copyTree(src, dst string) error {
	info, err := os.Lstat(src)
	if err != nil {
		return err
	}
	if info.Mode()&os.ModeSymlink != 0 {
		target, err := os.Readlink(src)
		if err != nil {
			return err
		}
		return os.Symlink(target, dst)
	}
	if info.IsDir() {
		if err := os.MkdirAll(dst, info.Mode().Perm()); err != nil {
			return err
		}
		entries, err := os.ReadDir(src)
		if err != nil {
			return err
		}
		for _, e := range entries {
			if err := copyTree(filepath.Join(src, e.Name()), filepath.Join(dst, e.Name())); err != nil {
				return err
			}
		}
		return nil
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
	return out.Close()
}

func prune(backupRoot string, keep int) {
	entries, err := os.ReadDir(backupRoot)
	if err != nil {
		return
	}
	dirs := make([]string, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() && !strings.HasPrefix(e.Name(), ".") {
			dirs = append(dirs, e.Name())
		}
	}
	sort.Strings(dirs)
	for len(dirs) > keep {
		_ = os.RemoveAll(filepath.Join(backupRoot, dirs[0]))
		dirs = dirs[1:]
	}
}
