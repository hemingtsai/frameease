package ui

// All user-facing text lives here, in one place, so that translating the
// application later means editing one file instead of hunting through widgets.
var text = struct {
	AppTitle   string
	Tagline    string
	InputLabel string
	InputHint  string
	Browse     string
	SourceNone string
	Preset     string
	Resolution string
	Bitrate    string
	FrameRate  string
	Output     string
	SaveAs     string
	Advanced   string
	Start      string
	Cancel     string
	OpenFolder string
	Ready      string
	Running    string
	Canceling  string
	Done       string
	Failed     string
	Auto       string
	FPSUnit    string
	KbpsUnit   string

	GroupVideo   string
	GroupAudio   string
	GroupPicture string
	GroupPerf    string

	Codec        string
	RateControl  string
	Quality      string
	MaxRate      string
	BufferSize   string
	EncoderSpeed string
	Tune         string
	Profile      string
	Level        string
	PixelFormat  string
	GOP          string
	BFrames      string
	Threads      string
	Scaler       string
	Fit          string
	ExtraFilters string
	HwAccel      string

	AudioMode    string
	AudioCodec   string
	AudioBitrate string
	SampleRate   string
	Channels     string
	Loudnorm     string

	Container string
	FastStart string
	Overwrite string
	NoUpscale string
	ExtraArgs string
	Metadata  string
	LogFile   string

	DialogPickFFmpeg string
	DialogTitleInfo  string
	DialogTitleError string
	DialogTitleDone  string
	About            string
}{
	AppTitle:   "帧简 FrameEase",
	Tagline:    "把教学视频转成合适的大小与清晰度 · 全程本地处理，不上传",
	InputLabel: "输入视频",
	InputHint:  "选择或把视频拖进窗口",
	Browse:     "选择…",
	SourceNone: "尚未选择文件",
	Preset:     "转码预设",
	Resolution: "目标分辨率",
	Bitrate:    "目标码率",
	FrameRate:  "目标帧率",
	Output:     "输出文件",
	SaveAs:     "另存为…",
	Advanced:   "高级设置",
	Start:      "开始转码",
	Cancel:     "取消",
	OpenFolder: "打开文件夹",
	Ready:      "就绪",
	Running:    "编码中",
	Canceling:  "正在取消…",
	Done:       "已完成",
	Failed:     "失败",
	Auto:       "自动",
	FPSUnit:    "fps",
	KbpsUnit:   "kbps",

	GroupVideo:   "视频编码",
	GroupAudio:   "音频",
	GroupPicture: "画面",
	GroupPerf:    "性能与容器",

	Codec:        "编码器",
	RateControl:  "码率控制",
	Quality:      "质量 (CRF)",
	MaxRate:      "最大码率 (kbps)",
	BufferSize:   "缓冲区 (kbps)",
	EncoderSpeed: "编码速度",
	Tune:         "调优",
	Profile:      "Profile",
	Level:        "Level",
	PixelFormat:  "像素格式",
	GOP:          "关键帧间隔",
	BFrames:      "B 帧数",
	Threads:      "线程数",
	Scaler:       "缩放算法",
	Fit:          "画面适配",
	ExtraFilters: "附加滤镜",
	HwAccel:      "硬件解码",

	AudioMode:    "音频处理",
	AudioCodec:   "音频编码器",
	AudioBitrate: "音频码率 (kbps)",
	SampleRate:   "采样率 (Hz)",
	Channels:     "声道数",
	Loudnorm:     "响度标准化 (EBU R128)",

	Container: "容器",
	FastStart: "网络快速起播 (faststart)",
	Overwrite: "覆盖已存在的文件",
	NoUpscale: "禁止放大（小视频保持原尺寸）",
	ExtraArgs: "附加参数（每行一个）",
	Metadata:  "复制元数据",
	LogFile:   "同时保存日志文件",

	DialogPickFFmpeg: "选择 FFmpeg 所在文件夹",
	DialogTitleInfo:  "提示",
	DialogTitleError: "出错了",
	DialogTitleDone:  "转码完成",
	About:            "关于",
}
