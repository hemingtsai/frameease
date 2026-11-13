package ffx

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// Binaries holds the resolved locations of the two programs the app runs.
type Binaries struct {
	FFmpeg  string
	FFprobe string
}

// Locate finds ffmpeg and ffprobe. It looks, in order, in preferredDir, in an
// "ffmpeg" or "bin" directory next to the executable, next to the executable
// itself, and finally on PATH. Empty results are an error that the interface
// turns into a setup screen.
func Locate(preferredDir string) (Binaries, error) {
	var dirs []string
	if strings.TrimSpace(preferredDir) != "" {
		dirs = append(dirs, preferredDir)
	}
	if exe, err := os.Executable(); err == nil {
		exeDir := filepath.Dir(exe)
		dirs = append(dirs,
			filepath.Join(exeDir, "ffmpeg"),
			filepath.Join(exeDir, "bin"),
			exeDir,
		)
	}

	for _, dir := range dirs {
		b, ok := lookupIn(dir)
		if ok {
			return b, nil
		}
	}

	ffmpeg, err1 := exec.LookPath(programName("ffmpeg"))
	ffprobe, err2 := exec.LookPath(programName("ffprobe"))
	if err1 == nil && err2 == nil {
		return Binaries{FFmpeg: ffmpeg, FFprobe: ffprobe}, nil
	}

	return Binaries{}, newError(CodeFFmpegNotFound, "ffmpeg and ffprobe were not found").
		withHint("put ffmpeg and ffprobe in an \"ffmpeg\" folder next to the application, or on PATH")
}

func lookupIn(dir string) (Binaries, bool) {
	if dir == "" {
		return Binaries{}, false
	}
	ffmpeg := filepath.Join(dir, programName("ffmpeg"))
	ffprobe := filepath.Join(dir, programName("ffprobe"))
	if isExecutableFile(ffmpeg) && isExecutableFile(ffprobe) {
		return Binaries{FFmpeg: ffmpeg, FFprobe: ffprobe}, true
	}
	return Binaries{}, false
}

func programName(name string) string {
	if runtime.GOOS == "windows" {
		return name + ".exe"
	}
	return name
}

func isExecutableFile(path string) bool {
	info, err := os.Stat(path)
	if err != nil || info.IsDir() {
		return false
	}
	if runtime.GOOS == "windows" {
		// Windows has no executable bit; existence is the signal.
		return true
	}
	return info.Mode()&0o111 != 0
}

// Version returns the version line of a program, for the about box and for
// logs.
func Version(ctx context.Context, program string) (string, error) {
	cmd := exec.CommandContext(ctx, program, "-version")
	cmd.WaitDelay = procWaitDelay
	out, err := cmd.Output()
	if err != nil {
		return "", newError(CodeFFmpegNotRunnable, "could not run "+filepath.Base(program)).withDetail("%v", err)
	}
	line, _, _ := strings.Cut(string(out), "\n")
	return strings.TrimSpace(line), nil
}
