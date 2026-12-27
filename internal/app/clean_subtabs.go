package app

import (
	"context"
	"fmt"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/haigeek/MyMole/internal/mole"
	kit "github.com/haigeek/MyMole/internal/ui"
)

// ---------------------------------------------------------------------------
// 候选项子页签（项目产物 / 旧安装包 / AI 工具）
// ---------------------------------------------------------------------------

func (a *app) ensureSubScan(c *ui.Context, tab string, force bool) {
	if a.offline {
		return
	}
	switch tab {
	case "purge":
		if a.clean.purgeJob.IsRunning() || (!force && a.clean.purgeItems.Peek() != nil) {
			return
		}
		kit.StartJob(c, a.clean.purgeJob,
			func(ctx context.Context, log func(string)) ([]mole.ScanCandidate, error) {
				return mole.ScanProjectArtifacts(ctx, mole.DefaultPurgeRoots())
			},
			func(items []mole.ScanCandidate, err error) {
				if err != nil {
					a.clean.purgeJob.Err.Set(err.Error())
					return
				}
				a.applyCandidates(a.clean.purgeItems, a.clean.purgeSelected, items)
				a.refreshCleanEnv(c)
			},
		)
	case "installer":
		if a.clean.installerJob.IsRunning() || (!force && a.clean.installerItems.Peek() != nil) {
			return
		}
		kit.StartJob(c, a.clean.installerJob,
			func(ctx context.Context, log func(string)) ([]mole.ScanCandidate, error) {
				return mole.ScanInstallers(ctx, mole.DefaultInstallerDirs())
			},
			func(items []mole.ScanCandidate, err error) {
				if err != nil {
					a.clean.installerJob.Err.Set(err.Error())
					return
				}
				a.applyCandidates(a.clean.installerItems, a.clean.installerSelected, items)
				a.refreshCleanEnv(c)
			},
		)
	case "ai":
		if a.clean.aiJob.IsRunning() || (!force && a.clean.aiItems.Peek() != nil) {
			return
		}
		kit.StartJob(c, a.clean.aiJob,
			func(ctx context.Context, log func(string)) ([]mole.ScanCandidate, error) {
				return mole.ScanAIArtifacts(ctx, "")
			},
			func(items []mole.ScanCandidate, err error) {
				if err != nil {
					a.clean.aiJob.Err.Set(err.Error())
					return
				}
				a.applyCandidates(a.clean.aiItems, a.clean.aiSelected, items)
				a.refreshCleanEnv(c)
			},
		)
	}
}

func (a *app) applyCandidates(target *ui.Signal[[]mole.ScanCandidate], sel map[string]*ui.Signal[bool], items []mole.ScanCandidate) {
	keep := map[string]bool{}
	for _, it := range items {
		keep[it.Path] = true
		if _, ok := sel[it.Path]; !ok {
			sel[it.Path] = ui.NewSignal(it.DefaultPick)
		}
	}
	for p := range sel {
		if !keep[p] {
			delete(sel, p)
		}
	}
	if items == nil {
		items = []mole.ScanCandidate{}
	}
	if target == a.clean.aiItems {
		a.clean.aiToolFilter.Set("")
		a.clean.aiExpanded = map[string]*ui.Signal[bool]{}
	}
	target.Set(items)
}

func (a *app) confirmTrashCandidates(c *ui.Context, tab string, itemsSig *ui.Signal[[]mole.ScanCandidate], sel map[string]*ui.Signal[bool], label string) {
	var picked []mole.ScanCandidate
	var totalKB float64
	for _, it := range itemsSig.Peek() {
		if sig := sel[it.Path]; sig != nil && sig.Peek() {
			picked = append(picked, it)
			totalKB += it.SizeKB
		}
	}
	if len(picked) == 0 {
		c.Toast("请先勾选要移入废纸篓的项目")
		return
	}
	msg := fmt.Sprintf("将把 %d 个%s移入废纸篓（约 %s）。你随时可以从废纸篓中恢复。", len(picked), label, mole.FormatKB(totalKB))
	a.ask("移入废纸篓？", msg, func() {
		if a.offline {
			return
		}
		go func() {
			removed, freedKB, errs := mole.TrashCandidates(picked)
			c.Post(func() {
				if len(errs) > 0 {
					c.Toast(fmt.Sprintf("已移入 %d 项，%d 项失败", removed, len(errs)))
				} else {
					c.Toast(fmt.Sprintf("已移入废纸篓 %d 项（约 %s）", removed, mole.FormatKB(freedKB)))
				}
				a.ensureSubScan(c, tab, true)
			})
		}()
	})
}

// ---------------------------------------------------------------------------
// AI 工具专项清理视图（分组、风险分层、保护清单、单条移入废纸篓）
// ---------------------------------------------------------------------------

func aiGroupName(it mole.ScanCandidate) string {
	if strings.TrimSpace(it.Tool) != "" {
		return it.Tool
	}
	return "其他 AI 工具"
}

func aiItemIsSafe(it mole.ScanCandidate) bool {
	if it.RiskLevel != "" {
		return it.RiskLevel == "safe"
	}
	return !it.NeedsReview
}

func aiToolIcon(tool string) *ui.SVG {
	switch tool {
	case "Codex":
		return kit.IcoTerminal
	case "Pi":
		return kit.IcoCpuBot
	case "Antigravity (AGY)":
		return kit.IcoRocket
	case "Claude":
		return kit.IcoCPU
	case "Cursor":
		return kit.IcoAppWindow
	case "本地模型":
		return kit.IcoBox
	default:
		return kit.IcoCpuBot
	}
}

func (a *app) aiGroupExpandedSig(tool string) *ui.Signal[bool] {
	if a.clean.aiExpanded == nil {
		a.clean.aiExpanded = map[string]*ui.Signal[bool]{}
	}
	sig := a.clean.aiExpanded[tool]
	if sig == nil {
		sig = ui.NewSignal(true)
		a.clean.aiExpanded[tool] = sig
	}
	return sig
}

func (a *app) aiSelectOnlySafe() {
	for _, it := range a.clean.aiItems.Peek() {
		if a.clean.aiSelected[it.Path] == nil {
			a.clean.aiSelected[it.Path] = ui.NewSignal(false)
		}
		a.clean.aiSelected[it.Path].Set(aiItemIsSafe(it))
	}
}

func (a *app) aiSelectNone() {
	for _, it := range a.clean.aiItems.Peek() {
		if a.clean.aiSelected[it.Path] == nil {
			a.clean.aiSelected[it.Path] = ui.NewSignal(false)
		}
		a.clean.aiSelected[it.Path].Set(false)
	}
}

func (a *app) removeAIItem(targetPath string) {
	delete(a.clean.aiSelected, targetPath)
	cur := a.clean.aiItems.Peek()
	next := make([]mole.ScanCandidate, 0, len(cur))
	for _, it := range cur {
		if it.Path != targetPath {
			next = append(next, it)
		}
	}
	a.clean.aiItems.Set(next)
}

func (a *app) confirmTrashSingleAIItem(c *ui.Context, it mole.ScanCandidate) {
	a.ask("移入废纸篓？",
		fmt.Sprintf("确定将 %s（%s）移入废纸篓吗？移入后可在废纸篓中恢复。", it.Name, mole.FormatKB(it.SizeKB)),
		func() {
			if a.offline {
				a.removeAIItem(it.Path)
				c.Toast("已移入废纸篓：" + it.Name)
				return
			}
			go func() {
				err := mygo.Shell.TrashItem(it.Path)
				c.Post(func() {
					if err != nil {
						c.Toast("操作失败：" + err.Error())
						return
					}
					a.removeAIItem(it.Path)
					c.Toast("已移入废纸篓：" + it.Name)
				})
			}()
		})
}

func (a *app) cleanAIBody(c *ui.Context, st *cleanState) {
	itemsSig := st.aiItems
	sel := st.aiSelected
	j := st.aiJob

	// 顶部统计（仅在已有扫描结果时展示，避免扫描中出现空白块与重复提示）
	ui.Show(func() bool { return itemsSig.Get() != nil }, func() {
		ui.Column().Style(s.Gap(6), s.Padding(2, 0, 4, 0)).Children(func() {
			ui.Text(func() string {
				var total float64
				for _, it := range itemsSig.Get() {
					if sig := sel[it.Path]; sig != nil && sig.Get() {
						total += it.SizeKB
					}
				}
				return mole.FormatKB(total)
			}).Style(kit.BigNumber).ContentTransition(kit.NumericRoll)
			ui.Text(func() string {
				items := itemsSig.Get()
				selN, safeN, reviewN := 0, 0, 0
				var total float64
				for _, it := range items {
					if aiItemIsSafe(it) {
						safeN++
					} else {
						reviewN++
					}
					if sig := sel[it.Path]; sig != nil && sig.Get() {
						selN++
						total += it.SizeKB
					}
				}
				base := fmt.Sprintf("已选 %d / %d 项（可安全清理 %d 项 · 需确认 %d 项）· 清理将安全移入废纸篓", selN, len(items), safeN, reviewN)
				if hint := a.postCleanFreeHint(total); hint != "" {
					return base + " · " + hint
				}
				return base
			}).Style(kit.BigCaption)
		})
	})

	// 保护清单提示条（极简单行，不嵌套厚重卡片）
	ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.Padding(8, 12), s.Radius(6), s.Background(kit.ColCardBg), s.BorderWidth(1), s.BorderColor(kit.ColLine)).Children(func() {
		ui.Icon(kit.IcoShield).Style(s.Width(14), s.Height(14), s.TextColor(kit.ColBrand), s.NoShrink(true))
		ui.Text("已自动保护：记忆、技能、规则、提示词、MCP、设置与认证文件（如 config.toml、auth.json、settings.json、models.json、GEMINI.md）。").
			Style(kit.SmallTxt, s.SingleLine(true))
	})

	ui.Show(func() bool { return itemsSig.Get() != nil }, func() {
		ui.Dynamic(func() {
			items := itemsSig.Get()
			if len(items) == 0 {
				kit.EmptyState(kit.IcoCheckC, "没有发现可清理的 AI 工具缓存或旧会话")
				return
			}

			// 统计检测到的工具分组
			type aiGroup struct {
				Tool  string
				Items []mole.ScanCandidate
			}
			var order []string
			byTool := map[string][]mole.ScanCandidate{}
			for _, it := range items {
				g := aiGroupName(it)
				if _, ok := byTool[g]; !ok {
					order = append(order, g)
				}
				byTool[g] = append(byTool[g], it)
			}

			// 工具筛选条 + 快捷选择操作
			ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(6), s.Wrap(true)).Children(func() {
				allActive := func() bool { return st.aiToolFilter.Get() == "" }
				ui.Row().Style(kit.ChipBtn, s.When(allActive, kit.ChipBtnActive)).OnClick(func() {
					st.aiToolFilter.Set("")
				}).Children(func() {
					ui.Text("全部").Style(s.FontSize(12), s.TextColor(kit.ColText))
				})
				for _, tool := range order {
					tool := tool
					active := func() bool { return st.aiToolFilter.Get() == tool }
					ui.Row().Style(kit.ChipBtn, s.When(active, kit.ChipBtnActive)).OnClick(func() {
						st.aiToolFilter.Set(tool)
					}).Children(func() {
						ui.Text(tool).Style(s.FontSize(12), s.TextColor(kit.ColText))
					})
				}
				ui.Spacer()
				ui.Text("仅选安全项").Style(s.FontSize(12), s.FontWeight(s.Medium), s.TextColor(kit.ColBrand), s.Cursor(s.CursorPointer), s.Padding(0, 4)).
					OnClick(func() { a.aiSelectOnlySafe() })
				ui.Text("全不选").Style(s.FontSize(12), s.FontWeight(s.Medium), s.TextColor(kit.ColMuted), s.Cursor(s.CursorPointer), s.Padding(0, 4)).
					OnClick(func() { a.aiSelectNone() })
			})

			// 按工具分组渲染
			filter := st.aiToolFilter.Get()
			var groups []aiGroup
			for _, tool := range order {
				if filter != "" && filter != tool {
					continue
				}
				groups = append(groups, aiGroup{Tool: tool, Items: byTool[tool]})
			}
			for _, grp := range groups {
				grp := grp
				gExp := a.aiGroupExpandedSig(grp.Tool)
				safeN, reviewN := 0, 0
				var gTotal float64
				for _, it := range grp.Items {
					if sel[it.Path] == nil {
						sel[it.Path] = ui.NewSignal(it.DefaultPick)
					}
					gTotal += it.SizeKB
					if aiItemIsSafe(it) {
						safeN++
					} else {
						reviewN++
					}
				}
				groupChecked := ui.NewSignal(false)
				allChecked := true
				for _, it := range grp.Items {
					if !sel[it.Path].Peek() {
						allChecked = false
						break
					}
				}
				groupChecked.Set(allChecked)

				ui.Column().Style(kit.GroupBox, s.Width(s.Fill)).Children(func() {
					// 分组头
					ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(10), s.Padding(10, 12), s.Hover(s.Background(kit.ColRowHover))).Children(func() {
						ui.Checkbox(groupChecked, "").Label("选择 " + grp.Tool).OnClick(func() {
							next := !groupChecked.Peek()
							groupChecked.Set(next)
							for _, it := range grp.Items {
								sel[it.Path].Set(next)
							}
						})
						ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.Cursor(s.CursorPointer)).
							OnClick(func() { gExp.Update(func(v bool) bool { return !v }) }).Children(func() {
							ui.Icon(aiToolIcon(grp.Tool)).Style(s.Width(15), s.Height(15), s.TextColor(kit.ColMuted))
							ui.Text(grp.Tool).Style(kit.CatName)
							var parts []string
							if safeN > 0 {
								parts = append(parts, fmt.Sprintf("%d 项安全", safeN))
							}
							if reviewN > 0 {
								parts = append(parts, fmt.Sprintf("%d 项需确认", reviewN))
							}
							if len(parts) > 0 {
								ui.Text(strings.Join(parts, " · ")).Style(kit.SmallTxt)
							}
							ui.Spacer()
							ui.Text(mole.FormatKB(gTotal)).Style(kit.CatSize)
							ui.Icon(kit.IcoChevronR).Style(
								s.Width(13), s.Height(13), s.TextColor(kit.ColMuted),
								s.When(gExp.Get, s.Rotate(90)), kit.TransitionRotate,
							)
						})
					})

					// 分组子项
					ui.Show(gExp, func() {
						ui.Column().Style(s.Width(s.Fill),
							kit.TransitionReveal, s.Enter(s.Opacity(0), s.Y(-4)), s.Exit(s.Opacity(0), s.Y(-4))).Children(func() {
							for _, it := range grp.Items {
								it := it
								sig := sel[it.Path]
								ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(kit.ColLine))
								ui.Row().Style(kit.CatRow, s.Padding(9, 12, 9, 28)).ContextMenu(func(m *ui.Menu) {
									m.Item("在 Finder 中显示").OnClick(func() {
										if !a.offline {
											_ = mygo.Shell.RevealItem(it.Path)
										}
									})
									m.Separator()
									m.Item("移入废纸篓").Danger().OnClick(func() {
										a.confirmTrashSingleAIItem(c, it)
									})
								}).Children(func() {
									ui.Checkbox(sig, "").Label(it.Name)
									icon := kit.IcoFile
									if it.IsDir {
										icon = kit.IcoFolder
									}
									ui.Icon(icon).Style(s.Width(14), s.Height(14), s.TextColor(kit.ColMuted))
									ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(1)).Children(func() {
										ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8)).Children(func() {
											ui.Text(it.Name).Style(s.FontSize(13), s.FontWeight(s.Medium), s.TextColor(kit.ColText), s.SingleLine(true)).OnClick(func() {
												sig.Update(func(v bool) bool { return !v })
											})
											if it.RiskLevel == "caution" {
												ui.Text("高恢复成本").Style(s.FontSize(11), s.FontWeight(s.Medium), s.TextColor(kit.ColBad))
											} else if !aiItemIsSafe(it) {
												ui.Text("需确认").Style(s.FontSize(11), s.FontWeight(s.Medium), s.TextColor(kit.ColWarn))
											}
										})
										sub := it.Category
										if it.Detail != "" {
											sub += " · " + it.Detail
										}
										if it.AgeDays > 0 {
											sub += fmt.Sprintf(" · %d 天前修改", it.AgeDays)
										}
										ui.Text(sub).Style(kit.CatSub, s.SingleLine(true))
									})
									ui.Text(mole.FormatKB(it.SizeKB)).Style(kit.CatSize)
									kit.CompactIconBtn(kit.IcoFolderOpen, "在 Finder 中显示", func() {
										if !a.offline {
											_ = mygo.Shell.RevealItem(it.Path)
										}
									})
									kit.CompactIconBtn(kit.IcoTrash, "移入废纸篓", func() {
										a.confirmTrashSingleAIItem(c, it)
									})
								})
							}
						})
					})
				})
			}
		})
	}, func() {
		ui.Dynamic(func() {
			if j.Running.Get() {
				kit.LoadingPanel(
					"正在扫描 AI 工具缓存与旧会话",
					"正在检查 Codex、Pi、Claude、Cursor 等工具的缓存、日志、旧会话与残留 Worktree…",
					func() string { return j.Err.Get() },
					nil,
				)
				return
			}
			ui.Column().Style(kit.GroupBox, s.Width(s.Fill), s.Padding(32, 24), s.Align(s.Center), s.Gap(10)).Children(func() {
				ui.Icon(kit.IcoCpuBot).Style(s.Width(24), s.Height(24), s.TextColor(kit.ColBrand))
				ui.Text(func() string {
					if j.Err.Get() != "" {
						return "扫描失败"
					}
					return "AI 工具专项清理"
				}).Style(s.FontSize(15), s.FontWeight(s.Bold), s.TextColor(kit.ColText))
				ui.Text(func() string {
					if e := j.Err.Get(); e != "" {
						return e
					}
					return "专项扫描 Codex、Pi、Antigravity (AGY)、Claude、Cursor 与本地模型的缓存、日志、旧会话及残留 Worktree；自动保护记忆、技能、规则、提示词与认证配置。"
				}).Style(kit.MutedTxt, s.Dynamic(func() s.Attr {
					if j.Err.Get() != "" {
						return s.TextColor(kit.ColBad)
					}
					return s.Attr{}
				}))
				ui.Box().Style(s.Height(4))
				kit.IconButton(kit.IcoScanSearch, "开始扫描", true).
					OnClick(func() { a.ensureSubScan(c, "ai", true) })
			})
		})
	})
}

// cleanCandidateBody 渲染项目产物 / 旧安装包的候选列表。
func (a *app) cleanCandidateBody(c *ui.Context, tab string, j *kit.Job, itemsSig *ui.Signal[[]mole.ScanCandidate], sel map[string]*ui.Signal[bool], emptyText, desc string) {
	ui.Text(desc).Style(kit.MutedTxt)

	// 汇总大小（仅在已有扫描结果时展示，避免扫描中出现空白块与重复提示）
	ui.Show(func() bool { return itemsSig.Get() != nil }, func() {
		ui.Column().Style(s.Gap(6), s.Padding(2, 0, 4, 0)).Children(func() {
			ui.Text(func() string {
				var total float64
				for _, it := range itemsSig.Get() {
					if sig := sel[it.Path]; sig != nil && sig.Get() {
						total += it.SizeKB
					}
				}
				return mole.FormatKB(total)
			}).Style(kit.BigNumber).ContentTransition(kit.NumericRoll)
			ui.Text(func() string {
				items := itemsSig.Get()
				n := 0
				var total float64
				for _, it := range items {
					if sig := sel[it.Path]; sig != nil && sig.Get() {
						n++
						total += it.SizeKB
					}
				}
				base := fmt.Sprintf("已选 %d / %d 项 · 清理将安全移入废纸篓", n, len(items))
				if hint := a.postCleanFreeHint(total); hint != "" {
					return base + " · " + hint
				}
				return base
			}).Style(kit.BigCaption)
		})
	})

	ui.Show(func() bool { return itemsSig.Get() != nil }, func() {
		ui.Dynamic(func() {
			items := itemsSig.Get()
			if len(items) == 0 {
				kit.EmptyState(kit.IcoCheckC, emptyText)
				return
			}
			ui.Column().Style(kit.GroupBox, s.Width(s.Fill)).Children(func() {
				for i, it := range items {
					if i > 0 {
						ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(kit.ColLine))
					}
					it := it
					if sel[it.Path] == nil {
						sel[it.Path] = ui.NewSignal(it.DefaultPick)
					}
					sig := sel[it.Path]
					row := ui.Row().Style(kit.CatRow).ContextMenu(func(m *ui.Menu) {
						m.Item("在 Finder 中显示").OnClick(func() {
							if !a.offline {
								_ = mygo.Shell.RevealItem(it.Path)
							}
						})
						if !it.IsDir {
							m.Item("快速查看").OnClick(func() {
								if !a.offline {
									_ = mygo.Shell.PreviewItem(it.Path)
								}
							})
						}
						m.Separator()
						m.Item("移入废纸篓").Danger().OnClick(func() {
							a.ask("移入废纸篓？", fmt.Sprintf("确定将 %s（%s）移入废纸篓吗？", it.Name, mole.FormatKB(it.SizeKB)), func() {
								if a.offline {
									return
								}
								if err := mygo.Shell.TrashItem(it.Path); err != nil {
									c.Toast("操作失败：" + err.Error())
									return
								}
								c.Toast("已移入废纸篓：" + it.Name)
								a.ensureSubScan(c, tab, true)
							})
						})
					})
					row.Children(func() {
						ui.Checkbox(sig, "").Label(it.Name)
						icon := kit.IcoFile
						if it.IsDir {
							icon = kit.IcoFolder
						}
						ui.Icon(icon).Style(s.Width(15), s.Height(15), s.TextColor(kit.ColMuted))
						ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(1)).Children(func() {
							ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8)).Children(func() {
								ui.Text(it.Name).Style(kit.CatName, s.SingleLine(true)).OnClick(func() {
									sig.Update(func(v bool) bool { return !v })
								})
								if it.NeedsReview {
									ui.Text("需确认").Style(s.FontSize(11), s.FontWeight(s.Medium), s.TextColor(kit.ColWarn))
								}
							})
							sub := it.Category
							if it.Detail != "" {
								sub += " · " + it.Detail
							}
							if it.AgeDays > 0 {
								sub += fmt.Sprintf(" · %d 天前修改", it.AgeDays)
							}
							ui.Text(sub).Style(kit.CatSub, s.SingleLine(true))
						})
						ui.Text(mole.FormatKB(it.SizeKB)).Style(kit.CatSize)
						if !it.IsDir {
							kit.CompactIconBtn(kit.IcoEye, "快速查看", func() {
								if !a.offline {
									_ = mygo.Shell.PreviewItem(it.Path)
								}
							})
						}
						kit.CompactIconBtn(kit.IcoFolderOpen, "在 Finder 中显示", func() {
							if !a.offline {
								_ = mygo.Shell.RevealItem(it.Path)
							}
						})
					})
				}
			})
		})
	}, func() {
		ui.Dynamic(func() {
			if j.Running.Get() {
				kit.LoadingPanel(
					"正在扫描可清理的项目",
					"正在检查该分类下的缓存、日志与残留文件，请稍候…",
					func() string { return j.Err.Get() },
					nil,
				)
				return
			}
			ui.Column().Style(kit.GroupBox, s.Width(s.Fill), s.Padding(32, 24), s.Align(s.Center), s.Gap(10)).Children(func() {
				ui.Icon(kit.IcoScanSearch).Style(s.Width(24), s.Height(24), s.TextColor(kit.ColBrand))
				ui.Text(func() string {
					if j.Err.Get() != "" {
						return "扫描失败"
					}
					return "准备扫描"
				}).Style(s.FontSize(15), s.FontWeight(s.Bold), s.TextColor(kit.ColText))
				ui.Text(func() string {
					if e := j.Err.Get(); e != "" {
						return e
					}
					return "点击下方按钮开始扫描，扫描结果仅作预览，清理时安全移入废纸篓。"
				}).Style(kit.MutedTxt, s.Dynamic(func() s.Attr {
					if j.Err.Get() != "" {
						return s.TextColor(kit.ColBad)
					}
					return s.Attr{}
				}))
				ui.Box().Style(s.Height(4))
				kit.IconButton(kit.IcoScanSearch, "开始扫描", true).
					OnClick(func() { a.ensureSubScan(c, tab, true) })
			})
		})
	})
}

func (a *app) cleanCandidateFooter(c *ui.Context, tab string, j *kit.Job, itemsSig *ui.Signal[[]mole.ScanCandidate], sel map[string]*ui.Signal[bool], label string) {
	ui.Row().Style(kit.FootRow).Children(func() {
		ui.Text(func() string {
			items := itemsSig.Get()
			if items == nil {
				if j.Running.Get() {
					// 扫描进度由列表区域的加载卡片展示，避免重复提示
					return ""
				}
				return "点击“开始扫描”检查可清理项目"
			}
			n := 0
			for _, it := range items {
				if sig := sel[it.Path]; sig != nil && sig.Get() {
					n++
				}
			}
			return fmt.Sprintf("已选 %d 个%s · 安全移入废纸篓", n, label)
		}).Style(kit.MutedTxt, s.Grow(1))
		kit.IconButton(kit.IcoRefresh, func() string {
			if itemsSig.Get() == nil {
				return "开始扫描"
			}
			return "重新扫描"
		}, false).
			Disabled(j.Running).
			OnClick(func() { a.ensureSubScan(c, tab, true) })
		kit.IconButton(kit.IcoTrash, "移入废纸篓", true).
			Disabled(func() bool {
				if j.Running.Get() {
					return true
				}
				for _, it := range itemsSig.Get() {
					if sig := sel[it.Path]; sig != nil && sig.Get() {
						return false
					}
				}
				return true
			}).
			OnClick(func() { a.confirmTrashCandidates(c, tab, itemsSig, sel, label) })
	})
}
