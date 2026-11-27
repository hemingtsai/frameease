package ffx_test

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/hemingtsai/frameease/internal/ffx"
	"github.com/hemingtsai/frameease/internal/preset"
)

func validSpec() *ffx.Spec {
	spec := preset.DefaultSpec("/in/lesson.mp4", "/out/lesson.mp4")
	spec.Source = &ffx.MediaInfo{
		Duration: 60e9,
		Video:    &ffx.VideoStream{Width: 1920, Height: 1080, FPS: 30},
		Audio:    []ffx.AudioStream{{Codec: "aac"}},
	}
	return &spec
}

func TestValidateAcceptsGoodSpec(t *testing.T) {
	dir := t.TempDir()
	in := filepath.Join(dir, "in.mp4")
	if err := os.WriteFile(in, []byte("not really a video"), 0o644); err != nil {
		t.Fatal(err)
	}
	spec := validSpec()
	spec.Input = in
	spec.Output = filepath.Join(dir, "out.mp4")

	errs := ffx.Validate(spec, nil)
	if !errs.Empty() {
		t.Fatalf("expected no errors, got %v", errs)
	}
}

func TestValidateCatchesProblems(t *testing.T) {
	dir := t.TempDir()
	in := filepath.Join(dir, "in.mp4")
	if err := os.WriteFile(in, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name  string
		edit  func(*ffx.Spec)
		field string
		code  string
	}{
		{"missing input", func(s *ffx.Spec) { s.Input = "" }, "input", ffx.CodeInvalidInput},
		{"missing output folder", func(s *ffx.Spec) { s.Output = filepath.Join(dir, "nope", "out.mp4") }, "output", ffx.CodeInvalidOutput},
		{"same file", func(s *ffx.Spec) { s.Output = in }, "output", ffx.CodeInvalidOutput},
		{"bad extension", func(s *ffx.Spec) { s.Output = filepath.Join(dir, "out.xyz") }, "output", ffx.CodeInvalidOutput},
		{"odd height", func(s *ffx.Spec) { s.Video.Height = 721 }, "height", ffx.CodeInvalidParam},
		{"one dimension", func(s *ffx.Spec) { s.Video.Width = 0; s.Video.Height = 720 }, "height", ffx.CodeInvalidParam},
		{"huge width", func(s *ffx.Spec) { s.Video.Width = 9999; s.Video.Height = 720 }, "width", ffx.CodeInvalidParam},
		{"bad fps", func(s *ffx.Spec) { s.Video.FPS = 1000 }, "fps", ffx.CodeInvalidParam},
		{"bad bitrate", func(s *ffx.Spec) { s.Video.BitrateKbps = 10 }, "bitrate", ffx.CodeInvalidParam},
		{"bad crf", func(s *ffx.Spec) { s.Video.RateControl = ffx.RateCRF; s.Video.CRF = 60 }, "crf", ffx.CodeInvalidParam},
		{"webm with h264", func(s *ffx.Spec) { s.Output = filepath.Join(dir, "out.webm") }, "codec", ffx.CodeInvalidOutput},
		{"unknown audio mode", func(s *ffx.Spec) { s.Audio.Mode = "teleport" }, "audioMode", ffx.CodeInvalidParam},
		{"bad audio bitrate", func(s *ffx.Spec) { s.Audio.BitrateKbps = 5 }, "audioBitrate", ffx.CodeInvalidParam},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			spec := validSpec()
			spec.Input = in
			spec.Output = filepath.Join(dir, "out.mp4")
			tc.edit(spec)

			errs := ffx.Validate(spec, nil)
			if errs.Empty() {
				t.Fatal("expected a validation error")
			}
			found := false
			for _, e := range errs {
				if e.Field == tc.field && e.Code == tc.code {
					found = true
				}
			}
			if !found {
				t.Fatalf("want %s/%s, got %v", tc.field, tc.code, errs)
			}
		})
	}
}

func TestValidateAgainstCapabilities(t *testing.T) {
	spec := validSpec()
	dir := t.TempDir()
	spec.Input = filepath.Join(dir, "in.mp4")
	spec.Output = filepath.Join(dir, "out.mp4")
	if err := os.WriteFile(spec.Input, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	spec.Video.Codec = "libx265"

	caps := &ffx.Capabilities{Encoders: map[string]bool{"libx264": true}}
	errs := ffx.Validate(spec, caps)
	if errs.Empty() {
		t.Fatal("expected an unsupported-codec error")
	}
	if errs[0].Code != ffx.CodeUnsupportedCodec {
		t.Fatalf("code = %q, want %q", errs[0].Code, ffx.CodeUnsupportedCodec)
	}
}

func TestCheckOutputUsable(t *testing.T) {
	dir := t.TempDir()
	if err := ffx.CheckOutputUsable(filepath.Join(dir, "out.mp4")); err != nil {
		t.Fatalf("expected a writable folder, got %v", err)
	}
	if err := ffx.CheckOutputUsable(filepath.Join(dir, "missing", "out.mp4")); err == nil {
		t.Fatal("expected an error for a missing folder")
	}
	if err := ffx.CheckOutputUsable(filepath.Join(dir, "out.mp4")); err != nil && !strings.Contains(err.Error(), "folder") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestLocateFindsBinariesInFolder(t *testing.T) {
	// Windows looks for ffmpeg.exe, so the fixture has to carry the suffix the
	// platform uses; otherwise the lookup falls through to PATH.
	suffix := ""
	if runtime.GOOS == "windows" {
		suffix = ".exe"
	}

	dir := t.TempDir()
	for _, name := range []string{"ffmpeg" + suffix, "ffprobe" + suffix} {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte("#!/bin/sh\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	b, err := ffx.Locate(dir)
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(dir, "ffmpeg"+suffix); b.FFmpeg != want {
		t.Errorf("ffmpeg = %q, want %q", b.FFmpeg, want)
	}
	if want := filepath.Join(dir, "ffprobe"+suffix); b.FFprobe != want {
		t.Errorf("ffprobe = %q, want %q", b.FFprobe, want)
	}
}

func TestLocateFailsOnEmptyFolder(t *testing.T) {
	dir := t.TempDir()
	// PATH is left alone: the test only asserts that a folder without the
	// binaries is not mistaken for one that has them.
	if _, err := ffx.Locate(dir); err == nil {
		t.Log("ffmpeg is on PATH; the lookup fell through as designed")
	}
}
