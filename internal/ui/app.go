package ui

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/widget"

	"github.com/hemingtsai/frameease/internal/config"
	"github.com/hemingtsai/frameease/internal/ffx"
)

// Controller owns the window's state and widgets.
type Controller struct {
	app fyne.App
	win fyne.Window

	store    *config.Store
	settings config.Settings

	ffmpegPath  string
	ffprobePath string
	caps        *ffx.Capabilities
	info        *ffx.MediaInfo

	probeCtx    context.Context
	probeCancel context.CancelFunc
	probeTimer  *time.Timer

	codecOptions map[string]string
	hwOptions    map[string]string

	mu            sync.Mutex
	running       bool
	done          chan struct{}
	cancel        context.CancelFunc
	outputTouched bool
	updating      bool

	lastOutput string
	lastLog    string

	inputEntry   *widget.Entry
	outputEntry  *widget.Entry
	sourceLabel  *widget.Label
	sourceDetail *widget.Label
	presetRadio  *widget.RadioGroup
	presetNote   *widget.Label
	widthEntry   *widget.Entry
	heightEntry  *widget.Entry
	bitrateEntry *widget.Entry
	fpsEntry     *widget.Entry
	noUpscale    *widget.Check
	overwrite    *widget.Check
	logFile      *widget.Check

	advanced *widget.Accordion

	codecSelect   *widget.Select
	rateSelect    *widget.Select
	crfEntry      *widget.Entry
	maxrateEntry  *widget.Entry
	bufsizeEntry  *widget.Entry
	speedSelect   *widget.Select
	tuneEntry     *widget.Entry
	profileSelect *widget.Select
	levelEntry    *widget.Entry
	pixSelect     *widget.Select
	gopEntry      *widget.Entry
	bfEntry       *widget.Entry
	threadsEntry  *widget.Entry
	scalerSelect  *widget.Select
	fitSelect     *widget.Select
	hwSelect      *widget.Select
	filtersEntry  *widget.Entry

	audioMode     *widget.RadioGroup
	audioCodec    *widget.Select
	audioBitrate  *widget.Entry
	sampleRate    *widget.Entry
	channelsEntry *widget.Entry
	loudnorm      *widget.Check

	faststart *widget.Check
	metadata  *widget.Check
	extraArgs *widget.Entry

	progress     *widget.ProgressBar
	progressText *widget.Label
	statusLabel  *widget.Label
	startBtn     *widget.Button
	cancelBtn    *widget.Button
	openBtn      *widget.Button
}

// New builds the controller and its widgets. The window is not shown yet; call
// Boot after the window is created.
func New(a fyne.App, win fyne.Window) *Controller {
	c := &Controller{
		app:   a,
		win:   win,
		store: config.DefaultStore(),
	}
	if s, err := c.store.Load(); err == nil {
		c.settings = s
	} else {
		c.settings = config.Default()
	}
	c.build()
	return c
}

// Boot looks for FFmpeg and fills the controls. It is called once the window
// exists, so that setup problems can be shown in it.
func (c *Controller) Boot() {
	c.win.SetOnDropped(func(_ fyne.Position, uris []fyne.URI) {
		if len(uris) == 0 {
			return
		}
		c.setInput(uris[0].Path())
	})
	c.locateFFmpeg()
}

// LoadFile fills the input with path, as if the user had picked it. The window
// uses it for a file given on the command line; the screenshot tool uses it to
// show a realistic window.
func (c *Controller) LoadFile(path string) {
	if path == "" {
		return
	}
	c.outputTouched = false
	c.setInput(path)
}

// Content returns the window content.
func (c *Controller) Content() fyne.CanvasObject {
	return c.layout()
}

func (c *Controller) layout() fyne.CanvasObject {
	title := widget.NewLabelWithStyle(text.AppTitle, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	tagline := widget.NewLabel(text.Tagline)
	tagline.TextStyle = fyne.TextStyle{Italic: true}
	header := container.NewVBox(title, tagline, widget.NewSeparator())

	inputRow := container.NewBorder(nil, nil, nil,
		widget.NewButton(text.Browse, c.pickInput), c.inputEntry)

	sourceBox := container.NewVBox(c.sourceLabel, c.sourceDetail)

	normal := widget.NewForm(
		widget.NewFormItem(text.Preset, c.presetRadio),
		widget.NewFormItem("", c.presetNote),
		widget.NewFormItem(text.Resolution, c.resolutionRow()),
		widget.NewFormItem(text.Bitrate, c.unitRow(c.bitrateEntry, text.KbpsUnit)),
		widget.NewFormItem(text.FrameRate, c.unitRow(c.fpsEntry, text.FPSUnit)),
		widget.NewFormItem(text.Output, container.NewBorder(nil, nil, nil, c.saveAsButton(), c.outputEntry)),
		widget.NewFormItem("", container.NewVBox(c.noUpscale, c.overwrite, c.logFile)),
	)

	body := container.NewVBox(
		inputRow,
		sourceBox,
		container.NewVBox(widget.NewSeparator(), normal),
		container.NewVBox(widget.NewSeparator(), c.advanced),
	)
	scroll := container.NewVScroll(body)

	bottom := container.NewVBox(
		widget.NewSeparator(),
		c.progress,
		c.progressText,
		container.NewBorder(nil, nil, nil, container.NewHBox(c.openBtn, c.cancelBtn, c.startBtn), c.statusLabel),
	)

	return container.NewBorder(container.NewPadded(header), container.NewPadded(bottom), nil, nil, scroll)
}

func (c *Controller) resolutionRow() fyne.CanvasObject {
	return container.NewHBox(
		sized(c.widthEntry, 110),
		widget.NewLabel("×"),
		sized(c.heightEntry, 110),
		widget.NewLabel("像素"),
	)
}

// sized pins a control to a width, so that a form does not squeeze numbers into
// an unreadable box.
func sized(obj fyne.CanvasObject, width float32) fyne.CanvasObject {
	return container.NewGridWrap(fyne.NewSize(width, 38), obj)
}

func (c *Controller) unitRow(entry *widget.Entry, unit string) fyne.CanvasObject {
	return container.NewHBox(sized(entry, 120), widget.NewLabel(unit))
}

func (c *Controller) saveAsButton() fyne.CanvasObject {
	return widget.NewButton(text.SaveAs, c.pickOutput)
}

// pickInput opens the file dialog.
func (c *Controller) pickInput() {
	fd := dialog.NewFileOpen(func(rc fyne.URIReadCloser, err error) {
		if err != nil || rc == nil {
			return
		}
		path := rc.URI().Path()
		rc.Close()
		c.setInput(path)
	}, c.win)
	fd.SetFilter(storage.NewExtensionFileFilter([]string{
		".mp4", ".mkv", ".mov", ".avi", ".webm", ".flv", ".m4v", ".ts", ".mts", ".wmv", ".mpg", ".mpeg", ".3gp",
	}))
	fd.Resize(fyne.NewSize(760, 520))
	fd.Show()
}

// pickOutput opens the save dialog.
func (c *Controller) pickOutput() {
	fd := dialog.NewFileSave(func(wc fyne.URIWriteCloser, err error) {
		if err != nil || wc == nil {
			return
		}
		path := wc.URI().Path()
		wc.Close()
		c.outputTouched = true
		c.outputEntry.SetText(path)
	}, c.win)
	fd.SetFileName(c.suggestedName())
	fd.Resize(fyne.NewSize(760, 520))
	fd.Show()
}

func (c *Controller) suggestedName() string {
	base := "output"
	if c.info != nil && c.info.Path != "" {
		base = strings.TrimSuffix(filepath.Base(c.info.Path), filepath.Ext(c.info.Path))
	} else if t := strings.TrimSpace(c.inputEntry.Text); t != "" {
		base = strings.TrimSuffix(filepath.Base(t), filepath.Ext(t))
	}
	return base + "_" + c.currentPresetID() + ".mp4"
}

func (c *Controller) setInput(path string) {
	if path == "" {
		return
	}
	path = filepath.Clean(path)
	c.updating = true
	c.inputEntry.SetText(path)
	c.updating = false

	if !c.outputTouched || strings.TrimSpace(c.outputEntry.Text) == "" {
		dir := c.settings.OutputDir
		if dir == "" {
			dir = filepath.Dir(path)
		}
		c.outputEntry.SetText(filepath.Join(dir, c.suggestedName()))
	}
	c.startProbe(path)
}

// startProbe reads the file after a short pause, so typing a path does not
// spawn a process for every keystroke.
func (c *Controller) startProbe(path string) {
	if c.probeTimer != nil {
		c.probeTimer.Stop()
	}
	c.probeTimer = time.AfterFunc(250*time.Millisecond, func() {
		c.probe(path)
	})
}

func (c *Controller) probe(path string) {
	if c.ffprobePath == "" {
		return
	}
	if st, err := os.Stat(path); err != nil || st.IsDir() {
		fyne.Do(func() {
			c.sourceLabel.SetText(text.SourceNone)
			c.sourceDetail.SetText("")
			c.info = nil
		})
		return
	}

	if c.probeCancel != nil {
		c.probeCancel()
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	c.probeCancel = cancel

	go func() {
		info, err := ffx.Probe(ctx, c.ffprobePath, path)
		cancel()
		fyne.Do(func() {
			if strings.TrimSpace(c.inputEntry.Text) != path {
				return // the user picked another file while this one was read
			}
			if err != nil {
				c.info = nil
				c.sourceLabel.SetText("无法读取这个文件")
				c.sourceDetail.SetText(cleanDetail(err.Error()))
				return
			}
			c.info = info
			c.showSource(info)
		})
	}()
}

func (c *Controller) showSource(info *ffx.MediaInfo) {
	v := info.Video
	if v == nil {
		c.sourceLabel.SetText("没有画面轨道")
		c.sourceDetail.SetText("")
		return
	}
	c.sourceLabel.SetText(fmt.Sprintf("%d×%d · %s fps · %s · %s",
		v.Width, v.Height, ffx.FPSLabel(v.FPS), strings.ToUpper(v.Codec), ffx.DurationLabel(info.Duration)))

	audio := "无音频"
	if len(info.Audio) > 0 {
		a := info.Audio[0]
		audio = fmt.Sprintf("%s %d 声道", strings.ToUpper(a.Codec), a.Channels)
	}
	c.sourceDetail.SetText(fmt.Sprintf("%s · %s · %s", audio, ffx.SizeLabel(info.SizeBytes), info.ContainerLabel()))
}

// locateFFmpeg finds the tools and, when asked, offers a folder picker.
func (c *Controller) locateFFmpeg() {
	b, err := ffx.Locate(c.settings.FFmpegDir)
	if err != nil {
		c.startBtn.Disable()
		c.statusLabel.SetText("未找到 FFmpeg")
		c.sourceDetail.SetText("把 ffmpeg.exe 和 ffprobe.exe 放进程序目录的 ffmpeg 文件夹。")
		c.askForFFmpeg()
		return
	}
	// Existence is not enough: a missing DLL or an antivirus block shows up
	// only when the program runs.
	checkCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if _, err := ffx.Version(checkCtx, b.FFmpeg); err != nil {
		c.startBtn.Disable()
		c.statusLabel.SetText("FFmpeg 无法运行")
		c.showError(err)
		return
	}
	if _, err := ffx.Version(checkCtx, b.FFprobe); err != nil {
		c.startBtn.Disable()
		c.statusLabel.SetText("FFprobe 无法运行")
		c.showError(err)
		return
	}

	c.ffmpegPath = b.FFmpeg
	c.ffprobePath = b.FFprobe
	c.statusLabel.SetText(text.Ready)

	go func() {
		caps, err := ffx.DetectCapabilities(context.Background(), b.FFmpeg)
		if err != nil {
			return
		}
		fyne.Do(func() {
			c.caps = caps
			c.applyCapabilities(caps)
		})
	}()
}

// askForFFmpeg lets the user point at an existing FFmpeg folder.
func (c *Controller) askForFFmpeg() {
	fd := dialog.NewFolderOpen(func(lu fyne.ListableURI, err error) {
		if err != nil || lu == nil {
			return
		}
		dir := lu.Path()
		c.settings.FFmpegDir = dir
		_ = c.store.Save(c.settings)
		if b, err := ffx.Locate(dir); err == nil {
			c.ffmpegPath = b.FFmpeg
			c.ffprobePath = b.FFprobe
			c.statusLabel.SetText(text.Ready)
			c.startBtn.Enable()
			go func() {
				caps, err := ffx.DetectCapabilities(context.Background(), b.FFmpeg)
				if err == nil {
					fyne.Do(func() { c.caps = caps; c.applyCapabilities(caps) })
				}
			}()
			return
		}
		c.sourceDetail.SetText("这个文件夹里没有 ffmpeg.exe 和 ffprobe.exe")
	}, c.win)
	fd.Show()
}

// onStart validates, confirms overwriting, then encodes.
func (c *Controller) onStart() {
	if c.running {
		return
	}
	if err := c.ensureProbed(); err != nil {
		c.showError(err)
		return
	}

	spec := c.collect()
	if errs := ffx.Validate(&spec, c.caps); !errs.Empty() {
		c.showProblems(errs)
		return
	}
	if err := ffx.CheckOutputUsable(spec.Output); err != nil {
		c.showError(err)
		return
	}
	if _, err := os.Stat(spec.Output); err == nil && !spec.Overwrite {
		dialog.NewConfirm("输出文件已存在",
			"要覆盖 "+filepath.Base(spec.Output)+" 吗？",
			func(ok bool) {
				if !ok {
					return
				}
				c.overwrite.SetChecked(true)
				spec.Overwrite = true
				c.run(spec)
			}, c.win).Show()
		return
	}
	c.run(spec)
}

// ensureProbed makes sure the input has been read before a job is built, so
// the stream mapping and the duration are always right.
func (c *Controller) ensureProbed() error {
	input := strings.TrimSpace(c.inputEntry.Text)
	if input == "" || !fileExists(input) {
		return nil // Validate reports the missing file with a better message
	}
	if c.info != nil && c.info.Path == input {
		return nil
	}
	if c.ffprobePath == "" {
		return &ffx.Error{Code: ffx.CodeFFmpegNotFound, Message: "ffprobe is not available"}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	info, err := ffx.Probe(ctx, c.ffprobePath, input)
	if err != nil {
		return err
	}
	if !info.HasVideo() {
		return &ffx.Error{Code: ffx.CodeNoVideoStream, Message: "the file has no video stream"}
	}
	c.info = info
	c.showSource(info)
	return nil
}

func fileExists(path string) bool {
	st, err := os.Stat(path)
	return err == nil && !st.IsDir()
}

func (c *Controller) run(spec ffx.Spec) {
	if c.ffmpegPath == "" {
		c.askForFFmpeg()
		return
	}
	args, err := ffx.BuildArgs(&spec)
	if err != nil {
		c.showError(err)
		return
	}

	ctx, cancel := context.WithCancel(context.Background())
	c.cancel = cancel
	c.running = true
	c.mu.Lock()
	c.done = make(chan struct{})
	c.mu.Unlock()
	c.lastLog = ""
	c.startBtn.Disable()
	c.cancelBtn.Enable()
	c.openBtn.Disable()
	c.progress.SetValue(0)
	c.progressText.SetText("正在准备…")
	c.statusLabel.SetText(text.Running)

	var logFile *os.File
	if c.logFile.Checked {
		logPath := spec.Output + ".log"
		if f, err := os.Create(logPath); err == nil {
			logFile = f
			c.lastLog = logPath
		}
	}

	opts := ffx.RunOptions{
		FFmpeg:     c.ffmpegPath,
		Args:       args,
		Duration:   spec.Duration(),
		Overwrite:  spec.Overwrite,
		StallAfter: 60 * time.Second,
		OnStall: func(d time.Duration) {
			fyne.Do(func() {
				c.statusLabel.SetText(fmt.Sprintf("编码似乎停滞了（%s 无输出），仍在等待…", ffx.DurationLabel(d)))
			})
		},
	}
	if logFile != nil {
		opts.Log = logFile
	}

	var mu sync.Mutex
	lastUI := time.Now().Add(-time.Second)
	opts.OnProgress = func(p ffx.Progress) {
		mu.Lock()
		if time.Since(lastUI) < 100*time.Millisecond && p.Percent < 99.5 {
			mu.Unlock()
			return
		}
		lastUI = time.Now()
		mu.Unlock()

		fyne.Do(func() { c.showProgress(p) })
	}

	go func() {
		res, err := ffx.Run(ctx, opts)
		if logFile != nil {
			logFile.Close()
		}
		fyne.Do(func() { c.finish(res, err, spec) })
	}()
}

func (c *Controller) showProgress(p ffx.Progress) {
	if p.Percent >= 0 {
		c.progress.SetValue(p.Percent / 100)
	} else {
		// Unknown duration: keep the bar moving slowly so it reads as work.
		v := c.progress.Value + 0.005
		if v > 0.95 {
			v = 0.95
		}
		c.progress.SetValue(v)
	}
	c.progressText.SetText(formatProgress(p))
	c.statusLabel.SetText(text.Running)
}

func (c *Controller) finish(res *ffx.Result, err error, spec ffx.Spec) {
	c.running = false
	c.cancel = nil
	defer c.signalDone()
	c.startBtn.Enable()
	c.cancelBtn.Disable()

	if err != nil {
		c.progress.SetValue(0)
		p := describe(err)
		c.statusLabel.SetText("失败：" + p.Title)
		c.progressText.SetText(cleanDetail(p.Detail))
		c.showError(err)
		return
	}

	c.progress.SetValue(1)
	c.progressText.SetText(fmt.Sprintf("完成 · 用时 %s · %s", ffx.DurationLabel(res.Elapsed), ffx.SizeLabel(res.SizeBytes)))
	c.statusLabel.SetText(text.Done)
	c.lastOutput = res.Output
	c.openBtn.Enable()

	if dir := filepath.Dir(spec.Output); dir != "" {
		c.settings.OutputDir = dir
		_ = c.store.Save(c.settings)
	}
}

// signalDone closes the channel that Done hands out, after every widget has
// been updated, so a caller that waits on it sees the final state.
func (c *Controller) signalDone() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.done != nil {
		close(c.done)
		c.done = nil
	}
}

// Done returns a channel that is closed when the current encode finishes,
// whether it succeeded, failed or was canceled. It is nil when nothing runs.
func (c *Controller) Done() <-chan struct{} {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.done
}

func (c *Controller) onCancel() {
	if c.cancel == nil {
		return
	}
	c.statusLabel.SetText(text.Canceling)
	c.cancelBtn.Disable()
	c.cancel()
}

func (c *Controller) onOpenOutput() {
	dir := c.settings.OutputDir
	if c.lastOutput != "" {
		dir = filepath.Dir(c.lastOutput)
	}
	if dir == "" {
		return
	}
	openFolder(dir)
}

// showError explains an engine failure in a dialog.
func (c *Controller) showError(err error) {
	p := describe(err)
	body := widget.NewLabel(p.Detail)
	body.Wrapping = fyne.TextWrapWord
	content := container.NewVBox(body)
	if p.Hint != "" {
		hint := widget.NewLabel(p.Hint)
		hint.Wrapping = fyne.TextWrapWord
		hint.TextStyle = fyne.TextStyle{Italic: true}
		content.Add(hint)
	}
	if c.lastLog != "" {
		content.Add(widget.NewLabel("日志：" + c.lastLog))
	}
	d := dialog.NewCustom(p.Title, "知道了", content, c.win)
	d.Resize(fyne.NewSize(520, 240))
	d.Show()
}

func (c *Controller) showProblems(errs ffx.ValidationErrors) {
	var b strings.Builder
	for _, e := range errs {
		b.WriteString("· ")
		b.WriteString(e.Message)
		b.WriteString("\n")
	}
	label := widget.NewLabel(strings.TrimSpace(b.String()))
	label.Wrapping = fyne.TextWrapWord
	d := dialog.NewCustom("请先修正这些问题", "知道了", label, c.win)
	d.Resize(fyne.NewSize(460, 220))
	d.Show()
}

// showAbout tells the user what this program is and under which terms.
func (c *Controller) showAbout() {
	content := container.NewVBox(
		widget.NewLabelWithStyle(text.AppTitle, fyne.TextAlignCenter, fyne.TextStyle{Bold: true}),
		widget.NewLabel("版本 "+appVersion),
		widget.NewLabel("MIT 许可证 · 使用 FFmpeg（GPL）"),
		widget.NewLabel("作者的版权声明与第三方许可证见 licenses 文件夹。"),
	)
	dialog.NewCustom(text.About, "关闭", content, c.win).Show()
}

func openFolder(dir string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("explorer", dir)
	case "darwin":
		cmd = exec.Command("open", dir)
	default:
		cmd = exec.Command("xdg-open", dir)
	}
	_ = cmd.Start()
}

// appVersion is filled from the version package at start-up.
var appVersion = "dev"

// SetVersion records the version for the about box.
func SetVersion(v string) { appVersion = v }
