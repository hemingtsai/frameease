package ffx

import (
	"context"
	"encoding/json"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

// probeStream mirrors one entry of "ffprobe -show_streams".
type probeStream struct {
	Index        int    `json:"index"`
	CodecName    string `json:"codec_name"`
	CodecType    string `json:"codec_type"`
	Width        int    `json:"width"`
	Height       int    `json:"height"`
	PixFmt       string `json:"pix_fmt"`
	BitRate      string `json:"bit_rate"`
	RFrameRate   string `json:"r_frame_rate"`
	AvgFrameRate string `json:"avg_frame_rate"`
	NbFrames     string `json:"nb_frames"`
	Channels     int    `json:"channels"`
	SampleRate   string `json:"sample_rate"`
	SideDataList []struct {
		Rotation int `json:"rotation"`
	} `json:"side_data_list"`
	Tags map[string]string `json:"tags"`
}

// probeOutput mirrors the JSON ffprobe prints.
type probeOutput struct {
	Streams []probeStream `json:"streams"`
	Format  struct {
		FormatName string `json:"format_name"`
		FormatLong string `json:"format_long_name"`
		Duration   string `json:"duration"`
		Size       string `json:"size"`
		BitRate    string `json:"bit_rate"`
	} `json:"format"`
}

// Probe reads the streams and format of path with ffprobe.
func Probe(ctx context.Context, ffprobe string, path string) (*MediaInfo, error) {
	args := []string{
		"-v", "error",
		"-print_format", "json",
		"-show_format",
		"-show_streams",
		path,
	}
	cmd := exec.CommandContext(ctx, ffprobe, args...)
	cmd.WaitDelay = procWaitDelay

	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		if ctx.Err() != nil {
			return nil, newError(CodeCanceled, "probe canceled")
		}
		detail := firstLines(stderr.String(), 3)
		if detail == "" {
			detail = err.Error()
		}
		return nil, newError(CodeProbeFailed, "ffprobe could not read the file").
			withDetail("%s", detail).
			withHint("the file may be damaged, incomplete or not a media file")
	}

	var parsed probeOutput
	if err := json.Unmarshal(out, &parsed); err != nil {
		return nil, newError(CodeProbeFailed, "ffprobe returned unexpected output").
			withDetail("%v", err)
	}

	info := &MediaInfo{
		Path:       path,
		FormatName: parsed.Format.FormatName,
		FormatLong: parsed.Format.FormatLong,
		Duration:   seconds(parsed.Format.Duration),
		SizeBytes:  parseInt(parsed.Format.Size),
		BitRate:    parseInt(parsed.Format.BitRate),
	}

	for _, s := range parsed.Streams {
		switch s.CodecType {
		case "video":
			if info.Video != nil {
				continue // the first video stream is the one we transcode
			}
			info.Video = &VideoStream{
				Index:      s.Index,
				Codec:      s.CodecName,
				Width:      s.Width,
				Height:     s.Height,
				FPS:        frameRate(s.AvgFrameRate, s.RFrameRate),
				PixFmt:     s.PixFmt,
				BitRate:    parseInt(s.BitRate),
				Rotation:   streamRotation(s),
				FrameCount: parseInt(s.NbFrames),
			}
		case "audio":
			info.Audio = append(info.Audio, AudioStream{
				Index:      s.Index,
				Codec:      s.CodecName,
				Channels:   s.Channels,
				SampleRate: int(parseInt(s.SampleRate)),
				BitRate:    parseInt(s.BitRate),
			})
		}
	}

	return info, nil
}

// streamRotation prefers the modern side_data_list entry and falls back to the
// legacy tags.rotate field.
func streamRotation(s probeStream) int {
	for _, sd := range s.SideDataList {
		if sd.Rotation != 0 {
			return sd.Rotation
		}
	}
	if v, ok := s.Tags["rotate"]; ok {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return 0
}

// frameRate parses ffprobe's "30000/1001" rationals.
func frameRate(avg, r string) float64 {
	if f := parseRational(avg); f > 0 {
		return f
	}
	return parseRational(r)
}

func parseRational(s string) float64 {
	num, den, ok := strings.Cut(s, "/")
	if !ok {
		return 0
	}
	n, err1 := strconv.ParseFloat(num, 64)
	d, err2 := strconv.ParseFloat(den, 64)
	if err1 != nil || err2 != nil || d == 0 {
		return 0
	}
	return n / d
}

func seconds(s string) time.Duration {
	f, err := strconv.ParseFloat(s, 64)
	if err != nil || f <= 0 {
		return 0
	}
	return time.Duration(f * float64(time.Second))
}

func parseInt(s string) int64 {
	v, err := strconv.ParseInt(strings.TrimSpace(s), 10, 64)
	if err != nil {
		return 0
	}
	return v
}

func firstLines(s string, n int) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	lines := strings.Split(s, "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return strings.TrimSpace(strings.Join(lines, " | "))
}
