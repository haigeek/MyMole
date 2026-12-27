package app

import (
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/haigeek/MyMole/internal/mole"
	kit "github.com/haigeek/MyMole/internal/ui"
)

const panelWidth, panelHeight = 352, 750

func (a *app) toggleStatusPanel() {
	if a.panel != nil {
		a.panel.Close()
		return
	}
	height := panelHeight
	// 给系统弹窗的箭头和阴影留出空间，小屏幕可滚动查看底部内容。
	if work := mygo.Screen.DisplayMatching(a.tray.Bounds()).WorkArea.Height; work > 48 {
		height = min(height, work-36)
	}
	w := mygo.NewFlyout(mygo.FlyoutOptions{
		Tray: a.tray, Placement: mygo.PlacementBottom, Width: panelWidth, Height: height,
		Hidden: true, Focusable: true, Shadow: true, Popover: true, Content: ui.View(a.statusPanel),
	})
	a.panel = w
	w.OnClosed(func() {
		if a.panel == w {
			a.panel = nil
		}
	})
	w.Show()
	// 采集任务绑定主窗口，关闭浮层时仍能正常完成正在进行的采样。
	if !a.offline && a.mainUI != nil && a.mole.Path != "" {
		c := a.mainUI
		var tick func()
		tick = func() {
			if a.panel != w {
				return
			}
			if !a.monitorTicker {
				a.ensureStatus(c, true)
			}
			c.After(2*time.Second, tick)
		}
		c.Post(tick)
	}
}

var (
	panelGreen   = s.LightDark(s.Hex("#157C65"), s.Hex("#54CEAA"))
	panelBlue    = s.LightDark(s.Hex("#3476BD"), s.Hex("#6AA5E5"))
	panelGold    = s.LightDark(s.Hex("#92651F"), s.Hex("#E5C17D"))
	panelOrange  = s.LightDark(s.Hex("#AF6523"), s.Hex("#E7A769"))
	panelCaption = s.Of(s.FontSize(11), s.FontWeight(s.Medium), s.TextColor(kit.ColMuted), s.SingleLine(true), kit.Tnum)
	panelCard    = s.Of(s.Radius(11), s.Padding(8, 10), s.Gap(4), s.Background(s.LightDark(s.RGBA(255, 255, 255, 0.68), s.RGBA(255, 255, 255, 0.06))), s.BorderWidth(1), s.BorderColor(s.LightDark(s.RGBA(35, 50, 68, 0.08), s.RGBA(255, 255, 255, 0.085))))
)

func panelBadge(text string) {
	if text != "" {
		ui.Text(text).Style(panelCaption, s.FontSize(10.5), s.Background(s.LightDark(s.RGBA(30, 40, 60, 0.06), s.RGBA(255, 255, 255, 0.09))), s.Radius(4), s.Padding(2, 5))
	}
}

func (a *app) panelOpenPage(page string) {
	if a.offline {
		return
	}
	if a.panel != nil {
		a.panel.Close()
	}
	a.showMain(page)
}

func (a *app) statusPanel() {
	c := ui.Current()
	c.SetThemes(kit.ThemePairFor(a.themeID.Peek()))
	tint := s.LightDark(s.RGBA(241, 245, 250, 0.78), s.RGBA(18, 20, 25, 0.66))
	if !c.Vibrancy().Peek() {
		tint = kit.ColCanvas
	}
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tint)).Children(func() {
		ui.ScrollView().Style(kit.PageScroll).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(8), s.Padding(10)).Children(func() {
				if a.mole.Path == "" {
					moleMissingCard()
					return
				}
				ui.Dynamic(func() {
					rep := a.status.data.Get()
					if a.status.job.Err.Get() != "" {
						ui.Text("状态读取失败，正在重试…").Style(panelCaption, s.TextColor(kit.ColWarn))
					}
					if rep == nil {
						if a.status.job.Err.Get() == "" {
							kit.LoadingRow(func() string { return "正在读取系统状态…" })
						}
						return
					}
					panelHeader(rep)
					panelMetrics(rep, a.status.samples.Get())
					if len(rep.Batteries) > 0 {
						panelBattery(rep)
					}
					a.panelProcesses(rep)
				})
				ui.Row().Style(s.Align(s.Center), s.Gap(6), s.Padding(0, 3)).Children(func() {
					ui.Text(func() string {
						if r := a.status.data.Get(); r != nil && !r.FetchedAt.IsZero() {
							return "更新于 " + r.FetchedAt.Format("15:04:05")
						}
						return "MyMole"
					}).Style(panelCaption)
					ui.Spacer()
					kit.SmallIconButton(kit.IcoPulse, "系统监控").OnClick(func() { a.panelOpenPage("status") })
				})
			})
		})
	})
}

func panelHeader(r *mole.StatusReport) {
	ui.Column().Style(s.Gap(5)).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(7)).Children(func() {
			color := panelGreen
			if r.HealthScore < 75 {
				color = kit.ColWarn
			}
			if r.HealthScore < 40 {
				color = kit.ColBad
			}
			ui.Icon(kit.IcoSun).Style(s.Width(23), s.Height(23), s.TextColor(color))
			ui.Text(fmt.Sprintf("%.0f", r.HealthScore)).Style(s.FontSize(28), s.FontWeight(s.Bold), s.TextColor(kit.ColText), kit.Tnum)
			ui.Text(mole.TranslateHealthMsg(r.HealthScoreMsg)).Style(panelCaption, s.FontSize(13), s.Shrink(1))
		})
		ui.Row().Style(s.Gap(4), s.Wrap(true)).Children(func() {
			panelBadge(strings.TrimPrefix(r.Hardware.CPUModel, "Apple "))
			panelBadge(strings.ReplaceAll(r.Hardware.TotalRAM, ".0 GB", " GB"))
			panelBadge(r.Hardware.OSVersion)
			if r.Uptime != "" {
				panelBadge("已运行 " + strings.NewReplacer("d", "天", "h", "小时", "m", "分钟").Replace(r.Uptime))
			}
		})
	})
}

func panelBattery(r *mole.StatusReport) {
	b := r.Batteries[0]
	ui.Column().Style(panelCard, s.Width(s.Fill)).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
			ui.Icon(kit.IcoBattery).Style(s.Width(14), s.Height(14), s.TextColor(panelGreen))
			ui.Text("电池").Style(panelCaption)
			ui.Text(fmt.Sprintf("循环 %d 次", b.CycleCount)).Style(panelCaption)
			ui.Spacer()
			if b.Capacity > 0 {
				panelBadge(fmt.Sprintf("健康 %.0f%%", b.Capacity))
			} else {
				panelBadge(mole.TranslateBatteryHealth(b.Health))
			}
		})
		ui.Row().Style(s.Align(s.Center), s.Gap(7)).Children(func() {
			ui.Column().Style(s.Grow(1), s.Gap(2)).Children(func() {
				ui.Row().Style(s.Align(s.Center), s.Gap(7)).Children(func() {
					ui.Text(fmt.Sprintf("%.0f%%", b.Percent)).Style(s.FontSize(23), s.FontWeight(s.Bold), s.TextColor(kit.ColText), kit.Tnum)
					if watts := r.Thermal.AdapterPower; watts > 0 {
						ui.Icon(kit.IcoZap).Style(s.Width(12), s.Height(12), s.TextColor(kit.ColMuted))
						ui.Text(fmt.Sprintf("%.0f W", watts)).Style(panelCaption)
					}
				})
				text := mole.TranslateBatteryStatus(b.Status)
				if strings.EqualFold(b.Status, "AC") {
					text = "已连接电源"
				}
				if b.TimeLeft != "" {
					text += " · " + b.TimeLeft
				}
				ui.Text(text).Style(panelCaption)
			})
			panelRing(b.Percent, kit.IcoMonitor, "电池电量")
			if b.Capacity > 0 {
				panelRing(b.Capacity, kit.IcoHeartPulse, "电池健康度")
			}
		})
	})
}

func panelRing(value float64, icon *ui.SVG, label string) {
	ui.Box().Style(s.Width(35), s.Height(35), s.Align(s.Center), s.Justify(s.Center)).Tooltip(fmt.Sprintf("%s %.0f%%", label, value)).Draw(func(p *ui.Painter, r ui.Rect) {
		x, y := r.X+r.W/2, r.Y+r.H/2
		kit.DrawArc(p, x, y, 15, 1, 3, kit.ColTrack)
		kit.DrawArc(p, x, y, 15, float32(kit.Clamp01(value/100)), 3, panelGreen)
	}).Children(func() { ui.Icon(icon).Style(s.Width(14), s.Height(14), s.TextColor(kit.ColMuted)) })
}

func (a *app) panelProcesses(r *mole.StatusReport) {
	ui.Column().Style(panelCard, s.Width(s.Fill), s.Gap(2)).Children(func() {
		row := func() {
			ui.Text("高占用进程").Style(panelCaption, s.Grow(1))
			ui.Text("内存").Style(panelCaption, s.Width(72), s.TextAlign(s.End))
			ui.Text("% CPU").Style(panelCaption, s.Width(48), s.TextAlign(s.End))
			ui.Box().Style(s.Width(14))
		}
		ui.Row().Style(s.Gap(6), s.Height(21), s.Align(s.Center)).Children(row)
		if len(r.TopProcesses) == 0 {
			ui.Text("暂无进程数据").Style(panelCaption)
		}
		for _, p := range r.TopProcesses[:min(len(r.TopProcesses), 5)] {
			ui.Row().Style(s.Width(s.Fill), s.Height(25), s.Align(s.Center), s.Gap(6), s.Radius(5), s.Cursor(s.CursorPointer), s.Hover(s.Background(kit.ColRowHover))).Tooltip("在系统监控中查看 " + p.Name).OnClick(func() {
				if !a.offline {
					a.status.procQuery.Set(p.Name)
					a.panelOpenPage("status")
				}
			}).Children(func() {
				processIcon(p)
				ui.Text(p.Name).Style(panelCaption, s.FontSize(12), s.TextColor(kit.ColText), s.Grow(1), s.MinWidth(0))
				memory := fmt.Sprintf("%.1f%%", p.Memory)
				if r.Memory.Total > 0 && p.Memory > 0 {
					memory = mole.FormatBytes(r.Memory.Total * p.Memory / 100)
				}
				ui.Text(memory).Style(panelCaption, s.Width(72), s.TextAlign(s.End)).Tooltip(fmt.Sprintf("内存占比 %.1f%%", p.Memory))
				color := kit.ColMuted
				if p.CPU >= 40 {
					color = kit.ColWarn
				}
				if p.CPU >= 85 {
					color = kit.ColBad
				}
				ui.Text(fmt.Sprintf("%.1f", p.CPU)).Style(panelCaption, s.Width(48), s.TextAlign(s.End), s.TextColor(color))
				ui.Icon(kit.IcoChevronR).Style(s.Width(14), s.Height(14), s.TextColor(kit.ColFaint))
			})
		}
	})
}
