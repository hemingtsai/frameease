# 帧简 · FrameEase

[![CI](https://github.com/hemingtsai/frameease/actions/workflows/ci.yml/badge.svg)](https://github.com/hemingtsai/frameease/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

> 一个给英语老师用的小工具：把教学视频转成合适的大小与清晰度，全程本地处理，不上传。

![界面截图](docs/screenshot.png)

FrameEase 把 FFmpeg 包成一个只有几个控件的窗口：选视频 → 选 720p/1080p → 看进度条走完。
需要精细控制时，高级模式里几乎每个编码参数都能改。Windows 版是绿色压缩包，解压即用，
不写注册表、不需要管理员权限、不联网。

## 功能

**普通模式**

- 拖入或选择任意常见视频（MP4 / MKV / MOV / AVI / WEBM / FLV / TS …），自动读出分辨率、时长、码率、帧率、编码
- 两个预设：**720p（2800 kbps）** 与 **1080p（5500 kbps）**，一键套用
- 目标分辨率、目标码率、目标帧率都可以单独改
- 画面按比例缩放，非 16:9 的素材自动加黑边而不是被拉伸；默认禁止把小视频放大
- 实时进度：百分比、帧率、编码速度、剩余时间、输出体积
- 随时取消：进程被结束后，半成品文件自动清理，不会留下"能点开但播不完"的坏文件

**高级模式**

- 视频：编码器（libx264 / libx265 / NVENC / QSV / AMF / VP9 / AV1）、码率控制（ABR / CBR / CRF）、preset、tune、profile、level、像素格式、GOP、B 帧、线程数
- 画面：缩放算法、加黑边/缩放适应/拉伸、附加滤镜链
- 音频：重新编码 / 直接复制 / 去掉；编码器、码率、采样率、声道、EBU R128 响度标准化
- 容器：mp4/mkv/mov/webm、faststart、元数据
- 附加参数：需要时可以直接追加 FFmpeg 参数

软件启动时会读取当前 FFmpeg 实际支持的编码器与硬件加速，**不支持的选项直接灰掉**，而不是编码到 90% 才报错。

## 下载

到 [Releases](https://github.com/hemingtsai/frameease/releases) 下载 `FrameEase-<版本>-windows-amd64.zip`，解压到任意文件夹，双击 `FrameEase.exe`。

- 支持 Windows 10 / 11（64 位）
- 压缩包里已经带好 FFmpeg，无需另外安装
- 配置保存在程序目录的 `config/` 下；如果目录只读，会自动改用 `%APPDATA%\FrameEase`

## 使用

1. 点"选择…"或把视频拖进窗口
2. 选 720p 或 1080p（也可以自己改右边三个数值）
3. 确认输出位置
4. 点"开始转码"，等进度条走完

转码完成后可以点"打开文件夹"直接找到成品。

## 从源码构建

需要 Go 1.27 或更高版本。Fyne 使用 CGO，因此本机需要 C 编译器：

| 平台 | 依赖 |
|---|---|
| macOS | Xcode Command Line Tools |
| Linux | `libgl1-mesa-dev`、`xorg-dev`、`libxkbcommon-dev` |
| Windows | MinGW-w64（TDM-GCC 或 MSYS2） |

```sh
# 本机运行
go run .

# 单元测试 + 真实转码集成测试
go test ./...

# 端到端自检（生成测试视频 → 转码 → 校验输出）
go run . --selftest
```

在 macOS 上交叉编译 Windows 版本：

```sh
brew install mingw-w64

CGO_ENABLED=1 GOOS=windows GOARCH=amd64 CC=x86_64-w64-mingw32-gcc \
  go build -ldflags "-H=windowsgui -s -w" -o FrameEase.exe .
```

生成带图标、版本信息和 FFmpeg 的完整绿色包：

```sh
packaging/fetch-ffmpeg.sh      # 下载并校验 Windows 版 FFmpeg（约 82 MB）
packaging/make-dist.sh 1.0.0   # 产出 dist/FrameEase-1.0.0-windows-amd64.zip
```

## 项目结构

```
main.go              程序入口，--selftest 与 --version
internal/ffx         引擎：定位 FFmpeg、探测媒体、构建参数、执行与进度解析
internal/preset      720p / 1080p 预设
internal/config      便携配置（损坏自动备份并恢复默认）
internal/ui          Fyne 界面、主题、中文文案与错误翻译
cmd/shot             离屏渲染界面为 PNG，用于评审与截图
packaging/           FFmpeg 下载锁定、打包脚本、许可证扫描
licenses/            本项目与全部第三方许可证全文
```

引擎（`internal/ffx`）不依赖任何 UI 包，可以单独测试、也可以被将来的命令行版本复用。

## 测试

- 单元测试覆盖参数生成、校验规则、进度解析、配置读写、FFmpeg 定位
- 集成测试用 `testsrc2` 合成素材跑真实转码，验证输出分辨率、时长、进度回调与取消清理
- `--selftest` 在目标机器上验证随包 FFmpeg 是否可用（CI 与 Windows 首次部署都用它）

## 许可证与法律

- 本项目以 **MIT** 许可证发布，版权归 hemingtsai 所有，见 [LICENSE](LICENSE)
- 随包 FFmpeg 为 **GPLv3** 构建，以独立进程调用，与主程序构成聚合关系，见 [NOTICE.md](NOTICE.md)
- GPL 要求的对应源码获取方式与三年书面承诺，见 [SOURCE-OFFER.md](SOURCE-OFFER.md)
- 全部第三方组件与许可证文本，见 [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md)
- 界面字体 Noto Sans SC 以 SIL OFL 1.1 授权

**隐私**：本软件不联网、不收集数据、不含遥测。

## 贡献

欢迎提 Issue 和 PR。提交前请阅读 [CONTRIBUTING.md](CONTRIBUTING.md)，代码需通过 `go vet ./...` 与 `go test ./...`。

## 常见问题

**Q：提示"找不到 FFmpeg"？**
A：确认解压完整，`ffmpeg\ffmpeg.exe` 与 `ffmpeg\ffprobe.exe` 存在。也可以手动指定 FFmpeg 所在文件夹。

**Q：转码很慢？**
A：软件编码（libx264）对 CPU 要求高。机器支持的话，在高级模式里换 `h264_nvenc`（NVIDIA）或 `h264_qsv`（Intel）会快很多。

**Q：Windows 提示"未知发布者"？**
A：压缩包没有代码签名证书，SmartScreen 会提示。可以核对 `SHA256SUMS` 里的哈希，或直接从源码构建。

**Q：会不会损坏原视频？**
A：不会。默认不覆盖、输出到新文件；即使覆盖也会先写临时文件再改名。
