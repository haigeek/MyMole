package app

import (
	"log"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/haigeek/MyMole/internal/mole"
	"github.com/haigeek/MyMole/internal/platform"
	kit "github.com/haigeek/MyMole/internal/ui"
)

var appIconPNG []byte

// 导航条目。
type navPage struct {
	ID    string
	Label string
	Icon  *ui.SVG
}

var navPages = []navPage{
	{"overview", "概览", kit.IcoGrid},
	{"clean", "系统清理", kit.IcoBroom},
	{"uninstall", "应用卸载", kit.IcoPackage},
	{"analyze", "磁盘分析", kit.IcoDisk},
	{"status", "系统监控", kit.IcoPulse},
	{"optimize", "系统优化", kit.IcoSliders},
}

// metricSample 是系统监控的一次采样，用于绘制趋势图。
type metricSample struct {
	CPUTemp, GPUTemp float64
	GPU              float64 // 负值表示无采样
	CPU              float64
	Mem              float64
	RX               float64
	TX               float64
}

// 各页面状态。

type statusState struct {
	job       *kit.Job
	data      *ui.Signal[*mole.StatusReport]
	samples   *ui.Signal[[]metricSample]
	procQuery *ui.Signal[string]
	icons     processIconCache
}

type cleanState struct {
	detailsOpen         *ui.Signal[bool]   // 仅在用户查看扫描明细后显示清理操作
	tab                 *ui.Signal[string] // junk / purge / installer / ai
	scanJob             *kit.Job
	runJob              *kit.Job
	report              *ui.Signal[*mole.CleanReport]
	result              *ui.Signal[*mole.CleanRunResult]
	selected            map[string]*ui.Signal[bool]
	expanded            map[string]*ui.Signal[bool]
	showAllPaths        map[string]*ui.Signal[bool]
	pathExpanded        map[string]*ui.Signal[bool]
	pathChildren        map[string]*ui.Signal[[]mole.CleanPathEntry]
	pathLoading         map[string]*ui.Signal[bool]
	pathIncluded        map[string]*ui.Signal[bool]
	pathShowAllChildren map[string]*ui.Signal[bool]
	includeSystem       *ui.Signal[bool]

	purgeJob          *kit.Job
	purgeItems        *ui.Signal[[]mole.ScanCandidate]
	purgeSelected     map[string]*ui.Signal[bool]
	installerJob      *kit.Job
	installerItems    *ui.Signal[[]mole.ScanCandidate]
	installerSelected map[string]*ui.Signal[bool]
	aiJob             *kit.Job
	aiItems           *ui.Signal[[]mole.ScanCandidate]
	aiSelected        map[string]*ui.Signal[bool]
	aiToolFilter      *ui.Signal[string]
	aiExpanded        map[string]*ui.Signal[bool]

	diskFreeBytes *ui.Signal[uint64]
	runningProcs  *ui.Signal[map[string]bool]
	lastCopied    string
}

type optimizeState struct {
	scanJob      *kit.Job
	runJob       *kit.Job
	report       *ui.Signal[*mole.OptimizeReport]
	summary      *ui.Signal[string]
	selected     map[string]*ui.Signal[bool]
	activeAction *ui.Signal[string]
	doneAt       map[string]*ui.Signal[string]
}

type uninstallState struct {
	tab          *ui.Signal[string] // apps / startup
	sortBy       *ui.Signal[string] // size / name
	scanJob      *kit.Job
	runJob       *kit.Job
	apps         *ui.Signal[[]mole.AppInfo]
	selected     map[string]*ui.Signal[bool]
	query        *ui.Signal[string]
	lastDone     *ui.Signal[string]
	needsAdmin   *ui.Signal[bool]
	pendingAdmin []mole.AppInfo

	inspectOpen  *ui.Signal[bool]
	inspectApp   *ui.Signal[mole.AppInfo]
	inspectJob   *kit.Job
	inspectFiles *ui.Signal[[]mole.ResidualFile]

	startupJob   *kit.Job
	startupItems *ui.Signal[[]platform.StartupItem]
	startupBusy  *ui.Signal[bool]
	startupQuery *ui.Signal[string]
}

type analyzeState struct {
	job       *kit.Job
	dir       *ui.Signal[string]
	report    *ui.Signal[*mole.AnalyzeReport]
	coldPaths *ui.Signal[map[string]bool]
}

// app 保存窗口的全局状态；页面切换不会丢失数据。
type app struct {
	offline    bool // 测试模式：不执行外部命令
	page       *ui.Signal[string]
	themeID    *ui.Signal[string]
	appearance *ui.Signal[mygo.ThemeSource]
	mole       *mole.Mole

	fdaOK        *ui.Signal[bool]
	fdaDismissed *ui.Signal[bool]

	keepAwakeOn      *ui.Signal[bool]
	awakeDescription *ui.Signal[string]
	keepAwakeRelease func()
	awake            awakeSession
	mainWindow       *mygo.Window
	aboutWindow      *mygo.Window
	mainUI           *ui.Context
	tray             *mygo.Tray
	trayMenu         *mygo.Menu
	panel            *mygo.Window
	cleanScreenWin   *mygo.Window

	whitelistOpen  *ui.Signal[bool]
	whitelistItems *ui.Signal[[]string]
	whitelistInput *ui.Signal[string]

	status    *statusState
	clean     *cleanState
	optimize  *optimizeState
	uninstall *uninstallState
	analyze   *analyzeState

	// logsOpen 控制日志面板是否展开（各任务共享）。
	logsOpen *ui.Signal[bool]
	// monitorTicker 表示监控自动刷新的定时链正在运行（仅主线程读写）。
	monitorTicker bool

	confirmOpen    *ui.Signal[bool]
	confirmTitle   *ui.Signal[string]
	confirmMessage *ui.Signal[string]
	confirmAction  *ui.Signal[func()]
}

func newApp(offline bool) *app {
	fdaOK := true
	themeID := kit.AccentPresets[0].ID
	appearance := mygo.ThemeSystem
	if !offline {
		fdaOK = platform.HasFullDiskAccess()
		themeID = kit.LoadSavedTheme()
		appearance = kit.LoadAppearance()
	}
	a := &app{
		offline:          offline,
		page:             ui.NewSignal("overview"),
		themeID:          ui.NewSignal(themeID),
		appearance:       ui.NewSignal(appearance),
		fdaOK:            ui.NewSignal(fdaOK),
		fdaDismissed:     ui.NewSignal(false),
		keepAwakeOn:      ui.NewSignal(false),
		awakeDescription: ui.NewSignal("临时阻止显示器与系统自动休眠"),
		whitelistOpen:    ui.NewSignal(false),
		whitelistItems:   ui.NewSignalFunc[[]string](nil, nil),
		whitelistInput:   ui.NewSignal(""),
		status: &statusState{
			job:       kit.NewJob(),
			data:      ui.NewSignal[*mole.StatusReport](nil),
			samples:   ui.NewSignalFunc[[]metricSample](nil, nil),
			procQuery: ui.NewSignal(""),
		},
		clean: &cleanState{
			detailsOpen:         ui.NewSignal(false),
			tab:                 ui.NewSignal("junk"),
			scanJob:             kit.NewJob(),
			runJob:              kit.NewJob(),
			report:              ui.NewSignal[*mole.CleanReport](nil),
			result:              ui.NewSignal[*mole.CleanRunResult](nil),
			selected:            map[string]*ui.Signal[bool]{},
			expanded:            map[string]*ui.Signal[bool]{},
			showAllPaths:        map[string]*ui.Signal[bool]{},
			pathExpanded:        map[string]*ui.Signal[bool]{},
			pathChildren:        map[string]*ui.Signal[[]mole.CleanPathEntry]{},
			pathLoading:         map[string]*ui.Signal[bool]{},
			pathIncluded:        map[string]*ui.Signal[bool]{},
			pathShowAllChildren: map[string]*ui.Signal[bool]{},
			includeSystem:       ui.NewSignal(false),
			purgeJob:            kit.NewJob(),
			purgeItems:          ui.NewSignalFunc[[]mole.ScanCandidate](nil, nil),
			purgeSelected:       map[string]*ui.Signal[bool]{},
			installerJob:        kit.NewJob(),
			installerItems:      ui.NewSignalFunc[[]mole.ScanCandidate](nil, nil),
			installerSelected:   map[string]*ui.Signal[bool]{},
			aiJob:               kit.NewJob(),
			aiItems:             ui.NewSignalFunc[[]mole.ScanCandidate](nil, nil),
			aiSelected:          map[string]*ui.Signal[bool]{},
			aiToolFilter:        ui.NewSignal(""),
			aiExpanded:          map[string]*ui.Signal[bool]{},
			diskFreeBytes:       ui.NewSignal[uint64](0),
			runningProcs:        ui.NewSignalFunc[map[string]bool](nil, nil),
		},
		optimize: &optimizeState{
			scanJob:      kit.NewJob(),
			runJob:       kit.NewJob(),
			report:       ui.NewSignal[*mole.OptimizeReport](nil),
			summary:      ui.NewSignal(""),
			selected:     map[string]*ui.Signal[bool]{},
			activeAction: ui.NewSignal(""),
			doneAt:       map[string]*ui.Signal[string]{},
		},
		uninstall: &uninstallState{
			tab:          ui.NewSignal("apps"),
			sortBy:       ui.NewSignal("size"),
			scanJob:      kit.NewJob(),
			runJob:       kit.NewJob(),
			apps:         ui.NewSignalFunc[[]mole.AppInfo](nil, nil),
			selected:     map[string]*ui.Signal[bool]{},
			query:        ui.NewSignal(""),
			lastDone:     ui.NewSignal(""),
			needsAdmin:   ui.NewSignal(false),
			inspectOpen:  ui.NewSignal(false),
			inspectApp:   ui.NewSignalFunc(mole.AppInfo{}, nil),
			inspectJob:   kit.NewJob(),
			inspectFiles: ui.NewSignalFunc[[]mole.ResidualFile](nil, nil),
			startupJob:   kit.NewJob(),
			startupItems: ui.NewSignalFunc[[]platform.StartupItem](nil, nil),
			startupBusy:  ui.NewSignal(false),
			startupQuery: ui.NewSignal(""),
		},
		analyze: &analyzeState{
			job:       kit.NewJob(),
			dir:       ui.NewSignal(""),
			report:    ui.NewSignal[*mole.AnalyzeReport](nil),
			coldPaths: ui.NewSignalFunc[map[string]bool](nil, nil),
		},
		logsOpen:       ui.NewSignal(false),
		confirmOpen:    ui.NewSignal(false),
		confirmTitle:   ui.NewSignal(""),
		confirmMessage: ui.NewSignal(""),
		confirmAction:  ui.NewSignalFunc[func()](nil, nil),
	}
	if offline {
		a.mole = &mole.Mole{Path: "mock", Libexec: "mock", Harness: "mock"}
	} else {
		a.mole = mole.FindMole()
	}
	return a
}

// goPage 切换页面并收起上页面的日志面板。
func (a *app) goPage(id string) {
	a.logsOpen.Set(false)
	a.page.Set(id)
}

// openFDASettings 打开系统设置的“完全磁盘访问权限”面板，失败时提示手动路径。
func (a *app) openFDASettings(c *ui.Context) {
	if a.offline {
		return
	}
	if err := platform.OpenFullDiskAccessSettings(); err != nil {
		c.Toast("无法打开系统设置，请手动前往「隐私与安全性 → 完全磁盘访问权限」")
	}
}

// ask 打开确认对话框。
func (a *app) ask(title, message string, action func()) {
	a.confirmTitle.Set(title)
	a.confirmMessage.Set(message)
	a.confirmAction.Set(action)
	a.confirmOpen.Set(true)
}

// confirmDialog 渲染全局确认对话框；确认按钮标红，默认焦点落在“取消”。
func (a *app) confirmDialog() {
	ui.AlertDialog(a.confirmOpen, a.confirmTitle, a.confirmMessage,
		ui.AlertButton{Label: "取消"},
		ui.AlertButton{Label: "确认", Destructive: true, OnClick: func() {
			if fn := a.confirmAction.Peek(); fn != nil {
				fn()
			}
		}},
	)
}

func (a *app) appearancePicker() {
	c := ui.Current()
	ui.Row().Style(s.Width(s.Fill), s.Direction(s.Horizontal), s.Padding(3), s.Radius(9), s.Background(kit.ColTrack)).Children(func() {
		for _, option := range []struct {
			source mygo.ThemeSource
			label  string
			icon   *ui.SVG
		}{
			{mygo.ThemeLight, "日间", kit.IcoSun}, {mygo.ThemeDark, "夜间", kit.IcoMoon}, {mygo.ThemeSystem, "跟随系统", kit.IcoMonitor},
		} {
			active := func() bool { return a.appearance.Get() == option.source }
			ui.Button("").Label(option.label).Tooltip(option.label).Style(
				s.Basis(0), s.Grow(1), s.Height(26), s.MinWidth(0), s.Padding(0), s.Align(s.Center), s.Justify(s.Center),
				s.FontSize(12), s.Radius(7), s.BorderWidth(0), s.TextColor(kit.ColMuted),
				s.Background(s.Transparent), s.Hover(s.Background(kit.ColRowHover)),
				s.When(active, s.Background(kit.ColCardBg), s.TextColor(kit.ColText), s.FontWeight(s.Medium)),
			).OnClick(func() {
				if a.appearance.Peek() == option.source {
					return
				}
				a.appearance.Set(option.source)
				if a.offline {
					return
				}
				mygo.Theme.SetSource(option.source)
				if err := kit.SaveAppearance(option.source); err != nil {
					c.Toast("外观已切换，但未能保存偏好设置")
				}
			}).Children(func() {
				ui.Icon(option.icon).Style(s.Width(15), s.Height(15), s.TextColor(kit.ColMuted), s.When(active, s.TextColor(kit.ColBrand)))
			})
		}
	})
}

// sidebar 渲染左侧导航（含品牌徽标、分组秩序与柔和选中底色）。
func (a *app) sidebar(c *ui.Context) {
	bar := c.TitleBar()
	vibrant := c.Vibrancy()
	groups := []struct {
		title string
		ids   []string
	}{
		{"", []string{"overview"}},
		{"清理与维护", []string{"clean", "uninstall", "optimize"}},
		{"分析与监控", []string{"analyze", "status"}},
	}
	byID := map[string]navPage{}
	for _, p := range navPages {
		byID[p.ID] = p
	}

	ui.Column().Style(kit.SideCol, s.Dynamic(func() s.Attr {
		if vibrant.Get() {
			// 深色时覆盖原生的暖灰材质，浅色仍保留系统毛玻璃。
			return s.Background(s.LightDark(s.Transparent, kit.SideDark))
		}
		return s.Background(kit.ColSideBg)
	})).Children(func() {
		// 融合标题栏红绿灯占位与窗口拖拽区
		ui.Box().DragWindow().Style(s.Dynamic(func() s.Attr {
			h := bar.Get().Height - 4
			if h < 26 {
				h = 26
			}
			return s.Of(s.Height(h), s.Width(s.Fill))
		}))
		// 品牌标识
		ui.Row().DragWindow().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.Padding(2, 10, 10, 10)).Children(func() {
			ui.Icon(kit.IcoBrand).Style(s.Width(27), s.Height(27), s.TextColor(kit.ColText))
			ui.Column().Style(s.Gap(0)).Children(func() {
				ui.Text("MyMole").Style(kit.SideTitle)
				ui.Text("for Mac").Style(s.FontSize(10), s.TextColor(kit.ColFaint), s.LetterSpacing(0.2))
			})
		})
		for _, g := range groups {
			if g.title != "" {
				ui.Text(g.title).Style(kit.NavGroup)
			}
			for _, id := range g.ids {
				p := byID[id]
				active := func() bool { return a.page.Get() == p.ID }
				ui.Row().Style(kit.NavRow,
					s.When(active, kit.NavRowActive),
				).OnClick(func() { a.goPage(p.ID) }).Children(func() {
					ui.Icon(p.Icon).Style(kit.NavIcon, s.When(active, kit.NavIconOn))
					ui.Text(p.Label).Style(kit.NavLabel, s.When(active, kit.NavLabelOn))
				})
			}
		}
		ui.Spacer()
		a.sidebarFooter()
	})
}

// sidebarFooter 显示主题色、mole 版本与连接状态。
func (a *app) sidebarFooter() {
	ui.Column().Style(s.Width(s.Fill), s.Gap(4), s.Padding(8, 8, 4, 8), s.BorderWidth(1, 0, 0, 0), s.BorderColor(kit.ColBorder)).Children(func() {
		a.appearancePicker()
		ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(6), s.Padding(6, 0, 4, 0)).Children(func() {
			ui.Text("主题").Style(s.FontSize(11), s.TextColor(kit.ColFaint))
			ui.Spacer()
			for _, p := range kit.AccentPresets {
				p := p
				selected := func() bool { return a.themeID.Get() == p.ID }
				ui.Box().Style(
					s.Width(16), s.Height(16), s.Radius(8),
					s.Align(s.Center), s.Justify(s.Center),
					s.Cursor(s.CursorPointer),
				).Label("主题：" + p.Name).Tooltip(p.Name).OnClick(func() {
					a.themeID.Set(p.ID)
					if !a.offline {
						kit.SaveTheme(p.ID)
					}
				}).Children(func() {
					ui.Box().Style(
						s.Width(10), s.Height(10), s.Radius(5), s.Background(p.Swatch),
						s.When(selected, s.Width(14), s.Height(14), s.Radius(7)),
					)
				})
			}
		})
		label, tint := a.mole.VersionText()+" · 内置", kit.ColGood
		if a.mole.Err != nil {
			label, tint = "内置 Mole 不可用", kit.ColBad
		}
		ui.Row().Style(s.Align(s.Center), s.Gap(7), s.Padding(2, 0, 0, 0)).Children(func() {
			ui.Box().Style(s.Width(6), s.Height(6), s.Radius(3), s.Background(tint))
			ui.Text(label).Style(s.FontSize(11), s.TextColor(kit.ColFaint))
		})
	})
}

// view 构建整个窗口界面。
func (a *app) view() {
	c := ui.Current()
	a.mainUI = c
	light, dark := kit.ThemePairFor(a.themeID.Peek())
	c.SetThemes(light, dark)
	ui.Watch(a.themeID.Get, func(id, prev string) {
		if id == prev {
			return
		}
		l, d := kit.ThemePairFor(id)
		c.SetThemes(l, d)
	})

	vibrant := c.Vibrancy()
	c.Root().Style(s.Dynamic(func() s.Attr {
		if vibrant.Get() {
			return s.Background(s.Transparent)
		}
		return s.Attr{}
	}))

	// ⌘1–⌘6 快速切换页面
	keys := []ui.Key{ui.Key1, ui.Key2, ui.Key3, ui.Key4, ui.Key5, ui.Key6}
	for i, p := range navPages {
		id := p.ID
		ui.Shortcut(ui.Cmd, keys[i], func() { a.goPage(id) })
	}

	ui.Row().Style(kit.RootRow, s.Dynamic(func() s.Attr {
		if vibrant.Get() {
			return s.Background(s.Transparent)
		}
		return s.Background(s.Palette.Background)
	})).Children(func() {
		a.sidebar(c)
		ui.Column().Style(s.Grow(1), s.Height(s.Fill), s.Background(kit.ColCanvas)).Children(func() {
			ui.DynamicOn(a.page.Get, func(p string) {
				ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), kit.TransitionPageEnter, s.Enter(s.Opacity(0), s.Y(6))).Children(func() {
					switch p {
					case "overview":
						a.overviewPage(c)
					case "clean":
						a.cleanPage(c)
					case "uninstall":
						a.uninstallPage(c)
					case "analyze":
						a.analyzePage(c)
					case "status":
						a.monitorPage(c)
					case "optimize":
						a.optimizePage(c)
					}
				})
			})
		})
	})
	a.confirmDialog()
	a.whitelistDialog(c)
	a.residualDialog(c)
}

func (a *app) releaseKeepAwake() {
	if a.awake.timer != nil {
		a.awake.timer.Stop()
		a.awake.timer = nil
	}
	if a.keepAwakeRelease != nil {
		a.keepAwakeRelease()
		a.keepAwakeRelease = nil
	}
}

// Run 启动 MyMole 桌面应用。
func Run(iconPNG []byte) {
	appIconPNG = iconPNG
	a := newApp(false)
	mygo.Theme.SetSource(a.appearance.Peek())
	mygo.App.OnQuit(func() {
		a.releaseKeepAwake()
	})
	mygo.App.WhenReady(func() {
		mygo.App.SetMenu(a.applicationMenu())
		_ = mygo.App.Dock.SetIcon(appIconPNG)
		a.mainWindow = mygo.NewWindow(mygo.WindowOptions{
			Title:         "MyMole",
			Width:         1120,
			Height:        760,
			MinWidth:      940,
			MinHeight:     620,
			TitleBarStyle: mygo.TitleBarHiddenInset,
			Vibrancy:      mygo.VibrancySidebar,
			StateKey:      "main",
			Content:       ui.View(a.view),
		})
		if err := a.installTray(); err != nil {
			log.Printf("未能创建菜单栏工具，保留正常关闭行为：%v", err)
		}
		// 从系统设置切回窗口时重新探测权限，已授权则自动收起提示条。
		a.mainWindow.OnFocus(func() {
			a.fdaOK.Set(platform.HasFullDiskAccess())
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
