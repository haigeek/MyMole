package app

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/haigeek/MyMole/internal/mole"
	"github.com/haigeek/MyMole/internal/platform"
	kit "github.com/haigeek/MyMole/internal/ui"
)

var uninstallSubTabs = []kit.SubTabItem{
	{ID: "apps", Label: "已安装应用", Icon: kit.IcoPackage},
	{ID: "startup", Label: "开机启动项", Icon: kit.IcoRocket},
}

// ensureUninstallScan 在需要时异步扫描已安装的应用。
func (a *app) ensureUninstallScan(c *ui.Context, force bool) {
	if a.offline || a.mole.Path == "" {
		return
	}
	if a.uninstall.scanJob.IsRunning() {
		return
	}
	if !force && a.uninstall.apps.Peek() != nil {
		return
	}
	kit.StartJob(c, a.uninstall.scanJob,
		func(ctx context.Context, log func(string)) ([]mole.AppInfo, error) {
			return mole.ScanApps(ctx, log)
		},
		func(apps []mole.AppInfo, err error) {
			if err != nil {
				a.uninstall.scanJob.Err.Set(err.Error())
				return
			}
			keep := map[string]bool{}
			for _, app := range apps {
				keep[app.Path] = true
				if _, ok := a.uninstall.selected[app.Path]; !ok {
					a.uninstall.selected[app.Path] = ui.NewSignal(false)
				}
			}
			for p := range a.uninstall.selected {
				if !keep[p] {
					delete(a.uninstall.selected, p)
				}
			}
			a.uninstall.apps.Set(apps)
		},
	)
}

func (a *app) ensureStartupScan(c *ui.Context, force bool) {
	if a.offline {
		return
	}
	if a.uninstall.startupJob.IsRunning() || (!force && a.uninstall.startupItems.Peek() != nil) {
		return
	}
	kit.StartJob(c, a.uninstall.startupJob,
		func(ctx context.Context, log func(string)) ([]platform.StartupItem, error) {
			return platform.ScanStartupItems(ctx)
		},
		func(items []platform.StartupItem, err error) {
			if err != nil {
				a.uninstall.startupJob.Err.Set(err.Error())
				return
			}
			if items == nil {
				items = []platform.StartupItem{}
			}
			a.uninstall.startupItems.Set(items)
		},
	)
}

// selectedAppSig 返回某个应用的勾选信号（惰性创建）。
func (a *app) selectedAppSig(path string) *ui.Signal[bool] {
	if sig, ok := a.uninstall.selected[path]; ok {
		return sig
	}
	sig := ui.NewSignal(false)
	a.uninstall.selected[path] = sig
	return sig
}

// selectedApps 返回当前勾选的应用（Peek，用于事件处理）。
func (a *app) selectedApps() []mole.AppInfo {
	var out []mole.AppInfo
	for _, app := range a.uninstall.apps.Peek() {
		if sig := a.uninstall.selected[app.Path]; sig != nil && sig.Peek() {
			out = append(out, app)
		}
	}
	return out
}

// hasSelectedApps 返回是否有勾选的应用（Get，用于绑定跟踪）。
func (a *app) hasSelectedApps() bool {
	for _, app := range a.uninstall.apps.Get() {
		if sig := a.uninstall.selected[app.Path]; sig != nil && sig.Get() {
			return true
		}
	}
	return false
}

// selectedAppCount 返回当前已勾选应用数量（Get，用于绑定跟踪）。
func (a *app) selectedAppCount() int {
	n := 0
	for _, app := range a.uninstall.apps.Get() {
		if sig := a.uninstall.selected[app.Path]; sig != nil && sig.Get() {
			n++
		}
	}
	return n
}

// selectedAppsSizeKB 返回已选应用的总占用（KB），在绑定中使用会跟随选择变化。
func (a *app) selectedAppsSizeKB() float64 {
	var total float64
	for _, app := range a.uninstall.apps.Get() {
		if sig := a.uninstall.selected[app.Path]; sig != nil && sig.Get() {
			total += app.SizeKB
		}
	}
	return total
}

// finishUninstall 在主线程处理卸载结果：立即从列表和选择集中移除已删除应用，避免状态卡住或按钮不刷新。
func (a *app) finishUninstall(c *ui.Context, result mole.UninstallResult, err error) {
	removedSet := result.Removed
	a.uninstall.runJob.Err.Set("")
	a.uninstall.pendingAdmin = result.Admin
	a.uninstall.needsAdmin.Set(len(result.Admin) > 0)
	if len(removedSet) > 0 {
		for p := range removedSet {
			if sig := a.uninstall.selected[p]; sig != nil {
				sig.Set(false)
			}
			delete(a.uninstall.selected, p)
		}
		cur := a.uninstall.apps.Peek()
		remaining := make([]mole.AppInfo, 0, len(cur))
		for _, app := range cur {
			if !removedSet[app.Path] {
				remaining = append(remaining, app)
			}
		}
		a.uninstall.apps.Set(remaining)
		a.uninstall.lastDone.Set(fmt.Sprintf("上次卸载：%d 个应用 · %s", len(removedSet), nowClock()))
		a.ensureUninstallScan(c, true)
	}
	if err != nil {
		a.uninstall.runJob.Err.Set(err.Error())
		return
	}
	c.Toast(fmt.Sprintf("已卸载 %d 个应用", len(removedSet)))
}

// startUninstall 调用 mole 的卸载引擎移除所选应用。
func (a *app) startUninstall(c *ui.Context, apps []mole.AppInfo, elevated bool) {
	if len(apps) == 0 || a.uninstall.runJob.IsRunning() || a.offline {
		return
	}
	a.uninstall.lastDone.Set("")
	a.uninstall.needsAdmin.Set(false)
	a.uninstall.pendingAdmin = nil
	kit.StartJob(c, a.uninstall.runJob,
		func(ctx context.Context, log func(string)) (mole.UninstallResult, error) {
			return a.mole.UninstallApps(ctx, log, apps, elevated)
		},
		func(result mole.UninstallResult, err error) {
			a.finishUninstall(c, result, err)
		},
	)
}

// confirmUninstall 弹出卸载确认框。
func (a *app) confirmUninstall(c *ui.Context) {
	apps := a.selectedApps()
	if len(apps) == 0 {
		c.Toast("请先选择要卸载的应用")
		return
	}
	var size float64
	for _, app := range apps {
		size += app.SizeKB
	}
	a.ask("卸载所选应用？",
		fmt.Sprintf("将使用 mole 彻底卸载 %d 个应用（约 %s），并清理其缓存、配置等残留文件。此操作不可撤销。", len(apps), mole.FormatKB(size)),
		func() { a.startUninstall(c, apps, false) })
}

// openResidualInspect 打开某个应用的残留文件预览弹窗。
func (a *app) openResidualInspect(c *ui.Context, app mole.AppInfo) {
	st := a.uninstall
	st.inspectApp.Set(app)
	st.inspectFiles.Set(nil)
	st.inspectOpen.Set(true)
	if a.offline {
		return
	}
	kit.StartJob(c, st.inspectJob,
		func(ctx context.Context, log func(string)) ([]mole.ResidualFile, error) {
			return a.mole.InspectAppResiduals(ctx, app)
		},
		func(files []mole.ResidualFile, err error) {
			if err != nil {
				st.inspectJob.Err.Set(err.Error())
				st.inspectFiles.Set([]mole.ResidualFile{{Path: app.Path, SizeKB: app.SizeKB}})
				return
			}
			st.inspectFiles.Set(files)
		},
	)
}

// residualDialog 渲染卸载前残留文件预览对话框。
func (a *app) residualDialog(c *ui.Context) {
	st := a.uninstall
	ui.Dialog(st.inspectOpen, func(panel ui.Element) {
		panel.Style(s.Width(560), s.Padding(20), s.Gap(12), s.Radius(8),
			kit.TransitionDialog, s.Enter(s.Opacity(0), s.Scale(0.96)), s.Exit(s.Opacity(0), s.Scale(0.97)))
		ui.Dynamic(func() {
			app := st.inspectApp.Get()
			ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(10)).Children(func() {
				appIconView(app)
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(1)).Children(func() {
					ui.Text(app.Name+" · 残留文件预览").Style(s.FontSize(15), s.FontWeight(s.Bold), s.TextColor(kit.ColText), s.SingleLine(true))
					if app.BundleID != "" {
						ui.Text(app.BundleID).Style(kit.SmallTxt, s.SingleLine(true))
					}
				})
				kit.CompactIconBtn(kit.IcoX, "关闭", func() { st.inspectOpen.Set(false) })
			})
		})

		ui.Box().Style(s.Width(s.Fill), s.MaxHeight(300), s.Radius(6), s.Background(kit.ColCardBg), s.BorderWidth(1), s.BorderColor(kit.ColLine), s.Padding(6)).Children(func() {
			ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(284)).Children(func() {
				ui.Show(func() bool { return st.inspectFiles.Get() != nil }, func() {
					ui.Dynamic(func() {
						files := st.inspectFiles.Get()
						if len(files) == 0 {
							ui.Text("未发现相关文件").Style(kit.MutedTxt, s.Padding(12, 8))
							return
						}
						var total float64
						for _, f := range files {
							total += f.SizeKB
						}
						ui.Column().Style(s.Width(s.Fill), s.Gap(2)).Children(func() {
							ui.Text(fmt.Sprintf("共 %d 项，总计约 %s", len(files), mole.FormatKB(total))).Style(kit.SmallTxt, s.Padding(2, 6, 4, 6))
							for _, f := range files {
								f := f
								ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.Padding(5, 8), s.Radius(5), s.Hover(s.Background(kit.ColRowHover))).Children(func() {
									ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(1)).Children(func() {
										ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(6)).Children(func() {
											ui.Text(mole.ShortenHomePath(f.Path)).Style(s.FontSize(12), s.TextColor(kit.ColText), s.SingleLine(true))
											if f.IsSystem {
												ui.Text("系统").Style(kit.SmallTxt)
											}
										})
									})
									if f.SizeKB > 0 {
										ui.Text(mole.FormatKB(f.SizeKB)).Style(s.FontSize(11.5), s.TextColor(kit.ColMuted))
									}
									kit.CompactIconBtn(kit.IcoFolderOpen, "在 Finder 中显示", func() {
										if !a.offline {
											_ = mygo.Shell.RevealItem(f.Path)
										}
									})
								})
							}
						})
					})
				}, func() {
					kit.LoadingRow(func() string { return "正在扫描关联残留文件…" })
				})
			})
		})

		ui.Row().Style(s.Direction(s.Horizontal), s.Justify(s.End), s.Gap(8)).Children(func() {
			ui.Button("关闭").Style(kit.GhostStyle).OnClick(func() { st.inspectOpen.Set(false) })
			kit.IconButton(kit.IcoTrash, "立即卸载", true).OnClick(func() {
				app := st.inspectApp.Peek()
				st.inspectOpen.Set(false)
				a.ask("卸载所选应用？",
					fmt.Sprintf("将使用 mole 彻底卸载 %s（约 %s），并清理其缓存、配置等残留文件。此操作不可撤销。", app.Name, mole.FormatKB(app.SizeKB)),
					func() { a.startUninstall(c, []mole.AppInfo{app}, false) })
			})
		})
	})
}

// appIconView 渲染应用图标；没有取到图标时用首字母占位。
func appIconView(app mole.AppInfo) {
	if app.Icon != nil {
		ui.Image(app.Icon).Style(s.Width(32), s.Height(32))
		return
	}
	initial := "?"
	if r := []rune(strings.TrimSpace(app.Name)); len(r) > 0 {
		initial = strings.ToUpper(string(r[0]))
	}
	ui.Box().Style(
		s.Width(32), s.Height(32), s.Radius(7), s.Background(kit.ColChipBg),
		s.Align(s.Center), s.Justify(s.Center),
	).Children(func() {
		ui.Text(initial).Style(s.FontSize(14), s.FontWeight(s.Bold), s.TextColor(kit.ColMuted))
	})
}

// uninstallPage 渲染“应用卸载”页面（含“已安装应用”与“开机启动项”子页签）。
func (a *app) uninstallPage(c *ui.Context) {
	st := a.uninstall
	a.ensureUninstallScan(c, false)

	// 按搜索框过滤并排序的应用列表
	filtered := ui.NewMemoFunc(func() []mole.AppInfo {
		list := st.apps.Get()
		q := strings.ToLower(strings.TrimSpace(st.query.Get()))
		sortBy := st.sortBy.Get()
		var out []mole.AppInfo
		if q == "" {
			out = append([]mole.AppInfo(nil), list...)
		} else {
			out = make([]mole.AppInfo, 0, len(list))
			for _, app := range list {
				if strings.Contains(strings.ToLower(app.Name), q) || strings.Contains(strings.ToLower(app.BundleID), q) {
					out = append(out, app)
				}
			}
		}
		sort.SliceStable(out, func(i, j int) bool {
			if sortBy == "name" {
				return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name)
			}
			if out[i].SizeKB != out[j].SizeKB {
				return out[i].SizeKB > out[j].SizeKB
			}
			return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name)
		})
		return out
	}, nil)

	headerRight := func() {
		kit.IconButton(kit.IcoRefresh, "重新扫描", false).
			Disabled(func() bool {
				if st.tab.Get() == "startup" {
					return st.startupJob.Running.Get() || st.startupBusy.Get()
				}
				return st.scanJob.Running.Get() || st.runJob.Running.Get()
			}).
			OnClick(func() {
				if st.tab.Peek() == "startup" {
					a.ensureStartupScan(c, true)
				} else {
					a.ensureUninstallScan(c, true)
				}
			})
	}

	body := func() {
		kit.SubTabBar("uninstall-tabs", uninstallSubTabs, st.tab)
		ui.DynamicOn(st.tab.Get, func(tab string) {
			if tab == "startup" {
				a.ensureStartupScan(c, false)
				a.startupBody(c, st)
				return
			}
			a.uninstallAppsBody(c, st, filtered)
		})
	}

	footer := func() {
		ui.Show(func() bool { return st.tab.Get() == "apps" }, func() {
			ui.Row().Style(kit.FootRow).Children(func() {
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(4)).Children(func() {
					ui.Text(func() string {
						if st.runJob.Running.Get() {
							return "正在调用 mole 卸载应用…"
						}
						if st.scanJob.Running.Get() {
							if st.apps.Get() == nil {
								// 首次扫描的进度由列表区域的加载卡片展示，避免重复提示
								return ""
							}
							return "正在刷新应用列表…"
						}
						n := a.selectedAppCount()
						if n > 0 {
							return fmt.Sprintf("已选 %d 个应用 · 卸载会同时清理相关残留文件", n)
						}
						return "勾选要卸载的应用后点击右侧按钮"
					}).Style(kit.MutedTxt, s.SingleLine(true))
					ui.Show(func() bool { return st.runJob.Err.Get() != "" }, func() {
						ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8)).Children(func() {
							ui.Text(st.runJob.Err).Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.SingleLine(true), s.FontSize(12), s.TextColor(kit.ColBad)).Tooltip(st.runJob.Err.Get)
							ui.Show(st.needsAdmin, func() {
								kit.SmallIconButton(kit.IcoLock, "使用管理员权限重试").OnClick(func() {
									apps := st.pendingAdmin
									if len(apps) > 0 {
										names := make([]string, 0, len(apps))
										for _, app := range apps {
											names = append(names, app.Name)
										}
										a.ask("使用管理员权限重试？", "将卸载以下应用及其残留文件："+strings.Join(names, "、"), func() { a.startUninstall(c, apps, true) })
									}
								})
							})
						})
					})
				})
				kit.IconButton(kit.IcoTrash, func() string {
					if st.runJob.Running.Get() {
						return "正在卸载…"
					}
					return "卸载所选应用"
				}, true).Label("卸载所选应用").
					Disabled(func() bool {
						return st.runJob.Running.Get() || !a.hasSelectedApps()
					}).
					OnClick(func() { a.confirmUninstall(c) })
			})
		})
	}

	kit.PageShell(kit.IcoPackage, "应用管理", "彻底移除应用及其残留文件，管理开机启动项。", headerRight, body, footer)
}

func (a *app) uninstallAppsBody(c *ui.Context, st *uninstallState, filtered *ui.Memo[[]mole.AppInfo]) {
	if a.mole.Path == "" {
		moleMissingCard()
		return
	}

	// 顶部统计
	ui.Column().Style(s.Gap(6), s.Padding(4, 0, 4, 0)).Children(func() {
		ui.Text(func() string { return mole.FormatKB(a.selectedAppsSizeKB()) }).Style(kit.BigNumber,
			s.When(func() bool { return a.selectedAppsSizeKB() <= 0 }, s.TextColor(kit.ColFaint))).ContentTransition(kit.NumericRoll)
		ui.Text(func() string {
			apps := st.apps.Get()
			if apps == nil {
				return "已选应用占用空间"
			}
			selected := 0
			for _, app := range apps {
				if sig := st.selected[app.Path]; sig != nil && sig.Get() {
					selected++
				}
			}
			return fmt.Sprintf("已选应用占用空间 · 共 %d 个应用，已选 %d 个", len(apps), selected)
		}).Style(kit.BigCaption)
	})

	// 搜索框（支持 ⌘F 聚焦）+ 扁平排序切换
	ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(10), s.Wrap(true)).Children(func() {
		searchInput := ui.TextInput(st.query).Placeholder("搜索应用名称或 Bundle ID（⌘F）").Label("搜索应用").Style(s.Width(300), s.Radius(6))
		ui.Shortcut(ui.Cmd, ui.KeyF, func() { searchInput.Focus() })
		ui.Spacer()
		ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(4)).Children(func() {
			for _, opt := range []struct{ id, label string }{{"size", "按大小"}, {"name", "按名称"}} {
				opt := opt
				active := func() bool { return st.sortBy.Get() == opt.id }
				ui.Row().Style(kit.ChipBtn, s.When(active, kit.ChipBtnActive)).OnClick(func() {
					st.sortBy.Set(opt.id)
				}).Children(func() {
					ui.Text(opt.label).Style(s.FontSize(12.5), s.FontWeight(s.Medium), s.TextColor(kit.ColMuted), s.When(active, s.TextColor(kit.ColText)))
				})
			}
		})
	})

	// 上次卸载结果
	ui.Show(func() bool { return st.lastDone.Get() != "" }, func() {
		ui.Row().Style(kit.WarnBannerCard).Children(func() {
			ui.Icon(kit.IcoCheckC).Style(s.Width(15), s.Height(15), s.TextColor(kit.ColGood))
			ui.Text(st.lastDone).Style(s.FontSize(13), s.TextColor(kit.ColText))
		})
	})

	// 应用列表
	ui.Show(func() bool { return st.apps.Get() != nil }, func() {
		ui.Show(func() bool { return len(filtered.Get()) > 0 }, func() {
			ui.Column().Style(kit.GroupBox, s.Width(s.Fill)).Children(func() {
				ui.For(filtered, func(app mole.AppInfo) string { return app.Path }, func(app mole.AppInfo) {
					sig := a.selectedAppSig(app.Path)
					row := ui.Row().Style(kit.CatRow, s.Padding(7, 10), s.When(sig.Get, s.Background(kit.ColChipBg))).ContextMenu(func(m *ui.Menu) {
						m.Item("查看残留文件").OnClick(func() { a.openResidualInspect(c, app) })
						m.Item("在 Finder 中显示").OnClick(func() {
							if !a.offline {
								_ = mygo.Shell.RevealItem(app.Path)
							}
						})
					})
					row.Children(func() {
						ui.Checkbox(sig, "").Label(app.Name)
						ui.Box().Style(s.Width(38), s.Height(38), s.Radius(9), s.Background(kit.ColChipBg), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
							appIconView(app)
						})
						ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(3)).Children(func() {
							ui.Text(app.Name).Style(kit.CatName, s.SingleLine(true)).OnClick(func() {
								sig.Update(func(v bool) bool { return !v })
							})
							sub := app.BundleID
							if app.Version != "" {
								if sub != "" {
									sub += " · v" + app.Version
								} else {
									sub = "v" + app.Version
								}
							}
							if sub == "" {
								sub = mole.ShortenHomePath(app.Path)
							}
							ui.Text(sub).Style(kit.CatSub, s.SingleLine(true))
						})
						if app.SizeKB > 0 {
							ui.Text(mole.FormatKB(app.SizeKB)).Style(kit.CatSize, s.Width(76), s.TextAlign(s.End))
						} else {
							ui.Text("—").Style(kit.CatSize, s.Width(76), s.TextAlign(s.End), s.TextColor(kit.ColFaint))
						}
						kit.SmallIconButton(kit.IcoFileSearch, "残留").OnClick(func() {
							a.openResidualInspect(c, app)
						})
					})
				})
			})
		}, func() {
			kit.EmptyState(kit.IcoSearch, "没有匹配的应用")
		})
	}, func() {
		kit.LoadingPanel(
			"正在扫描已安装的应用",
			"正在读取应用名称、版本、体积与图标，请稍候…",
			func() string { return st.scanJob.Err.Get() },
			func() { a.ensureUninstallScan(c, true) },
		)
	})

	kit.ProgressLine(st.runJob)
	kit.LogSection(a.logsOpen, st.runJob)
}

func (st *uninstallState) updateStartupItem(item platform.StartupItem, enabled bool) {
	items := append([]platform.StartupItem(nil), st.startupItems.Peek()...)
	for i := range items {
		if items[i].Path == item.Path && items[i].Label == item.Label {
			items[i].Enabled = enabled
			st.startupItems.Set(items)
			return
		}
	}
}

func (a *app) startupBody(c *ui.Context, st *uninstallState) {
	ui.Text("查看 macOS 的 LaunchAgents 与 LaunchDaemons。用户级启动项可直接切换启用/禁用，系统级启动项建议在 Finder 中核实。").Style(kit.MutedTxt)
	ui.TextInput(st.startupQuery).Placeholder("搜索启动项 Label 或路径").Label("搜索启动项").Style(s.Width(320), s.Radius(6))

	filtered := ui.NewMemoFunc(func() []platform.StartupItem {
		items := st.startupItems.Get()
		q := strings.ToLower(strings.TrimSpace(st.startupQuery.Get()))
		if q == "" {
			return items
		}
		var out []platform.StartupItem
		for _, it := range items {
			if strings.Contains(strings.ToLower(it.Label), q) || strings.Contains(strings.ToLower(it.Program), q) {
				out = append(out, it)
			}
		}
		return out
	}, nil)

	ui.Show(func() bool { return st.startupItems.Get() != nil }, func() {
		ui.Dynamic(func() {
			list := filtered.Get()
			if len(list) == 0 {
				kit.EmptyState(kit.IcoRocket, "没有匹配的启动项")
				return
			}
			ui.Column().Style(kit.GroupBox, s.Width(s.Fill)).Children(func() {
				for i, it := range list {
					if i > 0 {
						ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(kit.ColLine))
					}
					it := it
					on := ui.NewSignal(it.Enabled)
					ui.Row().Style(kit.CatRow).Children(func() {
						ui.Icon(kit.IcoRocket).Style(s.Width(15), s.Height(15), s.TextColor(kit.ColMuted))
						ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(1)).Children(func() {
							ui.Text(it.Label).Style(kit.CatName, s.SingleLine(true))
							scope := "用户"
							if it.Scope != "user" {
								scope = "系统 · " + it.Kind
							}
							sub := it.Program
							if sub == "" {
								sub = mole.ShortenHomePath(it.Path)
							}
							ui.Text(scope+" · "+sub).Style(kit.CatSub, s.SingleLine(true))
						})
						kit.CompactIconBtn(kit.IcoFolderOpen, "在 Finder 中显示", func() {
							if !a.offline {
								_ = mygo.Shell.RevealItem(it.Path)
							}
						})
						if it.CanToggle {
							// 初始化、筛选和失败回滚不得触发启动项写入。
							ui.Switch(on, "").Label("切换启动项 " + it.Label).Disabled(func() bool {
								return st.startupBusy.Get() || st.startupJob.Running.Get()
							}).OnChange(func() {
								val := on.Peek()
								if a.offline {
									st.updateStartupItem(it, val)
									return
								}
								st.startupBusy.Set(true)
								go func() {
									err := platform.SetStartupItemEnabled(context.Background(), it, val)
									c.Post(func() {
										defer st.startupBusy.Set(false)
										if err != nil {
											on.Set(it.Enabled)
											c.Toast(err.Error())
											return
										}
										st.updateStartupItem(it, val)
									})
								}()
							})
						} else {
							ui.Text(func() string {
								if it.Enabled {
									return "已启用"
								}
								return "已禁用"
							}).Style(kit.SmallTxt)
						}
					})
				}
			})
		})
	}, func() {
		kit.LoadingPanel(
			"正在扫描开机启动项",
			"正在读取 LaunchAgents 与 LaunchDaemons，请稍候…",
			func() string { return st.startupJob.Err.Get() },
			func() { a.ensureStartupScan(c, true) },
		)
	})
}
