package ffx

import (
	"bufio"
	"bytes"
	"context"
	"os/exec"
	"strings"
)

// Capabilities is what the bundled FFmpeg build can do. The interface greys out
// encoders and hardware accelerators that the build does not have, instead of
// failing halfway through an encode.
type Capabilities struct {
	Encoders   map[string]bool
	HwAccels   map[string]bool
	Version    string
	Configured []string
}

// Supports reports whether an encoder name is available.
func (c *Capabilities) Supports(name string) bool {
	if c == nil {
		return false
	}
	return c.Encoders[name]
}

// SupportsHwAccel reports whether a hardware acceleration method is available.
func (c *Capabilities) SupportsHwAccel(name string) bool {
	if c == nil {
		return false
	}
	return c.HwAccels[name]
}

// DetectCapabilities asks FFmpeg for its encoders and hardware accelerators.
func DetectCapabilities(ctx context.Context, ffmpeg string) (*Capabilities, error) {
	caps := &Capabilities{
		Encoders: map[string]bool{},
		HwAccels: map[string]bool{},
	}

	version, err := Version(ctx, ffmpeg)
	if err != nil {
		return nil, err
	}
	caps.Version = version

	out, err := runOutput(ctx, ffmpeg, "-hide_banner", "-encoders")
	if err != nil {
		return nil, newError(CodeFFmpegNotRunnable, "could not list the encoders").withDetail("%v", err)
	}
	sc := bufio.NewScanner(bytes.NewReader(out))
	for sc.Scan() {
		line := sc.Text()
		// Encoder lines look like " V....D libx264   H.264 ... (codec h264)".
		if len(line) < 8 || line[0] != ' ' {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		name := fields[1]
		if strings.HasPrefix(name, "=") || name == "------" {
			continue
		}
		caps.Encoders[name] = true
	}

	out, err = runOutput(ctx, ffmpeg, "-hide_banner", "-hwaccels")
	if err == nil {
		for _, line := range strings.Split(string(out), "\n") {
			line = strings.TrimSpace(line)
			if line == "" || strings.HasPrefix(line, "Hardware acceleration methods") {
				continue
			}
			caps.HwAccels[line] = true
		}
	}

	return caps, nil
}

func runOutput(ctx context.Context, program string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, program, args...)
	cmd.WaitDelay = procWaitDelay
	return cmd.Output()
}
