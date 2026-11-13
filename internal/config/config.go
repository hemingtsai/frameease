// Package config stores the settings of the application in a file next to the
// executable when possible, so that the Windows build stays portable: unzip,
// run, and nothing is written to the registry or to the user's profile unless
// the folder is read-only.
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

// CurrentVersion is the schema version of the settings file.
const CurrentVersion = 1

// Settings is what the application remembers between runs.
type Settings struct {
	Version   int    `json:"version"`
	FFmpegDir string `json:"ffmpeg_dir,omitempty"`
	OutputDir string `json:"output_dir,omitempty"`
	Preset    string `json:"preset,omitempty"`
	NoUpscale bool   `json:"no_upscale"`
	Overwrite bool   `json:"overwrite"`
	Language  string `json:"language,omitempty"`
}

// Default returns the settings a first run starts from.
func Default() Settings {
	return Settings{
		Version:   CurrentVersion,
		Preset:    "1080p",
		NoUpscale: true,
		Overwrite: false,
		Language:  "zh-Hans",
	}
}

// Store reads and writes the settings file at Path.
type Store struct {
	Path string
}

// DefaultStore picks the settings location: a "config" folder beside the
// executable when it can be created and written, otherwise the per-user
// configuration folder that the platform defines.
func DefaultStore() *Store {
	if exe, err := os.Executable(); err == nil {
		dir := filepath.Join(filepath.Dir(exe), "config")
		if err := os.MkdirAll(dir, 0o755); err == nil {
			probe, err := os.CreateTemp(dir, ".write-test-*")
			if err == nil {
				name := probe.Name()
				probe.Close()
				_ = os.Remove(name)
				return &Store{Path: filepath.Join(dir, "settings.json")}
			}
		}
	}

	base, err := os.UserConfigDir()
	if err != nil || base == "" {
		base = "."
	}
	return &Store{Path: filepath.Join(base, "FrameEase", "settings.json")}
}

// Load reads the settings. A missing file is not an error: it returns the
// defaults. A corrupt file is moved aside to settings.json.bak, so a failed
// hand-edit never traps the user in a broken state.
func (s *Store) Load() (Settings, error) {
	data, err := os.ReadFile(s.Path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return Default(), nil
		}
		return Default(), fmt.Errorf("read settings: %w", err)
	}

	var out Settings
	if err := json.Unmarshal(data, &out); err != nil {
		_ = os.Rename(s.Path, s.Path+".bak")
		return Default(), fmt.Errorf("settings were corrupt, defaults restored: %w", err)
	}
	out = out.mergeDefaults()
	return out, nil
}

// mergeDefaults fills fields that an older settings file did not have.
func (s Settings) mergeDefaults() Settings {
	d := Default()
	if s.Version == 0 {
		s.Version = CurrentVersion
	}
	if s.Preset == "" {
		s.Preset = d.Preset
	}
	if s.Language == "" {
		s.Language = d.Language
	}
	return s
}

// Save writes the settings atomically.
func (s *Store) Save(settings Settings) error {
	if settings.Version == 0 {
		settings.Version = CurrentVersion
	}
	if err := os.MkdirAll(filepath.Dir(s.Path), 0o755); err != nil {
		return fmt.Errorf("create settings folder: %w", err)
	}

	data, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return fmt.Errorf("encode settings: %w", err)
	}
	data = append(data, '\n')

	tmp := s.Path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return fmt.Errorf("write settings: %w", err)
	}
	if err := os.Rename(tmp, s.Path); err != nil {
		_ = os.Remove(tmp)
		return fmt.Errorf("replace settings: %w", err)
	}
	return nil
}

// IsPortable reports whether the settings live next to the executable, which
// is what the Windows build is designed for.
func (s *Store) IsPortable() bool {
	exe, err := os.Executable()
	if err != nil {
		return false
	}
	rel, err := filepath.Rel(filepath.Dir(filepath.Dir(s.Path)), filepath.Dir(exe))
	if err != nil {
		return false
	}
	if runtime.GOOS == "windows" {
		rel = filepath.ToSlash(rel)
	}
	return rel == "." || rel == "./"
}
