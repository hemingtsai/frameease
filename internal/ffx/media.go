// Package ffx wraps the FFmpeg command line tools: it locates the binaries,
// probes media files, builds argument lists, runs encodes and reports progress.
//
// It imports nothing from the UI layer, so it can be tested and reused on its
// own.
package ffx

import (
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// MediaInfo is what ffprobe reports about an input file.
type MediaInfo struct {
	Path       string
	FormatName string
	FormatLong string
	Duration   time.Duration
	SizeBytes  int64
	BitRate    int64
	Video      *VideoStream
	Audio      []AudioStream
}

// HasVideo reports whether the file has at least one video stream.
func (m *MediaInfo) HasVideo() bool { return m != nil && m.Video != nil }

// VideoStream describes the first video stream of a file.
type VideoStream struct {
	Index      int
	Codec      string
	Width      int
	Height     int
	FPS        float64
	PixFmt     string
	BitRate    int64
	Rotation   int
	FrameCount int64
}

// AudioStream describes an audio stream of a file.
type AudioStream struct {
	Index      int
	Codec      string
	Channels   int
	SampleRate int
	BitRate    int64
}

// Aspect returns width divided by height, or 0 when unknown.
func (v *VideoStream) Aspect() float64 {
	if v == nil || v.Height == 0 {
		return 0
	}
	return float64(v.Width) / float64(v.Height)
}

// FPSLabel formats the frame rate the way people write it (29.97, 30, 59.94).
func FPSLabel(fps float64) string {
	if fps <= 0 {
		return "—"
	}
	s := strconv.FormatFloat(fps, 'f', 2, 64)
	s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	return s
}

// DurationLabel formats a duration as h:mm:ss or m:ss.
func DurationLabel(d time.Duration) string {
	if d <= 0 {
		return "—"
	}
	d = d.Round(time.Second)
	h := d / time.Hour
	d -= h * time.Hour
	m := d / time.Minute
	d -= m * time.Minute
	s := d / time.Second
	if h > 0 {
		return strconv.FormatInt(int64(h), 10) + ":" + pad2(int64(m)) + ":" + pad2(int64(s))
	}
	return strconv.FormatInt(int64(m), 10) + ":" + pad2(int64(s))
}

func pad2(v int64) string {
	if v < 10 {
		return "0" + strconv.FormatInt(v, 10)
	}
	return strconv.FormatInt(v, 10)
}

// SizeLabel formats a byte count in binary units.
func SizeLabel(n int64) string {
	const unit = 1024
	if n < unit {
		return strconv.FormatInt(n, 10) + " B"
	}
	div, exp := int64(unit), 0
	for v := n / unit; v >= unit; v /= unit {
		div *= unit
		exp++
	}
	val := float64(n) / float64(div)
	s := strconv.FormatFloat(val, 'f', 1, 64)
	return s + " " + string("KMGTPE"[exp]) + "iB"
}

// ContainerLabel returns a short, human name for the file's container, based
// on its extension: ffprobe reports "mov,mp4,m4a,3gp,3g2,mj2" for all of them.
func (m *MediaInfo) ContainerLabel() string {
	if m == nil {
		return ""
	}
	ext := strings.TrimPrefix(strings.ToLower(filepath.Ext(m.Path)), ".")
	switch ext {
	case "mp4", "m4v":
		return "MP4"
	case "mkv":
		return "MKV"
	case "mov":
		return "MOV"
	case "webm":
		return "WebM"
	case "avi":
		return "AVI"
	case "flv":
		return "FLV"
	case "ts", "mts", "m2ts":
		return "TS"
	case "wmv":
		return "WMV"
	case "":
		return strings.ToUpper(m.FormatName)
	}
	return strings.ToUpper(ext)
}
