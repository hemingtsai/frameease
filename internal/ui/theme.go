package ui

import (
	_ "embed"
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

// The fonts are Noto Sans SC (subset, Simplified Chinese) under the SIL Open
// Font License 1.1. Bundling them is what makes the interface render Chinese on
// every platform: Fyne's default font has no CJK glyphs and does not fall back
// to the system's fonts.
//
//go:embed fonts/NotoSansSC-Regular.otf
var fontRegular []byte

//go:embed fonts/NotoSansSC-Bold.otf
var fontBold []byte

var (
	resourceRegular = fyne.NewStaticResource("NotoSansSC-Regular.otf", fontRegular)
	resourceBold    = fyne.NewStaticResource("NotoSansSC-Bold.otf", fontBold)
)

// Theme is the default Fyne theme with Noto Sans SC in place of its fonts.
type Theme struct{}

// NewTheme returns the application theme.
func NewTheme() fyne.Theme { return Theme{} }

// Color delegates to the default theme, so that light and dark mode both work.
func (Theme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	return theme.DefaultTheme().Color(name, variant)
}

// Icon delegates to the default theme.
func (Theme) Icon(name fyne.ThemeIconName) fyne.Resource {
	return theme.DefaultTheme().Icon(name)
}

// Size delegates to the default theme.
func (Theme) Size(name fyne.ThemeSizeName) float32 {
	return theme.DefaultTheme().Size(name)
}

// Font returns Noto Sans SC for text, and the default monospace font for code
// and log output.
func (Theme) Font(style fyne.TextStyle) fyne.Resource {
	switch {
	case style.Monospace:
		return theme.DefaultTheme().Font(style)
	case style.Bold:
		return resourceBold
	default:
		return resourceRegular
	}
}
