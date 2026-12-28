<div align="center">
  <img src="resources/icon.png" width="96" alt="MyMole 图标" />
  <h1>MyMole</h1>
  <p>简洁的中文 macOS 系统维护工具 · 基于 Mole 与 MyGo</p>
  <p>
    <img src="https://img.shields.io/badge/platform-macOS-111827?logo=apple&logoColor=white" alt="macOS" />
    <img src="https://img.shields.io/badge/UI-MyGo%20原生-24569A" alt="MyGo 原生 UI" />
    <img src="https://img.shields.io/badge/Mole-内置引擎-0B6B76" alt="内置 Mole 引擎" />
    <img src="https://img.shields.io/badge/Go-1.27.3%2B-00ADD8?logo=go&logoColor=white" alt="Go 1.27.3+" />
    <a href="https://github.com/haigeek/MyMole/releases"><img src="https://img.shields.io/github/v/release/haigeek/MyMole?label=Release&color=167A54" alt="GitHub Release" /></a>
    <a href="LICENSE"><img src="https://img.shields.io/badge/License-MIT-blue" alt="MIT License" /></a>
  </p>
</div>

**MyMole** 是开源命令行清理工具 [Mole](https://github.com/tw93/Mole) 的原生 macOS 桌面应用：界面基于 [MyGo](https://github.com/egoist/mygo) 编写、GPU 原生绘制，**无 WebView、无前端构建**，开箱内置 Mole 运行时，无需另行安装 Homebrew 或后台常驻服务。

## 为什么叫 MyMole？

- **My Mole（我的 Mole）**：比命令行更直观的图形化 Mole——先预览、再勾选、确认后执行。
- **MyGo + Mole（双引擎驱动）**：`My` 来自 **MyGo**，驱动原生 UI、窗口与菜单栏能力；`Mole` 驱动系统清理、优化与状态诊断。

### 特性亮点

- **原生体验**：跟随系统外观或手动切换日间 / 夜间，内置科技蓝、极简黑白、青瓷青、暖陶橘 4 套强调色主题。
- **安全可控**：清理、优化、卸载前均二次确认；与 Mole CLI 共用白名单（`~/.config/mole/whitelist`）与保护规则，单条路径支持移入废纸篓或一键撤销白名单。
- **专项清理**：除常规系统垃圾外，内置项目构建产物、旧安装包及 AI 工具缓存 / 旧会话专项清理。
- **轻量流畅**：后台任务不阻塞界面，趋势图与日志局部刷新，支持快捷键 `⌘1`–`⌘6` 快速切换页面。

## 界面预览

以下为实机运行截图（MacBook Air M3 · macOS 27 · Mole 1.33.0）：

![系统清理 · 日间主题](docs/screenshots/clean-light.png)

| 概览 · 日间主题 | 系统监控 · 夜间主题 |
| --- | --- |
| ![概览界面实机截图](docs/screenshots/overview-light.png) | ![系统监控实机截图](docs/screenshots/monitor-dark.png) |

## 核心功能

| 页面 | 数据来源 | 主要能力 |
| --- | --- | --- |
| **概览** | `mole status --json` | 健康评分雷达环与影响因素诊断、快速扫描入口、磁盘 / 内存 / CPU 摘要及可折叠本机详情 |
| **系统清理** | `mole clean` + 内置扫描器 | 4 个子页签：<br>• **系统垃圾**：dry-run 预览、分类与二级目录展开、临时排除与永久白名单（支持撤销）、单条移入废纸篓、复制清理清单、可选管理员系统级缓存清理<br>• **项目产物**：扫描 `node_modules`、`target`、`.next`、`Pods`、`DerivedData` 等构建产物<br>• **旧安装包**：扫描 `.dmg`、`.pkg`、`.mpkg`、`.iso`、`.xip` 安装包<br>• **AI 工具**：按工具分组清理 Codex、Pi、Antigravity (AGY)、Claude、Cursor、OpenCode、Gemini CLI 及本地模型的缓存、日志、旧会话与残留 Worktree，自动保护记忆、技能、规则、提示词、MCP 与认证配置 |
| **应用管理** | 应用扫描 + Mole 卸载引擎 | 已安装应用搜索与按大小 / 名称排序、卸载前关联残留预览、批量卸载与受限应用管理员权限重试；支持管理用户级 LaunchAgent / 查看系统级 LaunchDaemon 启动项 |
| **系统优化** | `mole optimize` | 按「网络与连接」「界面与桌面缓存」「系统性能与搜索」「配置与权限维护」4 大模块逐项执行；内置**保持亮屏**与**清洁屏幕**实用工具 |
| **磁盘分析** | `mole analyze --json` | 可交互矩形树（Treemap）+ 占比列表、面包屑逐层下钻、超过 1 年未修改的冷文件标识，支持 Finder 定位、快速查看与移入废纸篓 |
| **系统监控** | `mole status --json` | 每 2 秒自动刷新 CPU 核心 / 负载、内存与交换分区、磁盘 IO、网络速率、电池功耗与温度趋势；支持高占用进程搜索与终止 |

### 菜单栏与温度监控

- **状态面板**：左键点击菜单栏图标查看 CPU、GPU、内存、磁盘、网络、温度、电池与高占用进程；点击进程可跳转至系统监控页并自动填入筛选条件。面板打开时每 2 秒刷新。
- **快捷工具**：右键菜单提供清洁屏幕（按 `Esc` 退出）、系统设置直达、活动监视器，以及按物理磁盘合并分区的**外接磁盘安全弹出**。
- **保持常亮**：支持 1 / 2 / 4 / 8 / 12 小时或不限时，可选择仅保持系统唤醒或同时保持屏幕常亮，与系统优化页开关实时同步。
- **窗口驻留**：菜单栏可用时，关闭主窗口（`⌘W`）仅隐藏窗口；`⌘Q` 退出并释放常亮电源断言。
- **温度补采**：优先采用 Mole 读数，在 M3 / M4 系列上通过 AppleSMC 只读补采缺失的 CPU / GPU 温度（无需 `sudo`）。80°C 起提示偏热，95°C 起提示高温。

> [!IMPORTANT]
> 清理、优化与卸载逻辑直接复用 Mole 自身的引擎函数，而非重写删除流程。默认操作以非交互用户态运行；涉及系统级缓存清理或受限应用卸载时，仅在用户显式勾选或点击重试后，才会通过 macOS 原生管理员授权对话框执行。

## 安装与使用

1. 前往 [GitHub Releases](https://github.com/haigeek/MyMole/releases) 下载与芯片匹配的 DMG（Apple Silicon 选 `arm64`，Intel 选 `amd64`），打开后将 `MyMole.app` 拖入「应用程序」。
2. 应用仅运行包内 `Contents/Resources/mole-runtime/` 中内置的 Mole，不会调用系统里另行安装的版本。
3. **关于首次打开提示**：当前发布包使用临时（ad-hoc）签名，尚未完成 Developer ID 签名与 Apple 公证。若 macOS 提示“无法验证开发者”或“已损坏”，可在「系统设置 → 隐私与安全性」中选择「仍要打开」，或在终端执行：
   ```sh
   xattr -dr com.apple.quarantine /Applications/MyMole.app
   ```
4. **完全磁盘访问权限（可选）**：若需完整扫描 Safari、邮件、废纸篓等受 TCC 保护的目录，可在系统清理页按提示前往系统设置授权。

## 从源码构建

环境要求：macOS、Go **1.27.3+**，以及与目标架构匹配的 Mole（优先使用 Homebrew 稳定版 `brew install mole`（`homebrew/core`，兼容旧版 `tw93/tap/mole`）；未安装 Homebrew Mole 时自动回退官方 install.sh 手动安装目录 `~/.config/mole`；本地已验证 1.33.0，CI 会安装并打包当前最新稳定版）。

```sh
git clone https://github.com/haigeek/MyMole.git
cd MyMole

/bin/bash bundle-mole.sh  # 准备内置 Mole 资源（正式打包会自动执行）
go tool mygo dev          # 启动带热重载的开发版本
go test ./...             # 运行单元测试与视图测试（无需窗口）
go tool mygo build        # 打包 MyMole.app 与 DMG 到 build/
```

> 提示：若首次拉取 Go 依赖较慢，可设置 `GOPROXY=https://goproxy.cn,direct`。

### 目录结构

```text
.
├── main.go                 # 入口（嵌入应用图标并启动 app.Run）
├── mygo.json               # MyGo 应用与打包配置
├── bundle-mole.sh          # 从 Homebrew 稳定版或手动安装目录收集并打包内置 Mole
├── resources/              # 应用图标与构建期生成的 mole-runtime（已 gitignore）
├── docs/screenshots/       # README 实机截图
└── internal/
    ├── platform/           # 底层 macOS / 跨平台能力（命令执行、权限、白名单、启动项、卷与弹出、SMC 温度、GPU 读取）
    ├── mole/               # Mole 引擎封装（clean / optimize / analyze / status / uninstall）、扫描器、应用列表与中文化
    ├── ui/                 # 主题、图标、后台任务调度与通用绘制组件（雷达环、趋势图、矩形树）
    └── app/                # 应用状态、6 个功能页面、菜单栏托盘与状态面板
```

## 已知限制

- 仅支持 macOS（Apple Silicon `arm64` 与 Intel `amd64`）。
- 当前发布包使用临时（ad-hoc）签名，尚未配置 Developer ID 签名与 Apple 公证。
- 受 SIP / 系统保护的路径以及运行中应用正在占用的缓存会在清理时自动跳过。
- 硬件未提供温度或 GPU 使用率传感器时显示「—」；趋势采样中断处不做跨缺口连线。

## 致谢与反馈

- 核心清理与系统状态引擎：[Mole](https://github.com/tw93/Mole)（MIT License）
- 原生桌面框架：[MyGo](https://github.com/egoist/mygo)（MIT License）
- 更多依赖与第三方许可请见 [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md)。

遇到问题或有功能建议，欢迎前往 [GitHub Issues](https://github.com/haigeek/MyMole/issues) 反馈；参与开发请阅读 [CONTRIBUTING.md](CONTRIBUTING.md)；安全漏洞请通过 [SECURITY.md](SECURITY.md) 中的私密渠道报告。

## 开源协议

本项目采用 [MIT License](LICENSE) 开源。
