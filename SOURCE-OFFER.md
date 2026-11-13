# 对应源码获取说明（GPL 合规）

Windows 版本随包分发的 FFmpeg 二进制以 **GPL-3.0-or-later** 授权。根据 GPLv3 第 6 条，我们在此提供对应源码（Corresponding Source）的获取方式。

## 随包的二进制

| 项目 | 值 |
|---|---|
| 构建 | [BtbN/FFmpeg-Builds](https://github.com/BtbN/FFmpeg-Builds)，变体 `win64-gpl-shared` |
| 上游版本 | FFmpeg n9.0（分支 9.0） |
| 构建日期 | 2026-11-12 |
| 下载地址 | https://github.com/BtbN/FFmpeg-Builds/releases/download/latest/ffmpeg-n9.0-latest-win64-gpl-shared-9.0.zip |
| SHA-256 | `dfde29675826fad6590da9f9cf9362dd05cc82a1a302a158a9130288bda8cbcf` |
| 构建配置 | 由 BtbN/FFmpeg-Builds 仓库中的 `scripts.d/` 脚本与对应变体参数决定（`--enable-gpl --enable-version3`，启用 libx264、libx265、libsvtav1、libvpx 等） |

## 对应源码

1. **FFmpeg 9.0 上游源码**：https://ffmpeg.org/releases/ffmpeg-9.0.tar.xz
   （官方 SHA-256 见 https://ffmpeg.org/releases/ 同目录）
2. **构建脚本**：https://github.com/BtbN/FFmpeg-Builds
   与上述构建日期对应的提交，包含完整的 `configure` 参数与补丁集。
3. **其他 GPL 组件**（libx264、libx265 等）：源码地址由上述构建脚本引用，均可在对应上游项目获取。

以上源码与原二进制完全对应；重新编译这些源码即可得到功能等价的二进制。

## 书面承诺

自本版本（1.0.0）发布之日起 **三年内**，任何持有本软件副本的个人或组织均可通过电子邮件索取上述对应源码的副本：

**hemingtsai@hotmail.com**

我们可提供下载链接，或以物理介质（U 盘/光盘）形式寄送，仅收取不超过介质与邮寄成本的费用。请在邮件中注明"FrameEase 源码请求"及所需版本。

---

*This written offer is made under section 6(b) of the GNU General Public License version 3, and is valid for three years from the release date of FrameEase 1.0.0.*
