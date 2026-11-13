package ffx

import (
	"os"
	"path/filepath"
	"strings"
)

// FieldError is one validation problem attached to one form field, so the
// interface can show it next to the control that caused it.
type FieldError struct {
	Field   string
	Code    string
	Message string
}

func (e FieldError) Error() string { return e.Field + ": " + e.Message }

// ValidationErrors is the list of problems found in a Spec.
type ValidationErrors []FieldError

func (v ValidationErrors) Error() string {
	parts := make([]string, len(v))
	for i, e := range v {
		parts[i] = e.Error()
	}
	return strings.Join(parts, "; ")
}

// Empty reports whether there were no problems.
func (v ValidationErrors) Empty() bool { return len(v) == 0 }

// Validate checks a Spec before anything is started. It is the last line of
// defence: the interface also validates as the user types, but the engine never
// trusts its caller.
func Validate(spec *Spec, caps *Capabilities) ValidationErrors {
	var errs ValidationErrors
	add := func(field, code, message string) {
		errs = append(errs, FieldError{Field: field, Code: code, Message: message})
	}

	if spec == nil {
		add("", CodeInvalidParam, "no job")
		return errs
	}

	// Input.
	if strings.TrimSpace(spec.Input) == "" {
		add("input", CodeInvalidInput, "choose an input video")
	} else if st, err := os.Stat(spec.Input); err != nil {
		add("input", CodeInvalidInput, "the input file cannot be read")
	} else if st.IsDir() {
		add("input", CodeInvalidInput, "the input is a folder, not a video")
	}

	// Output.
	out := strings.TrimSpace(spec.Output)
	if out == "" {
		add("output", CodeInvalidOutput, "choose an output file")
	} else {
		if spec.Container() == "" {
			add("output", CodeInvalidOutput, "unsupported output format; use .mp4, .mkv, .mov or .webm")
		}
		dir := filepath.Dir(out)
		if st, err := os.Stat(dir); err != nil || !st.IsDir() {
			add("output", CodeInvalidOutput, "the output folder does not exist")
		}
		if sameFile(spec.Input, out) {
			add("output", CodeInvalidOutput, "the output would overwrite the input")
		}
	}

	// Video.
	v := spec.Video
	if v.Codec == "" {
		add("codec", CodeInvalidParam, "choose a video encoder")
	} else if caps != nil && !caps.Supports(v.Codec) {
		add("codec", CodeUnsupportedCodec, "this build of FFmpeg has no "+v.Codec)
	}

	for _, wh := range []struct {
		field string
		value int
	}{
		{"width", v.Width},
		{"height", v.Height},
	} {
		if wh.value < 0 {
			add(wh.field, CodeInvalidParam, "resolution cannot be negative")
		} else if wh.value > 0 && (wh.value < 16 || wh.value > 7680) {
			add(wh.field, CodeInvalidParam, "resolution must be between 16 and 7680")
		} else if wh.value%2 != 0 {
			add(wh.field, CodeInvalidParam, "resolution must be an even number")
		}
	}
	if (v.Width == 0) != (v.Height == 0) {
		add("height", CodeInvalidParam, "set both width and height, or neither")
	}

	if v.FPS < 0 || v.FPS > 240 {
		add("fps", CodeInvalidParam, "frame rate must be between 1 and 240")
	} else if v.FPS > 0 && v.FPS < 1 {
		add("fps", CodeInvalidParam, "frame rate must be at least 1")
	}

	switch v.RateControl {
	case RateCRF:
		max := 51
		if f := codecFamily(v.Codec); f == "vp9" || f == "av1" {
			max = 63
		}
		if v.CRF < 0 || v.CRF > max {
			add("crf", CodeInvalidParam, "quality value is out of range")
		}
	case RateABR, RateCBR:
		if v.BitrateKbps < 50 || v.BitrateKbps > 200000 {
			add("bitrate", CodeInvalidParam, "bitrate must be between 50 and 200000 kbps")
		}
		if v.RateControl == RateCBR && v.BitrateKbps > 0 && v.BufsizeKbps == 0 {
			// CBR uses the same buffer as the target; nothing to check.
		}
	default:
		add("ratecontrol", CodeInvalidParam, "unknown rate control mode")
	}

	if v.MaxrateKbps > 0 && v.MaxrateKbps < v.BitrateKbps {
		add("maxrate", CodeInvalidParam, "maximum bitrate cannot be lower than the target bitrate")
	}

	// Audio.
	a := spec.Audio
	switch a.Mode {
	case "", "copy", "none":
	case "encode":
		if a.Codec == "" {
			add("audioCodec", CodeInvalidParam, "choose an audio encoder")
		}
		if a.BitrateKbps != 0 && (a.BitrateKbps < 32 || a.BitrateKbps > 512) {
			add("audioBitrate", CodeInvalidParam, "audio bitrate must be between 32 and 512 kbps")
		}
		if a.SampleRate != 0 && (a.SampleRate < 8000 || a.SampleRate > 192000) {
			add("sampleRate", CodeInvalidParam, "sample rate must be between 8000 and 192000 Hz")
		}
		if a.Channels < 0 || a.Channels > 8 {
			add("channels", CodeInvalidParam, "channel count must be between 1 and 8")
		}
	default:
		add("audioMode", CodeInvalidParam, "unknown audio mode")
	}

	// Container and codec compatibility.
	if c := spec.Container(); c == "webm" {
		if f := codecFamily(v.Codec); f != "vp9" && f != "av1" {
			add("codec", CodeInvalidOutput, "WebM needs a VP9 or AV1 video encoder")
		}
		if a.Mode == "encode" && a.Codec != "" && a.Codec != "libopus" && a.Codec != "libvorbis" {
			add("audioCodec", CodeInvalidOutput, "WebM needs Opus or Vorbis audio")
		}
		if a.Mode == "copy" {
			add("audioMode", CodeInvalidOutput, "WebM cannot copy most audio streams; encode the audio instead")
		}
	}

	return errs
}

// sameFile reports whether two paths point at the same existing file.
func sameFile(a, b string) bool {
	if a == "" || b == "" {
		return false
	}
	absA, errA := filepath.Abs(a)
	absB, errB := filepath.Abs(b)
	if errA == nil && errB == nil && filepath.Clean(absA) == filepath.Clean(absB) {
		return true
	}
	stA, errA := os.Stat(a)
	if errA != nil {
		return false
	}
	stB, errB := os.Stat(b)
	if errB != nil {
		return false
	}
	return os.SameFile(stA, stB)
}

// CheckOutputUsable reports why an output path cannot be written right now, or
// nil when it can. It catches a read-only folder, a missing folder and a file
// that another program holds open.
func CheckOutputUsable(path string) error {
	dir := filepath.Dir(path)
	if st, err := os.Stat(dir); err != nil || !st.IsDir() {
		return newError(CodeInvalidOutput, "the output folder does not exist").withDetail("%s", dir)
	}

	probe, err := os.CreateTemp(dir, ".frameease-write-test-*")
	if err != nil {
		return newError(CodePermission, "the output folder is not writable").
			withDetail("%s: %v", dir, err).
			withHint("choose another folder, or check its permissions")
	}
	name := probe.Name()
	probe.Close()
	_ = os.Remove(name)

	if st, err := os.Stat(path); err == nil && !st.IsDir() {
		f, err := os.OpenFile(path, os.O_WRONLY, 0)
		if err != nil {
			return newError(CodeOutputInUse, "the output file is open in another program").
				withDetail("%s: %v", path, err).
				withHint("close the player or editor that has the file open")
		}
		f.Close()
	}
	return nil
}
