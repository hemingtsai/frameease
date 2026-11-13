package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/hemingtsai/frameease/internal/ffx"
	"github.com/hemingtsai/frameease/internal/preset"
)

// selfTest exercises the whole engine with the binaries that ship with the
// application. It is what CI runs on Windows to prove the package works
// without a screen: generate a clip, transcode it, probe the result.
func selfTest() int {
	fmt.Println("FrameEase self-test")

	bins, err := ffx.Locate("")
	if err != nil {
		fmt.Println("FAIL: FFmpeg was not found:", err)
		return 1
	}
	fmt.Println("ffmpeg :", bins.FFmpeg)
	if v, err := ffx.Version(context.Background(), bins.FFmpeg); err == nil {
		fmt.Println("version:", v)
	}

	dir, err := os.MkdirTemp("", "frameease-selftest-")
	if err != nil {
		fmt.Println("FAIL:", err)
		return 1
	}
	defer os.RemoveAll(dir)

	src := filepath.Join(dir, "source.mp4")
	gen := exec.Command(bins.FFmpeg, "-hide_banner", "-loglevel", "error", "-y",
		"-f", "lavfi", "-i", "testsrc2=size=960x540:rate=30",
		"-f", "lavfi", "-i", "sine=frequency=440:sample_rate=48000",
		"-t", "2", "-c:v", "libx264", "-preset", "ultrafast", "-pix_fmt", "yuv420p",
		"-c:a", "aac", "-shortest", src)
	if out, err := gen.CombinedOutput(); err != nil {
		fmt.Printf("FAIL: could not create a test clip: %v\n%s\n", err, out)
		return 1
	}

	info, err := ffx.Probe(context.Background(), bins.FFprobe, src)
	if err != nil {
		fmt.Println("FAIL: probe:", err)
		return 1
	}
	if !info.HasVideo() {
		fmt.Println("FAIL: the test clip has no video")
		return 1
	}

	out := filepath.Join(dir, "result_720p.mp4")
	spec := preset.DefaultSpec(src, out)
	job, ok := preset.ByID("720p")
	if !ok {
		fmt.Println("FAIL: the 720p preset is missing")
		return 1
	}
	job.Apply(&spec)
	spec.Source = info

	if errs := ffx.Validate(&spec, nil); !errs.Empty() {
		fmt.Println("FAIL: validation:", errs)
		return 1
	}

	args, err := ffx.BuildArgs(&spec)
	if err != nil {
		fmt.Println("FAIL: build args:", err)
		return 1
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()

	var lastPercent float64
	start := time.Now()
	res, err := ffx.Run(ctx, ffx.RunOptions{
		FFmpeg:   bins.FFmpeg,
		Args:     args,
		Duration: info.Duration,
		OnProgress: func(p ffx.Progress) {
			if p.Percent >= lastPercent+10 {
				lastPercent = p.Percent
				fmt.Printf("progress: %.0f%%\n", p.Percent)
			}
		},
	})
	if err != nil {
		fmt.Println("FAIL: encode:", err)
		return 1
	}

	result, err := ffx.Probe(context.Background(), bins.FFprobe, res.Output)
	if err != nil {
		fmt.Println("FAIL: probing the output:", err)
		return 1
	}
	if result.Video == nil || result.Video.Height != 720 {
		fmt.Printf("FAIL: output height = %v, want 720\n", result.Video)
		return 1
	}
	if res.SizeBytes == 0 {
		fmt.Println("FAIL: the output is empty")
		return 1
	}
	fmt.Printf("ok: %dx%d, %s, %s in %s\n",
		result.Video.Width, result.Video.Height,
		ffx.SizeLabel(res.SizeBytes),
		ffx.DurationLabel(result.Duration),
		ffx.DurationLabel(time.Since(start)))
	return 0
}
