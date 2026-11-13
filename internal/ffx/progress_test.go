package ffx

import (
	"testing"
	"time"
)

func TestProgressParser(t *testing.T) {
	start := time.Now()
	p := newProgressParser(10*time.Second, start)

	lines := []string{
		"frame=90",
		"fps=30.00",
		"out_time_us=3000000",
		"total_size=1048576",
		"speed=2.0x",
		"progress=continue",
	}
	var got Progress
	var ok bool
	for _, line := range lines {
		got, ok = p.feed(line, start.Add(2*time.Second))
	}
	if !ok {
		t.Fatal("expected a progress update at the end of the block")
	}
	if got.Percent < 29.9 || got.Percent > 30.1 {
		t.Errorf("percent = %v, want ~30", got.Percent)
	}
	if got.FPS != 30 {
		t.Errorf("fps = %v, want 30", got.FPS)
	}
	if got.Speed != 2 {
		t.Errorf("speed = %v, want 2", got.Speed)
	}
	if got.SizeBytes != 1048576 {
		t.Errorf("size = %v, want 1048576", got.SizeBytes)
	}
	if got.ETA < 3*time.Second || got.ETA > 4*time.Second {
		t.Errorf("eta = %v, want ~3.5s", got.ETA)
	}
}

func TestProgressParserUnknownDuration(t *testing.T) {
	p := newProgressParser(0, time.Now())
	var got Progress
	var ok bool
	for _, line := range []string{"out_time_us=1000000", "progress=continue"} {
		got, ok = p.feed(line, time.Now())
	}
	if !ok {
		t.Fatal("expected an update")
	}
	if got.Percent != -1 {
		t.Errorf("percent = %v, want -1 for an unknown duration", got.Percent)
	}
}

func TestProgressParserEnd(t *testing.T) {
	p := newProgressParser(10*time.Second, time.Now())
	var got Progress
	for _, line := range []string{"out_time_us=10000000", "progress=end"} {
		got, _ = p.feed(line, time.Now())
	}
	if !got.Done {
		t.Error("expected Done on progress=end")
	}
	if got.Percent < 99 || got.Percent > 100 {
		t.Errorf("percent = %v, want 100", got.Percent)
	}
}

func TestProgressParserIgnoresNoise(t *testing.T) {
	p := newProgressParser(10*time.Second, time.Now())
	for _, line := range []string{"", "hello", "frame=abc", "=3"} {
		if _, ok := p.feed(line, time.Now()); ok {
			t.Fatalf("unexpected update for %q", line)
		}
	}
}

func TestProgressParserFallsBackToClock(t *testing.T) {
	p := newProgressParser(10*time.Second, time.Now())
	var got Progress
	for _, line := range []string{"out_time=00:00:05.000000", "progress=continue"} {
		got, _ = p.feed(line, time.Now())
	}
	if got.Percent < 49 || got.Percent > 51 {
		t.Errorf("percent = %v, want ~50 from out_time", got.Percent)
	}
}
