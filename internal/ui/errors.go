package ui

import (
	"errors"
	"strings"

	"github.com/hemingtsai/frameease/internal/ffx"
)

// problem is a failure translated for the person in front of the screen.
type problem struct {
	Title  string
	Detail string
	Hint   string
}

// describe turns an engine error into Chinese text. The engine speaks in codes
// so that it never needs to know which language the interface is in.
func describe(err error) problem {
	if err == nil {
		return problem{}
	}

	var e *ffx.Error
	if !errors.As(err, &e) {
		return problem{
			Title:  "未知错误",
			Detail: err.Error(),
			Hint:   "请把日志文件发给我，帮助改进这个工具。",
		}
	}

	p := problem{Detail: e.Detail, Hint: e.Hint}
	switch e.Code {
	case ffx.CodeFFmpegNotFound:
		p.Title = "找不到 FFmpeg"
		p.Hint = "把 ffmpeg.exe 和 ffprobe.exe 放进程序目录的 ffmpeg 文件夹，或在设置中指定位置。"
	case ffx.CodeFFmpegNotRunnable:
		p.Title = "FFmpeg 无法运行"
		p.Hint = "文件可能不完整，或被安全软件拦截。请重新解压完整的压缩包。"
	case ffx.CodeProbeFailed:
		p.Title = "无法读取这个视频"
		p.Hint = "文件可能已损坏、没有下载完整，或者并不是视频文件。"
	case ffx.CodeNoVideoStream:
		p.Title = "这个文件里没有画面"
		p.Hint = "它是纯音频文件，不能转码成视频。"
	case ffx.CodeInvalidInput:
		p.Title = "输入文件有问题"
		p.Hint = "请确认文件存在、可读，并且是一个视频。"
	case ffx.CodeInvalidOutput:
		p.Title = "输出位置不可用"
		p.Hint = "换一个输出文件夹，或换一个文件名。"
	case ffx.CodeInvalidParam:
		p.Title = "参数不合法"
		p.Hint = "检查标红的输入项，修正后再试。"
	case ffx.CodeOutputExists:
		p.Title = "输出文件已存在"
		p.Hint = "勾选“覆盖已存在的文件”，或者换一个文件名。"
	case ffx.CodeOutputInUse:
		p.Title = "输出文件正被占用"
		p.Hint = "先关闭正在播放或编辑这个文件的程序。"
	case ffx.CodePermission:
		p.Title = "没有写入权限"
		p.Hint = "换一个文件夹，例如“视频”或桌面。"
	case ffx.CodeDiskSpace:
		p.Title = "磁盘空间不足"
		p.Hint = "清理磁盘，或把输出放到空间更大的分区。"
	case ffx.CodeEncodeFailed:
		p.Title = "转码失败"
		p.Hint = "日志里通常写明了原因；如果是编码器问题，试试把编码器换成 libx264。"
	case ffx.CodeCanceled:
		p.Title = "已取消"
		p.Hint = "没有留下半成品文件。"
	case ffx.CodeUnsupportedCodec:
		p.Title = "这个编码器不可用"
		p.Hint = "当前 FFmpeg 版本不支持它，请在高级设置里换一个。"
	case ffx.CodeStalled:
		p.Title = "编码似乎卡住了"
		p.Hint = "可以继续等待，或者取消后重试。"
	default:
		p.Title = "出错了"
	}
	return p
}

// cleanDetail keeps the dialog readable when FFmpeg prints several lines.
func cleanDetail(s string) string {
	s = strings.TrimSpace(s)
	if len(s) > 600 {
		s = s[:600] + "…"
	}
	return s
}
