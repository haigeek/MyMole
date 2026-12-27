# 贡献指南（Contributing）

感谢你对 MyMole 的关注与贡献！无论是反馈 Bug、完善文档还是提交代码，都非常欢迎。

## 开发环境要求

- **操作系统**：macOS（Apple Silicon `arm64` 或 Intel `amd64`）
- **Go 版本**：1.27.3 或更高版本
- **Mole**：与本机架构匹配的 Homebrew 稳定版 `brew install mole`（`homebrew/core`，兼容旧版 `tw93/tap/mole`）

## 快速开始

```sh
git clone https://github.com/haigeek/MyMole.git
cd MyMole

/bin/bash bundle-mole.sh  # 准备内置 Mole 资源（正式构建也会自动执行）
go tool mygo dev          # 启动带热重载的开发版本
```

## 项目架构与依赖规范

项目采用单向分层的 `internal/` 结构，新增代码请保持依赖无环：

```text
main.go                     # 入口：嵌入应用图标并调用 app.Run
internal/
├── platform/               # 底层 macOS / 跨平台能力（零内部依赖）
├── mole/                   # Mole 引擎封装、扫描器、应用信息与中文化（仅依赖 platform）
├── ui/                     # 主题、图标、任务调度与通用绘制组件（仅依赖 platform）
└── app/                    # 应用状态、页面视图、菜单栏托盘与面板（依赖 platform / mole / ui）
```

> 提示：在 `internal/app` 中引入 `github.com/haigeek/MyMole/internal/ui` 时，请使用 `kit` 别名（`kit "github.com/haigeek/MyMole/internal/ui"`），以区分 MyGo 的 `ui` 包。

## 本地校验

提交 Pull Request 前，请确保以下命令通过：

```sh
go vet ./...
go test ./...
go test -tags trayintegration ./internal/app -run '^$'
go build .
```

如果你修改了界面布局或交互，建议补充或更新 `internal/app/view_test.go`（或对应包的测试），并在 PR 中附上日间 / 夜间模式截图。

## 提交规范

- 每个 PR 尽量聚焦单一问题或功能，保持改动清晰可控。
- 避免提交本地构建产物（`build/`、`.mygo/`、`resources/darwin-*/mole-runtime/` 等已在 `.gitignore` 中排除）。
- 涉及清理、删除或管理员提权的改动，请务必说明保护规则与边界测试。
- 使用 `git` 提交前建议确认已运行 `gofmt`。
