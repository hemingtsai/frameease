package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"

	"github.com/hemingtsai/frameease/internal/ui"
)

func main() {
	a := app.NewWithID("dev.hemingtsai.frameease")
	a.Settings().SetTheme(ui.NewTheme())

	w := a.NewWindow("帧简 FrameEase")
	w.SetContent(ui.MainView())
	w.Resize(fyne.NewSize(760, 600))
	w.ShowAndRun()
}
