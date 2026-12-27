package mole

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
)

// cleanItemTranslations 把 mole 输出中常见的清理项名称翻译为中文，未收录的保持原文。
var cleanItemTranslations = map[string]string{
	"User app cache":                  "用户应用缓存",
	"User app logs":                   "用户应用日志",
	"Trash":                           "废纸篓",
	"Saved application states":        "已保存的应用状态",
	"Wallpaper aerials thumbnails":    "壁纸缩略图",
	"Chrome cache":                    "Chrome 缓存",
	"GoogleUpdater CRX cache":         "GoogleUpdater 扩展缓存",
	"GoogleUpdater old files":         "GoogleUpdater 旧文件",
	"Edge cache":                      "Edge 缓存",
	"Edge old versions":               "Edge 旧版本",
	"Edge updater old versions":       "Edge 更新器旧版本",
	"Firefox cache":                   "Firefox 缓存",
	"Safari cache":                    "Safari 缓存",
	"npm cache":                       "npm 缓存",
	"npm cache directory":             "npm 缓存目录",
	"npm npx cache":                   "npx 缓存",
	"npm logs":                        "npm 日志",
	"pnpm cache":                      "pnpm 缓存",
	"Orphaned pnpm store":             "孤立的 pnpm 存储",
	"pip cache":                       "pip 缓存",
	"uv cache":                        "uv 缓存",
	"Go build cache":                  "Go 构建缓存",
	"Go module cache":                 "Go 模块缓存",
	"Homebrew cache":                  "Homebrew 缓存",
	"Xcode DerivedData":               "Xcode 派生数据",
	"Xcode cache":                     "Xcode 缓存",
	"Zsh completion cache":            "Zsh 补全缓存",
	"less history":                    "less 历史记录",
	"Application Support logs/caches": "应用支持日志/缓存",
	"iOS device backups":              "iOS 设备备份",
	"Time Machine local snapshots":    "Time Machine 本地快照",
	"Docker storage":                  "Docker 存储",
	"Font cache":                      "字体缓存",
	"QuickLook thumbnails":            "QuickLook 缩略图",
	"Mail downloads":                  "邮件下载附件",
}

// TranslateCleanLabel 翻译清理项名称，支持 “Orphaned WebKit: xxx” 之类的前缀。
func TranslateCleanLabel(label string) string {
	if v, ok := cleanItemTranslations[label]; ok {
		return v
	}
	for _, prefix := range []string{"Orphaned WebKit: ", "Orphaned HTTP: ", "Orphaned Cache: ", "Orphaned Logs: "} {
		if strings.HasPrefix(label, prefix) {
			return "残留数据：" + strings.TrimPrefix(label, prefix)
		}
	}
	if strings.HasPrefix(label, "Orphaned ") {
		return "残留数据：" + strings.TrimPrefix(label, "Orphaned ")
	}
	return label
}

// optimizeTaskTranslations 翻译优化任务名称。
var optimizeTaskTranslations = map[string]string{
	"DNS & Spotlight Check":      "DNS 与 Spotlight 检查",
	"Finder Cache Refresh":       "Finder 缓存刷新",
	"App State Cleanup":          "应用状态清理",
	"Broken Config Repair":       "损坏配置修复",
	"Network Cache Refresh":      "网络缓存刷新",
	"Database Optimization":      "数据库优化",
	"LaunchServices Repair":      "LaunchServices 修复",
	"Font Cache Rebuild":         "字体缓存重建",
	"Dock Refresh":               "Dock 刷新",
	"Memory Optimization":        "内存优化",
	"Network Stack Refresh":      "网络栈刷新",
	"Permission Repair":          "权限修复",
	"Bluetooth Refresh":          "蓝牙刷新",
	"Spotlight Optimization":     "Spotlight 优化",
	"Homebrew Health Check":      "Homebrew 健康检查",
	"Brew Health Check":          "Homebrew 健康检查",
	"Touch ID Check":             "Touch ID 检查",
	"Git Config Check":           "Git 配置检查",
	"System Health Check":        "系统健康检查",
	"Cache Refresh":              "缓存刷新",
	"Startup Items Check":        "启动项检查",
	"Disk Permissions Check":     "磁盘权限检查",
	"Preference Files Check":     "偏好设置文件检查",
	"System Logs Cleanup":        "系统日志清理",
	"Diagnostic Reports Cleanup": "诊断报告清理",
}

// optimizeDetailTranslations 翻译优化任务下的说明文字。
var optimizeDetailTranslations = map[string]string{
	"DNS cache flushed":                                       "DNS 缓存已刷新",
	"DNS cache already refreshed":                             "DNS 缓存已是最新",
	"Spotlight index verified":                                "Spotlight 索引已校验",
	"Spotlight index already optimal":                         "Spotlight 索引已是最佳状态",
	"QuickLook thumbnails refreshed":                          "QuickLook 缩略图已刷新",
	"Icon services cache rebuilt":                             "图标服务缓存已重建",
	"App saved states optimized":                              "应用保存状态已优化",
	"All preference files valid":                              "所有偏好设置文件正常",
	"mDNSResponder already restarted":                         "mDNSResponder 已重启",
	"All databases already optimized":                         "数据库均已优化",
	"LaunchServices repaired":                                 "LaunchServices 已修复",
	"File associations refreshed":                             "文件关联已刷新",
	"Font cache cleared":                                      "字体缓存已清理",
	"System will rebuild font database automatically":         "系统会自动重建字体数据库",
	"Dock refreshed":                                          "Dock 已刷新",
	"Inactive memory released":                                "非活跃内存已释放",
	"System responsiveness improved":                          "系统响应速度已提升",
	"Network routing table refreshed":                         "网络路由表已刷新",
	"ARP cache cleared":                                       "ARP 缓存已清理",
	"User directory permissions repaired":                     "用户目录权限已修复",
	"File access issues resolved":                             "文件访问问题已解决",
	"Bluetooth devices may disconnect briefly during refresh": "刷新期间蓝牙设备可能短暂断开",
	"Bluetooth module restarted":                              "蓝牙模块已重启",
	"Connectivity issues resolved":                            "连接问题已解决",
	"Nothing to optimize":                                     "无需优化",
	"All checks passed":                                       "所有检查通过",
	"All clear":                                               "一切正常",
	"Refresh DNS cache & verify Spotlight status":             "刷新 DNS 缓存并检查 Spotlight 索引状态",
	"Refresh QuickLook thumbnails & icon services cache":      "刷新快速预览缩略图与系统图标服务缓存",
	"Remove old saved application states (30+ days)":          "清理超过 30 天未使用的已保存应用窗口状态",
	"Fix corrupted preferences files":                         "检测并修复损坏的偏好设置（plist）文件",
	"Optimize DNS cache & restart mDNSResponder":              "刷新 DNS 缓存并重启 mDNSResponder 服务",
	"Compress SQLite databases for Mail, Safari & Messages (skips if apps are running)": "压缩邮件、Safari 与信息数据库（应用运行时自动跳过）",
	"Repair \"Open with\" menu & file associations":                                     "修复访达“打开方式”菜单重复项与文件关联",
	"Rebuild font database to fix rendering issues (skips if browsers are running)":     "重建字体数据库修复渲染异常（浏览器运行时自动跳过）",
	"Fix broken icons and visual glitches in the Dock":                                  "刷新程序坞以修复图标异常或显示错位",
	"Release inactive memory to improve system responsiveness":                          "释放非活跃内存以提升系统响应速度",
	"Flush routing table and ARP cache to resolve network issues":                       "刷新路由表与 ARP 缓存以排查网络异常",
	"Fix user directory permission issues":                                              "检查并修复用户目录常见权限异常",
	"Restart Bluetooth module to fix connectivity (skips if in use)":                    "重启蓝牙模块修复连接异常（设备使用中自动跳过）",
	"Rebuild index if search is slow (smart detection)":                                 "智能检测并在搜索卡顿时重建 Spotlight 索引",
}

// TranslateOptimizeTask 翻译优化任务名称。
func TranslateOptimizeTask(name string) string {
	if v, ok := optimizeTaskTranslations[name]; ok {
		return v
	}
	return name
}

// TranslateOptimizeDetail 翻译优化任务说明文字。
func TranslateOptimizeDetail(d string) string {
	if v, ok := optimizeDetailTranslations[d]; ok {
		return v
	}
	if strings.Contains(d, "already optimized") || strings.Contains(d, "already optimal") {
		return "已是最佳状态"
	}
	if strings.HasSuffix(d, " refreshed") {
		return strings.TrimSuffix(d, " refreshed") + " 已刷新"
	}
	if strings.HasSuffix(d, " repaired") {
		return strings.TrimSuffix(d, " repaired") + " 已修复"
	}
	return d
}

var reOptSystem = regexp.MustCompile(`(\d+)/(\d+) GB RAM \| (\d+)/(\d+) GB Disk \| Uptime (.+)`)

// TranslateSystemSummary 把 optimize 输出的系统摘要转换为中文。
func TranslateSystemSummary(s string) string {
	m := reOptSystem.FindStringSubmatch(s)
	if m == nil {
		return s
	}
	return fmt.Sprintf("内存 %s/%s GB · 磁盘 %s/%s GB · 已运行 %s", m[1], m[2], m[3], m[4], m[5])
}

// TranslateHealthMsg 翻译健康评分说明。
func TranslateHealthMsg(msg string) string {
	if msg == "" {
		return ""
	}
	replacements := [][2]string{
		{"Excellent", "优秀"},
		{"Good", "良好"},
		{"Fair", "一般"},
		{"Poor", "较差"},
		{"Critical", "告警"},
		{"Restart Recommended", "建议重启"},
		{"Restart", "重启"},
		{"Healthy", "健康"},
		{"Normal", "正常"},
		{"Running Smoothly", "运行顺畅"},
		{"Everything OK", "一切正常"},
		{"High Memory Usage", "内存占用偏高"},
		{"Low Disk Space", "磁盘空间不足"},
		{"High CPU Usage", "CPU 占用偏高"},
		{"High Temperature", "温度偏高"},
	}
	out := msg
	for _, r := range replacements {
		out = strings.ReplaceAll(out, r[0], r[1])
	}
	out = strings.ReplaceAll(out, ": ", "：")
	out = strings.ReplaceAll(out, ", ", "，")
	return out
}

// TranslateBatteryStatus 翻译电池状态。
func TranslateBatteryStatus(status string) string {
	switch strings.ToLower(status) {
	case "charging":
		return "充电中"
	case "finishing":
		return "即将充满"
	case "charged", "full":
		return "已充满"
	case "discharging":
		return "放电中"
	case "ac attached":
		return "已连接电源"
	case "":
		return "未知"
	default:
		return status
	}
}

// TranslateBatteryHealth 翻译电池健康度。
func TranslateBatteryHealth(health string) string {
	switch strings.ToLower(health) {
	case "normal":
		return "正常"
	case "good":
		return "良好"
	case "service", "service recommended":
		return "建议维修"
	case "replace", "replace soon":
		return "建议更换"
	case "":
		return "未知"
	default:
		return health
	}
}

// FormatCount 给整数加上千位分隔符。
func FormatCount(n int64) string {
	neg := n < 0
	if neg {
		n = -n
	}
	s := fmt.Sprintf("%d", n)
	var b strings.Builder
	for i, ch := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(ch)
	}
	if neg {
		return "-" + b.String()
	}
	return b.String()
}

// CleanPathDesc 描述清理路径对应的中文标题与提示。
type CleanPathDesc struct {
	Title string
	Hint  string
}

var exactCleanPathDescs = map[string]CleanPathDesc{
	"~/library/caches":                         {"用户应用缓存", "各应用产生的临时缓存，清理后按需自动重建"},
	"~/library/logs":                           {"用户应用日志", "应用运行产生的历史日志文件，可安全清理"},
	"~/library/saved application state":        {"已保存的应用状态", "应用退出时记录的窗口位置与恢复状态"},
	"~/library/logs/diagnosticreports":         {"崩溃与诊断报告", "应用崩溃转储与诊断日志，可安全清理"},
	"~/library/developer/xcode/deriveddata":    {"Xcode 派生数据", "编译索引与中间产物，下次构建时重新生成"},
	"~/library/developer/xcode/archives":       {"Xcode 打包归档", "历史发布归档包，含调试符号，删除前请确认"},
	"~/library/developer/coresimulator/caches": {"iOS 模拟器缓存", "模拟器运行时缓存，清理后自动重建"},
	"~/.npm":               {"npm 包缓存", "Node.js 包管理器缓存，清理后按需重新下载"},
	"~/.npm/_npx":          {"npx 临时包缓存", "通过 npx 临时下载执行的工具包缓存"},
	"~/.pnpm-store":        {"pnpm 内容存储", "pnpm 全局硬链接包存储，清理后按需重新下载"},
	"~/library/pnpm/store": {"pnpm 内容存储", "pnpm 全局硬链接包存储，清理后按需重新下载"},
	"~/.bun/install/cache": {"Bun 安装缓存", "Bun 包管理器下载缓存，清理后按需重新下载"},
	"~/.cargo/registry":    {"Cargo 依赖缓存", "Rust crate 索引与源码缓存，清理后按需重新下载"},
	"~/.gradle/caches":     {"Gradle 构建缓存", "Java / Android 依赖与构建缓存"},
	"~/.m2/repository":     {"Maven 本地仓库", "Java 项目依赖包缓存，清理后重新构建会拉取"},
	"~/.zsh_sessions":      {"Zsh 终端会话", "Terminal 保存的历史会话恢复记录"},
	"~/.zcompdump":         {"Zsh 补全缓存", "Shell 命令自动补全缓存，启动时自动重建"},
	"~/.lesshst":           {"less 搜索历史", "终端分页器 less 的历史搜索记录"},
}

var baseCleanPathDescs = map[string]CleanPathDesc{
	"jetbrains":                      {"JetBrains IDE 缓存", "IntelliJ / GoLand / WebStorm 等索引与构建缓存"},
	"yarn":                           {"Yarn 依赖包缓存", "前端包管理器离线缓存，清理后按需重新下载"},
	"go-build":                       {"Go 构建缓存", "Go 编译器生成的中间产物缓存"},
	"ms-playwright":                  {"Playwright 浏览器缓存", "自动化测试使用的无头浏览器二进制文件"},
	"ms-playwright-mcp":              {"Playwright MCP 缓存", "MCP 浏览器工具下载的运行时文件"},
	"pip":                            {"pip 包缓存", "Python 包安装下载缓存"},
	"uv":                             {"uv 包缓存", "Python 包管理器 uv 的离线缓存"},
	"homebrew":                       {"Homebrew 下载缓存", "brew 安装与更新遗留的下载包缓存"},
	"cocoapods":                      {"CocoaPods 缓存", "iOS / macOS 依赖库本地下载缓存"},
	"node-gyp":                       {"node-gyp 编译缓存", "Node 原生模块编译所需的头文件缓存"},
	"typescript":                     {"TypeScript 缓存", "编辑器类型检查与语言服务缓存"},
	"cypress":                        {"Cypress 测试缓存", "端到端测试工具运行时与二进制缓存"},
	"electron":                       {"Electron 下载缓存", "桌面框架预编译二进制包缓存"},
	"prisma":                         {"Prisma 引擎缓存", "数据库 ORM 工具下载的查询引擎缓存"},
	"huggingface":                    {"Hugging Face 模型缓存", "本地下载的模型权重与数据集缓存"},
	"com.google.antigravity":         {"Antigravity (AGY) 缓存", "AI 编程工具产生的临时缓存文件"},
	"cursor":                         {"Cursor 编辑器缓存", "AI 代码编辑器临时缓存与渲染数据"},
	"com.anthropic.claudefordesktop": {"Claude 桌面版缓存", "Claude 客户端临时缓存文件"},
	"claude":                         {"Claude 客户端缓存", "Claude 相关应用或命令行缓存"},
	"com.microsoft.vscode":           {"VS Code 缓存", "编辑器扩展与更新临时缓存"},
	"orbstack":                       {"OrbStack 缓存", "轻量容器与虚拟机临时缓存"},
	"docker":                         {"Docker 缓存", "容器客户端临时缓存文件"},
	"googleupdater":                  {"Google 更新器缓存", "Chrome 等应用自动更新下载残留"},
	"google":                         {"Google 应用缓存", "Google 系列应用产生的本地缓存"},
	"microsoft edge":                 {"Microsoft Edge 缓存", "浏览器网页与脚本缓存"},
	"firefox":                        {"Firefox 缓存", "浏览器网页与脚本缓存"},
	"com.apple.safari":               {"Safari 缓存", "浏览器网页与资源缓存"},
	"arc":                            {"Arc 浏览器缓存", "浏览器网页与脚本缓存"},
	"bravesoftware":                  {"Brave 浏览器缓存", "浏览器网页与脚本缓存"},
	"quark":                          {"夸克应用缓存", "夸克桌面端或浏览器本地缓存"},
	"com.tencent.xinwechat":          {"微信缓存", "桌面版微信产生的临时缓存文件"},
	"wechat":                         {"微信缓存", "桌面版微信产生的临时缓存文件"},
	"com.tencent.weworkmac":          {"企业微信缓存", "企业微信产生的临时缓存文件"},
	"com.tencent.workbuddy":          {"WorkBuddy 缓存", "办公助手产生的本地缓存文件"},
	"com.bytedance.macos.feishu":     {"飞书缓存", "飞书客户端产生的临时缓存文件"},
	"lark":                           {"飞书 / Lark 缓存", "客户端产生的临时缓存文件"},
	"com.alibaba.dingtalkmac":        {"钉钉缓存", "钉钉客户端产生的临时缓存文件"},
	"dingtalk":                       {"钉钉缓存", "钉钉客户端产生的临时缓存文件"},
	"com.spotify.client":             {"Spotify 缓存", "音乐流媒体离线播放缓存"},
	"spotify":                        {"Spotify 缓存", "音乐流媒体离线播放缓存"},
	"com.figma.desktop":              {"Figma 缓存", "设计工具本地渲染与字体缓存"},
	"figma":                          {"Figma 缓存", "设计工具本地渲染与字体缓存"},
	"notion":                         {"Notion 缓存", "笔记客户端本地页面与资源缓存"},
	"slack":                          {"Slack 缓存", "团队协作客户端消息与媒体缓存"},
	"discord":                        {"Discord 缓存", "语音与社区客户端临时缓存"},
	"telegram":                       {"Telegram 缓存", "即时通讯客户端媒体临时缓存"},
	"raycast":                        {"Raycast 缓存", "启动器插件与图标临时缓存"},
}

// DescribeCleanPath 返回确定可识别清理目录的中文标题与简短说明。
// 未收录的路径返回空字符串，不猜测用途。
func DescribeCleanPath(absPath string) (title, hint string) {
	raw := strings.TrimSpace(absPath)
	if raw == "" {
		return "", ""
	}
	clean := filepath.Clean(raw)
	lowFull := strings.ToLower(filepath.ToSlash(clean))
	lowShort := strings.TrimSuffix(strings.ToLower(filepath.ToSlash(ShortenHomePath(clean))), "/")
	base := strings.ToLower(filepath.Base(clean))

	// 1. 精确匹配的常见顶层路径
	if d, ok := exactCleanPathDescs[lowShort]; ok {
		return d.Title, d.Hint
	}

	// 2. 高置信度后缀与目录结构规则
	switch {
	case strings.HasSuffix(base, "-updater") || strings.HasSuffix(base, ".shipit") || strings.Contains(lowFull, "-updater/"):
		return "更新安装包残留", "应用自动更新遗留的临时安装包，可安全清理"
	case strings.Contains(lowFull, "/frameworks/") && strings.Contains(lowFull, "/versions/"):
		return "应用旧版本残留", "升级后遗留的旧版本运行时文件"
	case strings.Contains(lowFull, "crashreporter") || strings.Contains(lowFull, "diagnosticreports"):
		return "崩溃与诊断报告", "应用崩溃转储与诊断日志，可安全清理"
	case strings.HasSuffix(base, ".savedstate"):
		return "应用窗口状态", "退出时保存的窗口恢复记录"
	case base == "gpucache" || base == "dawngraphitecache" || base == "dawnwebgpucache":
		return "GPU 图形渲染缓存", "硬件加速渲染缓存，清理后自动重建"
	case base == "code cache" || base == "cacheddata":
		return "应用脚本编译缓存", "字节码编译缓存，清理后自动重建"
	}

	// 3. 常见开发工具、AI 工具、浏览器及 Mac 应用缓存目录
	if strings.HasSuffix(lowShort, "/google/chrome") {
		return "Chrome 浏览器缓存", "浏览器网页与脚本缓存"
	}
	if strings.HasPrefix(base, "com.quark.") {
		return "夸克应用缓存", "夸克桌面端或浏览器本地缓存"
	}
	if d, ok := baseCleanPathDescs[base]; ok {
		return d.Title, d.Hint
	}

	// 4. 未识别路径保持原样
	return "", ""
}

// HealthFactor 描述一项影响系统健康评分的关键指标。
type HealthFactor struct {
	Label  string
	Severe bool
}

// HealthScoreFactors 根据 StatusReport 提取最多 3 条可解释的健康分影响因素。
func HealthScoreFactors(rep *StatusReport) []HealthFactor {
	if rep == nil {
		return nil
	}
	var out []HealthFactor
	add := func(label string, severe bool) {
		if len(out) < 3 {
			out = append(out, HealthFactor{Label: label, Severe: severe})
		}
	}
	if len(rep.Disks) > 0 {
		pct := rep.Disks[0].UsedPercent
		if pct >= 90 {
			add(fmt.Sprintf("磁盘空间紧张（已用 %.0f%%）", pct), true)
		} else if pct >= 80 {
			add(fmt.Sprintf("磁盘占用偏高（已用 %.0f%%）", pct), false)
		}
	}
	if rep.Memory.UsedPercent >= 85 {
		add(fmt.Sprintf("内存压力偏高（已用 %.0f%%）", rep.Memory.UsedPercent), rep.Memory.UsedPercent >= 92)
	}
	if rep.CPU.Usage >= 80 {
		add(fmt.Sprintf("CPU 负载偏高（%.0f%%）", rep.CPU.Usage), rep.CPU.Usage >= 92)
	}
	if rep.UptimeSeconds >= 14*86400 {
		days := int(rep.UptimeSeconds / 86400)
		add(fmt.Sprintf("已连续运行 %d 天，建议重启", days), days >= 30)
	}
	if rep.Thermal.CPUTemp >= 85 {
		add(fmt.Sprintf("机身温度偏高（%.0f°C）", rep.Thermal.CPUTemp), rep.Thermal.CPUTemp >= 95)
	}
	if len(rep.Batteries) > 0 {
		b := rep.Batteries[0]
		h := strings.ToLower(strings.TrimSpace(b.Health))
		badHealth := h != "" && h != "normal" && h != "good"
		if badHealth || b.CycleCount >= 800 {
			add(fmt.Sprintf("电池老化（循环 %d 次）", b.CycleCount), badHealth)
		}
	}
	return out
}
