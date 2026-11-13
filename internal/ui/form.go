package ui

import (
	"path/filepath"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/hemingtsai/frameease/internal/ffx"
	"github.com/hemingtsai/frameease/internal/preset"
)

// build constructs every control and wires the callbacks.
func (c *Controller) build() {
	c.inputEntry = widget.NewEntry()
	c.inputEntry.SetPlaceHolder(text.InputHint)
	c.inputEntry.OnChanged = func(s string) {
		if c.updating {
			return
		}
		c.startProbe(strings.TrimSpace(s))
	}

	c.outputEntry = widget.NewEntry()
	c.outputEntry.SetPlaceHolder("输出文件路径")
	c.outputEntry.OnChanged = func(string) {
		if !c.updating {
			c.outputTouched = true
		}
	}

	c.sourceLabel = widget.NewLabelWithStyle(text.SourceNone, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	c.sourceDetail = widget.NewLabel("")
	c.sourceDetail.TextStyle = fyne.TextStyle{Italic: true}

	c.presetRadio = widget.NewRadioGroup([]string{"720p", "1080p"}, nil)
	c.presetRadio.Horizontal = true

	c.presetNote = widget.NewLabel("")

	c.widthEntry = numericEntry("1280")
	c.heightEntry = numericEntry("720")
	c.bitrateEntry = numericEntry("2800")
	c.fpsEntry = numericEntry("30")

	c.noUpscale = widget.NewCheck(text.NoUpscale, nil)
	c.overwrite = widget.NewCheck(text.Overwrite, nil)
	c.logFile = widget.NewCheck(text.LogFile, nil)
	c.noUpscale.SetChecked(c.settings.NoUpscale)
	c.overwrite.SetChecked(c.settings.Overwrite)
	c.logFile.SetChecked(true)
	c.noUpscale.OnChanged = func(bool) {
		c.settings.NoUpscale = c.noUpscale.Checked
		_ = c.store.Save(c.settings)
	}
	c.overwrite.OnChanged = func(bool) {
		c.settings.Overwrite = c.overwrite.Checked
		_ = c.store.Save(c.settings)
	}

	c.buildAdvanced()

	c.progress = widget.NewProgressBar()
	c.progress.Min = 0
	c.progress.Max = 1
	c.progressText = widget.NewLabel("")
	c.statusLabel = widget.NewLabel(text.Ready)

	c.startBtn = widget.NewButtonWithIcon(text.Start, theme.MediaPlayIcon(), c.onStart)
	c.startBtn.Importance = widget.HighImportance
	c.cancelBtn = widget.NewButtonWithIcon(text.Cancel, theme.CancelIcon(), c.onCancel)
	c.cancelBtn.Disable()
	c.openBtn = widget.NewButtonWithIcon(text.OpenFolder, theme.FolderOpenIcon(), c.onOpenOutput)
	c.openBtn.Disable()

	if id := c.settings.Preset; id != "" {
		if p, ok := preset.ByID(id); ok {
			c.presetRadio.SetSelected(p.ID)
		}
	}
	if c.presetRadio.Selected == "" {
		c.presetRadio.SetSelected("1080p")
	}
	c.presetRadio.OnChanged = c.onPresetChanged
	c.applyPreset(c.presetRadio.Selected)
}

// buildAdvanced builds the accordion of expert settings.
func (c *Controller) buildAdvanced() {
	c.codecSelect = widget.NewSelect([]string{"libx264"}, nil)
	c.codecSelect.SetSelected("libx264")
	c.codecSelect.OnChanged = c.onCodecChanged

	c.rateSelect = widget.NewSelect([]string{"平均码率 ABR", "固定码率 CBR", "恒定质量 CRF"}, nil)
	c.rateSelect.SetSelected("平均码率 ABR")

	c.crfEntry = numericEntry("23")
	c.maxrateEntry = numericEntry("自动")
	c.bufsizeEntry = numericEntry("自动")
	c.speedSelect = widget.NewSelect(x264Speeds, nil)
	c.speedSelect.SetSelected("medium")
	c.tuneEntry = widget.NewEntry()
	c.tuneEntry.SetPlaceHolder("film / animation / grain（可留空）")
	c.profileSelect = widget.NewSelect([]string{"自动", "baseline", "main", "high", "high10", "high422", "high444"}, nil)
	c.profileSelect.SetSelected("high")
	c.levelEntry = widget.NewEntry()
	c.levelEntry.SetPlaceHolder("4.0 / 4.1（可留空）")
	c.pixSelect = widget.NewSelect([]string{"yuv420p", "yuv422p", "yuv444p", "yuv420p10le"}, nil)
	c.pixSelect.SetSelected("yuv420p")
	c.gopEntry = numericEntry("自动")
	c.bfEntry = numericEntry("自动")
	c.threadsEntry = numericEntry("自动")
	c.scalerSelect = widget.NewSelect([]string{"bicubic", "lanczos", "bilinear", "neighbor", "area"}, nil)
	c.scalerSelect.SetSelected("bicubic")
	c.fitSelect = widget.NewSelect([]string{"加黑边（保持比例）", "缩放适应", "拉伸铺满"}, nil)
	c.fitSelect.SetSelected("加黑边（保持比例）")
	c.hwSelect = widget.NewSelect([]string{"不使用", "自动"}, nil)
	c.hwSelect.SetSelected("不使用")
	c.filtersEntry = widget.NewEntry()
	c.filtersEntry.SetPlaceHolder("例如 hqdn3d=2:1:2:3（可留空）")

	videoForm := widget.NewForm(
		widget.NewFormItem(text.Codec, c.codecSelect),
		widget.NewFormItem(text.RateControl, c.rateSelect),
		widget.NewFormItem(text.Quality, c.crfEntry),
		widget.NewFormItem(text.MaxRate, c.maxrateEntry),
		widget.NewFormItem(text.BufferSize, c.bufsizeEntry),
		widget.NewFormItem(text.EncoderSpeed, c.speedSelect),
		widget.NewFormItem(text.Tune, c.tuneEntry),
		widget.NewFormItem(text.Profile, c.profileSelect),
		widget.NewFormItem(text.Level, c.levelEntry),
		widget.NewFormItem(text.PixelFormat, c.pixSelect),
		widget.NewFormItem(text.GOP, c.gopEntry),
		widget.NewFormItem(text.BFrames, c.bfEntry),
	)

	pictureForm := widget.NewForm(
		widget.NewFormItem(text.Fit, c.fitSelect),
		widget.NewFormItem(text.Scaler, c.scalerSelect),
		widget.NewFormItem(text.ExtraFilters, c.filtersEntry),
		widget.NewFormItem(text.HwAccel, c.hwSelect),
	)

	c.audioMode = widget.NewRadioGroup([]string{"重新编码", "直接复制", "去掉音频"}, nil)
	c.audioMode.Horizontal = true
	c.audioMode.SetSelected("重新编码")

	c.audioCodec = widget.NewSelect([]string{"aac", "libmp3lame", "libopus", "flac", "ac3"}, nil)
	c.audioCodec.SetSelected("aac")
	c.audioBitrate = numericEntry("192")
	c.sampleRate = numericEntry("48000")
	c.channelsEntry = numericEntry("2")
	c.loudnorm = widget.NewCheck(text.Loudnorm, nil)

	c.audioMode.OnChanged = c.onAudioModeChanged
	c.onAudioModeChanged("重新编码")

	audioForm := widget.NewForm(
		widget.NewFormItem(text.AudioMode, c.audioMode),
		widget.NewFormItem(text.AudioCodec, c.audioCodec),
		widget.NewFormItem(text.AudioBitrate, c.audioBitrate),
		widget.NewFormItem(text.SampleRate, c.sampleRate),
		widget.NewFormItem(text.Channels, c.channelsEntry),
		widget.NewFormItem("", c.loudnorm),
	)

	c.faststart = widget.NewCheck(text.FastStart, nil)
	c.faststart.SetChecked(true)
	c.metadata = widget.NewCheck(text.Metadata, nil)
	c.metadata.SetChecked(true)

	c.extraArgs = widget.NewMultiLineEntry()
	c.extraArgs.SetPlaceHolder(text.ExtraArgs)
	c.extraArgs.SetMinRowsVisible(3)

	containerForm := widget.NewForm(
		widget.NewFormItem("", c.faststart),
		widget.NewFormItem("", c.metadata),
		widget.NewFormItem(text.ExtraArgs, c.extraArgs),
	)

	c.advanced = widget.NewAccordion(
		widget.NewAccordionItem(text.GroupVideo, videoForm),
		widget.NewAccordionItem(text.GroupAudio, audioForm),
		widget.NewAccordionItem(text.GroupPicture, pictureForm),
		widget.NewAccordionItem(text.GroupPerf, containerForm),
	)
}

func (c *Controller) onCodecChanged(label string) {
	if c.speedSelect == nil {
		return
	}
	codec := c.codecName(label)
	if codec == "" {
		return
	}
	if isHardwareCodec(codec) {
		c.speedSelect.Options = nvencSpeeds
		if !contains(nvencSpeeds, c.speedSelect.Selected) {
			c.speedSelect.SetSelected("p4")
		}
	} else {
		c.speedSelect.Options = x264Speeds
		if !contains(x264Speeds, c.speedSelect.Selected) {
			c.speedSelect.SetSelected("medium")
		}
	}
	c.speedSelect.Refresh()
	c.updateRateControls()
}

func (c *Controller) onPresetChanged(label string) {
	if c.updating {
		return
	}
	c.applyPreset(label)
}

func (c *Controller) applyPreset(id string) {
	p, ok := preset.ByID(id)
	if !ok {
		return
	}
	c.updating = true
	c.widthEntry.SetText(strconv.Itoa(p.Width))
	c.heightEntry.SetText(strconv.Itoa(p.Height))
	c.bitrateEntry.SetText(strconv.Itoa(p.BitrateKbps))
	c.fpsEntry.SetText(trimFloat(p.FPS))
	c.presetNote.SetText(p.Name + " · " + p.Description)
	if c.rateSelect != nil {
		c.rateSelect.SetSelected("平均码率 ABR")
	}
	if c.audioBitrate != nil {
		c.audioBitrate.SetText(strconv.Itoa(p.AudioBitrateKbps))
	}
	if !c.outputTouched {
		dir := c.settings.OutputDir
		if t := strings.TrimSpace(c.inputEntry.Text); t != "" {
			dir = filepathDir(t)
		}
		if dir == "" && c.inputEntry.Text != "" {
			dir = "."
		}
		if dir != "" {
			c.outputEntry.SetText(filepath.Join(dir, c.suggestedName()))
		}
	}
	c.updating = false
	c.settings.Preset = p.ID
	_ = c.store.Save(c.settings)
	c.updateRateControls()
}

func (c *Controller) onAudioModeChanged(mode string) {
	encode := mode == "重新编码"
	if encode {
		c.audioCodec.Enable()
		c.audioBitrate.Enable()
		c.sampleRate.Enable()
		c.channelsEntry.Enable()
		c.loudnorm.Enable()
	} else {
		c.audioCodec.Disable()
		c.audioBitrate.Disable()
		c.sampleRate.Disable()
		c.channelsEntry.Disable()
		c.loudnorm.Disable()
	}
}

// updateRateControls greys out the fields that the current mode ignores.
func (c *Controller) updateRateControls() {
	mode := c.rateSelect.Selected
	crf := mode == "恒定质量 CRF"
	if crf {
		c.crfEntry.Enable()
		c.bitrateEntry.Disable()
		c.maxrateEntry.Disable()
		c.bufsizeEntry.Disable()
	} else {
		c.crfEntry.Disable()
		c.bitrateEntry.Enable()
		c.maxrateEntry.Enable()
		c.bufsizeEntry.Enable()
	}
}

// applyCapabilities narrows the codec and hardware lists to what this FFmpeg
// build actually has.
func (c *Controller) applyCapabilities(caps *ffx.Capabilities) {
	if caps == nil {
		return
	}
	c.codecOptions = map[string]string{}
	var choices []string
	for _, name := range []string{"libx264", "libx265", "h264_nvenc", "hevc_nvenc", "h264_qsv", "hevc_qsv", "h264_amf", "hevc_amf", "libvpx-vp9", "libsvtav1"} {
		if !caps.Supports(name) {
			continue
		}
		label := codecLabel(name)
		c.codecOptions[label] = name
		choices = append(choices, label)
	}
	if len(choices) == 0 {
		return
	}

	previous := c.codecSelect.Selected
	c.codecSelect.Options = choices
	c.codecSelect.Refresh()
	if _, ok := c.codecOptions[previous]; ok {
		c.codecSelect.SetSelected(previous)
	} else {
		c.codecSelect.SetSelected(choices[0])
	}

	c.hwOptions = map[string]string{"不使用": "none", "自动": "auto"}
	hwChoices := []string{"不使用", "自动"}
	for _, name := range []string{"cuda", "qsv", "d3d11va", "videotoolbox", "vaapi", "amf"} {
		if caps.SupportsHwAccel(name) {
			label := name + "（硬件解码）"
			c.hwOptions[label] = name
			hwChoices = append(hwChoices, label)
		}
	}
	c.hwSelect.Options = hwChoices
	c.hwSelect.Refresh()
	c.hwSelect.SetSelected("不使用")
}

// collect assembles a Spec from every control.
func (c *Controller) collect() ffx.Spec {
	spec := preset.DefaultSpec(strings.TrimSpace(c.inputEntry.Text), strings.TrimSpace(c.outputEntry.Text))
	if p, ok := preset.ByID(c.currentPresetID()); ok {
		p.Apply(&spec)
	}

	v := &spec.Video
	if codec := c.codecName(c.codecSelect.Selected); codec != "" {
		v.Codec = codec
	}
	switch c.rateSelect.Selected {
	case "恒定质量 CRF":
		v.RateControl = ffx.RateCRF
	case "固定码率 CBR":
		v.RateControl = ffx.RateCBR
	default:
		v.RateControl = ffx.RateABR
	}
	v.CRF = atoiOr(c.crfEntry.Text, v.CRF)
	v.MaxrateKbps = atoiOr(c.maxrateEntry.Text, 0)
	v.BufsizeKbps = atoiOr(c.bufsizeEntry.Text, 0)
	if s := c.speedSelect.Selected; s != "" {
		v.Preset = s
	}
	v.Tune = strings.TrimSpace(c.tuneEntry.Text)
	v.Profile = profileValue(c.profileSelect.Selected)
	v.Level = strings.TrimSpace(c.levelEntry.Text)
	if s := c.pixSelect.Selected; s != "" {
		v.PixFmt = s
	}
	v.GOP = atoiOr(c.gopEntry.Text, 0)
	if s := strings.TrimSpace(c.bfEntry.Text); s != "" {
		v.BFrames = atoiOr(s, -1)
	}
	v.Threads = atoiOr(c.threadsEntry.Text, 0)
	v.Scaler = c.scalerSelect.Selected
	v.Fit = fitMode(c.fitSelect.Selected)
	v.HwAccel = c.hwOptions[c.hwSelect.Selected]
	v.Filters = strings.TrimSpace(c.filtersEntry.Text)

	// The three normal-mode targets win over the preset and the advanced form.
	v.Width = atoiOr(c.widthEntry.Text, 0)
	v.Height = atoiOr(c.heightEntry.Text, 0)
	v.BitrateKbps = atoiOr(c.bitrateEntry.Text, 0)
	v.FPS = atofOr(c.fpsEntry.Text, 0)
	v.NoUpscale = c.noUpscale.Checked

	switch c.audioMode.Selected {
	case "去掉音频":
		spec.Audio.Mode = "none"
	case "直接复制":
		spec.Audio.Mode = "copy"
	default:
		spec.Audio.Mode = "encode"
		spec.Audio.Codec = c.audioCodec.Selected
		spec.Audio.BitrateKbps = atoiOr(c.audioBitrate.Text, 0)
		spec.Audio.SampleRate = atoiOr(c.sampleRate.Text, 0)
		spec.Audio.Channels = atoiOr(c.channelsEntry.Text, 0)
		spec.Audio.Loudnorm = c.loudnorm.Checked
	}

	spec.FastStart = c.faststart.Checked
	spec.Overwrite = c.overwrite.Checked
	spec.ExtraArgs = splitArgs(c.extraArgs.Text)
	spec.Source = c.info
	return spec
}

func (c *Controller) currentPresetID() string {
	if c.presetRadio == nil || c.presetRadio.Selected == "" {
		return "1080p"
	}
	return c.presetRadio.Selected
}

func (c *Controller) codecName(label string) string {
	if c.codecOptions != nil {
		if name, ok := c.codecOptions[label]; ok {
			return name
		}
	}
	if label == "" {
		return ""
	}
	return strings.TrimSuffix(strings.TrimSuffix(label, "（软件）"), "（硬件）")
}

func numericEntry(placeholder string) *widget.Entry {
	e := widget.NewEntry()
	e.SetPlaceHolder(placeholder)
	e.OnChanged = func(s string) {
		clean := digitsOnly(s)
		if clean != s {
			e.SetText(clean)
		}
	}
	return e
}

// --- conversions between labels and values ---------------------------------

var (
	x264Speeds  = []string{"ultrafast", "superfast", "veryfast", "faster", "fast", "medium", "slow", "slower", "veryslow"}
	nvencSpeeds = []string{"p1", "p2", "p3", "p4", "p5", "p6", "p7"}
)

func codecLabel(name string) string {
	if isHardwareCodec(name) {
		return name + "（硬件）"
	}
	return name + "（软件）"
}

func isHardwareCodec(name string) bool {
	for _, suffix := range []string{"_nvenc", "_qsv", "_amf", "_videotoolbox"} {
		if strings.HasSuffix(name, suffix) {
			return true
		}
	}
	return false
}

func profileValue(label string) string {
	if label == "自动" {
		return ""
	}
	return label
}

func fitMode(label string) ffx.FitMode {
	switch label {
	case "缩放适应":
		return ffx.FitFit
	case "拉伸铺满":
		return ffx.FitStretch
	default:
		return ffx.FitPad
	}
}

func digitsOnly(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func atoiOr(s string, def int) int {
	s = strings.TrimSpace(s)
	if s == "" {
		return def
	}
	v, err := strconv.Atoi(s)
	if err != nil {
		return def
	}
	return v
}

func atofOr(s string, def float64) float64 {
	s = strings.TrimSpace(s)
	if s == "" {
		return def
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return def
	}
	return v
}

func trimFloat(f float64) string {
	return strconv.FormatFloat(f, 'f', -1, 64)
}

func splitArgs(s string) []string {
	var out []string
	for _, line := range strings.Split(s, "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			out = append(out, line)
		}
	}
	return out
}

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

func filepathDir(p string) string {
	if i := strings.LastIndexAny(p, `/\`); i > 0 {
		return p[:i]
	}
	return ""
}
