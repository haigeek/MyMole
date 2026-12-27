package app

import (
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/haigeek/MyMole/internal/mole"
	"github.com/haigeek/MyMole/internal/platform"
	kit "github.com/haigeek/MyMole/internal/ui"
)

// newTestApp 构造离线测试用的 app：不执行外部命令，状态直接注入。
func newTestApp() *app {
	a := newApp(true)
	a.offline = true
	return a
}

func TestCleanPageInteraction(t *testing.T) {
	a := newTestApp()
	rep := &mole.CleanReport{
		ScannedAt:  time.Date(2026, 12, 26, 15, 21, 0, 0, time.Local),
		TotalKB:    18.56 * 1024 * 1024,
		TotalFiles: 320,
		Categories: []mole.CleanCategory{
			{
				ID: "appcache", Title: "App caches", Name: "应用缓存",
				KB: 12.04 * 1024 * 1024, Files: 210,
				Items: []mole.CleanItem{{Label: "User app cache", SizeKB: 12.04 * 1024 * 1024}},
			},
			{
				ID: "dev", Title: "Developer tools", Name: "开发工具缓存",
				KB: 6.52 * 1024 * 1024, Files: 110,
				Items: []mole.CleanItem{{Label: "npm cache", SizeKB: 6.52 * 1024 * 1024}},
				Paths: []mole.CleanPathEntry{
					{Path: "/tmp/demo-npm-cache", SizeKB: 6.52 * 1024 * 1024, ItemCount: 12, IsDir: true},
				},
			},
		},
	}
	a.applyCleanReport(rep)
	a.page.Set("clean")

	tt := ui.NewTester(a.view, 1120, 760)
	if !tt.HasText("系统清理") {
		t.Fatalf("clean page title missing, texts: %v", tt.Texts())
	}
	if !tt.HasText("18.56 GB") {
		t.Errorf("expected total 18.56 GB, texts: %v", tt.Texts())
	}
	if tt.HasText("清理选中项目") || tt.HasText("应用缓存") || tt.HasText("开发工具缓存") || tt.HasText("已选") {
		t.Errorf("scan summary should not show cleanup selections, texts: %v", tt.Texts())
	}
	if err := tt.Click("查看详情"); err != nil {
		t.Fatalf("click view details: %v", err)
	}
	if !tt.HasText("应用缓存") || !tt.HasText("开发工具缓存") {
		t.Errorf("category rows missing, texts: %v", tt.Texts())
	}

	// 点击分类行主体应直接展开具体路径
	if err := tt.Click("开发工具缓存"); err != nil {
		t.Fatalf("click category row to expand: %v", err)
	}
	if exp := a.clean.expanded["dev"]; exp == nil || !exp.Peek() {
		t.Errorf("dev should expand after clicking row body")
	}
	if !tt.HasText("/tmp/demo-npm-cache") {
		t.Errorf("concrete path missing after expand, texts: %v", tt.Texts())
	}

	// 取消勾选“选择 开发工具缓存”，总释放空间应跟着变化
	if err := tt.Click("选择 开发工具缓存"); err != nil {
		t.Fatalf("click category checkbox: %v", err)
	}
	if sig := a.clean.selected["dev"]; sig == nil || sig.Peek() {
		t.Errorf("dev selection should be false after checkbox click")
	}
	if !tt.HasText("12.04 GB") {
		t.Errorf("expected total 12.04 GB after unselect, texts: %v", tt.Texts())
	}
	if !tt.HasText("已选 1 个分类") {
		t.Errorf("expected selection summary, texts: %v", tt.Texts())
	}

	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("signals read once outside bindings: %v", u)
	}
}

func TestAboutView(t *testing.T) {
	a := newTestApp()
	a.mole.Version = "1.33.0"
	item := a.applicationMenu().ItemByID("about")
	if item == nil || item.Label != "关于 MyMole" || item.Click == nil {
		t.Fatal("关于菜单未绑定窗口")
	}
	tt := ui.NewTester(a.aboutView, 376, 294)
	for _, text := range []string{"MyMole", "内置 Mole 1.33.0", "磁盘占用", "Mole", "MyGo"} {
		if !containsAnyText(tt.Texts(), text) {
			t.Errorf("关于窗口缺少 %s", text)
		}
	}
	if tt.HasText("Mole 项目") || tt.HasText("MyGo 项目") {
		t.Fatal("关于窗口应使用行内链接")
	}
}

func TestNavigation(t *testing.T) {
	a := newTestApp()
	tt := ui.NewTester(a.view, 1120, 760)

	// 从概览切到系统监控
	if err := tt.Click("系统监控"); err != nil {
		t.Fatalf("click nav: %v", err)
	}
	if got := a.page.Peek(); got != "status" {
		t.Errorf("page = %q, want status", got)
	}

	// 切到系统优化
	if err := tt.Click("系统优化"); err != nil {
		t.Fatalf("click nav: %v", err)
	}
	if got := a.page.Peek(); got != "optimize" {
		t.Errorf("page = %q, want optimize", got)
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("signals read once outside bindings: %v", u)
	}
}

func TestMonitorPageWithReport(t *testing.T) {
	a := newTestApp()
	a.status.data.Set(&mole.StatusReport{
		Host:           "Mac",
		Uptime:         "3d 4h",
		Procs:          500,
		HealthScore:    82,
		HealthScoreMsg: "Good",
		Hardware:       mole.StatusHardware{Model: "MacBook Air", CPUModel: "Apple M3", OSVersion: "macOS 27"},
		CPU:            mole.StatusCPU{Usage: 31.5, LogicalCPU: 8, PCoreCount: 4, ECoreCount: 4, PerCore: []float64{40, 20, 10, 50}},
		Memory:         mole.StatusMemory{Used: 8 << 30, Total: 16 << 30, UsedPercent: 50},
		Disks:          []mole.StatusDisk{{Mount: "/", Used: 200 << 30, Total: 400 << 30, UsedPercent: 50, Fstype: "apfs"}},
		Batteries:      []mole.StatusBattery{{Percent: 90, Status: "charging", Health: "Normal", CycleCount: 88}},
		TopProcesses:   []mole.StatusProcess{{Name: "WindowServer", CPU: 12.5, Memory: 1.4}},
		FetchedAt:      time.Now(),
	})
	a.page.Set("status")

	tt := ui.NewTester(a.view, 1120, 760)
	for _, want := range []string{"系统监控", "82", "31.5%", "充电中", "WindowServer"} {
		if !tt.HasText(want) {
			t.Errorf("monitor page missing %q, texts: %v", want, tt.Texts())
		}
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("signals read once outside bindings: %v", u)
	}
}

func TestCleanConfirmDialog(t *testing.T) {
	a := newTestApp()
	a.applyCleanReport(&mole.CleanReport{
		ScannedAt: time.Now(),
		Categories: []mole.CleanCategory{
			{ID: "appcache", Name: "应用缓存", KB: 2 * 1024 * 1024, Files: 5},
		},
	})
	a.page.Set("clean")

	tt := ui.NewTester(a.view, 1120, 760)
	if err := tt.Click("查看详情"); err != nil {
		t.Fatalf("click view details: %v", err)
	}
	if err := tt.Click("清理选中项目"); err != nil {
		t.Fatalf("click clean button: %v", err)
	}
	if !a.confirmOpen.Peek() {
		t.Fatal("confirm dialog should open")
	}
	if !tt.HasText("清理选中项目？") {
		t.Errorf("confirm dialog title missing, texts: %v", tt.Texts())
	}
	// 取消后对话框关闭，不触发清理
	if err := tt.Click("取消"); err != nil {
		t.Fatalf("click cancel: %v", err)
	}
	if a.confirmOpen.Peek() {
		t.Error("confirm dialog should close after cancel")
	}
	if a.clean.result.Peek() != nil || a.clean.runJob.Running.Peek() {
		t.Error("clean should not start after cancel")
	}
}

func TestCleanSubTabsAndExpand(t *testing.T) {
	a := newTestApp()
	a.applyCleanReport(&mole.CleanReport{
		ScannedAt: time.Now(),
		TotalKB:   2 * 1024 * 1024,
		Categories: []mole.CleanCategory{
			{
				ID: "dev", Name: "开发工具缓存", KB: 2 * 1024 * 1024, Files: 10,
				Items: []mole.CleanItem{{Label: "npm cache", Detail: "10 items", SizeKB: 2 * 1024 * 1024}},
			},
		},
	})
	a.clean.purgeItems.Set([]mole.ScanCandidate{{Path: "/tmp/p/node_modules", Name: "p / node_modules", Category: "Node 依赖", SizeKB: 500 * 1024, DefaultPick: true, IsDir: true}})
	a.clean.installerItems.Set([]mole.ScanCandidate{{Path: "/tmp/Demo.dmg", Name: "Demo.dmg", Category: "DMG 安装包", SizeKB: 100 * 1024, DefaultPick: true}})
	a.clean.aiItems.Set([]mole.ScanCandidate{{Path: "/tmp/cursor-cache", Name: "Cursor 缓存", Category: "AI 编辑器缓存", SizeKB: 80 * 1024, DefaultPick: true, IsDir: true}})
	a.page.Set("clean")

	tt := ui.NewTester(a.view, 1120, 760)
	if err := tt.Click("查看详情"); err != nil {
		t.Fatalf("click view details: %v", err)
	}
	// 展开明细按钮
	a.clean.expanded["dev"].Set(true)
	if !tt.HasText("npm cache") && !tt.HasText("npm 缓存") {
		t.Errorf("expanded detail missing, texts: %v", tt.Texts())
	}
	// 打开并关闭白名单弹窗
	if err := tt.Click("白名单"); err != nil {
		t.Fatalf("click whitelist: %v", err)
	}
	if !a.whitelistOpen.Peek() || !tt.HasText("清理白名单") {
		t.Fatalf("whitelist dialog should open")
	}
	if err := tt.Click("完成"); err != nil {
		t.Fatalf("click close whitelist: %v", err)
	}
	// 切换子页签
	for _, tc := range []struct{ label, want string }{
		{"项目产物", "p / node_modules"},
		{"旧安装包", "Demo.dmg"},
		{"AI 工具", "Cursor 缓存"},
		{"系统垃圾", "开发工具缓存"},
	} {
		if err := tt.Click(tc.label); err != nil {
			t.Fatalf("click tab %s: %v", tc.label, err)
		}
		if !tt.HasText(tc.want) {
			t.Errorf("tab %s missing %q, texts: %v", tc.label, tc.want, tt.Texts())
		}
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("signals read once outside bindings: %v", u)
	}
}

func TestOptimizeSelectiveCheckboxesAndTools(t *testing.T) {
	a := newTestApp()
	a.applyOptimizeReport(&mole.OptimizeReport{
		Structured: true,
		Count:      2,
		Tasks: []mole.OptimizeTask{
			{Action: "dock_refresh", Name: "Dock Refresh", Details: []string{"Dock refreshed"}, Safe: true},
			{Action: "font_cache_rebuild", Name: "Font Cache Rebuild", Details: []string{"Font cache cleared"}, Safe: true},
		},
		ScannedAt: time.Now(),
	})
	a.page.Set("optimize")

	tt := ui.NewTester(a.view, 1120, 760)
	if !tt.HasText("保持亮屏") || !tt.HasText("清洁屏幕") {
		t.Errorf("utility cards missing, texts: %v", tt.Texts())
	}
	if !tt.HasText("界面与桌面缓存") || !tt.HasText("Dock 刷新") || !tt.HasText("字体缓存重建") {
		t.Errorf("expected module group and task titles, texts: %v", tt.Texts())
	}
	if tt.HasText("执行系统优化") {
		t.Errorf("batch optimize button should be removed")
	}
	if err := tt.Click("执行 Dock 刷新"); err != nil {
		t.Fatalf("click module execute button: %v", err)
	}
	if !a.confirmOpen.Peek() || !tt.HasText("执行 Dock 刷新？") {
		t.Fatalf("expected single module confirm dialog, texts: %v", tt.Texts())
	}
	if err := tt.Click("取消"); err != nil {
		t.Fatalf("click cancel: %v", err)
	}
	if a.confirmOpen.Peek() || a.optimize.runJob.Running.Peek() {
		t.Errorf("dialog should close without starting optimize")
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("signals read once outside bindings: %v", u)
	}
}

func TestAnalyzeBreadcrumbsAndActions(t *testing.T) {
	a := newTestApp()
	a.analyze.report.Set(&mole.AnalyzeReport{
		Path:       "/Users/demo/Documents",
		TotalSize:  300 << 20,
		TotalFiles: 42,
		Entries: []mole.AnalyzeEntry{
			{Name: "Videos", Path: "/Users/demo/Documents/Videos", Size: 200 << 20, IsDir: true},
			{Name: "archive.zip", Path: "/Users/demo/Documents/archive.zip", Size: 100 << 20, IsDir: false},
		},
		AnalyzedAt: time.Now(),
	})
	a.page.Set("analyze")

	tt := ui.NewTester(a.view, 1120, 760)
	for _, want := range []string{"磁盘分析", "Documents", "Videos", "archive.zip", "主目录"} {
		if !tt.HasText(want) {
			t.Errorf("analyze page missing %q, texts: %v", want, tt.Texts())
		}
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("signals read once outside bindings: %v", u)
	}
}

func TestUninstallSubTabsAndSort(t *testing.T) {
	a := newTestApp()
	a.uninstall.apps.Set([]mole.AppInfo{
		{Name: "Zeta", Path: "/Applications/Zeta.app", BundleID: "com.test.zeta", SizeKB: 500 * 1024},
		{Name: "Alpha", Path: "/Applications/Alpha.app", BundleID: "com.test.alpha", SizeKB: 100 * 1024},
	})
	a.uninstall.startupItems.Set([]platform.StartupItem{
		{Label: "com.demo.agent", Path: "/tmp/com.demo.agent.plist", Program: "/usr/bin/true", Scope: "user", Kind: "LaunchAgent", Enabled: true, CanToggle: true},
	})
	a.page.Set("uninstall")

	tt := ui.NewTester(a.view, 1120, 760)
	if !tt.HasText("Zeta") || !tt.HasText("Alpha") {
		t.Fatalf("apps missing, texts: %v", tt.Texts())
	}
	if err := tt.Click("按名称"); err != nil {
		t.Fatalf("click sort: %v", err)
	}
	if a.uninstall.sortBy.Peek() != "name" {
		t.Errorf("sortBy = %q, want name", a.uninstall.sortBy.Peek())
	}
	if err := tt.Click("开机启动项"); err != nil {
		t.Fatalf("click startup tab: %v", err)
	}
	if !tt.HasText("com.demo.agent") {
		t.Errorf("startup item missing, texts: %v", tt.Texts())
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("signals read once outside bindings: %v", u)
	}
}

func TestMonitorProcessFilter(t *testing.T) {
	a := newTestApp()
	a.status.data.Set(&mole.StatusReport{
		HealthScore:    90,
		HealthScoreMsg: "Good",
		TopProcesses: []mole.StatusProcess{
			{PID: 101, Name: "WindowServer", CPU: 12.0, Memory: 1.2},
			{PID: 202, Name: "Finder", CPU: 1.5, Memory: 0.4},
		},
		FetchedAt: time.Now(),
	})
	a.status.procQuery.Set("finder")
	a.page.Set("status")

	tt := ui.NewTester(a.view, 1120, 760)
	if !tt.HasText("Finder") {
		t.Errorf("expected Finder in filtered list, texts: %v", tt.Texts())
	}
	if tt.HasText("WindowServer") {
		t.Errorf("WindowServer should be filtered out")
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("signals read once outside bindings: %v", u)
	}
}

func TestAppearanceSwitcher(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	a := newTestApp()
	tt := ui.NewTester(a.view, 940, 620)
	if kit.LoadAppearance() != mygo.ThemeSystem {
		t.Fatal("首次启动应跟随系统")
	}
	for _, option := range []struct {
		label  string
		source mygo.ThemeSource
	}{
		{"夜间", mygo.ThemeDark}, {"日间", mygo.ThemeLight}, {"跟随系统", mygo.ThemeSystem},
	} {
		if err := tt.Click(option.label); err != nil {
			t.Fatal(err)
		}
		if got := a.appearance.Peek(); got != option.source {
			t.Fatalf("%s 切换结果为 %s", option.label, got)
		}
		if err := kit.SaveAppearance(a.appearance.Peek()); err != nil {
			t.Fatal(err)
		}
		kit.SaveTheme("graphite")
		if kit.LoadAppearance() != option.source || kit.LoadSavedTheme() != "graphite" {
			t.Fatalf("外观和强调色未独立保存 %s", option.label)
		}
	}
}

func TestThemeSwitcher(t *testing.T) {
	a := newTestApp()
	tt := ui.NewTester(a.view, 1120, 760)
	for _, tc := range []struct{ label, want string }{
		{"主题：青瓷青", "cyan"},
		{"主题：极简黑白", "graphite"},
		{"主题：暖陶橘", "amber"},
		{"主题：科技蓝", "blue"},
	} {
		if err := tt.Click(tc.label); err != nil {
			t.Fatalf("click %s: %v", tc.label, err)
		}
		if got := a.themeID.Peek(); got != tc.want {
			t.Errorf("themeID = %q, want %q", got, tc.want)
		}
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("signals read once outside bindings: %v", u)
	}
}

func TestUninstallRefreshAfterRemove(t *testing.T) {
	a := newTestApp()
	zeta := mole.AppInfo{Name: "Zeta", Path: "/Applications/Zeta.app", BundleID: "com.test.zeta", SizeKB: 500 * 1024}
	alpha := mole.AppInfo{Name: "Alpha", Path: "/Applications/Alpha.app", BundleID: "com.test.alpha", SizeKB: 100 * 1024}
	a.uninstall.apps.Set([]mole.AppInfo{zeta, alpha})
	a.selectedAppSig(zeta.Path).Set(true)
	a.page.Set("uninstall")

	var ctx *ui.Context
	tt := ui.NewTester(func() {
		ctx = ui.Current()
		a.view()
	}, 1120, 760)
	if !tt.HasText("已选 1 个应用 · 卸载会同时清理相关残留文件") {
		t.Fatalf("expected reactive selected count in footer, texts: %v", tt.Texts())
	}
	a.finishUninstall(ctx, mole.UninstallResult{Removed: map[string]bool{zeta.Path: true}}, nil)
	if tt.HasText("Zeta") {
		t.Errorf("Zeta should be removed immediately after uninstall, texts: %v", tt.Texts())
	}
	if !tt.HasText("Alpha") {
		t.Errorf("Alpha should remain in list")
	}
	if !tt.HasText("勾选要卸载的应用后点击右侧按钮") {
		t.Errorf("footer should reset after uninstall, texts: %v", tt.Texts())
	}
	if !tt.HasText("卸载所选应用") {
		t.Errorf("uninstall button label should reset, texts: %v", tt.Texts())
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("signals read once outside bindings: %v", u)
	}
}

func TestCleanRescanStates(t *testing.T) {
	a := newTestApp()
	a.page.Set("clean")
	a.applyCleanReport(&mole.CleanReport{Categories: []mole.CleanCategory{{ID: "cache", KB: 1024}}})
	a.clean.detailsOpen.Set(true)
	a.clean.scanJob.Running.Set(true)
	tt := ui.NewTester(a.view, 940, 620)
	if !tt.HasText("停止扫描") || tt.HasText("清理选中项目") || tt.HasText("查看详情") {
		t.Fatalf("重扫时不应操作旧报告 %v", tt.Texts())
	}
	a.clean.scanJob.Running.Set(false)
	a.clean.scanJob.Err.Set("测试错误")
	tt = ui.NewTester(a.view, 940, 620)
	if !tt.HasText("扫描失败") || !tt.HasText("开始扫描") || tt.HasText("清理选中项目") {
		t.Fatalf("重扫失败应显示重试入口 %v", tt.Texts())
	}
}

func TestCleanIdleBeforeScan(t *testing.T) {
	a := newTestApp()
	a.page.Set("clean")

	tt := ui.NewTester(a.view, 1120, 760)
	if !tt.HasText("开始扫描") {
		t.Errorf("expected start scan button on junk tab, texts: %v", tt.Texts())
	}
	if tt.HasText("正在扫描…") || tt.HasText("正在扫描可清理的内容，可能需要一些时间…") {
		t.Errorf("junk tab should not show scanning state before click, texts: %v", tt.Texts())
	}
	for _, tab := range []string{"项目产物", "旧安装包", "AI 工具"} {
		if err := tt.Click(tab); err != nil {
			t.Fatalf("click tab %s: %v", tab, err)
		}
		if !tt.HasText("开始扫描") {
			t.Errorf("tab %s missing start scan button, texts: %v", tab, tt.Texts())
		}
		if tt.HasText("正在扫描…") || tt.HasText("正在扫描，请稍候…") {
			t.Errorf("tab %s should not show scanning state before click, texts: %v", tab, tt.Texts())
		}
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("signals read once outside bindings: %v", u)
	}
}

func TestAnalyzeIdleBeforeStart(t *testing.T) {
	a := newTestApp()
	a.page.Set("analyze")

	tt := ui.NewTester(a.view, 1120, 760)
	if !tt.HasText("开始分析") {
		t.Fatalf("expected start analyze button, texts: %v", tt.Texts())
	}
	if tt.HasText("正在分析磁盘占用，可能需要几十秒…") {
		t.Errorf("analyze page should not show loading state before click")
	}
	if err := tt.Click("下载"); err != nil {
		t.Fatalf("click quick dir 下载: %v", err)
	}
	if !tt.HasText("开始分析") || tt.HasText("正在分析磁盘占用，可能需要几十秒…") {
		t.Errorf("selecting quick dir before first scan should stay idle")
	}
	if got := a.analyze.dir.Peek(); got == "" || got == "/" {
		t.Errorf("expected analyze.dir updated to Downloads, got %q", got)
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("signals read once outside bindings: %v", u)
	}
}

func TestCleanPathCheckboxesAndWhitelistButton(t *testing.T) {
	a := newTestApp()
	cacheDir := "/tmp/demo-caches"
	jbDir := "/tmp/demo-caches/JetBrains"
	yarnDir := "/tmp/demo-caches/Yarn"
	a.applyCleanReport(&mole.CleanReport{
		ScannedAt: time.Now(),
		TotalKB:   11 * 1024 * 1024,
		Categories: []mole.CleanCategory{
			{
				ID: "user", Title: "User essentials", Name: "用户缓存与日志",
				KB: 11 * 1024 * 1024, Files: 85,
				Paths: []mole.CleanPathEntry{{Path: cacheDir, SizeKB: 11 * 1024 * 1024, ItemCount: 2, IsDir: true}},
			},
		},
	})
	a.clean.expanded["user"].Set(true)
	exp, kids, _ := a.cleanPathSignals(cacheDir)
	exp.Set(true)
	kids.Set([]mole.CleanPathEntry{
		{Path: jbDir, SizeKB: 6 * 1024 * 1024, IsDir: true},
		{Path: yarnDir, SizeKB: 5 * 1024 * 1024, IsDir: true},
	})
	a.whitelistItems.Set([]string{})
	a.page.Set("clean")

	tt := ui.NewTester(a.view, 1120, 760)
	if err := tt.Click("查看详情"); err != nil {
		t.Fatalf("click view details: %v", err)
	}
	if tt.HasText("加入白名单") {
		t.Errorf("whitelist button should be icon-only without visible text")
	}
	for _, want := range []string{"JetBrains IDE 缓存", "Yarn 依赖包缓存"} {
		if !tt.HasText(want) {
			t.Errorf("expected Chinese description %q for recognized cache folder, texts: %v", want, tt.Texts())
		}
	}
	if err := tt.Click("清理 " + jbDir); err != nil {
		t.Fatalf("click JetBrains checkbox: %v", err)
	}
	excludes := a.excludedCleanPaths()
	if len(excludes) != 1 || excludes[0] != jbDir {
		t.Fatalf("excludedCleanPaths = %v, want [%s]", excludes, jbDir)
	}
	if !tt.HasText("已选 1 个分类 · 已排除 1 条路径") {
		t.Errorf("expected footer exclusion summary, texts: %v", tt.Texts())
	}
	// 点击纯图标白名单按钮添加 Yarn
	if err := tt.Click("白名单 " + yarnDir); err != nil {
		t.Fatalf("click Yarn whitelist icon button: %v", err)
	}
	if !a.isWhitelistedPathPeek(yarnDir) {
		t.Errorf("expected %s to be whitelisted", yarnDir)
	}
	// 点击单条删除按钮应弹出确认框，确认后立即移除该子项
	if err := tt.Click("删除 " + jbDir); err != nil {
		t.Fatalf("click JetBrains delete icon button: %v", err)
	}
	if !a.confirmOpen.Peek() || !tt.HasText("移入废纸篓？") {
		t.Fatalf("expected trash confirm dialog, texts: %v", tt.Texts())
	}
	if err := tt.Click("确认"); err != nil {
		t.Fatalf("click confirm delete: %v", err)
	}
	if !tt.HasText("已移入废纸篓：" + jbDir) {
		t.Errorf("expected trash toast for %s, texts: %v", jbDir, tt.Texts())
	}
	if got := len(kids.Peek()); got != 1 || kids.Peek()[0].Path != yarnDir {
		t.Errorf("expected only Yarn remaining in kids, got %+v", kids.Peek())
	}
	if err := tt.Click("删除 " + jbDir); err == nil {
		t.Errorf("expected %s delete button to be removed from list after confirm", jbDir)
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("signals read once outside bindings: %v", u)
	}
}

func TestAICleanupGroupedFilterAndQuickSelect(t *testing.T) {
	a := newTestApp()
	a.applyCandidates(a.clean.aiItems, a.clean.aiSelected, []mole.ScanCandidate{
		{Path: "/tmp/codex/log", Name: "Codex 运行日志", Category: "AI CLI 日志", Tool: "Codex", RiskLevel: "safe", SizeKB: 1024, DefaultPick: true, IsDir: true},
		{Path: "/tmp/codex/wt", Name: "Codex 残留 Worktree：demo", Category: "残留 Worktree", Tool: "Codex", RiskLevel: "review", NeedsReview: true, SizeKB: 2048, DefaultPick: false, IsDir: true},
		{Path: "/tmp/pi/logs", Name: "Pi 运行日志", Category: "AI CLI 日志", Tool: "Pi", RiskLevel: "safe", SizeKB: 512, DefaultPick: true, IsDir: true},
		{Path: "/tmp/agy/brain", Name: "AGY 旧会话：abcd1234", Category: "旧会话（>14天）", Tool: "Antigravity (AGY)", RiskLevel: "review", NeedsReview: true, SizeKB: 4096, DefaultPick: false, IsDir: true},
	})
	a.clean.tab.Set("ai")
	a.page.Set("clean")

	tt := ui.NewTester(a.view, 1120, 760)
	for _, want := range []string{"Codex", "Pi", "Antigravity (AGY)", "Codex 运行日志", "Pi 运行日志", "AGY 旧会话：abcd1234"} {
		if !tt.HasText(want) {
			t.Errorf("AI page missing %q, texts: %v", want, tt.Texts())
		}
	}
	if !tt.HasText("已自动保护：") {
		t.Errorf("expected protection strip on AI page")
	}
	// 筛选仅显示 Codex
	if err := tt.Click("Codex"); err != nil {
		t.Fatalf("click Codex filter: %v", err)
	}
	if tt.HasText("Pi 运行日志") || tt.HasText("AGY 旧会话：abcd1234") {
		t.Errorf("Pi/AGY rows should be filtered out when Codex filter is active, texts: %v", tt.Texts())
	}
	if !tt.HasText("Codex 运行日志") {
		t.Errorf("Codex row missing under Codex filter")
	}
	// 切回全部并测试“全不选”与“仅选安全项”
	if err := tt.Click("全部"); err != nil {
		t.Fatalf("click 全部: %v", err)
	}
	if err := tt.Click("全不选"); err != nil {
		t.Fatalf("click 全不选: %v", err)
	}
	for p, sig := range a.clean.aiSelected {
		if sig.Peek() {
			t.Errorf("expected %s unchecked after 全不选", p)
		}
	}
	if err := tt.Click("仅选安全项"); err != nil {
		t.Fatalf("click 仅选安全项: %v", err)
	}
	if !a.clean.aiSelected["/tmp/codex/log"].Peek() || !a.clean.aiSelected["/tmp/pi/logs"].Peek() {
		t.Errorf("safe items should be checked after 仅选安全项")
	}
	if a.clean.aiSelected["/tmp/codex/wt"].Peek() || a.clean.aiSelected["/tmp/agy/brain"].Peek() {
		t.Errorf("review items should stay unchecked after 仅选安全项")
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("signals read once outside bindings: %v", u)
	}
}

func TestWhitelistUndoAndCopyChecklist(t *testing.T) {
	a := newTestApp()
	yarnDir := "/tmp/demo-caches/Yarn"
	jbDir := "/tmp/demo-caches/JetBrains"
	a.applyCleanReport(&mole.CleanReport{
		ScannedAt: time.Now(),
		TotalKB:   11 * 1024 * 1024,
		Categories: []mole.CleanCategory{
			{
				ID: "user", Title: "User essentials", Name: "用户缓存与日志",
				KB: 11 * 1024 * 1024, Files: 10,
				Paths: []mole.CleanPathEntry{
					{Path: jbDir, SizeKB: 6 * 1024 * 1024, IsDir: true},
					{Path: yarnDir, SizeKB: 5 * 1024 * 1024, IsDir: true},
				},
			},
		},
	})
	a.clean.expanded["user"].Set(true)
	a.whitelistItems.Set([]string{})
	a.page.Set("clean")

	tt := ui.NewTester(a.view, 1120, 760)
	if err := tt.Click("查看详情"); err != nil {
		t.Fatalf("click view details: %v", err)
	}
	// 加入白名单后应弹出带“撤销”按钮的提示
	if err := tt.Click("白名单 " + yarnDir); err != nil {
		t.Fatalf("click whitelist icon: %v", err)
	}
	if !a.isWhitelistedPathPeek(yarnDir) || !tt.HasText("撤销") {
		t.Fatalf("expected whitelist toast with 撤销 action, texts: %v", tt.Texts())
	}
	if err := tt.Click("撤销"); err != nil {
		t.Fatalf("click undo whitelist: %v", err)
	}
	if a.isWhitelistedPathPeek(yarnDir) {
		t.Errorf("expected %s removed from whitelist after undo", yarnDir)
	}
	if !a.cleanPathIncludedSig(yarnDir).Peek() {
		t.Errorf("expected %s re-checked after undo", yarnDir)
	}

	// 复制清单
	if err := tt.Click("复制清单"); err != nil {
		t.Fatalf("click copy checklist: %v", err)
	}
	if !containsSub(a.clean.lastCopied, "JetBrains IDE 缓存") || !containsSub(a.clean.lastCopied, "Yarn 依赖包缓存") {
		t.Errorf("unexpected copied checklist: %q", a.clean.lastCopied)
	}

	// 预设按钮：全不选 / 全选 / 推荐
	if err := tt.Click("全不选"); err != nil {
		t.Fatalf("click 全不选: %v", err)
	}
	if a.clean.selected["user"].Peek() {
		t.Errorf("expected user unchecked after 全不选")
	}
	if err := tt.Click("全选"); err != nil {
		t.Fatalf("click 全选: %v", err)
	}
	if !a.clean.selected["user"].Peek() {
		t.Errorf("expected user checked after 全选")
	}
	if err := tt.Click("推荐"); err != nil {
		t.Fatalf("click 推荐: %v", err)
	}
	if !a.clean.selected["user"].Peek() {
		t.Errorf("expected user checked after 推荐")
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("signals read once outside bindings: %v", u)
	}
}

func TestCleanResultCardAndRunningBadge(t *testing.T) {
	a := newTestApp()
	chromeDir := "/Users/demo/Library/Caches/Google/Chrome"
	a.applyCleanReport(&mole.CleanReport{
		ScannedAt: time.Now(),
		TotalKB:   2 * 1024 * 1024,
		Categories: []mole.CleanCategory{
			{
				ID: "browsers", Title: "Browsers", Name: "浏览器缓存",
				KB: 2 * 1024 * 1024, Files: 20,
				Paths: []mole.CleanPathEntry{{Path: chromeDir, SizeKB: 2 * 1024 * 1024, IsDir: true}},
			},
		},
	})
	a.clean.expanded["browsers"].Set(true)
	a.clean.runningProcs.Set(map[string]bool{"google chrome": true})
	a.clean.diskFreeBytes.Set(100 << 30)
	a.clean.result.Set(&mole.CleanRunResult{
		KB:            10 * 1024 * 1024,
		Files:         42,
		ExcludedCount: 1,
		SkippedCount:  2,
		SkipNotes:     []string{"正在运行"},
		RanAt:         time.Now(),
	})
	a.whitelistItems.Set([]string{})
	a.page.Set("clean")

	tt := ui.NewTester(a.view, 1120, 760)
	if err := tt.Click("查看详情"); err != nil {
		t.Fatalf("click view details: %v", err)
	}
	for _, want := range []string{"清理完成", "10.00 GB", "使用中", "约省 ¥", "清理后磁盘可用", "已保留 1 条手动排除路径"} {
		if !containsAnyText(tt.Texts(), want) {
			t.Errorf("missing %q, texts: %v", want, tt.Texts())
		}
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("signals read once outside bindings: %v", u)
	}
}

func TestOverviewHealthFactorsAndAnalyzeColdBadge(t *testing.T) {
	a := newTestApp()
	a.status.data.Set(&mole.StatusReport{
		HealthScore:    62,
		HealthScoreMsg: "Fair",
		Uptime:         "32d",
		UptimeSeconds:  32 * 86400,
		Hardware:       mole.StatusHardware{Model: "MacBook Air", CPUModel: "Apple M3", OSVersion: "macOS 27"},
		Memory:         mole.StatusMemory{Used: 20 << 30, Total: 24 << 30, UsedPercent: 88},
		Disks:          []mole.StatusDisk{{Mount: "/", Used: 200 << 30, Total: 400 << 30, UsedPercent: 50}},
		FetchedAt:      time.Now(),
	})
	a.page.Set("overview")

	tt := ui.NewTester(a.view, 1120, 760)
	if !containsAnyText(tt.Texts(), "影响因素：") {
		t.Errorf("expected health factors line on overview, texts: %v", tt.Texts())
	}
	if !tt.HasText("尚未扫描系统垃圾") {
		t.Errorf("本机详细信息内容应默认展开，texts: %v", tt.Texts())
	}
	for _, want := range []string{"本机详细信息", "macOS", "设备", "处理器", "尚未扫描系统垃圾"} {
		if !tt.HasText(want) {
			t.Errorf("expanded local details missing %q, texts: %v", want, tt.Texts())
		}
	}
	if err := tt.Click("本机详细信息"); err != nil {
		t.Fatalf("click local details to collapse: %v", err)
	}
	if tt.HasText("尚未扫描系统垃圾") {
		t.Errorf("local details should be hidden after collapse, texts: %v", tt.Texts())
	}
	if err := tt.Click("本机详细信息"); err != nil || !tt.HasText("尚未扫描系统垃圾") {
		t.Fatalf("重新展开本机信息失败 %v", err)
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("signals read once outside bindings: %v", u)
	}

	// 磁盘分析冷文件标识与 APFS 提示
	oldFile := "/Users/demo/Documents/old-archive.zip"
	a.analyze.report.Set(&mole.AnalyzeReport{
		Path:       "/Users/demo/Documents",
		TotalSize:  300 << 20,
		TotalFiles: 10,
		Entries:    []mole.AnalyzeEntry{{Name: "old-archive.zip", Path: oldFile, Size: 300 << 20, IsDir: false}},
		AnalyzedAt: time.Now(),
	})
	a.analyze.coldPaths.Set(map[string]bool{oldFile: true})
	a.page.Set("analyze")
	tt2 := ui.NewTester(a.view, 1120, 760)
	if !tt2.HasText("1年以上未动") {
		t.Errorf("expected cold file badge on analyze page, texts: %v", tt2.Texts())
	}
	if !containsAnyText(tt2.Texts(), "APFS 克隆") {
		t.Errorf("expected APFS note on analyze page, texts: %v", tt2.Texts())
	}
	if u := tt2.Untracked(); len(u) > 0 {
		t.Errorf("signals read once outside bindings: %v", u)
	}
}

func TestFDAPermissionBanner(t *testing.T) {
	a := newTestApp()
	a.fdaOK.Set(false)
	a.page.Set("overview")
	tt := ui.NewTester(a.view, 1120, 760)

	msg := "开启磁盘访问权限，让 Mole 清理得更彻底，释放更多空间。"
	if !tt.HasText(msg) || !tt.HasText("打开系统设置") {
		t.Fatalf("overview FDA banner missing, texts: %v", tt.Texts())
	}
	if err := tt.Click("打开系统设置"); err != nil {
		t.Fatalf("click open settings: %v", err)
	}

	// 获得权限后提示条自动隐藏；再次未授权且点击关闭后跨页面保持关闭。
	a.fdaOK.Set(true)
	tt.Frame()
	if tt.HasText(msg) {
		t.Errorf("banner should hide after FDA granted, texts: %v", tt.Texts())
	}
	a.fdaOK.Set(false)
	tt.Frame()
	if err := tt.Click("关闭"); err != nil {
		t.Fatalf("click close banner: %v", err)
	}
	if tt.HasText(msg) {
		t.Errorf("banner should hide after dismiss, texts: %v", tt.Texts())
	}
	a.page.Set("clean")
	tt.Frame()
	if tt.HasText(msg) {
		t.Errorf("dismissed banner should stay hidden on clean page, texts: %v", tt.Texts())
	}
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("signals read once outside bindings: %v", u)
	}
}

func containsSub(s, sub string) bool {
	return len(sub) == 0 || len(s) >= len(sub) && indexOf(s, sub) >= 0
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}

func containsAnyText(texts []string, sub string) bool {
	for _, txt := range texts {
		if containsSub(txt, sub) {
			return true
		}
	}
	return false
}
