// Command shot renders the window content offscreen to a PNG file. It exists so
// that the interface can be reviewed without opening a window, on machines
// without a display and in CI.
package main

import (
	"flag"
	"image/png"
	"log"
	"os"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"github.com/hemingtsai/frameease/internal/ui"
)

func main() {
	out := flag.String("o", "shot.png", "output PNG file")
	width := flag.Float64("w", 780, "window width")
	height := flag.Float64("h", 640, "window height")
	advanced := flag.Bool("advanced", false, "open the advanced accordion")
	input := flag.String("input", "", "video file to show in the window")
	flag.Parse()

	a := test.NewApp()
	a.Settings().SetTheme(ui.NewTheme())

	w := test.NewWindow(nil)
	c := ui.New(a, w)
	if *advanced {
		c.OpenAdvanced(true)
	}
	if *input != "" {
		c.Boot()
		c.LoadFile(*input)
		time.Sleep(700 * time.Millisecond)
	}
	w.SetContent(c.Content())
	w.Resize(fyne.NewSize(float32(*width), float32(*height)))

	f, err := os.Create(*out)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()

	if err := png.Encode(f, w.Canvas().Capture()); err != nil {
		log.Fatal(err)
	}
}
