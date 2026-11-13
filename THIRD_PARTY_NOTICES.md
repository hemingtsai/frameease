# 第三方组件与许可证

FrameEase 以 MIT 许可证发布，并包含或随附以下第三方组件。所有许可证全文均随包提供，位于 `licenses/` 目录。

## 随包分发的程序与数据

| 组件 | 版本 | 许可证 | 许可证全文 |
|---|---|---|---|
| FFmpeg（ffmpeg.exe、ffprobe.exe、libav* DLL） | n9.0（BtbN win64-gpl-shared） | GPL-3.0-or-later | `licenses/GPL-3.0.txt`, `licenses/LGPL-2.1.txt` |
| Noto Sans SC（界面字体，子集 OTF） | notofonts/noto-cjk，2026-11-13 获取 | SIL OFL 1.1 | `licenses/OFL-1.1.txt` |

FFmpeg 以独立进程调用，与 FrameEase 构成聚合关系；详见 [NOTICE.md](NOTICE.md) 与 [SOURCE-OFFER.md](SOURCE-OFFER.md)。

## Go 模块

以下模块被编译进可执行文件（`go list -deps` 的结果），许可证文本见 `licenses/deps/`。

| 模块 | 版本 | 许可证 |
|---|---|---|
| `fyne.io/fyne/v2` | v2.8.2 | BSD-3-Clause |
| `fyne.io/systray` | v1.12.3-0.20260810170012-af4e8e793ec4 | Apache-2.0 |
| `github.com/anthonynsimon/bild` | v0.14.0 | MIT |
| `github.com/BurntSushi/toml` | v1.6.0 | MIT |
| `github.com/clipperhouse/uax29/v2` | v2.2.0 | MIT |
| `github.com/fsnotify/fsnotify` | v1.9.0 | BSD-3-Clause |
| `github.com/fyne-io/image` | v0.1.1 | BSD-3-Clause |
| `github.com/fyne-io/oksvg` | v0.2.1-0.20260918172519-a9af55fa95d9 | BSD-3-Clause |
| `github.com/FyshOS/fancyfs` | v0.0.1 | BSD-3-Clause |
| `github.com/go-gl/gl` | v0.0.0-20260331235117-4566fea9a276 | MIT |
| `github.com/go-gl/glfw/v3.4/glfw` | v0.1.0-pre.2 | BSD-3-Clause |
| `github.com/go-text/render` | v0.2.1 | BSD-3-Clause |
| `github.com/go-text/typesetting` | v0.3.5 | BSD-3-Clause |
| `github.com/godbus/dbus/v5` | v5.2.2 | BSD-2-Clause |
| `github.com/jeandeaual/go-locale` | v0.0.0-20250612000132-0ef82f21eade | MIT |
| `github.com/jsummers/gobmp` | v0.0.0-20230614200233-a9de23ed2e25 | MIT |
| `github.com/mattn/go-runewidth` | v0.0.24 | MIT |
| `github.com/nfnt/resize` | v0.0.0-20180221191011-83c6a9932646 | ISC |
| `github.com/nicksnyder/go-i18n/v2` | v2.5.1 | MIT |
| `github.com/srwiley/oksvg` | v0.0.0-20221011165216-be6e8873101c | BSD-3-Clause |
| `github.com/srwiley/rasterx` | v0.0.0-20220730225603-2ab79fcdd4ef | BSD-3-Clause |
| `github.com/yuin/goldmark` | v1.8.2 | MIT |
| `golang.org/x/image` | v0.24.0 | BSD-3-Clause |
| `golang.org/x/net` | v0.35.0 | BSD-3-Clause |
| `golang.org/x/sys` | v0.30.0 | BSD-3-Clause |
| `golang.org/x/text` | v0.22.0 | BSD-3-Clause |

## 兼容性说明

上述许可证均为 BSD-2/3 条款、MIT、Apache-2.0 或 ISC，与 MIT 许可证兼容，不构成对 FrameEase 以 MIT 分发的限制。Apache-2.0 组件（`fyne.io/systray`）要求保留其 NOTICE 与许可证文本，已随 `licenses/deps/` 提供。

本清单由构建脚本从 `go list -deps` 与各模块的 LICENSE 文件自动生成，可通过 `packaging/scan-licenses.sh` 复现。
