// Package preset defines the ready-made encoding targets the interface offers
// and the defaults behind them.
package preset

import "github.com/hemingtsai/frameease/internal/ffx"

// Preset is one entry of the preset picker.
type Preset struct {
	ID               string
	Name             string
	Description      string
	Width            int
	Height           int
	BitrateKbps      int
	MaxrateKbps      int
	FPS              float64
	VideoCodec       string
	EncoderPreset    string
	Profile          string
	AudioCodec       string
	AudioBitrateKbps int
}

// All returns the presets in the order they are shown.
func All() []Preset {
	return []Preset{
		{
			ID:               "720p",
			Name:             "720p 高清",
			Description:      "1280×720 · 2800 kbps · 30 fps",
			Width:            1280,
			Height:           720,
			BitrateKbps:      2800,
			MaxrateKbps:      3200,
			FPS:              30,
			VideoCodec:       "libx264",
			EncoderPreset:    "medium",
			Profile:          "high",
			AudioCodec:       "aac",
			AudioBitrateKbps: 128,
		},
		{
			ID:               "1080p",
			Name:             "1080p 全高清",
			Description:      "1920×1080 · 5500 kbps · 30 fps",
			Width:            1920,
			Height:           1080,
			BitrateKbps:      5500,
			MaxrateKbps:      6200,
			FPS:              30,
			VideoCodec:       "libx264",
			EncoderPreset:    "medium",
			Profile:          "high",
			AudioCodec:       "aac",
			AudioBitrateKbps: 192,
		},
	}
}

// ByID looks a preset up by its identifier.
func ByID(id string) (Preset, bool) {
	for _, p := range All() {
		if p.ID == id {
			return p, true
		}
	}
	return Preset{}, false
}

// Apply writes the preset's video and audio settings into spec. It does not
// touch the paths, the container options or the advanced-only fields.
func (p Preset) Apply(spec *ffx.Spec) {
	spec.Video.Width = p.Width
	spec.Video.Height = p.Height
	spec.Video.Codec = p.VideoCodec
	spec.Video.RateControl = ffx.RateABR
	spec.Video.BitrateKbps = p.BitrateKbps
	spec.Video.MaxrateKbps = p.MaxrateKbps
	spec.Video.BufsizeKbps = p.BitrateKbps * 2
	spec.Video.FPS = p.FPS
	spec.Video.Preset = p.EncoderPreset
	spec.Video.Profile = p.Profile
	spec.Video.PixFmt = "yuv420p"
	spec.Video.Scaler = "bicubic"
	spec.Video.Fit = ffx.FitPad
	spec.Video.BFrames = -1

	spec.Audio.Mode = "encode"
	spec.Audio.Codec = p.AudioCodec
	spec.Audio.BitrateKbps = p.AudioBitrateKbps
	spec.Audio.SampleRate = 48000
	spec.Audio.Channels = 2

	spec.FastStart = true
}

// DefaultSpec returns a spec with sensible defaults for a 1080p source, ready
// for a preset to be applied.
func DefaultSpec(input, output string) ffx.Spec {
	return ffx.Spec{
		Input:  input,
		Output: output,
		Video: ffx.VideoSpec{
			Codec:       "libx264",
			RateControl: ffx.RateABR,
			BitrateKbps: 5500,
			MaxrateKbps: 6200,
			BufsizeKbps: 11000,
			FPS:         30,
			Preset:      "medium",
			Profile:     "high",
			PixFmt:      "yuv420p",
			Scaler:      "bicubic",
			Fit:         ffx.FitPad,
			BFrames:     -1,
		},
		Audio: ffx.AudioSpec{
			Mode:        "encode",
			Codec:       "aac",
			BitrateKbps: 192,
			SampleRate:  48000,
			Channels:    2,
		},
		FastStart: true,
	}
}
