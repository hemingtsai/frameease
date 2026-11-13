package ui

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"fyne.io/fyne/v2/test"

	"github.com/hemingtsai/frameease/internal/config"
)

// TestControllerEncodes drives the real window: fill the fields, press start,
// wait for the worker, and check the file on disk.
func TestControllerEncodes(t *testing.T) {
	ffmpeg, err := exec.LookPath("ffmpeg")
	if err != nil {
		t.Skip("ffmpeg is not installed")
	}

	dir := t.TempDir()
	src := filepath.Join(dir, "lesson.mp4")
	gen := exec.Command(ffmpeg, "-hide_banner", "-loglevel", "error", "-y",
		"-f", "lavfi", "-i", "testsrc2=size=1280x720:rate=30",
		"-f", "lavfi", "-i", "sine=frequency=440",
		"-t", "2", "-c:v", "libx264", "-preset", "ultrafast", "-pix_fmt", "yuv420p",
		"-c:a", "aac", "-shortest", src)
	if out, err := gen.CombinedOutput(); err != nil {
		t.Fatalf("could not create the clip: %v\n%s", err, out)
	}

	a := test.NewApp()
	defer a.Quit()

	w := test.NewWindow(nil)
	defer w.Close()

	c := New(a, w)
	c.store = &config.Store{Path: filepath.Join(dir, "settings.json")}
	w.SetContent(c.Content())
	c.Boot()

	out := filepath.Join(dir, "lesson_720p.mp4")
	c.outputTouched = true
	c.inputEntry.SetText(src)
	c.outputEntry.SetText(out)
	c.presetRadio.SetSelected("720p")

	c.onStart()

	done := c.Done()
	if done == nil {
		t.Fatal("the encode did not start; a validation error was probably shown")
	}
	select {
	case <-done:
	case <-time.After(2 * time.Minute):
		t.Fatal("the encode did not finish")
	}

	st, err := os.Stat(out)
	if err != nil {
		t.Fatalf("no output file: %v", err)
	}
	if st.Size() == 0 {
		t.Fatal("the output file is empty")
	}
	if c.statusLabel.Text != text.Done {
		t.Errorf("status = %q, want %q", c.statusLabel.Text, text.Done)
	}
	if v := c.progress.Value; v < 0.99 {
		t.Errorf("progress = %v, want it full", v)
	}
}
