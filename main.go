package main

import (
	"fmt"
	"os"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"

	"github.com/hemingtsai/frameease/internal/ui"
	"github.com/hemingtsai/frameease/internal/version"
)

func main() {
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "--selftest":
			os.Exit(selfTest())
		case "--version":
			fmt.Println("FrameEase " + version.Version)
			return
		}
	}

	a := app.NewWithID("dev.hemingtsai.frameease")
	a.Settings().SetTheme(ui.NewTheme())
	// The packaged build carries its version in the executable metadata; a
	// `go run` build falls back to the one linked at compile time.
	ui.SetVersion(version.Version)
	if v := a.Metadata().Version; v != "" {
		ui.SetVersion(v)
	}

	w := a.NewWindow("帧简 FrameEase")
	c := ui.New(a, w)
	w.SetContent(c.Content())
	w.Resize(fyne.NewSize(780, 680))
	// Boot after the window exists, so a setup problem can be shown in a
	// dialog that belongs to a visible window.
	go func() {
		time.Sleep(250 * time.Millisecond)
		fyne.Do(func() {
			c.Boot()
			if len(os.Args) > 1 && !strings.HasPrefix(os.Args[1], "-") {
				c.LoadFile(os.Args[1])
			}
		})
	}()
	w.ShowAndRun()
}
