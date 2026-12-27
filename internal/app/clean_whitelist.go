package app

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/haigeek/MyMole/internal/platform"
	kit "github.com/haigeek/MyMole/internal/ui"
)

// ---------------------------------------------------------------------------
// 白名单管理弹窗
// ---------------------------------------------------------------------------

func (a *app) openWhitelist() {
	if !a.offline {
		items, err := platform.LoadWhitelist(platform.WhitelistPath())
		if err == nil {
			a.whitelistItems.Set(items)
		} else {
			a.whitelistItems.Set([]string{})
		}
	} else if a.whitelistItems.Peek() == nil {
		a.whitelistItems.Set([]string{})
	}
	a.whitelistInput.Set("")
	a.whitelistOpen.Set(true)
}

func (a *app) whitelistDialog(c *ui.Context) {
	ui.Dialog(a.whitelistOpen, func(panel ui.Element) {
		panel.Style(s.Width(520), s.Padding(20), s.Gap(12), s.Radius(8),
			kit.TransitionDialog, s.Enter(s.Opacity(0), s.Scale(0.96)), s.Exit(s.Opacity(0), s.Scale(0.97)))
		ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Icon(kit.IcoShield).Style(s.Width(16), s.Height(16), s.TextColor(kit.ColMuted))
			ui.Column().Style(s.Grow(1), s.Gap(1)).Children(func() {
				ui.Text("清理白名单").Style(s.FontSize(15), s.FontWeight(s.Bold), s.TextColor(kit.ColText))
				ui.Text("以下路径或规则在清理时将被跳过（与 mole CLI 共用 ~/.config/mole/whitelist）").Style(kit.SmallTxt)
			})
			kit.CompactIconBtn(kit.IcoX, "关闭", func() { a.whitelistOpen.Set(false) })
		})

		// 添加规则输入行
		ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.TextInput(a.whitelistInput).Placeholder("例如：~/Library/Caches/com.example/*").Label("白名单规则").Style(s.Grow(1), s.Radius(6))
			kit.IconButton(kit.IcoPlus, "添加", true).OnClick(func() {
				rule := strings.TrimSpace(a.whitelistInput.Peek())
				if rule == "" {
					return
				}
				items := append([]string(nil), a.whitelistItems.Peek()...)
				dup := false
				for _, it := range items {
					if it == rule {
						dup = true
						break
					}
				}
				if !dup {
					items = append(items, rule)
					a.whitelistItems.Set(items)
					if !a.offline {
						if err := platform.SaveWhitelist(platform.WhitelistPath(), items); err != nil {
							c.Toast("保存失败：" + err.Error())
							return
						}
					}
				}
				a.whitelistInput.Set("")
			})
		})

		// 规则列表
		ui.Box().Style(s.Width(s.Fill), s.MaxHeight(260), s.Radius(6), s.Background(kit.ColCardBg), s.BorderWidth(1), s.BorderColor(kit.ColLine), s.Padding(6)).Children(func() {
			ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(244)).Children(func() {
				ui.Dynamic(func() {
					items := a.whitelistItems.Get()
					if len(items) == 0 {
						ui.Text("暂无自定义白名单规则").Style(kit.MutedTxt, s.Padding(16, 8))
						return
					}
					ui.Column().Style(s.Width(s.Fill), s.Gap(2)).Children(func() {
						for _, rule := range items {
							rule := rule
							ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.Padding(5, 8), s.Radius(5), s.Hover(s.Background(kit.ColRowHover))).Children(func() {
								ui.Text(rule).Style(s.FontSize(12), s.TextColor(kit.ColText), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
								kit.CompactIconBtn(kit.IcoTrash, "移除", func() {
									cur := a.whitelistItems.Peek()
									next := make([]string, 0, len(cur))
									for _, it := range cur {
										if it != rule {
											next = append(next, it)
										}
									}
									a.whitelistItems.Set(next)
									if !a.offline {
										if err := platform.SaveWhitelist(platform.WhitelistPath(), next); err != nil {
											c.Toast("保存失败：" + err.Error())
										}
									}
								})
							})
						}
					})
				})
			})
		})

		ui.Row().Style(s.Direction(s.Horizontal), s.Justify(s.End)).Children(func() {
			ui.Button("完成").Style(kit.GhostStyle).OnClick(func() { a.whitelistOpen.Set(false) })
		})
	})
}
