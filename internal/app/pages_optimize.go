package app

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/haigeek/MyMole/internal/mole"
	kit "github.com/haigeek/MyMole/internal/ui"
)

func optimizeTaskKey(t mole.OptimizeTask) string {
	if strings.TrimSpace(t.Action) != "" {
		return t.Action
	}
	return t.Name
}

func (a *app) optimizeDoneSig(key string) *ui.Signal[string] {
	if a.optimize.doneAt == nil {
		a.optimize.doneAt = map[string]*ui.Signal[string]{}
	}
	sig := a.optimize.doneAt[key]
	if sig == nil {
		sig = ui.NewSignal("")
		a.optimize.doneAt[key] = sig
	}
	return sig
}

// optimizeModuleMeta 将优化任务归入 4 个功能模块。
func optimizeModuleMeta(task mole.OptimizeTask) (groupID, groupTitle string, icon *ui.SVG) {
	switch task.Action {
	case "network_optimization", "network_stack_optimize", "bluetooth_reset", "system_maintenance":
		return "network", "网络与连接", kit.IcoNetwork
	case "cache_refresh", "dock_refresh", "launch_services_rebuild", "font_cache_rebuild":
		return "ui", "界面与桌面缓存", kit.IcoLayers
	case "memory_pressure_relief", "spotlight_index_optimize", "sqlite_vacuum":
		return "perf", "系统性能与搜索", kit.IcoGauge
	case "saved_state_cleanup", "fix_broken_configs", "disk_permissions_repair":
		return "config", "配置与权限维护", kit.IcoShield
	default:
		return "other", "其他维护项", kit.IcoSliders
	}
}

// applyOptimizeReport 在主线程接收优化报告，并保留已完成记录。
func (a *app) applyOptimizeReport(rep *mole.OptimizeReport) {
	for _, t := range rep.Tasks {
		k := optimizeTaskKey(t)
		if _, ok := a.optimize.selected[k]; !ok {
			a.optimize.selected[k] = ui.NewSignal(true)
		}
		if _, ok := a.optimize.doneAt[k]; !ok {
			a.optimize.doneAt[k] = ui.NewSignal("")
		}
	}
	a.optimize.report.Set(rep)
}

// ensureOptimizeScan 在需要时异步执行优化项检查。
func (a *app) ensureOptimizeScan(c *ui.Context, force bool) {
	if a.offline || a.mole.Path == "" {
		return
	}
	if a.optimize.scanJob.IsRunning() {
		return
	}
	if !force && a.optimize.report.Peek() != nil {
		return
	}
	kit.StartJob(c, a.optimize.scanJob,
		func(ctx context.Context, log func(string)) (*mole.OptimizeReport, error) {
			return a.mole.OptimizeDryRun(ctx, nil)
		},
		func(rep *mole.OptimizeReport, err error) {
			if err != nil {
				a.optimize.scanJob.Err.Set(err.Error())
				return
			}
			if rep != nil {
				a.applyOptimizeReport(rep)
			}
		},
	)
}

// startOptimizeTask 执行单个优化模块。
func (a *app) startOptimizeTask(c *ui.Context, task mole.OptimizeTask) {
	rep := a.optimize.report.Peek()
	key := optimizeTaskKey(task)
	title := mole.TranslateOptimizeTask(task.Name)
	useSelective := rep != nil && rep.Structured && strings.TrimSpace(task.Action) != ""

	a.optimize.summary.Set("")
	a.optimize.activeAction.Set(key)
	kit.StartJob(c, a.optimize.runJob,
		func(ctx context.Context, log func(string)) (string, error) {
			if useSelective {
				return a.mole.OptimizeRunActions(ctx, []string{task.Action}, log)
			}
			return a.mole.OptimizeApply(ctx, log)
		},
		func(out string, err error) {
			a.optimize.activeAction.Set("")
			if err != nil {
				a.optimize.runJob.Err.Set(err.Error())
				return
			}
			ts := nowClock()
			a.optimizeDoneSig(key).Set(ts)
			a.optimize.summary.Set(fmt.Sprintf("已执行「%s」· %s", title, ts))
			c.Toast("已完成：" + title)
		},
	)
}

// confirmOptimizeTask 弹出单个优化模块的执行确认框。
func (a *app) confirmOptimizeTask(c *ui.Context, task mole.OptimizeTask) {
	title := mole.TranslateOptimizeTask(task.Name)
	desc := ""
	if len(task.Details) > 0 {
		desc = mole.TranslateOptimizeDetail(task.Details[0])
	}
	msg := "确定要执行「" + title + "」吗？"
	if desc != "" {
		msg = desc + "。期间可能短暂重启相关系统服务。"
	}
	a.ask("执行 "+title+"？", msg, func() { a.startOptimizeTask(c, task) })
}

// currentOptimizeStep 从优化日志中解析当前正在执行的任务。
func currentOptimizeStep(lines []string) (name, detail string) {
	for i := len(lines) - 1; i >= 0; i-- {
		line := strings.TrimSpace(lines[i])
		if strings.HasPrefix(line, "➤") {
			title := strings.TrimSpace(strings.TrimPrefix(line, "➤"))
			name = mole.TranslateOptimizeTask(title)
			break
		}
	}
	detail = kit.LastLogLine(lines)
	detail = strings.TrimSpace(strings.TrimLeft(detail, "➤ "))
	if detail == name {
		detail = ""
	}
	return name, detail
}

// openCleanScreen 打开全屏纯黑“清洁屏幕”遮罩窗口。
func (a *app) openCleanScreen() {
	if a.offline {
		return
	}
	if a.cleanScreenWin != nil {
		a.cleanScreenWin.Focus()
		return
	}
	var win *mygo.Window
	closeWin := func() {
		if win != nil {
			win.Close()
		}
	}
	win = mygo.NewWindow(mygo.WindowOptions{
		Title:           "清洁屏幕",
		Frameless:       true,
		FullScreen:      true,
		AlwaysOnTop:     true,
		BackgroundColor: "#000000",
		Content: ui.View(func() {
			ui.Shortcut(0, ui.KeyEscape, closeWin)
			ui.Column().Style(
				s.Width(s.Fill), s.Height(s.Fill),
				s.Background(s.Hex("#000000")),
				s.Align(s.Center), s.Justify(s.Center), s.Gap(16),
			).Children(func() {
				ui.Text("清洁屏幕模式").Style(s.FontSize(20), s.FontWeight(s.Medium), s.TextColor(s.RGBA(255, 255, 255, 0.28)))
				ui.Text("请安心擦拭屏幕 · 按 Esc 或点击下方按钮退出").Style(s.FontSize(13), s.TextColor(s.RGBA(255, 255, 255, 0.18)))
				ui.Button("退出清洁模式").Style(
					s.Radius(6), s.Padding(8, 18),
					s.Background(s.RGBA(255, 255, 255, 0.10)),
					s.TextColor(s.RGBA(255, 255, 255, 0.55)),
				).OnClick(closeWin)
			})
		}),
	})
	win.OnClosed(func() {
		a.cleanScreenWin = nil
	})
	a.cleanScreenWin = win
}

// optimizeUtilitiesCard 渲染“保持亮屏”与“清洁屏幕”实用工具卡片。
func (a *app) optimizeUtilitiesCard(c *ui.Context) {
	ui.Row().Style(kit.GroupBox, s.Direction(s.Horizontal), s.Width(s.Fill), s.Align(s.Stretch)).Children(func() {
		// 保持亮屏
		ui.Row().Style(s.Grow(1), s.Basis(0), s.MinWidth(220), s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(10), s.Padding(10, 14)).Children(func() {
			ui.Icon(kit.IcoSun).Style(s.Width(16), s.Height(16), s.TextColor(kit.ColMuted))
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(1)).Children(func() {
				ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8)).Children(func() {
					ui.Text("保持亮屏").Style(s.FontSize(13.5), s.FontWeight(s.Medium), s.TextColor(kit.ColText))
					ui.Show(a.keepAwakeOn, func() {
						ui.Text("已开启").Style(s.FontSize(11.5), s.FontWeight(s.Medium), s.TextColor(kit.ColGood))
					})
				})
				ui.Text(a.awakeDescription).Style(kit.SmallTxt)
			})
			ui.Switch(a.keepAwakeOn, "").Label("保持屏幕常亮").OnChange(func() {
				a.setAwake(a.keepAwakeOn.Peek(), 0)
			})
		})
		kit.VDivider()
		// 清洁屏幕
		ui.Row().Style(s.Grow(1), s.Basis(0), s.MinWidth(220), s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(10), s.Padding(10, 14)).Children(func() {
			ui.Icon(kit.IcoMonitor).Style(s.Width(16), s.Height(16), s.TextColor(kit.ColMuted))
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(1)).Children(func() {
				ui.Text("清洁屏幕").Style(s.FontSize(13.5), s.FontWeight(s.Medium), s.TextColor(kit.ColText))
				ui.Text("进入纯黑全屏遮罩，按 Esc 退出").Style(kit.SmallTxt)
			})
			kit.SmallIconButton(kit.IcoMonitor, "进入清洁模式").OnClick(func() {
				a.openCleanScreen()
			})
		})
	})
}

// optimizePage 渲染“系统优化”页面。
func (a *app) optimizePage(c *ui.Context) {
	a.ensureOptimizeScan(c, false)
	st := a.optimize

	headerRight := func() {
		kit.IconButton(kit.IcoRefresh, "重新检查", false).
			Disabled(st.scanJob.Running).
			OnClick(func() { a.ensureOptimizeScan(c, true) })
	}

	body := func() {
		// 实用工具（保持亮屏 / 清洁屏幕）
		a.optimizeUtilitiesCard(c)

		if a.mole.Path == "" {
			moleMissingCard()
			return
		}

		ui.Show(st.runJob.Running, func() {
			kit.StepCard(kit.IcoZap, "正在执行系统优化…", currentOptimizeStep, st.runJob)
		})

		ui.Dynamic(func() {
			rep := st.report.Get()
			if rep == nil {
				kit.LoadingPanel(
					"正在检查系统优化项目",
					"正在读取系统健康状态并生成维护建议，请稍候…",
					func() string { return st.scanJob.Err.Get() },
					func() { a.ensureOptimizeScan(c, true) },
				)
				return
			}

			// 摘要提示
			ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.Wrap(true)).Children(func() {
				ui.Text("点击任意模块上的“执行”按钮单独运行，无需批量执行").Style(kit.SmallTxt)
				ui.Spacer()
				if rep.SystemSum != "" {
					ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(6)).Children(func() {
						ui.Icon(kit.IcoInfo).Style(s.Width(12), s.Height(12), s.TextColor(kit.ColMuted))
						ui.Text(mole.TranslateSystemSummary(rep.SystemSum)).Style(kit.SmallTxt, kit.Tnum)
					})
				}
			})

			// 按 4 大功能模块展示优化卡片（每行 2 张等高对齐卡片）
			if len(rep.Tasks) == 0 {
				kit.EmptyState(kit.IcoCheckC, "没有需要执行的优化项目")
				return
			}
			type optModule struct {
				ID    string
				Title string
				Icon  *ui.SVG
				Tasks []mole.OptimizeTask
			}
			modOrder := []string{"network", "ui", "perf", "config", "other"}
			modMap := map[string]*optModule{}
			for _, task := range rep.Tasks {
				id, title, icon := optimizeModuleMeta(task)
				m := modMap[id]
				if m == nil {
					m = &optModule{ID: id, Title: title, Icon: icon}
					modMap[id] = m
				}
				m.Tasks = append(m.Tasks, task)
			}
			for _, id := range modOrder {
				m := modMap[id]
				if m == nil || len(m.Tasks) == 0 {
					continue
				}
				ui.Column().Style(s.Width(s.Fill), s.Gap(7)).Children(func() {
					kit.SectionHeading(m.Title, fmt.Sprintf("%d 项", len(m.Tasks)))
					// 空位也保留卡片的内边距和边框占位，确保奇数项的末行等宽。
					cell := s.Of(s.Padding(12, 14), s.BorderWidth(1), s.Grow(1), s.Basis(0), s.MinWidth(240))
					for i := 0; i < len(m.Tasks); i += 2 {
						ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Stretch), s.Gap(8), s.Width(s.Fill)).Children(func() {
							for j := 0; j < 2; j++ {
								if i+j >= len(m.Tasks) {
									ui.Box().Style(cell, s.BorderColor(s.Transparent))
									continue
								}
								task := m.Tasks[i+j]
								key := optimizeTaskKey(task)
								title := mole.TranslateOptimizeTask(task.Name)
								doneSig := a.optimizeDoneSig(key)
								isRunningThis := func() bool {
									return st.runJob.Running.Get() && st.activeAction.Get() == key
								}
								ui.Column().Style(kit.Card, cell, s.Gap(6)).Children(func() {
									ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(7)).Children(func() {
										ui.Icon(m.Icon).Style(s.Width(14), s.Height(14), s.TextColor(kit.ColMuted), s.NoShrink(true))
										ui.Text(title).Style(s.FontSize(13.5), s.FontWeight(s.Medium), s.TextColor(kit.ColText), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
										kit.SmallIconButton(kit.IcoZap, func() string {
											if isRunningThis() {
												return "执行中…"
											}
											return "执行"
										}).Style(kit.SubtleBtnStyle).Label("执行 " + title).
											Disabled(st.runJob.Running).
											OnClick(func() { a.confirmOptimizeTask(c, task) })
									})
									if len(task.Details) > 0 {
										ui.Text(mole.TranslateOptimizeDetail(task.Details[0])).Style(kit.CatSub)
									}
									ui.Show(func() bool { return doneSig.Get() != "" }, func() {
										ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(5)).Children(func() {
											ui.Icon(kit.IcoCheckC).Style(s.Width(12), s.Height(12), s.TextColor(kit.ColGood))
											ui.Text(func() string { return "已完成 · " + doneSig.Get() }).Style(kit.SmallTxt, kit.Tnum)
										})
									})
								})
							}
						})
					}
				})
			}
		})

		// 错误提示与最近执行结果
		ui.Show(func() bool { return st.runJob.Err.Get() != "" }, func() {
			ui.Row().Style(kit.WarnBannerCard).Children(func() {
				ui.Icon(kit.IcoAlert).Style(s.Width(15), s.Height(15), s.TextColor(kit.ColBad))
				ui.Text(st.runJob.Err).Style(s.FontSize(12.5), s.TextColor(kit.ColBad))
			})
		})
		ui.Show(func() bool { return st.summary.Get() != "" }, func() {
			ui.Row().Style(kit.WarnBannerCard).Children(func() {
				ui.Icon(kit.IcoCheckC).Style(s.Width(15), s.Height(15), s.TextColor(kit.ColGood))
				ui.Text(st.summary).Style(s.FontSize(13), s.TextColor(kit.ColText))
			})
		})
		kit.LogSection(a.logsOpen, st.runJob)
	}

	kit.PageShell(kit.IcoSliders, "系统优化", "按模块点击执行单项维护，让 Mac 保持顺畅。", headerRight, body, nil)
}

// nowClock 返回当前时间（时:分:秒）。
func nowClock() string {
	return time.Now().Format("15:04:05")
}
