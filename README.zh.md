<!-- TEMPLATE (ZH) BEGIN: BADGES -->

[![GitHub Workflow Status (branch)](https://img.shields.io/github/actions/workflow/status/yylego/kratos-wire/release.yml?branch=main&label=BUILD)](https://github.com/yylego/kratos-wire/actions/workflows/release.yml?query=branch%3Amain)
[![GoDoc](https://pkg.go.dev/badge/github.com/yylego/kratos-wire)](https://pkg.go.dev/github.com/yylego/kratos-wire)
[![Coverage Status](https://img.shields.io/coveralls/github/yylego/kratos-wire/main.svg)](https://coveralls.io/github/yylego/kratos-wire?branch=main)
[![Supported Go Versions](https://img.shields.io/badge/Go-1.26%2B-lightgrey.svg)](https://go.dev/)
[![GitHub Release](https://img.shields.io/github/release/yylego/kratos-wire.svg)](https://github.com/yylego/kratos-wire/releases)
[![Go Report Card](https://goreportcard.com/badge/github.com/yylego/kratos-wire)](https://goreportcard.com/report/github.com/yylego/kratos-wire)

<!-- TEMPLATE (ZH) CLOSE: BADGES -->

# kratos-wire

在 Go 工作区（`go.work`）中为 Kratos 应用生成 Wire 依赖注入代码。

---

<!-- TEMPLATE (ZH) BEGIN: LANGUAGE NAVIGATION -->

## 英文文档

[ENGLISH README](README.md)

<!-- TEMPLATE (ZH) CLOSE: LANGUAGE NAVIGATION -->

## Go 工作区中的 Wire

启用 `go.work` 时，首次运行 Google Wire 可以生成 `wire_gen.go`。但修改构造函数后再执行 `go generate ./...`，Go 会提示工作区模式不支持 `-mod=mod`，注入代码仍停留在上一次生成的版本。

```text
go: -mod may only be set to readonly or vendor when in workspace mode, but it is set to "mod"
	Remove the -mod flag to use the default readonly value,
	or set GOWORK=off to disable workspace mode.
cmd/demo1kratos/wire_gen.go:3: running "go": exit status 1
```

kratos-wire 复用 [Google Wire v0.7.0 的生成源码](https://github.com/google/wire/tree/v0.7.0/internal/wire)，生成时直接写入适用于工作区的指令，后续执行 `go generate ./...` 即可更新注入代码。

## 安装

安装命令后，确保开发机和 CI 都能从 `PATH` 找到 `wirekratos`。

```bash
go install github.com/yylego/kratos-wire/cmd/wirekratos@latest
```

## 首次生成

应用使用 `github.com/google/wire` 的 `wire.NewSet` 组织构造函数，用 `wire.Build` 声明依赖。在应用模块根目录执行以下命令，把 `./cmd/myapp` 换成包含 `wire.Build` 的包路径。

```bash
wirekratos gen ./cmd/myapp
```

- 只生成当前包的代码，运行 `wirekratos gen`。
- 扫描整个模块，运行 `wirekratos gen ./...`。
- 指定构建标签，运行 `wirekratos gen -tags prod ./cmd/myapp`。生成指令会保留标签。

## 更新生成代码

`wirekratos` 在内存中生成依赖注入代码，将代码和生成指令一起写进对应包的 `wire_gen.go`。未指定构建标签时，指令如下。

```go
//go:generate wirekratos gen
```

修改构造函数或依赖关系后，在应用模块根目录执行以下命令。Go 会按当前工作区配置解析各模块的依赖。

```bash
go generate ./...
```

## 上游维护

[上游维护者](https://github.com/google/wire/pull/434)确认仓库因无人维护而自动归档。随项目分发的 Wire 源码沿用 [Apache 2.0 许可](internal/wire/LICENSE)。

每次发版前检查上游归档状态和正式版本。若上游恢复维护，先比对 `internal/wire` 的变化。若官方已支持工作区，用两个模块验证首次生成、跨模块构造函数改名和重复生成，再决定是否移除这份源码。

<!-- TEMPLATE (ZH) BEGIN: STANDARD PROJECT FOOTER -->
<!-- VERSION 2025-11-25 03:52:28.131064 +0000 UTC -->

## 📄 许可证类型

MIT 许可证 - 详见 [LICENSE](LICENSE)。

---

## 💬 联系与反馈

非常欢迎贡献代码！报告 BUG、建议功能、贡献代码：

- 🐛 **问题报告？** 在 GitHub 上提交问题并附上重现步骤
- 💡 **新颖思路？** 创建 issue 讨论
- 📖 **文档疑惑？** 报告问题，帮助我们完善文档
- 🚀 **需要功能？** 分享使用场景，帮助理解需求
- ⚡ **性能瓶颈？** 报告慢操作，协助解决性能问题
- 🔧 **配置困扰？** 询问复杂设置的相关问题
- 📢 **关注进展？** 关注仓库以获取新版本和功能
- 🌟 **成功案例？** 分享这个包如何改善工作流程
- 💬 **反馈意见？** 欢迎提出建议和意见

---

## 🔧 代码贡献

新代码贡献，请遵循此流程：

1. **Fork**：在 GitHub 上 Fork 仓库（使用网页界面）
2. **克隆**：克隆 Fork 的项目（`git clone https://github.com/yourname/repo-name.git`）
3. **导航**：进入克隆的项目（`cd repo-name`）
4. **分支**：创建功能分支（`git checkout -b feature/xxx`）
5. **编码**：实现您的更改，并给主要用法写测试
6. **测试**：（Golang 项目）确保测试通过（`go test ./...`）并遵循 Go 代码风格约定
7. **文档**：面向用户的更改需要更新文档
8. **暂存**：暂存更改（`git add .`）
9. **提交**：提交更改（`git commit -m "Add feature xxx"`）
10. **推送**：推送到分支（`git push origin feature/xxx`）
11. **PR**：在 GitHub 上打开 Merge Request（在 GitHub 网页上）并提供详细描述

请确保测试通过并包含相关的文档更新。

---

## 🌟 项目支持

非常欢迎通过提交 Merge Request 和报告问题来贡献此项目。

**项目支持：**

- ⭐ **给予星标**如果项目对您有帮助
- 🤝 **分享项目**给团队成员和（golang）编程朋友
- 📝 **撰写博客**关于开发工具和工作流程 - 我们提供写作支持
- 🌟 **加入生态** - 致力于支持开源和（golang）开发场景

**祝你用这个包编程愉快！** 🎉🎉🎉

<!-- TEMPLATE (ZH) CLOSE: STANDARD PROJECT FOOTER -->
