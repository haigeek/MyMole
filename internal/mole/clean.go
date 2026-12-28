package mole

import (
	"context"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/haigeek/MyMole/internal/platform"
)

const (
	markerSection = "@@MYMOLE_SECTION@@"
	markerPath    = "@@MYMOLE_PATH@@"
	markerTotal   = "@@MYMOLE_TOTAL@@"
)

// CleanCategoryDef 描述 mole clean 中一个可独立执行的分类。
type CleanCategoryDef struct {
	ID     string
	Title  string   // mole 输出的英文段落名
	Name   string   // 界面显示的中文名
	Funcs  []string // mole 内部负责该分类的函数
	Hidden bool     // 是否不在界面分类列表中展示
}

// CleanCategories 对应 bin/clean.sh 中各 section 的调用，顺序与 mole 保持一致。
var CleanCategories = []CleanCategoryDef{
	{ID: "user", Title: "User essentials", Name: "用户缓存与日志", Funcs: []string{"clean_user_essentials", "clean_finder_metadata"}},
	{ID: "appcache", Title: "App caches", Name: "应用缓存", Funcs: []string{"clean_app_caches"}},
	{ID: "browsers", Title: "Browsers", Name: "浏览器缓存", Funcs: []string{"clean_browsers"}},
	{ID: "cloud", Title: "Cloud & Office", Name: "云盘与办公", Funcs: []string{"clean_cloud_storage", "clean_office_applications"}},
	{ID: "dev", Title: "Developer tools", Name: "开发工具缓存", Funcs: []string{"clean_developer_tools"}},
	{ID: "guiapps", Title: "Applications", Name: "图形应用缓存", Funcs: []string{"clean_user_gui_applications"}},
	{ID: "virt", Title: "Virtualization", Name: "虚拟机缓存", Funcs: []string{"clean_virtualization_tools"}},
	{ID: "appsupport", Title: "Application Support", Name: "应用支持日志", Funcs: []string{"clean_application_support_logs"}},
	{ID: "orphan", Title: "Orphaned data", Name: "其他残留文件", Funcs: []string{"clean_orphaned_app_data", "clean_orphaned_system_services", "show_user_launch_agent_hint_notice"}},
	{ID: "applesilicon", Title: "Apple Silicon", Name: "Apple 芯片缓存", Funcs: []string{"clean_apple_silicon_caches"}},
	{ID: "backups", Title: "Device backups", Name: "设备备份", Funcs: []string{"check_ios_device_backups"}},
	{ID: "timemachine", Title: "Time Machine", Name: "Time Machine", Funcs: []string{"clean_time_machine_failed_backups"}},
	{ID: "largefiles", Title: "Large files", Name: "大文件线索", Funcs: []string{"check_large_file_candidates"}},
	{ID: "systemdata", Title: "System Data clues", Name: "系统数据线索", Funcs: []string{"show_system_data_hint_notice"}},
	{ID: "project", Title: "Project artifacts", Name: "项目构建产物", Funcs: []string{"show_project_artifact_hint_notice"}},
}

// CleanCategoryByID 按 ID 查找清理分类定义。
func CleanCategoryByID(id string) *CleanCategoryDef {
	for i := range CleanCategories {
		if CleanCategories[i].ID == id {
			return &CleanCategories[i]
		}
	}
	return nil
}

// CleanItem 是某个分类下的一条明细。
type CleanItem struct {
	Label  string
	Detail string
	SizeKB float64
}

// CleanPathEntry 是某个清理分类下扫描到的具体文件或目录路径。
type CleanPathEntry struct {
	Path      string
	SizeKB    float64
	ItemCount int
	IsDir     bool
}

// CleanCategory 是一个清理分类的扫描结果。
type CleanCategory struct {
	ID     string
	Title  string
	Name   string
	KB     float64
	Files  int
	Items  []CleanItem
	Paths  []CleanPathEntry
	IsHint bool // 仅提示、没有可清理项
}

// CleanReport 是一次 dry-run 扫描的结果。
type CleanReport struct {
	Categories    []CleanCategory
	TotalKB       float64
	TotalFiles    int
	SystemSkipped bool
	ScannedAt     time.Time
}

// CleanRunResult 是一次实际清理的结果。
type CleanRunResult struct {
	KB            float64
	Files         int
	PerSection    map[string]float64
	ExcludedCount int
	SkippedCount  int
	SkipNotes     []string
	RanAt         time.Time
}

// EstimateAppleStorageCNY 按 Apple 加购存储价（约 ¥1,500 / 256 GB）估算清理空间的参考价值。
// 小于 100 MB 时返回 0，避免展示无意义的极小金额。
func EstimateAppleStorageCNY(kb float64) int {
	if kb < 100*1024 {
		return 0
	}
	gb := kb / (1024 * 1024)
	return int(math.Round(gb * (1500.0 / 256.0)))
}

// CleanScript 生成一段 bash 脚本，按传入的分类调用 mole 内部的清理函数。
func (m *Mole) CleanScript(ids []string, dry bool) string {
	return m.CleanScriptWithSystem(ids, dry, false)
}

// CleanScriptWithSystem 生成清理脚本；includeSystem 为 true 时一并执行系统级深层清理（需管理员权限）。
func (m *Mole) CleanScriptWithSystem(ids []string, dry, includeSystem bool) string {
	return m.CleanScriptWithExcludes(ids, dry, includeSystem, nil)
}

// CleanScriptWithExcludes 生成清理脚本，并将 excludePaths 临时注入内存 WHITELIST_PATTERNS（不修改磁盘白名单）。
func (m *Mole) CleanScriptWithExcludes(ids []string, dry, includeSystem bool, excludePaths []string) string {
	var b strings.Builder
	b.WriteString("export LC_ALL=C LANG=C\n")
	if dry || !includeSystem {
		// 非提权模式禁用交互式 sudo 与 Finder osascript 弹窗，防止挂起或阻塞
		b.WriteString("export MOLE_TEST_NO_AUTH=1\n")
		b.WriteString("sudo() { return 1; }\n")
	}
	if includeSystem {
		if home, err := os.UserHomeDir(); err == nil && home != "" {
			fmt.Fprintf(&b, "export HOME=%q\n", home)
		}
	}
	fmt.Fprintf(&b, "source %q\n", filepath.Join(m.Harness, "bin", "clean.sh"))
	if len(excludePaths) > 0 {
		seen := map[string]bool{}
		for _, raw := range excludePaths {
			p := strings.TrimRight(ExpandHomePath(strings.TrimSpace(raw)), "/")
			if p == "" || p == "/" || seen[p] {
				continue
			}
			seen[p] = true
			fmt.Fprintf(&b, "WHITELIST_PATTERNS+=(%q)\n", p)
		}
	}
	if dry {
		b.WriteString("DRY_RUN=true\nexport MOLE_DRY_RUN=1\n")
		b.WriteString(`__mymole_export=$(mktemp "${TMPDIR:-/tmp}/mymole-clean-list.XXXXXX")` + "\n")
		b.WriteString(`EXPORT_LIST_FILE="$__mymole_export"` + "\n")
		b.WriteString("trap 'rm -f \"${__mymole_export:-}\"; cleanup_temp_files' EXIT INT TERM\n")
	} else {
		b.WriteString("DRY_RUN=false\nexport MOLE_DRY_RUN=0\n")
		b.WriteString("trap cleanup_temp_files EXIT INT TERM\n")
	}
	b.WriteString("set +e\n")
	b.WriteString("start_cleanup\n")
	if includeSystem && !dry {
		b.WriteString("SYSTEM_CLEAN=true\n")
	} else {
		b.WriteString(`if [ "$DRY_RUN" = true ]; then SYSTEM_CLEAN=false; fi` + "\n")
	}
	b.WriteString("total_items=0; files_cleaned=0; total_size_cleaned=0\n")
	b.WriteString(`__mymole_section() {
  local id="$1"; local title="$2"; shift 2
  local __ledger_off=0
  if [ -n "${CLEAN_PREVIEW_LEDGER_FILE:-}" ] && [ -f "$CLEAN_PREVIEW_LEDGER_FILE" ]; then
    __ledger_off=$(wc -c < "$CLEAN_PREVIEW_LEDGER_FILE" | tr -d ' ')
  fi
  if [ "$DRY_RUN" = true ] && [ -n "${EXPORT_LIST_FILE:-}" ]; then : > "$EXPORT_LIST_FILE"; fi
  start_section "$title"
  local before_kb=$total_size_cleaned before_files=$files_cleaned
  local fn
  for fn in "$@"; do
    if declare -F "$fn" >/dev/null 2>&1; then "$fn"; fi
  done
  end_section
  if [ "$DRY_RUN" = true ] && [ -n "${CLEAN_PREVIEW_LEDGER_FILE:-}" ] && [ -s "$CLEAN_PREVIEW_LEDGER_FILE" ]; then
    # 新版 mole dry-run 将路径写入 NUL 分隔的 ledger（6 字段一组），读取本分类新增的增量部分
    tail -c +"$(( __ledger_off + 1 ))" "$CLEAN_PREVIEW_LEDGER_FILE" 2>/dev/null | {
      __id=''; __kb=0; __cnt=1; __known=''; __sec=''; __p=''
      while IFS= read -r -d '' __id &&
            IFS= read -r -d '' __kb &&
            IFS= read -r -d '' __cnt &&
            IFS= read -r -d '' __known &&
            IFS= read -r -d '' __sec &&
            IFS= read -r -d '' __p; do
        printf '@@MYMOLE_PATH@@|%s|%s  # %sKB, %s items\n' "$id" "$__p" "${__kb:-0}" "${__cnt:-1}"
      done
    }
  elif [ "$DRY_RUN" = true ] && [ -s "${EXPORT_LIST_FILE:-}" ]; then
    while IFS= read -r __p; do
      case "$__p" in ""|"=== "*) continue ;; esac
      printf '@@MYMOLE_PATH@@|%s|%s\n' "$id" "$__p"
    done < "$EXPORT_LIST_FILE"
  fi
  printf '\n@@MYMOLE_SECTION@@|%s|%s|%s\n' "$id" "$((total_size_cleaned - before_kb))" "$((files_cleaned - before_files))"
}
`)
	if includeSystem && !dry {
		b.WriteString(`__mymole_section "system" "System" clean_deep_system clean_local_snapshots` + "\n")
	}
	for _, id := range ids {
		def := CleanCategoryByID(id)
		if def == nil {
			continue
		}
		fmt.Fprintf(&b, "__mymole_section %q %q %s\n", def.ID, def.Title, strings.Join(def.Funcs, " "))
	}
	b.WriteString(`printf '\n@@MYMOLE_TOTAL@@|%s|%s\n' "$total_size_cleaned" "$files_cleaned"` + "\n")
	return b.String()
}

// CleanDryRun 执行 dry-run 扫描并解析结果（带 3 分钟超时保护）。
func (m *Mole) CleanDryRun(ctx context.Context, log func(string)) (*CleanReport, error) {
	if err := m.EnsureHarness(); err != nil {
		return nil, fmt.Errorf("mole 安装不完整：%w", err)
	}
	scanCtx, cancel := context.WithTimeout(ctx, 3*time.Minute)
	defer cancel()
	ids := make([]string, 0, len(CleanCategories))
	for _, c := range CleanCategories {
		ids = append(ids, c.ID)
	}
	out, err := platform.RunScript(scanCtx, log, m.CleanScript(ids, true))
	rep := ParseCleanReport(out, time.Now())
	if rep == nil {
		if err != nil {
			return nil, fmt.Errorf("清理扫描失败: %w", err)
		}
		return nil, errors.New("无法解析 mole clean 的输出")
	}
	if err != nil && rep.TotalKB == 0 && len(rep.Categories) == 0 {
		return nil, fmt.Errorf("清理扫描失败: %w", err)
	}
	return rep, nil
}

// CleanRun 按选中的分类执行真实清理。
func (m *Mole) CleanRun(ctx context.Context, ids []string, log func(string)) (*CleanRunResult, error) {
	return m.cleanRunMode(ctx, ids, false, nil, log)
}

// CleanRunWithExcludes 按选中的分类执行真实清理，同时临时排除指定路径。
func (m *Mole) CleanRunWithExcludes(ctx context.Context, ids, excludePaths []string, log func(string)) (*CleanRunResult, error) {
	return m.cleanRunMode(ctx, ids, false, excludePaths, log)
}

// CleanRunElevated 使用管理员权限执行所选分类及系统级深层清理。
func (m *Mole) CleanRunElevated(ctx context.Context, ids []string, log func(string)) (*CleanRunResult, error) {
	return m.cleanRunMode(ctx, ids, true, nil, log)
}

// CleanRunElevatedWithExcludes 使用管理员权限执行所选分类及系统级深层清理，同时临时排除指定路径。
func (m *Mole) CleanRunElevatedWithExcludes(ctx context.Context, ids, excludePaths []string, log func(string)) (*CleanRunResult, error) {
	return m.cleanRunMode(ctx, ids, true, excludePaths, log)
}

func (m *Mole) cleanRunMode(ctx context.Context, ids []string, elevated bool, excludePaths []string, log func(string)) (*CleanRunResult, error) {
	if err := m.EnsureHarness(); err != nil {
		return nil, fmt.Errorf("mole 安装不完整：%w", err)
	}
	script := m.CleanScriptWithExcludes(ids, false, elevated, excludePaths)
	var (
		out string
		err error
	)
	if elevated {
		out, err = platform.RunElevatedScript(ctx, log, script)
	} else {
		out, err = platform.RunScript(ctx, log, script)
	}
	res := &CleanRunResult{
		PerSection:    map[string]float64{},
		ExcludedCount: len(excludePaths),
		RanAt:         time.Now(),
	}
	seenSkip := map[string]bool{}
	addSkip := func(rawLine, note string) {
		if seenSkip[rawLine] {
			return
		}
		seenSkip[rawLine] = true
		res.SkippedCount++
		if note != "" && len(res.SkipNotes) < 3 {
			found := false
			for _, ex := range res.SkipNotes {
				if ex == note {
					found = true
					break
				}
			}
			if !found {
				res.SkipNotes = append(res.SkipNotes, note)
			}
		}
	}
	for _, raw := range strings.Split(out, "\n") {
		line := strings.TrimSpace(raw)
		if strings.HasPrefix(line, markerSection) {
			parts := strings.Split(line, "|")
			if len(parts) >= 3 {
				kb, _ := strconv.ParseFloat(parts[2], 64)
				res.PerSection[parts[1]] = kb
				res.KB += kb
			}
			continue
		}
		if strings.HasPrefix(line, markerTotal) {
			parts := strings.Split(line, "|")
			if len(parts) >= 3 {
				kb, _ := strconv.ParseFloat(parts[1], 64)
				files, _ := strconv.Atoi(parts[2])
				res.KB = kb
				res.Files = files
			}
			continue
		}
		low := strings.ToLower(line)
		switch {
		case strings.Contains(low, "whitelist"):
			addSkip(line, "白名单保护")
		case strings.Contains(low, "in use") || strings.Contains(low, "running"):
			addSkip(line, "正在运行")
		case strings.Contains(low, "protected"):
			addSkip(line, "系统保护")
		case strings.Contains(low, "skipped"):
			addSkip(line, "已跳过")
		}
	}
	if err != nil && res.KB == 0 {
		if elevated && strings.Contains(err.Error(), "已取消管理员授权") {
			return res, err
		}
		return res, fmt.Errorf("清理失败: %w", err)
	}
	return res, nil
}

// ParseCleanItemLine 解析摘要中的一行明细（前缀为 →，或新版 mole 的 ICON_DRY_RUN ○）。
func ParseCleanItemLine(line string) (CleanItem, bool) {
	line = strings.TrimSpace(line)
	rest := ""
	switch {
	case strings.HasPrefix(line, "→"):
		rest = strings.TrimSpace(strings.TrimPrefix(line, "→"))
	case strings.HasPrefix(line, "○"):
		rest = strings.TrimSpace(strings.TrimPrefix(line, "○"))
	default:
		return CleanItem{}, false
	}
	if rest == "" {
		return CleanItem{}, false
	}
	// 去掉 hint 类文案的括号提示
	rest = strings.TrimSuffix(rest, " dry")
	it := CleanItem{}
	parts := strings.Split(rest, ", ")
	if len(parts) > 1 {
		if kb, ok := HumanSizeToKB(parts[len(parts)-1]); ok {
			it.SizeKB = kb
			parts = parts[:len(parts)-1]
		}
	} else if kb, ok := HumanSizeToKB(rest); ok {
		it.SizeKB = kb
		parts = nil
	}
	label := strings.Join(parts, ", ")
	if label == "" {
		label = rest
	}
	// 提取 “223 items” / “1 dirs” 之类的数量说明
	reCount := regexp.MustCompile(`^(.*?)[\s,]*(\d+\s+(?:items?|dirs?))$`)
	if mm := reCount.FindStringSubmatch(strings.TrimSpace(label)); mm != nil {
		label = strings.TrimSpace(strings.TrimRight(strings.TrimSpace(mm[1]), "·"))
		it.Detail = mm[2]
	}
	// "npm cache · would clean" 之类拆成 label 与 detail
	if idx := strings.Index(label, " · "); idx > 0 {
		if it.Detail == "" {
			it.Detail = strings.TrimSpace(label[idx+3:])
		}
		label = strings.TrimSpace(label[:idx])
	}
	it.Label = label
	return it, true
}

var rePathItemCount = regexp.MustCompile(`^(\d+)\s+items?$`)

// ExpandHomePath 将以 "~/" 开头或等于 "~" 的路径展开为用户主目录绝对路径。
func ExpandHomePath(p string) string {
	if p == "~" {
		if home, err := os.UserHomeDir(); err == nil && home != "" {
			return home
		}
		return p
	}
	if strings.HasPrefix(p, "~/") {
		if home, err := os.UserHomeDir(); err == nil && home != "" {
			return filepath.Join(home, p[2:])
		}
	}
	return p
}

// ParseCleanPathLine 解析 EXPORT_LIST_FILE 中形如 "~/Library/Caches  # 11.8GB, 226 items" 的路径行。
func ParseCleanPathLine(raw string) (CleanPathEntry, bool) {
	line := strings.TrimSpace(platform.StripANSI(raw))
	if line == "" || strings.HasPrefix(line, "===") || strings.HasPrefix(line, "#") {
		return CleanPathEntry{}, false
	}
	pathPart := line
	metaPart := ""
	if idx := strings.Index(line, "  # "); idx >= 0 {
		pathPart = strings.TrimSpace(line[:idx])
		metaPart = strings.TrimSpace(line[idx+4:])
	} else if idx := strings.Index(line, " # "); idx >= 0 {
		pathPart = strings.TrimSpace(line[:idx])
		metaPart = strings.TrimSpace(line[idx+3:])
	}
	if pathPart == "" {
		return CleanPathEntry{}, false
	}
	absPath := filepath.Clean(ExpandHomePath(pathPart))
	entry := CleanPathEntry{Path: absPath}
	if metaPart != "" {
		for _, tok := range strings.Split(metaPart, ",") {
			tok = strings.TrimSpace(tok)
			if tok == "" {
				continue
			}
			if kb, ok := HumanSizeToKB(tok); ok {
				entry.SizeKB = kb
				continue
			}
			if mm := rePathItemCount.FindStringSubmatch(strings.ToLower(tok)); mm != nil {
				entry.ItemCount, _ = strconv.Atoi(mm[1])
			}
		}
	}
	fi, err := os.Stat(absPath)
	entry.IsDir = (err == nil && fi.IsDir()) || entry.ItemCount > 1
	return entry, true
}

// MergeCleanPaths 去重并按占用降序排列路径列表。
func MergeCleanPaths(paths []CleanPathEntry) []CleanPathEntry {
	if len(paths) == 0 {
		return nil
	}
	byPath := make(map[string]CleanPathEntry, len(paths))
	for _, p := range paths {
		if prev, ok := byPath[p.Path]; ok {
			if p.SizeKB > prev.SizeKB {
				prev.SizeKB = p.SizeKB
			}
			if p.ItemCount > prev.ItemCount {
				prev.ItemCount = p.ItemCount
			}
			prev.IsDir = prev.IsDir || p.IsDir
			byPath[p.Path] = prev
			continue
		}
		byPath[p.Path] = p
	}
	out := make([]CleanPathEntry, 0, len(byPath))
	for _, p := range byPath {
		out = append(out, p)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].SizeKB != out[j].SizeKB {
			return out[i].SizeKB > out[j].SizeKB
		}
		return out[i].Path < out[j].Path
	})
	return out
}

// ParseCleanReport 解析生成脚本的输出（含有 @@MYMOLE_SECTION@@ 与 @@MYMOLE_PATH@@ 标记）。
func ParseCleanReport(out string, at time.Time) *CleanReport {
	rep := &CleanReport{ScannedAt: at}
	var pending []CleanItem
	var pendingPaths []CleanPathEntry
	for _, raw := range strings.Split(out, "\n") {
		line := strings.TrimSpace(platform.StripANSI(raw))
		switch {
		case strings.HasPrefix(line, markerPath):
			parts := strings.SplitN(line, "|", 3)
			if len(parts) == 3 {
				if pe, ok := ParseCleanPathLine(parts[2]); ok {
					pendingPaths = append(pendingPaths, pe)
				}
			}
		case strings.HasPrefix(line, markerSection):
			parts := strings.Split(line, "|")
			if len(parts) >= 4 {
				id := parts[1]
				kb, _ := strconv.ParseFloat(parts[2], 64)
				files, _ := strconv.Atoi(parts[3])
				if def := CleanCategoryByID(id); def != nil && kb > 0 {
					rep.Categories = append(rep.Categories, CleanCategory{
						ID: id, Title: def.Title, Name: def.Name,
						KB: kb, Files: files, Items: pending,
						Paths:  MergeCleanPaths(pendingPaths),
						IsHint: kb == 0 && files == 0,
					})
				}
			}
			pending = nil
			pendingPaths = nil
		case strings.HasPrefix(line, markerTotal):
			parts := strings.Split(line, "|")
			if len(parts) >= 3 {
				rep.TotalKB, _ = strconv.ParseFloat(parts[1], 64)
				rep.TotalFiles, _ = strconv.Atoi(parts[2])
			}
		case strings.Contains(line, "@@MYMOLE_"):
			// 忽略其他标记
		case strings.Contains(line, "System caches need sudo"):
			rep.SystemSkipped = true
		default:
			if it, ok := ParseCleanItemLine(line); ok {
				pending = append(pending, it)
			}
		}
	}
	return rep
}
