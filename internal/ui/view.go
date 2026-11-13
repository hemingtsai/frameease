package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

// MainView is the root content of the window. This first version proves that
// fonts, layout and theming work; the real controls replace it in the next
// steps.
func MainView() fyne.CanvasObject {
	title := widget.NewLabelWithStyle("帧简 FrameEase", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	subtitle := widget.NewLabel("把教学视频转成合适的大小与清晰度 · 全程本地处理，不上传")

	progress := widget.NewProgressBar()
	progress.SetValue(0.42)

	status := widget.NewLabel("编码中 · 42% · 18.4 fps · 2.1x · 剩余 00:01:23")

	start := widget.NewButton("开始转码", func() {})
	cancel := widget.NewButton("取消", func() {})
	buttons := container.NewHBox(layout.NewSpacer(), cancel, start)

	return container.NewPadded(container.NewVBox(
		title,
		subtitle,
		widget.NewSeparator(),
		widget.NewForm(
			widget.NewFormItem("输入视频", widget.NewEntry()),
			widget.NewFormItem("目标预设", widget.NewSelect([]string{"720p", "1080p"}, nil)),
			widget.NewFormItem("目标分辨率", widget.NewEntry()),
			widget.NewFormItem("目标码率", widget.NewEntry()),
			widget.NewFormItem("目标帧率", widget.NewEntry()),
		),
		layout.NewSpacer(),
		progress,
		status,
		buttons,
	))
}
