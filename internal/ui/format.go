package ui

import (
	"fmt"
	"strings"

	"github.com/hemingtsai/frameease/internal/ffx"
)

// formatProgress writes the live line under the progress bar:
// "42.3% · 18 fps · 2.1x · 剩余 00:01:23 · 128 MiB".
func formatProgress(p ffx.Progress) string {
	var parts []string
	if p.Percent >= 0 {
		parts = append(parts, fmt.Sprintf("%.1f%%", p.Percent))
	}
	if p.FPS > 0 {
		parts = append(parts, fmt.Sprintf("%.0f fps", p.FPS))
	}
	if p.Speed > 0 {
		parts = append(parts, fmt.Sprintf("%.2fx", p.Speed))
	}
	if p.ETA > 0 {
		parts = append(parts, "剩余 "+ffx.DurationLabel(p.ETA))
	}
	if p.SizeBytes > 0 {
		parts = append(parts, ffx.SizeLabel(p.SizeBytes))
	}
	if len(parts) == 0 {
		return "正在编码…"
	}
	return strings.Join(parts, " · ")
}

// OpenAdvanced expands the first section of the advanced settings, for
// screenshots and for people who always open it.
func (c *Controller) OpenAdvanced(open bool) {
	if c.advanced == nil || len(c.advanced.Items) == 0 {
		return
	}
	if open {
		c.advanced.Open(0)
	}
}
