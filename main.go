package main

import (
	"fmt"
	"os"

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
	ui.SetVersion(version.Version)

	w := a.NewWindow("帧简 FrameEase")
	c := ui.New(a, w)
	w.SetContent(c.Content())
	w.Resize(fyne.NewSize(780, 680))
	c.Boot()
	w.ShowAndRun()
}
