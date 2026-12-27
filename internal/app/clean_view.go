package app

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/haigeek/MyMole/internal/mole"
	"github.com/haigeek/MyMole/internal/platform"
	kit "github.com/haigeek/MyMole/internal/ui"
)

// ---------------------------------------------------------------------------
// 辅助文本函数
// ---------------------------------------------------------------------------

// cleanCategorySub 返回分类下的一行摘要说明。
func cleanCategorySub(cat mole.CleanCategory) string {
	var names []string
	allResidual := true
	for _, it := range cat.Items {
		if it.SizeKB > 0 && it.Label != "" {
			name := mole.TranslateCleanLabel(it.Label)
			if !strings.HasPrefix(name, "残留数据：") {
				allResidual = false
			}
			names = append(names, strings.TrimPrefix(name, "残留数据："))
		}
	}
	switch {
	case len(names) >= 2:
		first := strings.TrimPrefix(names[0], "残留数据：")
		second := strings.TrimPrefix(names[1], "残留数据：")
		res := first + "、" + second + " 等"
		if allResidual {
			res = "残留数据：" + res
		}
		return res
	case len(names) == 1:
		if allResidual {
			return "残留数据：" + names[0]
		}
		return names[0]
	case cat.Files > 0:
		return fmt.Sprintf("%d 个文件", cat.Files)
	case cat.IsHint:
		return "mole 仅给出提示，不会自动清理"
	default:
		return ""
	}
}

// currentCleanStep 从 mole 的清理日志中解析当前正在执行的分类。
func currentCleanStep(lines []string) (name, detail string) {
	titles := map[string]string{}
	for _, c := range mole.CleanCategories {
		titles[c.Title] = c.Name
	}
	for i := len(lines) - 1; i >= 0; i-- {
		line := strings.TrimSpace(lines[i])
		if strings.HasPrefix(line, "➤") {
			title := strings.TrimSpace(strings.TrimPrefix(line, "➤"))
			if cn, ok := titles[title]; ok {
				name = cn
			} else if title != "" {
				name = title
			}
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

// ---------------------------------------------------------------------------
// 页面渲染
// ---------------------------------------------------------------------------

// 明细和底部清理操作同步显示，重扫期间禁止操作旧报告。
func (st *cleanState) showingDetails() bool {
	return st.detailsOpen.Get() && st.report.Get() != nil && !st.scanJob.Running.Get() && st.scanJob.Err.Get() == ""
}

func (a *app) cleanPage(c *ui.Context) {
	st := a.clean
	a.ensureWhitelistLoaded()
	if !a.offline && st.diskFreeBytes.Peek() == 0 {
		a.refreshCleanEnv(c)
	}

	totalMemo := ui.NewMemoFunc(func() string {
		rep := st.report.Get()
		if rep == nil {
			return "—"
		}
		return mole.FormatKB(a.selectedCleanTotal())
	}, nil)
	segs := ui.NewMemoFunc(a.cleanSegments, nil)

	hasActiveScan := func() bool {
		switch st.tab.Get() {
		case "ai":
			return st.aiItems.Get() != nil
		case "purge":
			return st.purgeItems.Get() != nil
		case "installer":
			return st.installerItems.Get() != nil
		default:
			return st.report.Get() != nil
		}
	}

	headerRight := func() {
		ui.Show(hasActiveScan, func() {
			kit.SmallIconButton(kit.IcoCopy, "复制清单").OnClick(func() {
				text, n := a.buildCleanChecklist()
				if n == 0 {
					c.Toast("当前没有已勾选的清理项")
					return
				}
				a.clean.lastCopied = text
				if !a.offline {
					mygo.Clipboard.WriteText(text)
				}
				c.Toast(fmt.Sprintf("已复制清理清单（%d 项）", n))
			})
		})
		kit.SmallIconButton(kit.IcoShield, "白名单").OnClick(func() { a.openWhitelist() })
		ui.Show(func() bool { return st.tab.Get() == "junk" }, func() {
			ui.Text(func() string {
				if r := st.report.Get(); r != nil {
					return "上次扫描 " + r.ScannedAt.Format("15:04:05")
				}
				if st.scanJob.Running.Get() {
					return "正在扫描…"
				}
				return ""
			}).Style(kit.SmallTxt)
		})
	}

	body := func() {
		kit.SubTabBar("clean-tabs", cleanSubTabs, st.tab)

		if !a.fdaOK {
			kit.FDABanner(a.fdaDismissed, func() {
				if !a.offline {
					_ = platform.OpenFullDiskAccessSettings()
				}
			})
		}

		ui.DynamicOn(st.tab.Get, func(tab string) {
			switch tab {
			case "purge":
				a.cleanCandidateBody(c, "purge", st.purgeJob, st.purgeItems, st.purgeSelected,
					"未发现大于 1 MB 的项目构建产物", "扫描常见开发目录中的 node_modules、target、.next、Pods 等构建产物（默认勾选 14 天未修改的项）。")
			case "installer":
				a.cleanCandidateBody(c, "installer", st.installerJob, st.installerItems, st.installerSelected,
					"太棒了，没有发现旧安装包", "扫描下载、桌面、文稿与 Homebrew 缓存中的 .dmg、.pkg、.mpkg、.iso、.xip 安装包。")
			case "ai":
				a.cleanAIBody(c, st)
			default:
				a.cleanJunkBody(c, st, totalMemo, segs)
			}
		})
	}

	footer := func() {
		ui.DynamicOn(st.tab.Get, func(tab string) {
			switch tab {
			case "purge":
				a.cleanCandidateFooter(c, "purge", st.purgeJob, st.purgeItems, st.purgeSelected, "项目产物")
			case "installer":
				a.cleanCandidateFooter(c, "installer", st.installerJob, st.installerItems, st.installerSelected, "安装包")
			case "ai":
				a.cleanCandidateFooter(c, "ai", st.aiJob, st.aiItems, st.aiSelected, "AI 工具数据")
			default:
				ui.Show(st.showingDetails, func() {
					a.cleanJunkFooter(c, st)
				})
			}
		})
	}

	kit.PageShell(kit.IcoBroom, "系统清理", "释放磁盘空间，保持系统轻量运行。", headerRight, body, footer)
}

func (a *app) cleanJunkBody(c *ui.Context, st *cleanState, totalMemo *ui.Memo[string], segs *ui.Memo[[]kit.BarSeg]) {
	if a.mole.Path == "" {
		moleMissingCard()
		return
	}

	// 大数字 + 说明 + 分段占用条（仅在已有扫描结果时展示，避免扫描中出现空白块与重复日志）
	ui.Show(st.showingDetails, func() {
		ui.Column().Style(s.Gap(8), s.Padding(4, 0, 6, 0)).Children(func() {
			ui.Text(totalMemo).Style(kit.BigNumber).ContentTransition(kit.NumericRoll)
			ui.Text(func() string {
				if hint := a.postCleanFreeHint(a.selectedCleanTotal()); hint != "" {
					return "可释放空间 · " + hint
				}
				return "可释放空间"
			}).Style(kit.BigCaption, s.SingleLine(true), kit.Tnum)
			kit.CompositionBar(segs)
		})
	})

	// 清理进行中的步骤卡片
	ui.Show(st.runJob.Running, func() {
		kit.StepCard(kit.IcoBroom, "正在清理所选分类…", currentCleanStep, st.runJob)
	})

	// 上次清理结果（结构化摘要卡）
	ui.Show(func() bool { return st.result.Get() != nil }, func() {
		ui.Dynamic(func() {
			r := st.result.Get()
			if r == nil {
				return
			}
			ui.Column().Style(kit.GroupBox, s.Width(s.Fill), s.Padding(14, 16), s.Gap(8),
				kit.TransitionReveal, s.Enter(s.Opacity(0), s.Y(-4)), s.Exit(s.Opacity(0), s.Y(-4))).Children(func() {
				ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8)).Children(func() {
					ui.Icon(kit.IcoCheckC).Style(s.Width(16), s.Height(16), s.TextColor(kit.ColGood))
					ui.Text("清理完成").Style(s.FontSize(13.5), s.FontWeight(s.Bold), s.TextColor(kit.ColText))
					ui.Text(r.RanAt.Format("15:04:05")).Style(kit.SmallTxt, kit.Tnum)
					ui.Spacer()
					kit.CompactIconBtn(kit.IcoX, "关闭结果", func() { st.result.Set(nil) })
				})
				ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.End), s.Gap(14), s.Wrap(true)).Children(func() {
					ui.Text(mole.FormatKB(r.KB)).Style(s.FontSize(22), s.FontWeight(s.Bold), s.TextColor(kit.ColGood), s.LetterSpacing(-0.4), kit.Tnum)
					ui.Text(fmt.Sprintf("已释放 · 处理 %d 个文件", r.Files)).Style(kit.MutedTxt, kit.Tnum)
					if cny := mole.EstimateAppleStorageCNY(r.KB); cny > 0 {
						ui.Text(fmt.Sprintf("按 Mac 加购存储折算，约省 ¥%d", cny)).Style(kit.SmallTxt, kit.Tnum)
					}
				})
				var notes []string
				if r.ExcludedCount > 0 {
					notes = append(notes, fmt.Sprintf("已保留 %d 条手动排除路径", r.ExcludedCount))
				}
				if r.SkippedCount > 0 {
					reason := "正在运行/受保护"
					if len(r.SkipNotes) > 0 {
						reason = strings.Join(r.SkipNotes, "、")
					}
					notes = append(notes, fmt.Sprintf("跳过 %d 项（%s）", r.SkippedCount, reason))
				}
				if len(notes) > 0 {
					ui.Text(strings.Join(notes, " · ")).Style(kit.SmallTxt)
				}
			})
		})
	})

	// 扫描中居中展示雷达与停止操作；扫描完成后先展示容量摘要，再由用户进入分类明细。
	ui.Dynamic(func() {
		rep := st.report.Get()
		if st.scanJob.Running.Get() {
			ui.Column().Style(kit.GroupBox, s.Width(s.Fill), s.Padding(28, 24), s.Align(s.Center), s.Gap(14)).Children(func() {
				kit.RadarGauge(kit.RadarScanning, 150, 0)
				ui.Text("正在扫描可清理的内容…").Style(s.FontSize(15), s.FontWeight(s.Bold), s.TextColor(kit.ColText))
				ui.Text(func() string { return kit.LastLogLine(st.scanJob.Logs.Get()) }).Style(kit.MutedTxt, s.SingleLine(true))
				ui.ProgressBar(-1.0).Style(s.Width(220), s.Height(4), s.Radius(2), s.Background(kit.ColTrack)).Label("扫描进度")
				kit.IconButton(kit.IcoX, "停止扫描", false).OnClick(func() { st.scanJob.Stop() })
			})
			return
		}
		if rep == nil || st.scanJob.Err.Get() != "" {
			ui.Column().Style(s.Width(s.Fill), s.Padding(32, 24), s.Align(s.Center), s.Gap(10)).Children(func() {
				kit.RadarGauge(kit.RadarIdle, 150, 0)
				ui.Text(func() string {
					if st.scanJob.Err.Get() != "" {
						return "扫描失败"
					}
					return "扫描系统可清理内容"
				}).Style(s.FontSize(15), s.FontWeight(s.Bold), s.TextColor(kit.ColText))
				ui.Text(func() string {
					if e := st.scanJob.Err.Get(); e != "" {
						return e
					}
					return "将检查用户缓存、应用日志、浏览器缓存与开发工具缓存；扫描仅预览，不会自动删除文件。"
				}).Style(kit.MutedTxt, s.Dynamic(func() s.Attr {
					if st.scanJob.Err.Get() != "" {
						return s.TextColor(kit.ColBad)
					}
					return s.Attr{}
				}))
				ui.Box().Style(s.Height(4))
				kit.IconButton(kit.IcoScanSearch, "开始扫描", true).Style(kit.HeroButtonStyle).
					Disabled(a.mole.Libexec == "").
					OnClick(func() { a.ensureCleanScan(c, true) })
			})
			return
		}
		if !st.detailsOpen.Get() {
			var totalKB float64
			for _, cat := range rep.Categories {
				totalKB += cat.KB
			}
			ui.Column().Style(kit.GroupBox, s.Width(s.Fill), s.Padding(28, 24), s.Align(s.Center), s.Gap(12)).Children(func() {
				kit.RadarGauge(kit.RadarComplete, 150, 0)
				ui.Text("扫描完成").Style(s.FontSize(16), s.FontWeight(s.Bold), s.TextColor(kit.ColText))
				ui.Text(mole.FormatKB(totalKB)).Style(s.FontSize(28), s.FontWeight(s.Bold), s.TextColor(kit.ColBrand), kit.Tnum)
				ui.Text(fmt.Sprintf("共 %d 个分类，查看详情后可选择清理范围", len(rep.Categories))).Style(kit.MutedTxt)
				kit.IconButton(kit.IcoScanSearch, "查看详情", true).Style(kit.HeroButtonStyle).OnClick(func() { st.detailsOpen.Set(true) })
				kit.SmallIconButton(kit.IcoRefresh, "重新扫描").OnClick(func() { a.ensureCleanScan(c, true) })
			})
			return
		}
		if len(rep.Categories) == 0 {
			kit.EmptyState(kit.IcoCheckC, "太棒了，没有发现可清理的内容")
			return
		}
		ui.Row().Style(s.Width(s.Fill), s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(10), s.Padding(0, 2)).Children(func() {
			ui.Text(fmt.Sprintf("共 %d 个分类", len(rep.Categories))).Style(kit.SmallTxt)
			ui.Spacer()
			ui.Text("全选").Style(s.FontSize(12), s.FontWeight(s.Medium), s.TextColor(kit.ColMuted), s.Cursor(s.CursorPointer), s.Hover(s.TextColor(kit.ColText))).OnClick(func() { a.selectAllClean() })
			ui.Text("·").Style(kit.SmallTxt)
			ui.Text("全不选").Style(s.FontSize(12), s.FontWeight(s.Medium), s.TextColor(kit.ColMuted), s.Cursor(s.CursorPointer), s.Hover(s.TextColor(kit.ColText))).OnClick(func() { a.selectNoneClean() })
			ui.Text("·").Style(kit.SmallTxt)
			ui.Text("推荐").Style(s.FontSize(12), s.FontWeight(s.Medium), s.TextColor(kit.ColBrand), s.Cursor(s.CursorPointer)).OnClick(func() { a.selectRecommendedClean() })
		})
		ui.Column().Style(kit.GroupBox, s.Width(s.Fill)).Children(func() {
			for i, cat := range rep.Categories {
				if i > 0 {
					ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(kit.ColLine))
				}
				a.cleanCategoryRow(c, cat)
			}
		})
	})

	// 清理日志（可折叠）
	kit.LogSection(a.logsOpen, st.runJob)
}

func (a *app) cleanJunkFooter(c *ui.Context, st *cleanState) {
	ui.Row().Style(kit.FootRow).Children(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(5)).Children(func() {
			ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(14), s.Wrap(true)).Children(func() {
				ui.Text(func() string {
					if st.runJob.Running.Get() {
						return "正在使用 mole 清理…"
					}
					if st.scanJob.Running.Get() {
						return "正在调用 mole 扫描可清理的内容…"
					}
					rep := st.report.Get()
					if rep == nil {
						return "点击“开始扫描”检查可清理项目"
					}
					n := 0
					for _, cat := range rep.Categories {
						if sig := st.selected[cat.ID]; sig != nil && sig.Get() && cat.KB > 0 {
							n++
						}
					}
					if ex := a.excludedCleanPathCount(); ex > 0 {
						return fmt.Sprintf("已选 %d 个分类 · 已排除 %d 条路径", n, ex)
					}
					return fmt.Sprintf("已选 %d 个分类", n)
				}).Style(kit.MutedTxt, s.SingleLine(true))
				ui.Checkbox(st.includeSystem, "包含系统级缓存（需管理员密码）").Label("包含系统级缓存")
			})
			ui.Show(func() bool { return st.runJob.Err.Get() != "" }, func() {
				ui.Text(st.runJob.Err).Style(s.FontSize(12), s.TextColor(kit.ColBad))
			})
		})
		kit.SmallIconButton(kit.IcoRefresh, "重新扫描").
			Disabled(st.runJob.Running).
			OnClick(func() { a.ensureCleanScan(c, true) })
		kit.IconButton(kit.IcoBroom, func() string {
			if st.runJob.Running.Get() {
				return "正在清理…"
			}
			return "清理选中项目"
		}, true).Label("清理选中项目").
			Disabled(func() bool {
				return st.runJob.Running.Get() || st.scanJob.Running.Get() || !st.detailsOpen.Get() || (!a.hasCleanSelection() && !st.includeSystem.Get())
			}).
			OnClick(func() { a.confirmClean(c) })
	})
}

// cleanCategoryRow 渲染一个整行可点击展开明细/具体路径的清理分类勾选行。
func (a *app) cleanCategoryRow(c *ui.Context, cat mole.CleanCategory) {
	if a.clean.selected[cat.ID] == nil {
		a.clean.selected[cat.ID] = ui.NewSignal(true)
	}
	if a.clean.expanded[cat.ID] == nil {
		a.clean.expanded[cat.ID] = ui.NewSignal(false)
	}
	sig := a.clean.selected[cat.ID]
	exp := a.clean.expanded[cat.ID]
	hasDetails := len(cat.Paths) > 0 || len(cat.Items) > 0

	ui.Column().Style(s.Width(s.Fill)).Children(func() {
		ui.Row().Style(kit.CatRow, s.Padding(10, 14)).Children(func() {
			ui.Checkbox(sig, "").Label("选择 " + cat.Name).Disabled(cat.KB <= 0)

			bodyRow := ui.Row().Style(
				s.Grow(1), s.MinWidth(0),
				s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(10),
			)
			if hasDetails {
				bodyRow.Style(s.Cursor(s.CursorPointer)).
					Tooltip(func() string {
						if exp.Get() {
							return "收起明细"
						}
						return "点击展开具体路径"
					}).
					OnClick(func() {
						exp.Update(func(v bool) bool { return !v })
					})
			}
			bodyRow.Children(func() {
				ui.Icon(kit.CleanCategoryIcon(cat.ID)).Style(s.Width(16), s.Height(16), s.TextColor(kit.ColMuted), s.When(sig.Get, s.TextColor(kit.ColBrand)))
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(1)).Children(func() {
					ui.Text(cat.Name).Style(kit.CatName)
					if sub := cleanCategorySub(cat); sub != "" {
						ui.Text(sub).Style(kit.CatSub, s.SingleLine(true))
					}
				})
				if cat.KB > 0 {
					ui.Text(mole.FormatKB(cat.KB)).Style(kit.CatSize, s.Width(88), s.TextAlign(s.End))
				} else {
					ui.Text("—").Style(kit.CatSize, s.Width(88), s.TextAlign(s.End), s.TextColor(kit.ColFaint))
				}
				if hasDetails {
					ui.Icon(kit.IcoChevronR).Style(
						s.Width(13), s.Height(13), s.TextColor(kit.ColMuted),
						s.When(exp.Get, s.Rotate(90)), kit.TransitionRotate,
					)
				} else {
					ui.Box().Style(s.Width(13))
				}
			})
		})

		// 展开的分类明细（左侧细竖线缩进，不再嵌套灰底圆角块）
		ui.Show(exp, func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(0, 14, 10, 42),
				kit.TransitionReveal, s.Enter(s.Opacity(0), s.Y(-4)), s.Exit(s.Opacity(0), s.Y(-4))).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.BorderWidth(0, 0, 0, 1), s.BorderColor(kit.ColLine), s.Padding(2, 0, 2, 14), s.Gap(2)).Children(func() {
					if len(cat.Paths) > 0 {
						showAll := a.clean.showAllPaths[cat.ID]
						if showAll == nil {
							showAll = ui.NewSignal(false)
							a.clean.showAllPaths[cat.ID] = showAll
						}
						ui.Text(fmt.Sprintf("具体路径（共 %d 条，按占用排序）· 点击目录可继续展开", len(cat.Paths))).
							Style(kit.SmallTxt, s.Padding(2, 6, 4, 6))
						ui.Dynamic(func() {
							visible := cat.Paths
							if len(visible) > 10 && !showAll.Get() {
								visible = visible[:10]
							}
							for _, entry := range visible {
								a.cleanPathEntryRow(c, cat.ID, "", entry, true)
							}
						})
						if len(cat.Paths) > 10 {
							ui.Row().Style(s.Padding(4, 6, 2, 6)).Children(func() {
								ui.Text(func() string {
									if showAll.Get() {
										return "收起部分路径"
									}
									return fmt.Sprintf("展开全部 %d 条路径", len(cat.Paths))
								}).Style(s.FontSize(11.5), s.FontWeight(s.Medium), s.TextColor(kit.ColBrand), s.Cursor(s.CursorPointer)).
									OnClick(func() {
										showAll.Update(func(v bool) bool { return !v })
									})
							})
						}
						return
					}
					for _, it := range cat.Items {
						ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(10), s.Padding(4, 6), s.Radius(5), s.Hover(s.Background(kit.ColRowHover))).Children(func() {
							ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(1)).Children(func() {
								ui.Text(mole.TranslateCleanLabel(it.Label)).Style(s.FontSize(12.5), s.TextColor(kit.ColText), s.SingleLine(true))
								if it.Detail != "" {
									ui.Text(it.Detail).Style(kit.SmallTxt, s.SingleLine(true))
								}
							})
							if it.SizeKB > 0 {
								ui.Text(mole.FormatKB(it.SizeKB)).Style(s.FontSize(12), s.TextColor(kit.ColMuted), kit.Tnum)
							}
						})
					}
				})
			})
		})
	})
}

// cleanPathEntryRow 渲染单条具体清理路径行（含复选框、Finder 定位、白名单图标按钮与单条删除按钮）；allowDrill 为 true 且路径是目录时支持二级展开。
func (a *app) cleanPathEntryRow(c *ui.Context, catID, parentDir string, entry mole.CleanPathEntry, allowDrill bool) {
	canDrill := allowDrill && entry.IsDir
	var (
		pExp     *ui.Signal[bool]
		pKids    *ui.Signal[[]mole.CleanPathEntry]
		pLoading *ui.Signal[bool]
	)
	if canDrill {
		pExp, pKids, pLoading = a.cleanPathSignals(entry.Path)
	}
	incSig := a.cleanPathIncludedSig(entry.Path)
	catSig := a.clean.selected[catID]
	display := mole.ShortenHomePath(entry.Path)
	title, hint := mole.DescribeCleanPath(entry.Path)

	ui.Column().Style(s.Width(s.Fill)).Children(func() {
		ui.Row().Style(
			s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8),
			s.Padding(4, 6), s.Radius(5),
			s.Hover(s.Background(kit.ColRowHover)),
		).Children(func() {
			ui.Checkbox(incSig, "").Label("清理 " + display).
				Disabled(func() bool {
					return (catSig != nil && !catSig.Get()) || a.isWhitelistedPath(entry.Path)
				}).
				OnClick(func() {
					a.setCleanPathIncluded(catID, entry.Path, !incSig.Peek())
				})
			mainArea := ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(6)).
				Tooltip(entry.Path)
			if canDrill {
				mainArea.Style(s.Cursor(s.CursorPointer)).OnClick(func() {
					a.toggleCleanPathExpand(c, entry.Path)
				})
			}
			mainArea.Children(func() {
				if canDrill {
					ui.Icon(kit.IcoChevronR).Style(
						s.Width(12), s.Height(12), s.TextColor(kit.ColFaint),
						s.When(pExp.Get, s.Rotate(90)), kit.TransitionRotate,
					)
				} else if entry.IsDir {
					ui.Icon(kit.IcoFolder).Style(s.Width(12), s.Height(12), s.TextColor(kit.ColFaint))
				} else {
					ui.Icon(kit.IcoFile).Style(s.Width(12), s.Height(12), s.TextColor(kit.ColFaint))
				}
				inUseBadge := func() {
					ui.Show(func() bool {
						return platform.MatchRunningAppForPath(entry.Path, a.clean.runningProcs.Get()) != ""
					}, func() {
						ui.Text("使用中").Style(s.FontSize(11), s.FontWeight(s.Medium), s.TextColor(kit.ColWarn), s.SingleLine(true)).
							Tooltip(func() string {
								if owner := platform.MatchRunningAppForPath(entry.Path, a.clean.runningProcs.Get()); owner != "" {
									return owner + " 正在运行，清理时可能跳过或立即重建"
								}
								return ""
							})
					})
				}
				if title != "" {
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(1)).Children(func() {
						ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(6), s.MinWidth(0)).Children(func() {
							ui.Text(title).Style(
								s.FontSize(12), s.FontWeight(s.Medium), s.TextColor(kit.ColText), s.SingleLine(true), s.Shrink(1), s.MinWidth(0),
								s.When(func() bool { return !incSig.Get() || a.isWhitelistedPath(entry.Path) }, s.TextColor(kit.ColFaint)),
							)
							inUseBadge()
							if entry.ItemCount > 1 {
								ui.Text(fmt.Sprintf("%d 项", entry.ItemCount)).Style(kit.SmallTxt, s.SingleLine(true))
							}
						})
						ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(6), s.MinWidth(0)).Children(func() {
							ui.Text(display).Style(kit.SmallTxt, s.SingleLine(true), s.Shrink(1), s.MinWidth(0))
							if hint != "" {
								ui.Text("· "+hint).Style(kit.SmallTxt, s.TextColor(kit.ColFaint), s.SingleLine(true), s.Shrink(1), s.MinWidth(0))
							}
						})
					})
				} else {
					ui.Text(display).Style(
						s.FontSize(12), s.TextColor(kit.ColText), s.SingleLine(true), s.Shrink(1), s.MinWidth(0),
						s.When(func() bool { return !incSig.Get() || a.isWhitelistedPath(entry.Path) }, s.TextColor(kit.ColFaint)),
					)
					inUseBadge()
					if entry.ItemCount > 1 {
						ui.Text(fmt.Sprintf("%d 项", entry.ItemCount)).Style(kit.SmallTxt, s.SingleLine(true))
					}
				}
			})
			if entry.SizeKB > 0 {
				ui.Text(mole.FormatKB(entry.SizeKB)).Style(s.Width(82), s.TextAlign(s.End), s.FontSize(12), s.TextColor(kit.ColMuted), kit.Tnum)
			}
			kit.CompactIconBtn(kit.IcoFolderOpen, "在 Finder 中显示", func() {
				if !a.offline {
					_ = mygo.Shell.RevealItem(entry.Path)
				}
			})
			ui.Box().Style(
				s.Width(24), s.Height(24), s.Radius(5),
				s.Align(s.Center), s.Justify(s.Center),
				s.Cursor(s.CursorPointer),
				s.Hover(s.Background(kit.ColChipBg)),
				kit.TransitionColors,
			).Tooltip(func() string {
				if a.isWhitelistedPath(entry.Path) {
					return "已在白名单"
				}
				return "加入白名单"
			}).Label("白名单 " + display).OnClick(func() {
				if !a.isWhitelistedPathPeek(entry.Path) {
					a.addPathToWhitelist(c, entry.Path)
				}
			}).Children(func() {
				ui.Icon(kit.IcoShield).Style(
					s.Width(13), s.Height(13), s.TextColor(kit.ColMuted),
					s.When(func() bool { return a.isWhitelistedPath(entry.Path) }, s.TextColor(kit.ColBrand)),
				)
			})
			ui.Box().Style(
				s.Width(24), s.Height(24), s.Radius(5),
				s.Align(s.Center), s.Justify(s.Center),
				s.Cursor(s.CursorPointer),
				s.Hover(s.Background(kit.ColChipBg)),
				kit.TransitionColors,
			).Tooltip("移入废纸篓").Label("删除 " + display).OnClick(func() {
				if !a.clean.runJob.IsRunning() {
					a.confirmDeleteCleanPath(c, catID, parentDir, entry)
				}
			}).Children(func() {
				ui.Icon(kit.IcoTrash).Style(s.Width(13), s.Height(13), s.TextColor(kit.ColMuted))
			})
		})

		if canDrill {
			ui.Show(pExp, func() {
				ui.Column().Style(s.Width(s.Fill), s.Padding(0, 0, 4, 24),
					kit.TransitionReveal, s.Enter(s.Opacity(0), s.Y(-4)), s.Exit(s.Opacity(0), s.Y(-4))).Children(func() {
					ui.Column().Style(s.Width(s.Fill), s.BorderWidth(0, 0, 0, 1), s.BorderColor(kit.ColLine), s.Padding(2, 0, 2, 10), s.Gap(1)).Children(func() {
						ui.Dynamic(func() {
							if pLoading.Get() {
								ui.Text("正在读取子目录大小…").Style(kit.SmallTxt, s.Padding(3, 6))
								return
							}
							kids := pKids.Get()
							if len(kids) == 0 {
								ui.Text("该目录下暂无可列出的子项").Style(kit.SmallTxt, s.Padding(3, 6))
								return
							}
							ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(10), s.Padding(2, 6, 4, 6)).Children(func() {
								ui.Text(fmt.Sprintf("共 %d 项 · 取消勾选仅本次跳过，右侧可定位、加白名单或单独移入废纸篓", len(kids))).Style(kit.SmallTxt, s.Grow(1), s.SingleLine(true))
								ui.Text("全选").Style(s.FontSize(11.5), s.FontWeight(s.Medium), s.TextColor(kit.ColBrand), s.Cursor(s.CursorPointer)).
									OnClick(func() { a.setCleanDirAllChildren(catID, entry.Path, true) })
								ui.Text("全不选").Style(s.FontSize(11.5), s.FontWeight(s.Medium), s.TextColor(kit.ColMuted), s.Cursor(s.CursorPointer)).
									OnClick(func() { a.setCleanDirAllChildren(catID, entry.Path, false) })
							})
							showAllKids := a.clean.pathShowAllChildren[entry.Path]
							if showAllKids == nil {
								showAllKids = ui.NewSignal(false)
								a.clean.pathShowAllChildren[entry.Path] = showAllKids
							}
							visible := kids
							if len(visible) > 20 && !showAllKids.Get() {
								visible = visible[:20]
							}
							for _, ch := range visible {
								a.cleanPathEntryRow(c, catID, entry.Path, ch, false)
							}
							if len(kids) > 20 {
								ui.Row().Style(s.Padding(4, 6, 2, 6)).Children(func() {
									ui.Text(func() string {
										if showAllKids.Get() {
											return "收起部分子项"
										}
										return fmt.Sprintf("展开全部 %d 项", len(kids))
									}).Style(s.FontSize(11.5), s.FontWeight(s.Medium), s.TextColor(kit.ColBrand), s.Cursor(s.CursorPointer)).
										OnClick(func() {
											showAllKids.Update(func(v bool) bool { return !v })
										})
								})
							}
						})
					})
				})
			})
		}
	})
}
