package ffx

import (
	"strconv"
	"strings"
	"time"
)

// Progress is one update of an encode in flight. Percent is -1 while the
// duration of the input is unknown, which the interface shows as an
// indeterminate bar.
type Progress struct {
	Percent   float64
	OutTime   time.Duration
	Duration  time.Duration
	FPS       float64
	Speed     float64
	SizeBytes int64
	Bitrate   string
	ETA       time.Duration
	Frame     int64
	Done      bool
}

// progressParser turns the key=value lines of "ffmpeg -progress pipe:1" into
// Progress values. FFmpeg prints a block of lines and ends it with
// "progress=continue" or "progress=end".
type progressParser struct {
	duration     time.Duration
	start        time.Time
	cur          Progress
	lastActivity time.Time
}

func newProgressParser(duration time.Duration, start time.Time) *progressParser {
	return &progressParser{
		duration:     duration,
		start:        start,
		lastActivity: start,
		cur:          Progress{Percent: -1, Duration: duration},
	}
}

// feed consumes one line and returns a Progress when a block is complete.
func (p *progressParser) feed(line string, now time.Time) (Progress, bool) {
	key, value, ok := strings.Cut(strings.TrimSpace(line), "=")
	if !ok {
		return Progress{}, false
	}
	p.lastActivity = now

	switch key {
	case "frame":
		p.cur.Frame = atoi64(value)
	case "fps":
		p.cur.FPS = atof(value)
	case "out_time_us":
		p.cur.OutTime = time.Duration(atoi64(value)) * time.Microsecond
	case "out_time_ms":
		// Older builds call microseconds "ms"; only use it when out_time_us is
		// absent.
		if p.cur.OutTime == 0 {
			p.cur.OutTime = time.Duration(atoi64(value)) * time.Microsecond
		}
	case "out_time":
		if p.cur.OutTime == 0 {
			p.cur.OutTime = parseClock(value)
		}
	case "total_size":
		p.cur.SizeBytes = atoi64(value)
	case "bitrate":
		p.cur.Bitrate = strings.TrimSpace(value)
	case "speed":
		p.cur.Speed = atof(strings.TrimSuffix(strings.TrimSpace(value), "x"))
	case "progress":
		done := strings.TrimSpace(value) == "end"
		p.cur.Done = done
		p.cur.Percent = p.percent()
		p.cur.ETA = p.eta()
		out := p.cur
		if !done {
			p.cur.OutTime = 0 // the next block starts from scratch
		}
		return out, true
	}
	return Progress{}, false
}

func (p *progressParser) percent() float64 {
	if p.duration <= 0 {
		return -1
	}
	if p.cur.OutTime <= 0 {
		return 0
	}
	pct := float64(p.cur.OutTime) / float64(p.duration) * 100
	if pct > 99.9 {
		pct = 99.9 // the last fraction is the muxing step
	}
	return pct
}

func (p *progressParser) eta() time.Duration {
	if p.duration <= 0 || p.cur.OutTime <= 0 || p.cur.Speed <= 0 {
		return 0
	}
	remaining := p.duration - p.cur.OutTime
	if remaining <= 0 {
		return 0
	}
	return time.Duration(float64(remaining) / p.cur.Speed)
}

// idle returns how long it has been since the last progress or log line.
func (p *progressParser) idle(now time.Time) time.Duration { return now.Sub(p.lastActivity) }

func atoi64(s string) int64 {
	v, err := strconv.ParseInt(strings.TrimSpace(s), 10, 64)
	if err != nil {
		return 0
	}
	return v
}

func atof(s string) float64 {
	v, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	if err != nil {
		return 0
	}
	return v
}

// parseClock parses "00:01:23.456000".
func parseClock(s string) time.Duration {
	parts := strings.Split(strings.TrimSpace(s), ":")
	if len(parts) != 3 {
		return 0
	}
	h := atoi64(parts[0])
	m := atoi64(parts[1])
	sec := atof(parts[2])
	return time.Duration(h)*time.Hour + time.Duration(m)*time.Minute +
		time.Duration(sec*float64(time.Second))
}
