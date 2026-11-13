package ffx

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// RateControl is how the encoder decides the bitrate.
type RateControl string

const (
	// RateCRF keeps a constant quality and lets the size vary.
	RateCRF RateControl = "crf"
	// RateABR targets an average bitrate.
	RateABR RateControl = "abr"
	// RateCBR keeps the bitrate close to the target at every moment.
	RateCBR RateControl = "cbr"
)

// FitMode says how a picture whose aspect ratio differs from the target is
// made to fit.
type FitMode string

const (
	// FitPad scales to fit and fills the rest with black bars.
	FitPad FitMode = "pad"
	// FitFit scales to fit and leaves the output smaller than the target.
	FitFit FitMode = "fit"
	// FitStretch scales to exactly the target size, distorting the picture.
	FitStretch FitMode = "stretch"
)

// VideoSpec is everything the encoder needs to know about the picture.
type VideoSpec struct {
	Codec       string      // libx264, libx265, h264_nvenc, libvpx-vp9, libsvtav1…
	RateControl RateControl // crf, abr, cbr
	CRF         int         // used by RateCRF
	BitrateKbps int         // used by RateABR and RateCBR
	MaxrateKbps int         // 0 means BitrateKbps*1.15
	BufsizeKbps int         // 0 means BitrateKbps*2
	Preset      string      // medium, slow, p1…p7 (NVENC)
	Tune        string
	Profile     string
	Level       string
	PixFmt      string
	Width       int     // 0 means keep the source width
	Height      int     // 0 means keep the source height
	FPS         float64 // 0 means keep the source frame rate
	GOP         int     // 0 means the encoder default
	BFrames     int     // -1 means the encoder default
	Scaler      string  // bicubic, lanczos, neighbor…
	Fit         FitMode // pad, fit, stretch
	NoUpscale   bool
	Filters     string // extra filter chain, appended after the scale filter
	Threads     int    // 0 means automatic
	HwAccel     string // auto, cuda, qsv, d3d11va, videotoolbox, none
}

// AudioSpec is what the encoder needs to know about the sound.
type AudioSpec struct {
	Mode        string // copy, encode, none
	Codec       string // aac, libopus, libmp3lame…
	BitrateKbps int
	SampleRate  int
	Channels    int
	Loudnorm    bool
}

// Spec describes one transcode job.
type Spec struct {
	Input  string
	Output string

	Video VideoSpec
	Audio AudioSpec

	FastStart bool
	Overwrite bool
	ExtraArgs []string

	// Source is the probed input. BuildArgs uses it to decide whether a scale
	// filter is needed; Duration is used for the progress bar.
	Source *MediaInfo
}

// Duration returns the length of the input, or 0 when unknown.
func (s *Spec) Duration() time.Duration {
	if s.Source != nil {
		return s.Source.Duration
	}
	return 0
}

// Container returns the container name inferred from the output extension.
func (s *Spec) Container() string {
	ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(s.Output), "."))
	switch ext {
	case "mp4", "m4v":
		return "mp4"
	case "mkv":
		return "matroska"
	case "mov":
		return "mov"
	case "webm":
		return "webm"
	case "avi":
		return "avi"
	}
	return ""
}

// codecFamily groups encoders by the format they produce.
func codecFamily(codec string) string {
	switch codec {
	case "libx264", "libx264rgb", "h264_nvenc", "h264_qsv", "h264_amf", "h264_videotoolbox":
		return "h264"
	case "libx265", "hevc_nvenc", "hevc_qsv", "hevc_amf", "hevc_videotoolbox":
		return "hevc"
	case "libvpx-vp9", "libvpx":
		return "vp9"
	case "libsvtav1", "libaom-av1", "av1_nvenc", "av1_qsv":
		return "av1"
	case "mpeg4":
		return "mpeg4"
	}
	return ""
}

// isHardware reports whether the encoder is a hardware one, which uses a
// different vocabulary for quality settings.
func isHardware(codec string) bool {
	return strings.HasSuffix(codec, "_nvenc") ||
		strings.HasSuffix(codec, "_qsv") ||
		strings.HasSuffix(codec, "_amf") ||
		strings.HasSuffix(codec, "_videotoolbox")
}

// BuildArgs turns a Spec into the argument list of one FFmpeg run. The last
// argument is the temporary output path that Run replaces before starting.
func BuildArgs(spec *Spec) ([]string, error) {
	if spec == nil {
		return nil, newError(CodeInvalidParam, "no spec").withHint("internal error")
	}
	args := []string{"-hide_banner", "-nostdin"}
	if spec.Overwrite {
		args = append(args, "-y")
	} else {
		args = append(args, "-n")
	}

	if spec.Video.HwAccel != "" && spec.Video.HwAccel != "none" && spec.Video.HwAccel != "auto" {
		args = append(args, "-hwaccel", spec.Video.HwAccel)
	} else if spec.Video.HwAccel == "auto" {
		args = append(args, "-hwaccel", "auto")
	}

	args = append(args, "-i", spec.Input, "-map", "0:v:0")

	hasAudio := spec.Source == nil || len(spec.Source.Audio) > 0
	if hasAudio && spec.Audio.Mode != "none" {
		args = append(args, "-map", "0:a:0")
	}

	if err := appendVideoArgs(&args, spec); err != nil {
		return nil, err
	}
	if err := appendAudioArgs(&args, spec, hasAudio); err != nil {
		return nil, err
	}

	if spec.Container() == "mp4" && spec.FastStart {
		args = append(args, "-movflags", "+faststart")
	}
	args = append(args, "-map_metadata", "0")

	if len(spec.ExtraArgs) > 0 {
		args = append(args, spec.ExtraArgs...)
	}

	args = append(args, "-progress", "pipe:1", "-nostats", "-loglevel", "warning")

	return append(args, spec.Output), nil
}

func appendVideoArgs(args *[]string, spec *Spec) error {
	v := spec.Video
	family := codecFamily(v.Codec)
	if family == "" {
		return newError(CodeUnsupportedCodec, "unknown video encoder "+v.Codec).
			withHint("choose an encoder from the list")
	}

	*args = append(*args, "-c:v", v.Codec)

	switch {
	case isHardware(v.Codec):
		// NVENC/QSV/AMF: constant quality with a cap, or a plain target bitrate.
		if v.RateControl == RateCRF {
			*args = append(*args, "-rc", "vbr", "-cq", strconv.Itoa(v.CRF))
		} else {
			*args = append(*args, "-b:v", kbps(v.BitrateKbps))
			if v.RateControl == RateCBR {
				*args = append(*args, "-minrate", kbps(v.BitrateKbps), "-maxrate", kbps(v.BitrateKbps), "-bufsize", kbps(bufsize(v)))
			} else {
				*args = append(*args, "-maxrate", kbps(maxrate(v)), "-bufsize", kbps(bufsize(v)))
			}
		}
		if v.Preset != "" {
			*args = append(*args, "-preset", v.Preset)
		}
	case family == "vp9" || family == "av1":
		if v.RateControl == RateCRF {
			*args = append(*args, "-crf", strconv.Itoa(v.CRF), "-b:v", "0")
		} else {
			*args = append(*args, "-b:v", kbps(v.BitrateKbps))
			if v.RateControl == RateCBR {
				*args = append(*args, "-minrate", kbps(v.BitrateKbps), "-maxrate", kbps(v.BitrateKbps))
			} else {
				*args = append(*args, "-maxrate", kbps(maxrate(v)))
			}
			*args = append(*args, "-bufsize", kbps(bufsize(v)))
		}
		if v.Preset != "" {
			*args = append(*args, "-deadline", "good", "-cpu-used", "2")
		}
	default: // x264 / x265
		if v.RateControl == RateCRF {
			*args = append(*args, "-crf", strconv.Itoa(v.CRF))
		} else {
			*args = append(*args, "-b:v", kbps(v.BitrateKbps))
			if v.RateControl == RateCBR {
				*args = append(*args, "-minrate", kbps(v.BitrateKbps), "-maxrate", kbps(v.BitrateKbps), "-bufsize", kbps(bufsize(v)))
			} else {
				*args = append(*args, "-maxrate", kbps(maxrate(v)), "-bufsize", kbps(bufsize(v)))
			}
		}
		if v.Preset != "" {
			*args = append(*args, "-preset", v.Preset)
		}
	}

	if v.Tune != "" && !isHardware(v.Codec) {
		*args = append(*args, "-tune", v.Tune)
	}
	if v.Profile != "" && (family == "h264" || family == "hevc") {
		*args = append(*args, "-profile:v", v.Profile)
	}
	if v.Level != "" && (family == "h264" || family == "hevc") {
		*args = append(*args, "-level", v.Level)
	}
	if v.PixFmt != "" {
		*args = append(*args, "-pix_fmt", v.PixFmt)
	}
	if v.FPS > 0 {
		*args = append(*args, "-r", trimFloat(v.FPS))
	}
	if v.GOP > 0 {
		*args = append(*args, "-g", strconv.Itoa(v.GOP))
	}
	if v.BFrames >= 0 {
		*args = append(*args, "-bf", strconv.Itoa(v.BFrames))
	}
	if v.Threads > 0 {
		*args = append(*args, "-threads", strconv.Itoa(v.Threads))
	}

	if filters := buildFilters(spec); filters != "" {
		*args = append(*args, "-vf", filters)
	}
	return nil
}

// buildFilters joins the scale, deinterlace and user filter chains.
func buildFilters(spec *Spec) string {
	var parts []string
	if f := scaleFilter(spec); f != "" {
		parts = append(parts, f)
	}
	if extra := strings.TrimSpace(spec.Video.Filters); extra != "" {
		parts = append(parts, extra)
	}
	return strings.Join(parts, ",")
}

// scaleFilter returns the scale expression, or "" when the source already fits.
func scaleFilter(spec *Spec) string {
	v := spec.Video
	if v.Width == 0 && v.Height == 0 {
		return ""
	}
	scaler := ""
	if v.Scaler != "" && v.Scaler != "bicubic" {
		scaler = ":flags=" + v.Scaler
	}

	src := (*VideoStream)(nil)
	if spec.Source != nil {
		src = spec.Source.Video
	}

	switch {
	case v.Width > 0 && v.Height > 0:
		if v.NoUpscale && src != nil && src.Width <= v.Width && src.Height <= v.Height {
			return ""
		}
		switch v.Fit {
		case FitStretch:
			return fmt.Sprintf("scale=%d:%d%s,setsar=1", v.Width, v.Height, scaler)
		case FitFit:
			return fmt.Sprintf("scale=%d:%d:force_original_aspect_ratio=decrease%s,setsar=1", v.Width, v.Height, scaler)
		default:
			return fmt.Sprintf("scale=%d:%d:force_original_aspect_ratio=decrease%s,pad=%d:%d:(ow-iw)/2:(oh-ih)/2:color=black,setsar=1",
				v.Width, v.Height, scaler, v.Width, v.Height)
		}
	case v.Height > 0:
		if v.NoUpscale && src != nil && src.Height <= v.Height {
			return ""
		}
		return fmt.Sprintf("scale=-2:%d%s", v.Height, scaler)
	default:
		if v.NoUpscale && src != nil && src.Width <= v.Width {
			return ""
		}
		return fmt.Sprintf("scale=%d:-2%s", v.Width, scaler)
	}
}

func appendAudioArgs(args *[]string, spec *Spec, hasAudio bool) error {
	a := spec.Audio
	if !hasAudio || a.Mode == "none" {
		*args = append(*args, "-an")
		return nil
	}
	switch a.Mode {
	case "copy", "":
		*args = append(*args, "-c:a", "copy")
		return nil
	case "encode":
		if a.Codec == "" {
			return newError(CodeInvalidParam, "audio encoder is empty").withHint("choose an audio encoder")
		}
		*args = append(*args, "-c:a", a.Codec)
		if a.BitrateKbps > 0 {
			*args = append(*args, "-b:a", kbps(a.BitrateKbps))
		}
		if a.SampleRate > 0 {
			*args = append(*args, "-ar", strconv.Itoa(a.SampleRate))
		}
		if a.Channels > 0 {
			*args = append(*args, "-ac", strconv.Itoa(a.Channels))
		}
		if a.Loudnorm {
			*args = append(*args, "-af", "loudnorm=I=-16:TP=-1.5:LRA=11")
		}
		return nil
	}
	return newError(CodeInvalidParam, "unknown audio mode "+a.Mode)
}

func kbps(v int) string { return strconv.Itoa(v) + "k" }

func maxrate(v VideoSpec) int {
	if v.MaxrateKbps > 0 {
		return v.MaxrateKbps
	}
	return v.BitrateKbps * 115 / 100
}

func bufsize(v VideoSpec) int {
	if v.BufsizeKbps > 0 {
		return v.BufsizeKbps
	}
	return v.BitrateKbps * 2
}

func trimFloat(f float64) string {
	return strconv.FormatFloat(f, 'f', -1, 64)
}
