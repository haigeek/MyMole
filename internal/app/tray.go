package app

import (
	"fmt"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	kit "github.com/haigeek/MyMole/internal/ui"
)

// 由主线程统一维护，离开优化页不会丢失定时器。
type awakeSession struct {
	timer      *time.Timer
	until      time.Time
	duration   time.Duration
	systemOnly bool
	title      *mygo.MenuItem
	stop       *mygo.MenuItem
	choices    map[time.Duration]*mygo.MenuItem
}

func (a *app) setAwake(on bool, duration time.Duration) {
	a.releaseKeepAwake()
	state := &a.awake
	state.duration = duration
	state.until = time.Time{}
	if on {
		a.acquireAwake()
		if duration > 0 {
			state.until = time.Now().Add(duration)
			deadline := state.until
			if !a.offline {
				state.timer = time.AfterFunc(duration, func() {
					mygo.RunOnMain(func() {
						// 若已重新计时，忽略排队中的旧回调。
						if state.timer != nil && state.until.Equal(deadline) {
							a.setAwake(false, 0)
						}
					})
				})
			}
		}
	}
	a.keepAwakeOn.Set(on)
	a.syncAwakeMenu()
}

func (a *app) acquireAwake() {
	if a.keepAwakeRelease != nil {
		a.keepAwakeRelease()
		a.keepAwakeRelease = nil
	}
	if !a.offline {
		a.keepAwakeRelease = mygo.Power.KeepAwake("MyMole 防止自动休眠", !a.awake.systemOnly)
	}
}

func (a *app) syncAwakeMenu() {
	state := &a.awake
	active := a.keepAwakeOn.Peek()
	description := "临时阻止显示器与系统自动休眠"
	if state.systemOnly {
		description = "仅防止系统休眠，允许屏幕关闭"
	}
	if active && !state.until.IsZero() {
		description += " · 至 " + state.until.Format("15:04")
	}
	a.awakeDescription.Set(description)
	if state.title == nil {
		return
	}
	title := "保持常亮"
	if active {
		if state.systemOnly {
			title = "保持系统唤醒"
		}
		if state.until.IsZero() {
			title += " · 不限时"
		} else {
			title += " · 至 " + state.until.Format("15:04")
		}
	}
	state.title.SetLabel(title)
	state.stop.SetEnabled(active)
	for d, item := range state.choices {
		if item.IsChecked() != (active && d == state.duration) {
			item.SetChecked(active && d == state.duration)
		}
	}
}

func trayAction(label string, icon *ui.SVG, action func()) *mygo.MenuItem {
	item := &mygo.MenuItem{Label: label, Click: func(*mygo.MenuItem, *mygo.Window) { action() }}
	if icon != nil {
		item.Icon = trayMenuIcon(icon)
	}
	return item
}

func (a *app) awakeMenu() *mygo.MenuItem {
	state := &a.awake
	state.choices = make(map[time.Duration]*mygo.MenuItem)
	var items []*mygo.MenuItem
	for _, hours := range []int{1, 2, 4, 8, 12, 0} {
		d := time.Duration(hours) * time.Hour
		label := fmt.Sprintf("%d 小时", hours)
		if d == 0 {
			label = "不限时"
		}
		item := trayAction(label, nil, func() { a.setAwake(true, d) })
		item.Type = mygo.MenuItemRadio
		state.choices[d] = item
		items = append(items, item)
	}
	var modes []*mygo.MenuItem
	for i, label := range []string{"屏幕与系统保持唤醒", "仅系统唤醒，允许息屏"} {
		item := trayAction(label, nil, func() {
			state.systemOnly = i == 1
			if a.keepAwakeOn.Peek() {
				a.acquireAwake()
			}
			a.syncAwakeMenu()
		})
		item.Type = mygo.MenuItemRadio
		item.Checked = (i == 1) == state.systemOnly
		modes = append(modes, item)
	}
	state.stop = trayAction("停止保持常亮", nil, func() { a.setAwake(false, 0) })
	state.stop.Disabled = true
	items = append(items, mygo.Separator(), &mygo.MenuItem{Label: "常亮模式", Submenu: modes}, state.stop)
	state.title = &mygo.MenuItem{Label: "保持常亮", Icon: trayMenuIcon(kit.IcoSun), Submenu: items}
	return state.title
}

func (a *app) showMain(page string) {
	w := a.mainWindow
	if w.IsMinimized() {
		w.Restore()
	}
	mygo.App.Show()
	w.Show()
	mygo.App.Focus()
	w.Focus()
	if page != "" && a.mainUI != nil {
		a.mainUI.Post(func() { a.goPage(page) })
	}
}

func (a *app) openTrayTools(eject *ejectMenu) {
	if a.panel != nil {
		a.panel.Close()
	}
	eject.refresh()
	// macOS 绑定原生菜单后会接管左键，只在右键菜单跟踪期间绑定。
	a.tray.SetMenu(a.trayMenu)
	defer a.tray.SetMenu(nil)
	a.tray.PopUpMenu()
}

func (a *app) installTray() error {
	open := func(label, path string, icon *ui.SVG) *mygo.MenuItem {
		return trayAction(label, icon, func() {
			if err := mygo.Shell.OpenPath(path); err != nil && a.mainUI != nil {
				a.showMain("")
				a.mainUI.Post(func() { a.mainUI.Toast("无法打开" + label + "：" + err.Error()) })
			}
		})
	}
	eject := &ejectMenu{app: a}
	items := []*mygo.MenuItem{
		a.awakeMenu(),
		trayAction("清洁屏幕", kit.IcoBroom, func() { mygo.App.Show(); mygo.App.Focus(); a.openCleanScreen() }),
		mygo.Separator(),
		open("显示器设置", "/System/Library/PreferencePanes/Displays.prefPane", kit.IcoMonitor),
		open("网络设置", "/System/Library/PreferencePanes/Network.prefPane", kit.IcoNetwork),
		open("活动监视器", "/System/Applications/Utilities/Activity Monitor.app", kit.IcoPulse),
		eject.item(nil, "正在读取磁盘…"),
		mygo.Separator(),
		trayAction("系统清理", kit.IcoLayers, func() { a.showMain("clean") }),
		trayAction("系统监控", kit.IcoCPU, func() { a.showMain("status") }),
		trayAction("打开 MyMole", kit.IcoBrand, func() { a.showMain("") }),
		mygo.Separator(),
		trayAction("退出 MyMole", nil, mygo.App.Quit),
	}
	eject.items = items
	a.trayMenu = mygo.NewMenu(items)
	tray, err := mygo.NewTray(mygo.TrayOptions{ID: "mymole.tools", Icon: trayIconPNG(), IconIsTemplate: true, ToolTip: "MyMole · 左键查看状态，右键打开工具"})
	if err != nil {
		return err
	}
	a.tray = tray
	tray.OnClick(a.toggleStatusPanel)
	tray.OnRightClick(func() { a.openTrayTools(eject) })
	if !a.offline {
		eject.refresh()
	} else {
		eject.update(nil, "暂无可弹出的磁盘")
	}
	w := a.mainWindow
	// 仅在菜单栏入口可用时将关闭改为隐藏，退出应用时正常销毁窗口。
	w.OnClose(func(e *mygo.CloseEvent) {
		if !e.Quitting {
			e.PreventDefault()
			w.Hide()
		}
	})
	mygo.App.OnActivate(func(visible bool) {
		if !visible && a.cleanScreenWin == nil && a.panel == nil {
			w.Show()
			w.Focus()
		}
	})
	w.OnFocus(func() {
		if c := a.mainUI; c != nil {
			c.Post(func() {
				switch a.page.Peek() {
				case "overview":
					a.ensureStatus(c, false)
				case "status":
					if !a.monitorTicker {
						a.ensureStatus(c, true)
						a.startMonitorTicker(c)
					}
				}
			})
		}
	})
	return nil
}
