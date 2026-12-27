package app

import (
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	kit "github.com/haigeek/MyMole/internal/ui"
)

// 保留 macOS 标准菜单与快捷键，只替换「关于」的打开动作。
func (a *app) applicationMenu() *mygo.Menu {
	return mygo.NewMenu([]*mygo.MenuItem{
		{Role: mygo.RoleAppMenu, Submenu: []*mygo.MenuItem{
			{ID: "about", Label: "关于 MyMole", Click: func(*mygo.MenuItem, *mygo.Window) { a.showAbout() }},
			mygo.Separator(), {Role: mygo.RoleServices}, mygo.Separator(),
			{Role: mygo.RoleHide}, {Role: mygo.RoleHideOthers}, {Role: mygo.RoleUnhide},
			mygo.Separator(), {Role: mygo.RoleQuit},
		}},
		{Role: mygo.RoleFileMenu}, {Role: mygo.RoleEditMenu}, {Role: mygo.RoleViewMenu}, {Role: mygo.RoleWindowMenu},
	})
}

func (a *app) showAbout() {
	if w := a.aboutWindow; w != nil {
		w.Show()
		w.Focus()
		return
	}
	w := mygo.NewWindow(mygo.WindowOptions{
		Title: "关于 MyMole", Width: 376, Height: 294,
		TitleBarStyle: mygo.TitleBarHiddenInset,
		DisableResize: true, DisableMinimize: true, DisableMaximize: true, DisableFullScreen: true,
		Content: ui.View(a.aboutView),
	})
	a.aboutWindow = w
	w.OnClosed(func() { a.aboutWindow = nil })
}

func (a *app) aboutView() {
	c := ui.Current()
	c.SetThemes(kit.ThemePairFor(a.themeID.Peek()))
	version := mygo.App.Version()
	if version == "" {
		version = "开发版"
	}
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(kit.ColCanvas), s.Align(s.Center), s.Gap(5)).Children(func() {
		ui.Box().DragWindow().Style(s.Width(s.Fill), s.Height(25))
		if icon, err := ui.DecodeBitmapScaled(appIconPNG, 192); err == nil {
			ui.Image(icon).Style(s.Width(88), s.Height(88))
		}
		ui.Text("MyMole").Style(kit.PageTitle)
		ui.Text("版本 "+version+"  ·  内置 "+a.mole.VersionText()).Style(kit.MutedTxt, kit.Tnum)
		ui.Text("查看 Mac 的运行状态和磁盘占用，\n清理系统垃圾、卸载应用并管理启动项。").Style(s.Padding(10, 0), s.FontSize(13), s.LineHeight(1.55), s.TextColor(kit.ColText), s.TextAlign(s.Center))
		ui.Row().Style(s.Align(s.Center), s.Gap(4)).Children(func() {
			credit := s.Of(s.FontSize(12), s.TextColor(kit.ColMuted))
			link := s.Of(s.FontSize(12), s.TextColor(kit.ColBrand), s.Underline(false), s.Hover(s.Underline(true)))
			ui.Text("基于").Style(credit)
			ui.Link("Mole", "https://github.com/tw93/Mole").Style(link)
			ui.Text("和").Style(credit)
			ui.Link("MyGo", "https://github.com/egoist/mygo").Style(link)
			ui.Text("构建").Style(credit)
		})
	})
}
