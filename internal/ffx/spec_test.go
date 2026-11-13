package ffx_test

import (
	"strings"
	"testing"

	"github.com/hemingtsai/frameease/internal/ffx"
	"github.com/hemingtsai/frameease/internal/preset"
)

func argValue(args []string, flag string) (string, bool) {
	for i := 0; i+1 < len(args); i++ {
		if args[i] == flag {
			return args[i+1], true
		}
	}
	return "", false
}

func hasArg(args []string, flag string) bool {
	for _, a := range args {
		if a == flag {
			return true
		}
	}
	return false
}

func specFor1080p(t *testing.T) *ffx.Spec {
	t.Helper()
	spec := preset.DefaultSpec("/in/lesson.mp4", "/out/lesson_720p.mp4")
	p, ok := preset.ByID("720p")
	if !ok {
		t.Fatal("720p preset missing")
	}
	p.Apply(&spec)
	spec.Source = &ffx.MediaInfo{
		Duration: 10 * 1e9,
		Video:    &ffx.VideoStream{Width: 1920, Height: 1080, FPS: 30},
		Audio:    []ffx.AudioStream{{Codec: "aac", Channels: 2}},
	}
	return &spec
}

func TestBuildArgsUsesPresetValues(t *testing.T) {
	args, err := ffx.BuildArgs(specFor1080p(t))
	if err != nil {
		t.Fatal(err)
	}

	checks := map[string]string{
		"-c:v":     "libx264",
		"-b:v":     "2800k",
		"-maxrate": "3200k",
		"-bufsize": "5600k",
		"-r":       "30",
		"-c:a":     "aac",
		"-b:a":     "128k",
		"-preset":  "medium",
		"-pix_fmt": "yuv420p",
	}
	for flag, want := range checks {
		got, ok := argValue(args, flag)
		if !ok || got != want {
			t.Errorf("%s = %q (found %v), want %q", flag, got, ok, want)
		}
	}
	vf, _ := argValue(args, "-vf")
	if !strings.Contains(vf, "scale=1280:720:force_original_aspect_ratio=decrease") ||
		!strings.Contains(vf, "pad=1280:720") {
		t.Errorf("scale filter = %q, want letterboxing to 1280x720", vf)
	}
	if got, _ := argValue(args, "-movflags"); got != "+faststart" {
		t.Errorf("movflags = %q, want +faststart", got)
	}
	if args[len(args)-1] != "/out/lesson_720p.mp4" {
		t.Errorf("last argument = %q, want the output path", args[len(args)-1])
	}
}

func TestBuildArgsNeverUpscalesWhenAsked(t *testing.T) {
	spec := preset.DefaultSpec("/in/small.mp4", "/out/small_720p.mp4")
	p, _ := preset.ByID("720p")
	p.Apply(&spec)
	spec.Video.NoUpscale = true
	spec.Source = &ffx.MediaInfo{Video: &ffx.VideoStream{Width: 640, Height: 360}}

	args, err := ffx.BuildArgs(&spec)
	if err != nil {
		t.Fatal(err)
	}
	if hasArg(args, "-vf") {
		t.Fatalf("expected no scale filter for a small source, got %v", args)
	}
}

func TestBuildArgsCRF(t *testing.T) {
	spec := preset.DefaultSpec("/in/a.mp4", "/out/a.mp4")
	spec.Video.RateControl = ffx.RateCRF
	spec.Video.CRF = 20
	spec.Video.BitrateKbps = 0

	args, err := ffx.BuildArgs(&spec)
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := argValue(args, "-crf"); got != "20" {
		t.Errorf("crf = %q, want 20", got)
	}
	if hasArg(args, "-b:v") {
		t.Errorf("CRF mode must not pass -b:v: %v", args)
	}
}

func TestBuildArgsCopiesAudio(t *testing.T) {
	spec := preset.DefaultSpec("/in/a.mkv", "/out/a.mp4")
	spec.Audio.Mode = "copy"
	args, err := ffx.BuildArgs(&spec)
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := argValue(args, "-c:a"); got != "copy" {
		t.Errorf("audio codec = %q, want copy", got)
	}
}

func TestBuildArgsRejectsUnknownCodec(t *testing.T) {
	spec := preset.DefaultSpec("/in/a.mp4", "/out/a.mp4")
	spec.Video.Codec = "h264_magic"
	if _, err := ffx.BuildArgs(&spec); err == nil {
		t.Fatal("expected an error for an unknown encoder")
	}
}

func TestBuildArgsWebMHasNoFastStart(t *testing.T) {
	spec := preset.DefaultSpec("/in/a.mp4", "/out/a.webm")
	spec.Video.Codec = "libvpx-vp9"
	spec.Audio.Codec = "libopus"
	spec.FastStart = true

	args, err := ffx.BuildArgs(&spec)
	if err != nil {
		t.Fatal(err)
	}
	if hasArg(args, "-movflags") {
		t.Errorf("WebM must not get -movflags: %v", args)
	}
}

func TestPartialPath(t *testing.T) {
	got := ffx.PartialPath("/videos/lesson.mp4")
	want := "/videos/lesson.partial.mp4"
	if got != want {
		t.Fatalf("PartialPath = %q, want %q", got, want)
	}
	if !ffx.IsPartial(got) {
		t.Fatal("IsPartial should recognise our temporary files")
	}
	if ffx.IsPartial("/videos/lesson.mp4") {
		t.Fatal("IsPartial should not match the final file")
	}
}
