# 贡献指南

感谢你愿意花时间改进 FrameEase。

## 开发环境

- Go 1.27+
- C 编译器（macOS 用 Xcode CLT，Linux 用 gcc 与 X11 头文件，Windows 用 MinGW-w64）
- FFmpeg 与 ffprobe（测试用，任意 4.0 以上版本）

```sh
go test ./...
go vet ./...
go run . --selftest
```

## 提交之前

1. `gofmt -l .` 没有输出
2. `go vet ./...` 通过
3. `go test ./...` 通过（没有 FFmpeg 的机器会自动跳过集成测试）
4. 新增用户可见文案时，放进 `internal/ui/strings.go`，不要散落在控件里
5. 新增错误码时，同步更新 `internal/ui/errors.go` 的中文说明

## 提交信息

使用 [Conventional Commits](https://www.conventionalcommits.org/)：

```
feat(ffx): add two-pass encoding
fix(ui): keep the cancel button enabled while the encoder starts
docs: explain the GPL obligations of the bundled FFmpeg
```

## 开发者原创声明（DCO）

本项目不要求签署 CLA。每个提交需要包含 `Signed-off-by` 行，表示你确认有权按 MIT 许可证提交这段代码：

```sh
git commit -s -m "feat: ..."
```

## 许可证

你提交的代码将以 MIT 许可证发布。请勿提交来源不明或与 MIT 不兼容的代码（例如 GPL 代码片段）。
引入新的 Go 依赖时，请在 PR 中说明其许可证，并运行 `packaging/scan-licenses.sh` 更新清单。

## 报告问题

- 功能缺陷请附：系统版本、FrameEase 版本、复现步骤、`--selftest` 输出、转码日志（勾选"同时保存日志文件"后生成）
- 安全问题请按 [SECURITY.md](SECURITY.md) 私下报告，不要公开提交 Issue
