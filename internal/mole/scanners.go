package mole

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/haigeek/MyMole/internal/platform"
)

// ScanCandidate 描述一个可清理的目录或文件候选（项目产物、安装包、AI 工具缓存等）。
type ScanCandidate struct {
	Path        string
	Name        string
	Category    string // 展示用分类/来源说明
	Detail      string // 补充说明（如项目名、所在目录）
	SizeKB      float64
	ModTime     time.Time
	AgeDays     int
	IsDir       bool
	DefaultPick bool   // 默认是否勾选
	NeedsReview bool   // 是否属于需手动确认的敏感项
	Tool        string // 所属 AI 工具分组名（如 "Codex"、"Pi"、"Antigravity (AGY)"）
	RiskLevel   string // "safe" / "review" / "caution"
}

// ---------------------------------------------------------------------------
// 项目构建产物扫描（Purge）
// ---------------------------------------------------------------------------

// DefaultPurgeRoots 返回默认扫描的开发目录列表（读取 ~/.config/mole/purge_paths，否则回退常见目录）。
func DefaultPurgeRoots() []string {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil
	}
	cfg := filepath.Join(home, ".config", "mole", "purge_paths")
	if data, err := os.ReadFile(cfg); err == nil {
		var roots []string
		for _, raw := range strings.Split(string(data), "\n") {
			p := strings.TrimSpace(raw)
			if p == "" || strings.HasPrefix(p, "#") {
				continue
			}
			if strings.HasPrefix(p, "~/") {
				p = filepath.Join(home, p[2:])
			}
			if info, err := os.Stat(p); err == nil && info.IsDir() {
				roots = append(roots, p)
			}
		}
		if len(roots) > 0 {
			return roots
		}
	}
	candidates := []string{
		"www", "dev", "Projects", "projects", "GitHub", "Code", "code",
		"Workspace", "workspace", "Repos", "Development",
	}
	var roots []string
	for _, name := range candidates {
		p := filepath.Join(home, name)
		if info, err := os.Stat(p); err == nil && info.IsDir() {
			roots = append(roots, p)
		}
	}
	return roots
}

var purgeDirLabels = map[string]string{
	"node_modules": "Node 依赖",
	".next":        "Next.js 构建",
	"dist":         "构建输出",
	"build":        "构建输出",
	"__pycache__":  "Python 缓存",
	".venv":        "Python 虚拟环境",
	"venv":         "Python 虚拟环境",
	".gradle":      "Gradle 缓存",
	"Pods":         "CocoaPods 依赖",
	"DerivedData":  "Xcode 派生数据",
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// isPurgeTargetDir 判断目录是否为可清理的构建产物目录。
func isPurgeTargetDir(dirPath, name string) (label string, ok bool) {
	if lbl, found := purgeDirLabels[name]; found {
		return lbl, true
	}
	if name == "target" {
		parent := filepath.Dir(dirPath)
		if fileExists(filepath.Join(parent, "Cargo.toml")) {
			return "Rust 构建产物", true
		}
		if fileExists(filepath.Join(parent, "pom.xml")) {
			return "Maven 构建产物", true
		}
	}
	return "", false
}

// walkPathSizeKB 在 Go 内计算文件或目录的总占用（KB，按 1024 字节换算）。
func walkPathSizeKB(ctx context.Context, root string) (float64, time.Time) {
	info, err := os.Lstat(root)
	if err != nil {
		return 0, time.Time{}
	}
	latest := info.ModTime()
	if !info.IsDir() {
		return float64(info.Size()) / 1024.0, latest
	}
	var total int64
	_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, walkErr error) error {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if walkErr != nil {
			return nil
		}
		if d.Type()&os.ModeSymlink != 0 {
			return nil
		}
		fi, err := d.Info()
		if err != nil {
			return nil
		}
		if fi.ModTime().After(latest) {
			latest = fi.ModTime()
		}
		if !fi.IsDir() {
			total += fi.Size()
		}
		return nil
	})
	return float64(total) / 1024.0, latest
}

// ScanProjectArtifacts 扫描指定根目录下的项目构建产物（最多 4 层深度）。
func ScanProjectArtifacts(ctx context.Context, roots []string) ([]ScanCandidate, error) {
	now := time.Now()
	seen := map[string]bool{}
	var out []ScanCandidate

	var walk func(dir string, depth int)
	walk = func(dir string, depth int) {
		if ctx.Err() != nil || depth > 4 {
			return
		}
		entries, err := os.ReadDir(dir)
		if err != nil {
			return
		}
		for _, e := range entries {
			if ctx.Err() != nil {
				return
			}
			if !e.IsDir() || e.Type()&os.ModeSymlink != 0 {
				continue
			}
			name := e.Name()
			if name == ".git" || name == ".Trash" || name == "Library" {
				continue
			}
			full := filepath.Join(dir, name)
			if seen[full] {
				continue
			}
			if label, ok := isPurgeTargetDir(full, name); ok {
				seen[full] = true
				kb, latest := walkPathSizeKB(ctx, full)
				if kb < 1024 { // 忽略小于 1 MB 的微小产物目录
					continue
				}
				age := int(now.Sub(latest).Hours() / 24)
				if age < 0 {
					age = 0
				}
				out = append(out, ScanCandidate{
					Path:        full,
					Name:        filepath.Base(dir) + " / " + name,
					Category:    label,
					Detail:      ShortenHomePath(full),
					SizeKB:      kb,
					ModTime:     latest,
					AgeDays:     age,
					IsDir:       true,
					DefaultPick: age >= 14,
				})
				// 命中产物目录后不再向下钻取
				continue
			}
			// 普通隐藏目录跳过
			if strings.HasPrefix(name, ".") {
				continue
			}
			walk(full, depth+1)
		}
	}

	for _, r := range roots {
		clean := filepath.Clean(r)
		walk(clean, 0)
	}
	sort.SliceStable(out, func(i, j int) bool {
		return out[i].SizeKB > out[j].SizeKB
	})
	return out, ctx.Err()
}

// ---------------------------------------------------------------------------
// 旧安装包扫描（Installer）
// ---------------------------------------------------------------------------

var installerExts = map[string]bool{
	".dmg":  true,
	".pkg":  true,
	".mpkg": true,
	".iso":  true,
	".xip":  true,
}

// DefaultInstallerDirs 返回默认扫描安装包的目录。
func DefaultInstallerDirs() []string {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil
	}
	return []string{
		filepath.Join(home, "Downloads"),
		filepath.Join(home, "Desktop"),
		filepath.Join(home, "Documents"),
		filepath.Join(home, "Library", "Downloads"),
		filepath.Join(home, "Library", "Caches", "Homebrew"),
	}
}

// ScanInstallers 扫描目录中最多 2 层深度的安装包文件（跳过符号链接）。
func ScanInstallers(ctx context.Context, dirs []string) ([]ScanCandidate, error) {
	now := time.Now()
	seen := map[string]bool{}
	var out []ScanCandidate

	var walk func(dir string, depth int)
	walk = func(dir string, depth int) {
		if ctx.Err() != nil || depth > 2 {
			return
		}
		entries, err := os.ReadDir(dir)
		if err != nil {
			return
		}
		for _, e := range entries {
			if ctx.Err() != nil {
				return
			}
			if e.Type()&os.ModeSymlink != 0 {
				continue
			}
			full := filepath.Join(dir, e.Name())
			if e.IsDir() {
				if strings.HasPrefix(e.Name(), ".") || strings.HasSuffix(strings.ToLower(e.Name()), ".app") {
					continue
				}
				walk(full, depth+1)
				continue
			}
			ext := strings.ToLower(filepath.Ext(e.Name()))
			if !installerExts[ext] || seen[full] {
				continue
			}
			fi, err := e.Info()
			if err != nil || fi.Size() == 0 {
				continue
			}
			seen[full] = true
			age := int(now.Sub(fi.ModTime()).Hours() / 24)
			if age < 0 {
				age = 0
			}
			out = append(out, ScanCandidate{
				Path:        full,
				Name:        e.Name(),
				Category:    strings.ToUpper(strings.TrimPrefix(ext, ".")) + " 安装包",
				Detail:      ShortenHomePath(filepath.Dir(full)),
				SizeKB:      float64(fi.Size()) / 1024.0,
				ModTime:     fi.ModTime(),
				AgeDays:     age,
				IsDir:       false,
				DefaultPick: true,
			})
		}
	}

	for _, d := range dirs {
		walk(filepath.Clean(d), 0)
	}
	sort.SliceStable(out, func(i, j int) bool {
		return out[i].SizeKB > out[j].SizeKB
	})
	return out, ctx.Err()
}

// ---------------------------------------------------------------------------
// AI 工具缓存与旧会话扫描
// ---------------------------------------------------------------------------

// aiProtectedNames 是 AI 工具中绝不能被扫描或删除的记忆/技能/规则/配置/认证名称。
var aiProtectedNames = map[string]bool{
	"skills":          true,
	"rules":           true,
	"prompts":         true,
	"memory":          true,
	"memories":        true,
	"plans":           true,
	"extensions":      true,
	"builtin":         true,
	"config.toml":     true,
	"settings.json":   true,
	"models.json":     true,
	"auth.json":       true,
	"mcp_config.json": true,
	"hooks.json":      true,
	"history.jsonl":   true,
	"claude.md":       true,
	"gemini.md":       true,
	"agents.md":       true,
}

// isProtectedAIPath 检查路径是否属于受保护的 AI 个人资产（纵深防御）。
func isProtectedAIPath(p string) bool {
	norm := strings.ToLower(filepath.ToSlash(filepath.Clean(p)))
	if strings.Contains(norm, "/.gemini/config") {
		return true
	}
	for _, seg := range strings.Split(norm, "/") {
		if seg == "" {
			continue
		}
		if aiProtectedNames[seg] {
			return true
		}
	}
	return false
}

// decodePiProjectDir 将 Pi 的 "--Users-foo-dev-myproj--" 目录名解码为简洁可读的项目名。
func decodePiProjectDir(name string) string {
	trimmed := strings.Trim(name, "-")
	if trimmed == "" {
		return name
	}
	parts := strings.Split(trimmed, "-")
	var kept []string
	for _, part := range parts {
		if part != "" {
			kept = append(kept, part)
		}
	}
	if len(kept) >= 2 {
		return kept[len(kept)-2] + "/" + kept[len(kept)-1]
	}
	if len(kept) == 1 {
		return kept[0]
	}
	return trimmed
}

func shortConversationID(id string) string {
	if len(id) > 8 {
		return id[:8]
	}
	return id
}

func aiToolPriority(tool string) int {
	switch tool {
	case "Codex":
		return 0
	case "Pi":
		return 1
	case "Antigravity (AGY)":
		return 2
	case "Claude":
		return 3
	case "Cursor":
		return 4
	case "OpenCode":
		return 5
	case "Gemini CLI":
		return 6
	case "本地模型":
		return 7
	default:
		return 99
	}
}

func aiRiskPriority(risk string) int {
	switch risk {
	case "safe", "":
		return 0
	case "review":
		return 1
	case "caution":
		return 2
	default:
		return 3
	}
}

// ScanAIArtifacts 扫描 Codex、Pi、Antigravity (AGY)、Claude、Cursor、OpenCode 及本地模型的缓存、日志、旧会话与残留 Worktree。
// 严格排除记忆、技能、规则、提示词、MCP、设置与认证文件。
func ScanAIArtifacts(ctx context.Context, home string) ([]ScanCandidate, error) {
	defaultHome, _ := os.UserHomeDir()
	useEnv := false
	if home == "" {
		var err error
		home, err = os.UserHomeDir()
		if err != nil {
			return nil, err
		}
		useEnv = true
	} else if defaultHome != "" && filepath.Clean(home) == filepath.Clean(defaultHome) {
		useEnv = true
	}

	codexHome := filepath.Join(home, ".codex")
	piAgentDir := filepath.Join(home, ".pi", "agent")
	if useEnv {
		if v := strings.TrimSpace(os.Getenv("CODEX_HOME")); v != "" {
			codexHome = v
		}
		if v := strings.TrimSpace(os.Getenv("PI_CODING_AGENT_DIR")); v != "" {
			piAgentDir = v
		}
	}

	now := time.Now()
	seen := map[string]bool{}
	var out []ScanCandidate

	addCandidate := func(full, tool, name, category, risk string, minKB float64, minAgeDays int, defaultPick bool) {
		if ctx.Err() != nil {
			return
		}
		full = filepath.Clean(full)
		if seen[full] || isProtectedAIPath(full) {
			return
		}
		fi, err := os.Stat(full)
		if err != nil {
			return
		}
		kb, latest := walkPathSizeKB(ctx, full)
		if kb < minKB {
			return
		}
		age := int(now.Sub(latest).Hours() / 24)
		if age < 0 {
			age = 0
		}
		if minAgeDays > 0 && age < minAgeDays {
			return
		}
		seen[full] = true
		out = append(out, ScanCandidate{
			Path:        full,
			Name:        name,
			Category:    category,
			Detail:      ShortenHomePath(full),
			SizeKB:      kb,
			ModTime:     latest,
			AgeDays:     age,
			IsDir:       fi.IsDir(),
			DefaultPick: defaultPick,
			NeedsReview: risk != "safe",
			Tool:        tool,
			RiskLevel:   risk,
		})
	}

	scanChildDirs := func(parent, tool, prefix, category, risk string, minKB float64, minAgeDays int, defaultPick bool, labelFn func(string) string) {
		entries, err := os.ReadDir(parent)
		if err != nil {
			return
		}
		for _, e := range entries {
			if ctx.Err() != nil {
				return
			}
			if !e.IsDir() || strings.HasPrefix(e.Name(), ".") {
				continue
			}
			label := e.Name()
			if labelFn != nil {
				label = labelFn(e.Name())
			}
			addCandidate(filepath.Join(parent, e.Name()), tool, prefix+label, category, risk, minKB, minAgeDays, defaultPick)
		}
	}

	// 1. Codex
	for _, rel := range []struct{ path, name, cat string }{
		{filepath.Join(codexHome, "log"), "Codex 运行日志", "AI CLI 日志"},
		{filepath.Join(codexHome, "logs"), "Codex 日志目录", "AI CLI 日志"},
		{filepath.Join(codexHome, "cache"), "Codex 缓存", "AI CLI 缓存"},
		{filepath.Join(codexHome, "tmp"), "Codex 临时文件", "AI CLI 临时"},
		{filepath.Join(home, "Library", "Caches", "com.openai.codex"), "Codex 桌面缓存", "AI 应用缓存"},
		{filepath.Join(home, "Library", "Logs", "Codex"), "Codex 桌面日志", "AI 应用日志"},
	} {
		addCandidate(rel.path, "Codex", rel.name, rel.cat, "safe", 64, 0, true)
	}
	addCandidate(filepath.Join(codexHome, "archived_sessions"), "Codex", "Codex 已归档会话", "已归档会话", "review", 64, 0, false)
	scanChildDirs(filepath.Join(codexHome, "sessions"), "Codex", "Codex 旧会话：", "旧会话（>14天）", "review", 64, 14, false, nil)
	scanChildDirs(filepath.Join(codexHome, "worktrees"), "Codex", "Codex 残留 Worktree：", "残留 Worktree（>7天）", "review", 256, 7, false, nil)

	// 2. Pi
	for _, rel := range []struct{ path, name, cat string }{
		{filepath.Join(piAgentDir, "logs"), "Pi 运行日志", "AI CLI 日志"},
		{filepath.Join(piAgentDir, "cache"), "Pi 缓存", "AI CLI 缓存"},
		{filepath.Join(piAgentDir, "tmp"), "Pi 临时文件", "AI CLI 临时"},
		{filepath.Join(home, ".pi", "logs"), "Pi 日志目录", "AI CLI 日志"},
		{filepath.Join(home, ".pi", "cache"), "Pi 缓存目录", "AI CLI 缓存"},
		{filepath.Join(home, ".pi", "tmp"), "Pi 临时目录", "AI CLI 临时"},
	} {
		addCandidate(rel.path, "Pi", rel.name, rel.cat, "safe", 64, 0, true)
	}
	scanChildDirs(filepath.Join(piAgentDir, "sessions"), "Pi", "Pi 旧会话：", "旧会话（>14天）", "review", 64, 14, false, decodePiProjectDir)
	if profEntries, err := os.ReadDir(filepath.Join(home, ".pi", "profiles")); err == nil {
		for _, pe := range profEntries {
			if pe.IsDir() {
				scanChildDirs(filepath.Join(home, ".pi", "profiles", pe.Name(), "sessions"), "Pi", "Pi("+pe.Name()+") 旧会话：", "旧会话（>14天）", "review", 64, 14, false, decodePiProjectDir)
			}
		}
	}

	// 3. Antigravity (AGY)
	for _, rel := range []struct{ path, name, cat string }{
		{filepath.Join(home, "Library", "Caches", "com.google.antigravity"), "AGY 应用缓存", "AI 应用缓存"},
		{filepath.Join(home, "Library", "Application Support", "Antigravity", "Cache"), "AGY 缓存", "AI 应用缓存"},
		{filepath.Join(home, "Library", "Application Support", "Antigravity", "Code Cache"), "AGY 代码缓存", "AI 应用缓存"},
		{filepath.Join(home, "Library", "Application Support", "Antigravity", "CachedData"), "AGY 编译缓存", "AI 应用缓存"},
		{filepath.Join(home, "Library", "Application Support", "Antigravity", "GPUCache"), "AGY GPU 缓存", "AI 应用缓存"},
		{filepath.Join(home, "Library", "Application Support", "Antigravity", "DawnGraphiteCache"), "AGY Dawn 缓存", "AI 应用缓存"},
		{filepath.Join(home, "Library", "Application Support", "Antigravity", "DawnWebGPUCache"), "AGY WebGPU 缓存", "AI 应用缓存"},
		{filepath.Join(home, "Library", "Application Support", "Antigravity", "logs"), "AGY 应用日志", "AI 应用日志"},
		{filepath.Join(home, ".gemini", "antigravity-cli", "logs"), "AGY CLI 日志", "AI CLI 日志"},
		{filepath.Join(home, ".gemini", "antigravity-cli", "cache"), "AGY CLI 缓存", "AI CLI 缓存"},
		{filepath.Join(home, ".gemini", "antigravity", "logs"), "AGY 日志", "AI CLI 日志"},
		{filepath.Join(home, ".gemini", "antigravity", "cache"), "AGY 缓存", "AI CLI 缓存"},
	} {
		addCandidate(rel.path, "Antigravity (AGY)", rel.name, rel.cat, "safe", 64, 0, true)
	}
	for _, brainRoot := range []string{
		filepath.Join(home, ".gemini", "antigravity-cli", "brain"),
		filepath.Join(home, ".gemini", "antigravity", "brain"),
	} {
		entries, err := os.ReadDir(brainRoot)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if ctx.Err() != nil {
				return out, ctx.Err()
			}
			if !e.IsDir() || strings.HasPrefix(e.Name(), ".") {
				continue
			}
			convDir := filepath.Join(brainRoot, e.Name())
			_, latest := walkPathSizeKB(ctx, convDir)
			ageDays := int(now.Sub(latest).Hours() / 24)
			if ageDays < 0 {
				ageDays = 0
			}
			shortID := shortConversationID(e.Name())
			// 超过 14 天：仅列出整个旧会话目录，避免与 scratch/tasks 重复计算
			if ageDays >= 14 {
				addCandidate(convDir, "Antigravity (AGY)", "AGY 旧会话："+shortID, "旧会话（>14天）", "review", 256, 14, false)
				continue
			}
			// 7~14 天：仅扫描临时草稿与任务日志
			addCandidate(filepath.Join(convDir, "scratch"), "Antigravity (AGY)", "AGY 临时草稿："+shortID, "临时草稿（>7天）", "safe", 64, 7, true)
			addCandidate(filepath.Join(convDir, ".system_generated", "tasks"), "Antigravity (AGY)", "AGY 任务日志："+shortID, "任务日志（>7天）", "safe", 64, 7, true)
		}
	}

	// 4. Claude
	for _, rel := range []struct{ path, name, cat string }{
		{filepath.Join(home, ".claude", "debug"), "Claude Code 调试日志", "AI CLI 日志"},
		{filepath.Join(home, ".claude", "logs"), "Claude Code 运行日志", "AI CLI 日志"},
		{filepath.Join(home, "Library", "Caches", "com.anthropic.claudefordesktop"), "Claude 桌面缓存", "AI 应用缓存"},
		{filepath.Join(home, "Library", "Logs", "Claude"), "Claude 桌面日志", "AI 应用日志"},
		{filepath.Join(home, "Library", "Application Support", "Claude", "Cache"), "Claude 缓存", "AI 应用缓存"},
		{filepath.Join(home, "Library", "Application Support", "Claude", "Code Cache"), "Claude 代码缓存", "AI 应用缓存"},
		{filepath.Join(home, "Library", "Application Support", "Claude", "GPUCache"), "Claude GPU 缓存", "AI 应用缓存"},
		{filepath.Join(home, "Library", "Application Support", "Claude", "DawnGraphiteCache"), "Claude Dawn 缓存", "AI 应用缓存"},
		{filepath.Join(home, "Library", "Application Support", "Claude", "DawnWebGPUCache"), "Claude WebGPU 缓存", "AI 应用缓存"},
	} {
		addCandidate(rel.path, "Claude", rel.name, rel.cat, "safe", 64, 0, true)
	}
	scanChildDirs(filepath.Join(home, ".claude", "projects"), "Claude", "Claude 旧会话：", "旧会话（>30天）", "review", 64, 30, false, nil)

	// 5. Cursor
	for _, rel := range []struct{ path, name, cat string }{
		{filepath.Join(home, "Library", "Caches", "Cursor"), "Cursor 缓存", "AI 编辑器缓存"},
		{filepath.Join(home, "Library", "Application Support", "Cursor", "Cache"), "Cursor 应用缓存", "AI 编辑器缓存"},
		{filepath.Join(home, "Library", "Application Support", "Cursor", "CachedData"), "Cursor 编译缓存", "AI 编辑器缓存"},
		{filepath.Join(home, "Library", "Application Support", "Cursor", "Code Cache"), "Cursor 代码缓存", "AI 编辑器缓存"},
		{filepath.Join(home, "Library", "Application Support", "Cursor", "CachedExtensionVSIXs"), "Cursor 扩展包缓存", "AI 编辑器缓存"},
		{filepath.Join(home, "Library", "Application Support", "Cursor", "GPUCache"), "Cursor GPU 缓存", "AI 编辑器缓存"},
		{filepath.Join(home, "Library", "Application Support", "Cursor", "DawnGraphiteCache"), "Cursor Dawn 缓存", "AI 编辑器缓存"},
		{filepath.Join(home, "Library", "Application Support", "Cursor", "DawnWebGPUCache"), "Cursor WebGPU 缓存", "AI 编辑器缓存"},
		{filepath.Join(home, "Library", "Application Support", "Cursor", "logs"), "Cursor 运行日志", "AI 编辑器日志"},
	} {
		addCandidate(rel.path, "Cursor", rel.name, rel.cat, "safe", 64, 0, true)
	}

	// 6. OpenCode & Gemini CLI
	addCandidate(filepath.Join(home, ".opencode", "log"), "OpenCode", "OpenCode 运行日志", "AI CLI 日志", "safe", 64, 0, true)
	addCandidate(filepath.Join(home, ".local", "share", "opencode", "log"), "OpenCode", "OpenCode 日志目录", "AI CLI 日志", "safe", 64, 0, true)
	addCandidate(filepath.Join(home, ".gemini", "tmp"), "Gemini CLI", "Gemini CLI 临时文件", "AI CLI 临时", "safe", 64, 0, true)

	// 7. 本地模型（高恢复成本，默认不勾选）
	addCandidate(filepath.Join(home, ".ollama", "models", "blobs"), "本地模型", "Ollama 本地模型文件", "本地模型（需重新下载）", "caution", 1024, 0, false)
	addCandidate(filepath.Join(home, ".cache", "lm-studio", "models"), "本地模型", "LM Studio 模型文件", "本地模型（需重新下载）", "caution", 1024, 0, false)
	addCandidate(filepath.Join(home, ".lmstudio", "models"), "本地模型", "LM Studio 本地模型", "本地模型（需重新下载）", "caution", 1024, 0, false)
	addCandidate(filepath.Join(home, ".cache", "huggingface", "hub"), "本地模型", "HuggingFace 模型缓存", "模型缓存（需重新下载）", "caution", 10*1024, 0, false)

	sort.SliceStable(out, func(i, j int) bool {
		pi, pj := aiToolPriority(out[i].Tool), aiToolPriority(out[j].Tool)
		if pi != pj {
			return pi < pj
		}
		ri, rj := aiRiskPriority(out[i].RiskLevel), aiRiskPriority(out[j].RiskLevel)
		if ri != rj {
			return ri < rj
		}
		return out[i].SizeKB > out[j].SizeKB
	})
	return out, ctx.Err()
}

// ---------------------------------------------------------------------------
// 通用辅助：移入废纸篓与路径缩写
// ---------------------------------------------------------------------------

// TrashCandidates 将选中的候选项逐个安全移入废纸篓，返回成功移入数量、估算释放 KB 与错误列表。
func TrashCandidates(items []ScanCandidate) (removed int, freedKB float64, errs []string) {
	for _, it := range items {
		if err := mygo.Shell.TrashItem(it.Path); err != nil {
			errs = append(errs, it.Name+": "+err.Error())
			continue
		}
		removed++
		freedKB += it.SizeKB
	}
	return removed, freedKB, errs
}

// ShortenHomePath 将路径中的用户主目录缩写为 "~"。
func ShortenHomePath(p string) string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return p
	}
	// HOME 环境变量可能带末尾斜杠（如 /Users/foo/），统一清理避免拼出双斜杠
	home = filepath.Clean(home)
	if p == home {
		return "~"
	}
	if strings.HasPrefix(p, home+string(os.PathSeparator)) {
		return "~" + p[len(home):]
	}
	return p
}

// ListCleanPathChildren 列出指定目录下各子项及其占用（KB），按大小降序返回前 limit 项。
func ListCleanPathChildren(ctx context.Context, dir string, limit int) ([]CleanPathEntry, int, error) {
	fi, err := os.Stat(dir)
	if err != nil {
		return nil, 0, err
	}
	if !fi.IsDir() {
		return nil, 0, nil
	}
	dirents, err := os.ReadDir(dir)
	if err != nil {
		return nil, 0, err
	}
	totalCount := len(dirents)
	if totalCount == 0 {
		return []CleanPathEntry{}, 0, nil
	}
	type childMeta struct {
		path  string
		isDir bool
	}
	children := make([]childMeta, 0, len(dirents))
	for _, d := range dirents {
		children = append(children, childMeta{
			path:  filepath.Join(dir, d.Name()),
			isDir: d.IsDir(),
		})
	}
	sizes := make(map[string]float64, len(children))
	const batchSize = 80
	for i := 0; i < len(children); i += batchSize {
		if ctx.Err() != nil {
			break
		}
		end := i + batchSize
		if end > len(children) {
			end = len(children)
		}
		args := make([]string, 0, 2+end-i)
		args = append(args, "-sk", "--")
		for _, ch := range children[i:end] {
			args = append(args, ch.path)
		}
		out, _ := platform.RunCommand(ctx, nil, "", "du", args...)
		for _, line := range strings.Split(out, "\n") {
			fields := strings.SplitN(strings.TrimSpace(line), "\t", 2)
			if len(fields) != 2 {
				continue
			}
			kb, err := strconv.ParseFloat(strings.TrimSpace(fields[0]), 64)
			if err != nil {
				continue
			}
			p := strings.TrimSpace(fields[1])
			sizes[p] = kb
		}
	}
	entries := make([]CleanPathEntry, 0, len(children))
	for _, ch := range children {
		kb, ok := sizes[ch.path]
		if !ok {
			if info, err := os.Lstat(ch.path); err == nil && !info.IsDir() {
				kb = float64(info.Size()) / 1024.0
				ok = true
			}
		}
		if !ok || kb <= 0 {
			continue
		}
		entries = append(entries, CleanPathEntry{
			Path:   ch.path,
			SizeKB: kb,
			IsDir:  ch.isDir,
		})
	}
	sort.SliceStable(entries, func(i, j int) bool {
		if entries[i].SizeKB != entries[j].SizeKB {
			return entries[i].SizeKB > entries[j].SizeKB
		}
		return entries[i].Path < entries[j].Path
	})
	if limit > 0 && len(entries) > limit {
		entries = entries[:limit]
	}
	return entries, totalCount, nil
}
