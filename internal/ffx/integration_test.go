package ffx_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/hemingtsai/frameease/internal/ffx"
	"github.com/hemingtsai/frameease/internal/preset"
)

// requireFFmpeg returns the ffmpeg and ffprobe paths, or skips the test.
func requireFFmpeg(t *testing.T) (string, string) {
	t.Helper()
	ffmpeg, err := exec.LookPath("ffmpeg")
	if err != nil {
		t.Skip("ffmpeg is not installed")
	}
	ffprobe, err := exec.LookPath("ffprobe")
	if err != nil {
		t.Skip("ffprobe is not installed")
	}
	return ffmpeg, ffprobe
}

// makeClip renders a short test video with a tone.
func makeClip(t *testing.T, ffmpeg, path string, seconds int) {
	t.Helper()
	cmd := exec.Command(ffmpeg, "-hide_banner", "-loglevel", "error", "-y",
		"-f", "lavfi", "-i", "testsrc2=size=1280x720:rate=30",
		"-f", "lavfi", "-i", "sine=frequency=440:sample_rate=48000",
		"-t", strconv.Itoa(seconds),
		"-c:v", "libx264", "-preset", "ultrafast", "-pix_fmt", "yuv420p",
		"-c:a", "aac", "-b:a", "128k", "-shortest", path)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("could not create the test clip: %v\n%s", err, out)
	}
}

func TestIntegrationTranscode720p(t *testing.T) {
	ffmpeg, ffprobe := requireFFmpeg(t)
	dir := t.TempDir()

	src := filepath.Join(dir, "lesson.mp4")
	makeClip(t, ffmpeg, src, 3)

	info, err := ffx.Probe(context.Background(), ffprobe, src)
	if err != nil {
		t.Fatal(err)
	}
	if !info.HasVideo() {
		t.Fatal("the test clip has no video stream")
	}

	spec := preset.DefaultSpec(src, filepath.Join(dir, "lesson_720p.mp4"))
	p, _ := preset.ByID("720p")
	p.Apply(&spec)
	spec.Source = info

	args, err := ffx.BuildArgs(&spec)
	if err != nil {
		t.Fatal(err)
	}

	var mu sync.Mutex
	var last ffx.Progress
	var updates int
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	res, err := ffx.Run(ctx, ffx.RunOptions{
		FFmpeg:   ffmpeg,
		Args:     args,
		Duration: info.Duration,
		OnProgress: func(p ffx.Progress) {
			mu.Lock()
			last = p
			updates++
			mu.Unlock()
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.SizeBytes == 0 {
		t.Fatal("the output file is empty")
	}
	if updates == 0 {
		t.Fatal("no progress was reported")
	}
	if last.Percent < 95 {
		t.Errorf("last progress = %.1f%%, want ~100", last.Percent)
	}

	out, err := ffx.Probe(context.Background(), ffprobe, res.Output)
	if err != nil {
		t.Fatal(err)
	}
	if out.Video.Height != 720 {
		t.Errorf("output height = %d, want 720", out.Video.Height)
	}
	if out.Duration < 2*time.Second || out.Duration > 4*time.Second {
		t.Errorf("output duration = %v, want ~3s", out.Duration)
	}

	partial, _ := filepath.Glob(filepath.Join(dir, "*.partial.*"))
	if len(partial) != 0 {
		t.Errorf("temporary files were left behind: %v", partial)
	}
}

func TestIntegrationCancelLeavesNoFiles(t *testing.T) {
	ffmpeg, ffprobe := requireFFmpeg(t)
	dir := t.TempDir()

	src := filepath.Join(dir, "lesson.mp4")
	makeClip(t, ffmpeg, src, 3)

	info, err := ffx.Probe(context.Background(), ffprobe, src)
	if err != nil {
		t.Fatal(err)
	}

	spec := preset.DefaultSpec(src, filepath.Join(dir, "out.mp4"))
	p, _ := preset.ByID("1080p")
	p.Apply(&spec)
	spec.Video.Preset = "veryslow"
	spec.Source = info

	args, err := ffx.BuildArgs(&spec)
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		_, err := ffx.Run(ctx, ffx.RunOptions{FFmpeg: ffmpeg, Args: args, Duration: info.Duration})
		done <- err
	}()

	time.Sleep(400 * time.Millisecond)
	cancel()

	select {
	case err := <-done:
		if ffx.CodeOf(err) != ffx.CodeCanceled {
			t.Fatalf("error = %v, want the canceled code", err)
		}
	case <-time.After(30 * time.Second):
		t.Fatal("the encode did not stop after the cancel")
	}

	if _, err := os.Stat(filepath.Join(dir, "out.mp4")); err == nil {
		t.Error("a canceled encode left a final output file behind")
	}
	partial, _ := filepath.Glob(filepath.Join(dir, "*.partial.*"))
	if len(partial) != 0 {
		t.Errorf("a canceled encode left temporary files behind: %v", partial)
	}
}
