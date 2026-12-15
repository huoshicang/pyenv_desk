package settings

import (
	"encoding/json"
	"os"
	"path/filepath"

	"pyenv-desk/internal/platform"
	"pyenv-desk/internal/update"
)

// Settings is the persisted application configuration.
type Settings struct {
	PyenvRoot         string   `json:"pyenvRoot"`
	VenvsDir          string   `json:"venvsDir"`
	Theme             string   `json:"theme"`
	ImportedVenvs     []string `json:"importedVenvs"`
	UpdateFeed        string   `json:"updateFeed"`
	PipIndexURL       string   `json:"pipIndexUrl"`
	PythonBuildMirror string   `json:"pythonBuildMirror"`
}

// Defaults returns settings pointing at the standard locations.
func Defaults() Settings {
	home, _ := os.UserHomeDir()
	return Settings{
		PyenvRoot:  platform.DefaultPyenvRoot(),
		VenvsDir:   platform.DefaultVenvsDir(home),
		Theme:      "system",
		UpdateFeed: update.DefaultFeed,
	}
}

func filePath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "pyenv-desk", "settings.json"), nil
}

// Load reads settings, falling back to defaults field by field.
func Load() Settings {
	s := Defaults()
	p, err := filePath()
	if err != nil {
		return s
	}
	data, err := os.ReadFile(p)
	if err != nil {
		return s
	}
	_ = json.Unmarshal(data, &s)
	// Move the old default (api.github.com) to the project site manifest.
	const legacyFeed = "https://api.github.com/repos/huoshicang/pyenv_desk/releases/latest"
	if s.UpdateFeed == "" || s.UpdateFeed == legacyFeed {
		s.UpdateFeed = update.DefaultFeed
	}
	if s.PyenvRoot == "" {
		s.PyenvRoot = platform.DefaultPyenvRoot()
	}
	// Migrate a root that points at <root>/versions (a common folder-picker mistake).
	if info, err := os.Stat(s.PyenvRoot); err == nil && info.IsDir() && !platform.LooksLikePyenvRoot(s.PyenvRoot) {
		s.PyenvRoot = platform.DefaultPyenvRoot()
	}
	if s.VenvsDir == "" {
		home, _ := os.UserHomeDir()
		s.VenvsDir = platform.DefaultVenvsDir(home)
	}
	if s.Theme == "" {
		s.Theme = "system"
	}
	return s
}

// Save writes settings atomically to disk.
func Save(s Settings) error {
	p, err := filePath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(p, append(data, '\n'), 0o644)
}
