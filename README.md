<!-- TEMPLATE (EN) BEGIN: BADGES -->

[![GitHub Workflow Status (branch)](https://img.shields.io/github/actions/workflow/status/yylego/kratos-wire/release.yml?branch=main&label=BUILD)](https://github.com/yylego/kratos-wire/actions/workflows/release.yml?query=branch%3Amain)
[![GoDoc](https://pkg.go.dev/badge/github.com/yylego/kratos-wire)](https://pkg.go.dev/github.com/yylego/kratos-wire)
[![Coverage Status](https://img.shields.io/coveralls/github/yylego/kratos-wire/main.svg)](https://coveralls.io/github/yylego/kratos-wire?branch=main)
[![Supported Go Versions](https://img.shields.io/badge/Go-1.26%2B-lightgrey.svg)](https://go.dev/)
[![GitHub Release](https://img.shields.io/github/release/yylego/kratos-wire.svg)](https://github.com/yylego/kratos-wire/releases)
[![Go Report Card](https://goreportcard.com/badge/github.com/yylego/kratos-wire)](https://goreportcard.com/report/github.com/yylego/kratos-wire)

<!-- TEMPLATE (EN) CLOSE: BADGES -->

# kratos-wire

Generate Wire injectors in Kratos apps with `go.work` active.

---

<!-- TEMPLATE (EN) BEGIN: LANGUAGE NAVIGATION -->

## CHINESE README

[中文说明](README.zh.md)

<!-- TEMPLATE (EN) CLOSE: LANGUAGE NAVIGATION -->

## Wire in Go workspaces

With `go.work` active, Google Wire can generate `wire_gen.go` on the first run. But when providers change and you run `go generate ./...`, Go rejects `-mod=mod` in workspace mode and leaves the injectors out of date.

```text
go: -mod may only be set to readonly or vendor when in workspace mode, but it is set to "mod"
	Remove the -mod flag to use the default readonly value,
	or set GOWORK=off to disable workspace mode.
cmd/demo1kratos/wire_gen.go:3: running "go": exit status 1
```

kratos-wire uses [Google Wire v0.7.0's generation code](https://github.com/google/wire/tree/v0.7.0/internal/wire) and emits a directive that lets `go generate ./...` update the injectors in workspace mode.

## Setup

Run this command and make sure `wirekratos` is on `PATH` in both development and CI.

```bash
go install github.com/yylego/kratos-wire/cmd/wirekratos@latest
```

## First run

Use `wire.NewSet` from `github.com/google/wire` to group providers and `wire.Build` to declare dependencies. Run this command at the app module root, replacing `./cmd/myapp` with the package that contains `wire.Build`.

```bash
wirekratos gen ./cmd/myapp
```

- To generate code in the current package, run `wirekratos gen`.
- To scan the entire module, run `wirekratos gen ./...`.
- To set build tags, run `wirekratos gen -tags prod ./cmd/myapp`. The generated directive keeps the tags.

## Regenerate code

`wirekratos` assembles the injectors and the generation directive before writing them to `wire_gen.go` in each target package. With no build tags, the directive looks like this.

```go
//go:generate wirekratos gen
```

Run this command at the app module root to pick up changes to providers and dependencies. Go resolves dependencies across modules using the active workspace.

```bash
go generate ./...
```

## Upstream maintenance

[Google confirms](https://github.com/google/wire/pull/434) that an automated process archived the repo due to lack of maintenance. The bundled Wire source retains its [Apache 2.0 license](internal/wire/LICENSE).

Before each release, check the archive status and upstream releases. If maintenance resumes, compare changes in `internal/wire`. If Wire gains workspace support, test a fresh run, rename a provider in a second module and repeat generation before deciding if the bundled code can be removed.

<!-- TEMPLATE (EN) BEGIN: STANDARD PROJECT FOOTER -->
<!-- VERSION 2025-11-25 03:52:28.131064 +0000 UTC -->

## 📄 License

MIT License - see [LICENSE](LICENSE).

---

## 💬 Contact & Feedback

Contributions are welcome! Report bugs, suggest features, and contribute code:

- 🐛 **Mistake reports?** Open an issue on GitHub with reproduction steps
- 💡 **Fresh ideas?** Create an issue to discuss
- 📖 **Documentation confusing?** Report it so we can improve
- 🚀 **Need new features?** Share the use cases to help us understand requirements
- ⚡ **Performance issue?** Help us optimize through reporting slow operations
- 🔧 **Configuration problem?** Ask questions about complex setups
- 📢 **Follow project progress?** Watch the repo to get new releases and features
- 🌟 **Success stories?** Share how this package improved the workflow
- 💬 **Feedback?** We welcome suggestions and comments

---

## 🔧 Development

New code contributions, follow this process:

1. **Fork**: Fork the repo on GitHub (using the webpage UI).
2. **Clone**: Clone the forked project (`git clone https://github.com/yourname/repo-name.git`).
3. **Navigate**: Navigate to the cloned project (`cd repo-name`)
4. **Branch**: Create a feature branch (`git checkout -b feature/xxx`).
5. **Code**: Implement the changes, with tests on the main use cases
6. **Testing**: (Golang project) Ensure tests pass (`go test ./...`) and follow Go code style conventions
7. **Documentation**: Update documentation to support client-facing changes
8. **Stage**: Stage changes (`git add .`)
9. **Commit**: Commit changes (`git commit -m "Add feature xxx"`)
10. **Push**: Push to the branch (`git push origin feature/xxx`).
11. **PR**: Open a merge request on GitHub (on the GitHub webpage) with detailed description.

Please ensure tests pass and include relevant documentation updates.

---

## 🌟 Support

Welcome to contribute to this project via submitting merge requests and reporting issues.

**Project Support:**

- ⭐ **Give GitHub stars** if this project helps you
- 🤝 **Share with teammates** and (golang) programming friends
- 📝 **Write tech blogs** about development tools and workflows - we provide content writing support
- 🌟 **Join the ecosystem** - committed to supporting open source and the (golang) development scene

**Have Fun Coding with this package!** 🎉🎉🎉

<!-- TEMPLATE (EN) CLOSE: STANDARD PROJECT FOOTER -->
