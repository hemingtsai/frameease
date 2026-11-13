# NOTICE

**帧简 FrameEase** — 英语教学视频转码工具
Copyright (c) 2026 hemingtsai

---

## 1. 本项目的许可证

FrameEase 的源代码以 **MIT 许可证**发布，全文见 [LICENSE](LICENSE)。

## 2. 随包分发的 FFmpeg

Windows 压缩包中附带以下二进制文件：

| 文件 | 说明 |
|---|---|
| `ffmpeg/ffmpeg.exe` | 转码程序 |
| `ffmpeg/ffprobe.exe` | 媒体信息读取程序 |
| `ffmpeg/*.dll` | FFmpeg 动态库（libavcodec、libavformat、libavutil、libswscale、libswresample、libavfilter、libavdevice） |

**来源与版本**：由 [BtbN/FFmpeg-Builds](https://github.com/BtbN/FFmpeg-Builds) 的 `win64-gpl-shared` 变体构建，基于 FFmpeg **n9.0** 源码，构建日期 2026-11-12。

**许可证**：**GPL-3.0-or-later**。该构建启用了 `--enable-gpl`，因此整体按 GPLv3 分发（其中包含 libx264、libx265 等 GPL 组件）。许可证全文见 `licenses/GPL-3.0.txt` 与 `licenses/LGPL-2.1.txt`。

**分发方式与法律定性**：FrameEase 通过**命令行以独立进程**方式启动 `ffmpeg.exe` 并读取其标准输出，不链接、不加载、不修改 FFmpeg 的任何代码。因此：

- FrameEase 与 FFmpeg 构成**聚合**（mere aggregation），而非衍生作品；
- FrameEase 自身仍以 MIT 分发；
- FFmpeg 二进制及其动态库仍完整受 GPLv3 约束，我们按 GPL 要求提供许可证全文与对应源码获取方式。

**源码获取**：见 [SOURCE-OFFER.md](SOURCE-OFFER.md)。

**商标**：FFmpeg 是 FFmpeg 项目的商标。本项目与 FFmpeg 项目无隶属关系，不使用 "FFmpeg" 名称或 Logo 作为产品标识，也不暗示其背书；"FFmpeg" 仅用于客观描述所调用的程序。

**专利**：H.264/AVC、H.265/HEVC、AV1 等编码标准可能涉及第三方专利池（如 Via LA）。本项目以开源方式免费分发，不收取任何费用；若你将本软件或其输出用于商业分发，请自行评估并取得必要的专利许可。这不构成法律意见。

## 3. 字体

界面使用 **Noto Sans SC**（子集 OTF，内嵌于可执行文件），以 **SIL Open Font License 1.1** 授权，版权归 Adobe 与 Google 所有。许可证全文见 `licenses/OFL-1.1.txt`。

字体仅用于渲染界面文字，未做修改；OFL 允许将字体嵌入文档或软件中随附分发。

## 4. Go 依赖

本项目使用若干 Go 模块（Fyne、go-gl、go-text 等），均为 BSD、MIT、Apache-2.0、ISC 等宽松许可证，与本项目的 MIT 许可兼容。完整清单见 [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md)，各许可证全文见 `licenses/deps/`。

## 5. 隐私

FrameEase **不收集任何数据，不发起任何网络请求，不含遥测、广告或自动更新**。视频只在本机处理，不会上传到任何服务器。

## 6. 免责声明

本软件按"现状"提供，不附带任何明示或暗示的担保，包括但不限于对适销性、特定用途适用性和不侵权的担保。在任何情况下，作者或版权持有人均不对因本软件或本软件的使用或其他交易而产生的任何索赔、损害或其他责任负责。

转码会重新编码画面与声音，可能造成画质损失；请始终保留原始视频文件。

## 7. 出口与制裁

本软件为开源软件，不包含加密功能，不针对任何特定国家或地区。
