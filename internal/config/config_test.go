package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSaveLoadRoundTrip(t *testing.T) {
	dir := t.TempDir()
	store := &Store{Path: filepath.Join(dir, "settings.json")}

	in := Default()
	in.FFmpegDir = "/opt/ffmpeg"
	in.OutputDir = "/videos/out"
	in.Preset = "720p"
	in.NoUpscale = false
	in.Overwrite = true

	if err := store.Save(in); err != nil {
		t.Fatal(err)
	}
	got, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if got.FFmpegDir != in.FFmpegDir || got.OutputDir != in.OutputDir {
		t.Errorf("paths did not survive: %+v", got)
	}
	if got.Preset != "720p" || got.NoUpscale || !got.Overwrite {
		t.Errorf("flags did not survive: %+v", got)
	}
}

func TestLoadMissingFileReturnsDefaults(t *testing.T) {
	dir := t.TempDir()
	store := &Store{Path: filepath.Join(dir, "nope.json")}
	got, err := store.Load()
	if err != nil {
		t.Fatalf("a missing file is not an error: %v", err)
	}
	if got.Preset != "1080p" || !got.NoUpscale {
		t.Errorf("unexpected defaults: %+v", got)
	}
}

func TestLoadCorruptFileBacksUp(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "settings.json")
	if err := os.WriteFile(path, []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}

	store := &Store{Path: path}
	got, err := store.Load()
	if err == nil {
		t.Fatal("expected a warning about the corrupt file")
	}
	if got.Preset != "1080p" {
		t.Errorf("expected defaults, got %+v", got)
	}
	if _, err := os.Stat(path + ".bak"); err != nil {
		t.Errorf("the corrupt file should be kept as .bak: %v", err)
	}
}

func TestSaveCreatesFolder(t *testing.T) {
	dir := t.TempDir()
	store := &Store{Path: filepath.Join(dir, "a", "b", "settings.json")}
	if err := store.Save(Default()); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(store.Path); err != nil {
		t.Fatal(err)
	}
}

func TestMergeDefaults(t *testing.T) {
	got := Settings{Version: 0}.mergeDefaults()
	if got.Version != CurrentVersion || got.Preset == "" || got.Language == "" {
		t.Errorf("defaults were not filled: %+v", got)
	}
}
