package platform

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"time"

	"github.com/egoist/mygo"
)

// ---------------------------------------------------------------------------
// 完全磁盘访问权限（Full Disk Access）检测与引导
// ---------------------------------------------------------------------------

// HasFullDiskAccess 探测当前进程是否具备完全磁盘访问权限。
// 只读检测若干受 TCC 保护的目录：只要有一个存在且可读即视为已授权；
// 若存在的受保护目录全部返回 Permission Denied 则判定为未授权。
func HasFullDiskAccess() bool {
	home, err := os.UserHomeDir()
	if err != nil {
		return true
	}
	probes := []string{
		filepath.Join(home, "Library", "Mail"),
		filepath.Join(home, "Library", "Safari"),
		filepath.Join(home, "Library", "Application Support", "com.apple.TCC"),
	}
	sawProtected := false
	for _, p := range probes {
		if _, err := os.Stat(p); err != nil {
			if os.IsPermission(err) {
				sawProtected = true
			}
			continue
		}
		sawProtected = true
		if _, err := os.ReadDir(p); err == nil {
			return true
		}
	}
	if !sawProtected {
		return true
	}
	return false
}

// OpenFullDiskAccessSettings 打开系统设置中的“完全磁盘访问权限”面板。
func OpenFullDiskAccessSettings() error {
	return mygo.Shell.OpenExternal("x-apple.systempreferences:com.apple.preference.security?Privacy_AllFiles")
}

// ---------------------------------------------------------------------------
// 管理员提权执行（osascript）
// ---------------------------------------------------------------------------

// RunElevatedScript 通过 macOS 原生管理员授权对话框以 root 权限执行 bash 脚本。
func RunElevatedScript(ctx context.Context, log func(string), script string) (string, error) {
	tmp, err := os.CreateTemp("", "mymole-elev-*.sh")
	if err != nil {
		return "", fmt.Errorf("创建临时脚本失败: %w", err)
	}
	tmpPath := tmp.Name()
	defer os.Remove(tmpPath)

	if _, err := tmp.WriteString(script); err != nil {
		_ = tmp.Close()
		return "", fmt.Errorf("写入临时脚本失败: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return "", fmt.Errorf("关闭临时脚本失败: %w", err)
	}
	if err := os.Chmod(tmpPath, 0o600); err != nil {
		return "", fmt.Errorf("设置临时脚本权限失败: %w", err)
	}

	out, err := RunCommandOpts(ctx, log, "", false, "/usr/bin/osascript",
		"-e", "on run argv",
		"-e", `do shell script "/bin/bash " & quoted form of (item 1 of argv) with administrator privileges`,
		"-e", "end run",
		tmpPath,
	)
	if err != nil {
		if strings.Contains(out, "User canceled") || strings.Contains(out, "(-128)") ||
			strings.Contains(err.Error(), "User canceled") || strings.Contains(err.Error(), "(-128)") {
			return out, errors.New("已取消管理员授权")
		}
		return out, fmt.Errorf("管理员操作失败: %w", err)
	}
	return out, nil
}

// ---------------------------------------------------------------------------
// 白名单管理（兼容 mole CLI）
// ---------------------------------------------------------------------------

const whitelistHeader = `# Mole Whitelist - Protected paths won't be deleted
# Add one pattern per line to keep items safe.
`

// WhitelistPath 返回 mole clean 白名单配置文件路径。
func WhitelistPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".config", "mole", "whitelist")
}

// LoadWhitelist 读取白名单条目（忽略空行与注释，去重保序）。
func LoadWhitelist(path string) ([]string, error) {
	if path == "" {
		return nil, errors.New("无法确定白名单文件路径")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return []string{}, nil
		}
		return nil, err
	}
	return ParseWhitelist(string(data)), nil
}

// ParseWhitelist 解析白名单文本。
func ParseWhitelist(content string) []string {
	var out []string
	seen := map[string]bool{}
	for _, raw := range strings.Split(content, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if seen[line] {
			continue
		}
		seen[line] = true
		out = append(out, line)
	}
	return out
}

// SaveWhitelist 将白名单去重后写入配置文件（保留头部注释）。
func SaveWhitelist(path string, patterns []string) error {
	if path == "" {
		return errors.New("无法确定白名单文件路径")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	var b strings.Builder
	b.WriteString(whitelistHeader)
	seen := map[string]bool{}
	var cleaned []string
	for _, raw := range patterns {
		p := strings.TrimSpace(raw)
		if p == "" || strings.HasPrefix(p, "#") || seen[p] {
			continue
		}
		seen[p] = true
		cleaned = append(cleaned, p)
	}
	if len(cleaned) > 0 {
		b.WriteByte('\n')
		for _, p := range cleaned {
			b.WriteString(p)
			b.WriteByte('\n')
		}
	}
	return os.WriteFile(path, []byte(b.String()), 0o644)
}

// AddToWhitelist 向白名单追加一条规则。
func AddToWhitelist(path, pattern string) error {
	pattern = strings.TrimSpace(pattern)
	if pattern == "" {
		return errors.New("规则不能为空")
	}
	items, err := LoadWhitelist(path)
	if err != nil {
		return err
	}
	items = append(items, pattern)
	return SaveWhitelist(path, items)
}

// RemoveFromWhitelist 从白名单移除指定规则。
func RemoveFromWhitelist(path, pattern string) error {
	pattern = strings.TrimSpace(pattern)
	items, err := LoadWhitelist(path)
	if err != nil {
		return err
	}
	out := make([]string, 0, len(items))
	for _, it := range items {
		if it != pattern {
			out = append(out, it)
		}
	}
	return SaveWhitelist(path, out)
}

// ---------------------------------------------------------------------------
// 开机启动项（LaunchAgents / LaunchDaemons）
// ---------------------------------------------------------------------------

// StartupItem 描述一个 macOS LaunchAgent 或 LaunchDaemon 启动项。
type StartupItem struct {
	Label     string
	Path      string
	Program   string
	Scope     string // "user" 或 "system"
	Kind      string // "LaunchAgent" 或 "LaunchDaemon"
	Enabled   bool
	RunAtLoad bool
	KeepAlive bool
	CanToggle bool // 用户级 LaunchAgent 可直接切换
}

// ParseStartupPlistJSON 解析 plutil -convert json 输出的 plist 内容。
func ParseStartupPlistJSON(data []byte, path, scope, kind string) (StartupItem, bool) {
	var raw map[string]any
	if err := json.Unmarshal(data, &raw); err != nil {
		return StartupItem{}, false
	}
	label, _ := raw["Label"].(string)
	if strings.TrimSpace(label) == "" {
		label = strings.TrimSuffix(filepath.Base(path), ".plist")
	}
	program := ""
	if p, ok := raw["Program"].(string); ok && p != "" {
		program = p
	} else if args, ok := raw["ProgramArguments"].([]any); ok && len(args) > 0 {
		parts := make([]string, 0, len(args))
		for _, a := range args {
			if s, ok := a.(string); ok {
				parts = append(parts, s)
			}
		}
		program = strings.Join(parts, " ")
	}
	disabled, _ := raw["Disabled"].(bool)
	runAtLoad, _ := raw["RunAtLoad"].(bool)
	keepAlive := false
	switch v := raw["KeepAlive"].(type) {
	case bool:
		keepAlive = v
	case map[string]any:
		keepAlive = len(v) > 0
	}
	return StartupItem{
		Label:     label,
		Path:      path,
		Program:   program,
		Scope:     scope,
		Kind:      kind,
		Enabled:   !disabled,
		RunAtLoad: runAtLoad,
		KeepAlive: keepAlive,
		CanToggle: scope == "user" && kind == "LaunchAgent",
	}, true
}

// ParseLaunchctlDisabled 解析 `launchctl print-disabled gui/<uid>` 输出的禁用服务表。
func ParseLaunchctlDisabled(out string) map[string]bool {
	disabled := map[string]bool{}
	for _, raw := range strings.Split(out, "\n") {
		line := strings.TrimSpace(raw)
		if !strings.Contains(line, "=>") {
			continue
		}
		parts := strings.SplitN(line, "=>", 2)
		key := strings.Trim(strings.TrimSpace(parts[0]), `"`)
		val := strings.TrimSpace(parts[1])
		if key != "" && (val == "disabled" || val == "true") {
			disabled[key] = true
		}
	}
	return disabled
}

// ScanStartupItems 扫描用户级和系统级 LaunchAgents / LaunchDaemons。
func ScanStartupItems(ctx context.Context) ([]StartupItem, error) {
	type dirSpec struct {
		path  string
		scope string
		kind  string
	}
	var dirs []dirSpec
	if home, err := os.UserHomeDir(); err == nil {
		dirs = append(dirs, dirSpec{filepath.Join(home, "Library", "LaunchAgents"), "user", "LaunchAgent"})
	}
	dirs = append(dirs,
		dirSpec{"/Library/LaunchAgents", "system", "LaunchAgent"},
		dirSpec{"/Library/LaunchDaemons", "system", "LaunchDaemon"},
	)

	uid := os.Getuid()
	disabledMap := map[string]bool{}
	if out, err := exec.CommandContext(ctx, "/bin/launchctl", "print-disabled", fmt.Sprintf("gui/%d", uid)).Output(); err == nil {
		disabledMap = ParseLaunchctlDisabled(string(out))
	}

	var items []StartupItem
	for _, d := range dirs {
		entries, err := os.ReadDir(d.path)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if e.IsDir() || !strings.HasSuffix(strings.ToLower(e.Name()), ".plist") {
				continue
			}
			full := filepath.Join(d.path, e.Name())
			out, err := exec.CommandContext(ctx, "/usr/bin/plutil", "-convert", "json", "-o", "-", full).Output()
			if err != nil {
				continue
			}
			it, ok := ParseStartupPlistJSON(out, full, d.scope, d.kind)
			if !ok {
				continue
			}
			if disabledMap[it.Label] {
				it.Enabled = false
			}
			items = append(items, it)
		}
	}

	sort.SliceStable(items, func(i, j int) bool {
		if items[i].Scope != items[j].Scope {
			return items[i].Scope == "user"
		}
		if items[i].Enabled != items[j].Enabled {
			return items[i].Enabled
		}
		return strings.ToLower(items[i].Label) < strings.ToLower(items[j].Label)
	})
	return items, nil
}

// SetStartupItemEnabled 切换用户级 LaunchAgent 的启用/禁用状态。
func SetStartupItemEnabled(ctx context.Context, item StartupItem, enable bool) error {
	if !item.CanToggle {
		return errors.New("系统级启动项暂不支持直接切换，请在 Finder 中查看")
	}
	domain := fmt.Sprintf("gui/%d", os.Getuid())
	target := domain + "/" + item.Label
	if enable {
		if out, err := exec.CommandContext(ctx, "/bin/launchctl", "enable", target).CombinedOutput(); err != nil {
			return fmt.Errorf("启用失败: %s", strings.TrimSpace(string(out)))
		}
		// 尝试加载服务；若已加载则忽略错误
		_, _ = exec.CommandContext(ctx, "/bin/launchctl", "bootstrap", domain, item.Path).CombinedOutput()
		return nil
	}
	if out, err := exec.CommandContext(ctx, "/bin/launchctl", "disable", target).CombinedOutput(); err != nil {
		return fmt.Errorf("禁用失败: %s", strings.TrimSpace(string(out)))
	}
	// 尝试卸载当前运行实例；未运行则忽略错误
	_, _ = exec.CommandContext(ctx, "/bin/launchctl", "bootout", target).CombinedOutput()
	return nil
}

// ---------------------------------------------------------------------------
// 磁盘可用空间与运行中进程探测
// ---------------------------------------------------------------------------

// DiskFreeBytes 返回指定挂载路径的当前可用字节数。
func DiskFreeBytes(path string) (uint64, error) {
	if path == "" {
		path = "/"
	}
	var st syscall.Statfs_t
	if err := syscall.Statfs(path, &st); err != nil {
		return 0, err
	}
	return st.Bavail * uint64(st.Bsize), nil
}

// RunningProcessNames 返回当前运行中进程的可执行文件基名集合（小写）。
func RunningProcessNames() map[string]bool {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "/bin/ps", "-axo", "comm").Output()
	if err != nil {
		return nil
	}
	res := map[string]bool{}
	for _, raw := range strings.Split(string(out), "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || line == "COMM" {
			continue
		}
		base := strings.ToLower(filepath.Base(line))
		if base != "" {
			res[base] = true
		}
	}
	return res
}

// MatchRunningAppForPath 判断给定缓存路径是否属于正在运行的常见应用，命中时返回友好应用名。
func MatchRunningAppForPath(absPath string, running map[string]bool) string {
	if len(running) == 0 {
		return ""
	}
	low := strings.ToLower(filepath.ToSlash(absPath))
	base := strings.ToLower(filepath.Base(absPath))

	type rule struct {
		app   string
		match func() bool
		procs []string
	}
	rules := []rule{
		{"Google Chrome", func() bool { return strings.Contains(low, "google/chrome") || base == "com.google.chrome" }, []string{"google chrome", "google chrome helper"}},
		{"Microsoft Edge", func() bool { return strings.Contains(low, "microsoft edge") || base == "com.microsoft.edgemac" }, []string{"microsoft edge", "microsoft edge helper"}},
		{"Antigravity", func() bool { return strings.Contains(low, "com.google.antigravity") }, []string{"antigravity", "antigravity helper"}},
		{"Cursor", func() bool { return base == "cursor" || strings.Contains(low, "com.todesktop.230313mzl4w4u92") }, []string{"cursor", "cursor helper"}},
		{"VS Code", func() bool {
			return base == "com.microsoft.vscode" || strings.Contains(low, "/application support/code")
		}, []string{"code", "code helper", "electron"}},
		{"微信", func() bool { return strings.Contains(low, "com.tencent.xinwechat") || base == "wechat" }, []string{"wechat"}},
		{"飞书", func() bool {
			return strings.Contains(low, "com.bytedance.macos.feishu") || base == "feishu" || base == "lark"
		}, []string{"feishu", "lark"}},
		{"钉钉", func() bool { return strings.Contains(low, "com.alibaba.dingtalkmac") || base == "dingtalk" }, []string{"dingtalk"}},
		{"Slack", func() bool { return base == "slack" || strings.Contains(low, "com.tinyspeck.slackmacgap") }, []string{"slack"}},
		{"Discord", func() bool { return base == "discord" || strings.Contains(low, "com.hnc.discord") }, []string{"discord"}},
		{"Spotify", func() bool { return base == "spotify" || strings.Contains(low, "com.spotify.client") }, []string{"spotify"}},
		{"Firefox", func() bool { return base == "firefox" || strings.Contains(low, "org.mozilla.firefox") }, []string{"firefox"}},
		{"Arc", func() bool { return base == "arc" || strings.Contains(low, "company.thebrowser.browser") }, []string{"arc"}},
		{"JetBrains IDE", func() bool { return base == "jetbrains" || strings.Contains(low, "/jetbrains/") }, []string{"idea", "goland", "webstorm", "pycharm", "clion", "rider"}},
		{"Telegram", func() bool { return base == "telegram" || strings.Contains(low, "ru.keepcoder.telegram") }, []string{"telegram"}},
		{"Notion", func() bool { return base == "notion" || strings.Contains(low, "notion.id") }, []string{"notion"}},
		{"Figma", func() bool { return base == "figma" || strings.Contains(low, "com.figma.desktop") }, []string{"figma"}},
	}
	for _, r := range rules {
		if !r.match() {
			continue
		}
		for _, p := range r.procs {
			if running[p] {
				return r.app
			}
		}
	}
	return ""
}
