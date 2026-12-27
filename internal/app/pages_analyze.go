package app

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/haigeek/MyMole/internal/mole"
	"github.com/haigeek/MyMole/internal/platform"
	kit "github.com/haigeek/MyMole/internal/ui"
)

// analyzeTarget 返回当前要分析的目录（未选择时为用户主目录）。
func (a *app) analyzeTarget() string {
	if d := a.analyze.dir.Peek(); d != "" {
		return d
	}
	if home, err := os.UserHomeDir(); err == nil {
		return home
	}
	return "/"
}

// ensureAnalyze 在需要时异步分析指定目录的磁盘占用。
func (a *app) ensureAnalyze(c *ui.Context, force bool) {
	if a.offline || a.mole.Path == "" {
		return
	}
	if a.analyze.job.IsRunning() {
		return
	}
	target := a.analyzeTarget()
	if !force {
		if rep := a.analyze.report.Peek(); rep != nil && filepath.Clean(rep.Path) == filepath.Clean(target) {
			return
		}
	}
	kit.StartJob(c, a.analyze.job,
		func(ctx context.Context, log func(string)) (*mole.AnalyzeReport, error) {
			return a.mole.Analyze(ctx, nil, target)
		},
		func(rep *mole.AnalyzeReport, err error) {
			if err != nil {
				a.analyze.job.Err.Set(err.Error())
				return
			}
			if rep != nil {
				a.analyze.report.Set(rep)
				a.probeAnalyzeColdFiles(c, rep)
			}
		},
	)
}

// probeAnalyzeColdFiles 异步检查前 25 条目中的非目录文件是否超过 1 年未修改。
func (a *app) probeAnalyzeColdFiles(c *ui.Context, rep *mole.AnalyzeReport) {
	if a.offline || rep == nil {
		return
	}
	entries := append([]mole.AnalyzeEntry(nil), rep.Entries...)
	if len(entries) > 25 {
		entries = entries[:25]
	}
	go func() {
		cutoff := time.Now().Add(-365 * 24 * time.Hour)
		cold := map[string]bool{}
		for _, e := range entries {
			if e.IsDir || e.Path == "" {
				continue
			}
			info, err := os.Stat(e.Path)
			if err != nil {
				continue
			}
			if info.ModTime().Before(cutoff) {
				cold[e.Path] = true
			}
		}
		c.Post(func() {
			a.analyze.coldPaths.Set(cold)
		})
	}()
}

// pathBreadcrumbs 将绝对路径拆分为面包屑标签与对应的完整路径切片。
func pathBreadcrumbs(p string) (labels []string, paths []string) {
	clean := filepath.Clean(p)
	if clean == "" || clean == "." {
		return nil, nil
	}
	if clean == "/" {
		return []string{"/"}, []string{"/"}
	}
	trimmed := strings.TrimPrefix(clean, "/")
	parts := strings.Split(trimmed, "/")
	labels = append(labels, "/")
	paths = append(paths, "/")
	cur := "/"
	for _, part := range parts {
		if part == "" {
			continue
		}
		cur = filepath.Join(cur, part)
		labels = append(labels, part)
		paths = append(paths, cur)
	}
	return labels, paths
}

type quickDir struct {
	Label string
	Path  string
}

func analyzeQuickDirs() []quickDir {
	var out []quickDir
	if home, err := os.UserHomeDir(); err == nil {
		out = append(out,
			quickDir{"主目录", home},
			quickDir{"下载", filepath.Join(home, "Downloads")},
			quickDir{"桌面", filepath.Join(home, "Desktop")},
			quickDir{"文稿", filepath.Join(home, "Documents")},
		)
	}
	out = append(out, quickDir{"应用程序", "/Applications"})
	return out
}

// 只读取系统挂载表快照，不访问卷内容，也不会列出 PD 卸载后遗留的空目录。
func (a *app) analyzeVolumes() []quickDir {
	if a.offline {
		return nil
	}
	mounts, _ := platform.MountedVolumes(false)
	vols := make([]quickDir, 0, len(mounts))
	for path := range mounts {
		if path != "/Volumes/Macintosh HD" {
			vols = append(vols, quickDir{filepath.Base(path), path})
		}
	}
	sort.Slice(vols, func(i, j int) bool { return vols[i].Label < vols[j].Label })
	return vols
}

// analyzePage 渲染“磁盘分析”页面。
func (a *app) analyzePage(c *ui.Context) {
	st := a.analyze
	volumes := ui.NewSignalFunc(a.analyzeVolumes(), nil)
	analyzeAccent := kit.ColBrand

	refresh := func() {
		volumes.Set(a.analyzeVolumes())
		a.ensureAnalyze(c, true)
	}
	drill := func(path string) {
		st.dir.Set(path)
		refresh()
	}
	reveal := func(path string) {
		if !a.offline {
			_ = mygo.Shell.RevealItem(path)
		}
	}
	preview := func(path string) {
		if !a.offline {
			_ = mygo.Shell.PreviewItem(path)
		}
	}
	trashItem := func(name, path string, size int64) {
		a.ask("移入废纸篓？", fmt.Sprintf("确定将 %s（%s）移入废纸篓吗？你随时可以从废纸篓中恢复。", name, mole.FormatBytes(float64(size))), func() {
			if a.offline {
				return
			}
			if err := mygo.Shell.TrashItem(path); err != nil {
				c.Toast("移入废纸篓失败：" + err.Error())
				return
			}
			c.Toast("已移入废纸篓：" + name)
			refresh()
		})
	}

	headerRight := func() {
		kit.SmallIconButton(kit.IcoFolderOpen, "选择目录").OnClick(func() {
			if a.offline {
				return
			}
			paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
				Title:     "选择要分析的目录",
				Directory: true,
			})
			if err != nil || len(paths) == 0 {
				return
			}
			drill(paths[0])
		})
		kit.IconButton(kit.IcoRefresh, func() string {
			if st.report.Get() == nil {
				return "开始分析"
			}
			return "重新分析"
		}, false).
			Disabled(st.job.Running).
			OnClick(refresh)
	}

	quickDirs := analyzeQuickDirs()

	body := func() {
		if a.mole.Path == "" {
			moleMissingCard()
			return
		}

		// 进入页面或重新分析时更新快捷目录。
		ui.Dynamic(func() {
			all := append([]quickDir(nil), quickDirs...)
			all = append(all, volumes.Get()...)
			ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(5), s.Wrap(true)).Children(func() {
				for _, qd := range all {
					qd := qd
					active := func() bool {
						rep := st.report.Get()
						if rep != nil {
							return filepath.Clean(rep.Path) == filepath.Clean(qd.Path)
						}
						cur := st.dir.Get()
						if cur == "" {
							cur = a.analyzeTarget()
						}
						return filepath.Clean(cur) == filepath.Clean(qd.Path)
					}
					ui.Row().Style(kit.ChipBtn, s.When(active, kit.ChipBtnActive)).OnClick(func() {
						if st.report.Peek() == nil && !st.job.IsRunning() {
							st.dir.Set(qd.Path)
							return
						}
						drill(qd.Path)
					}).Children(func() {
						ui.Text(qd.Label).Style(s.FontSize(12), s.TextColor(kit.ColText))
					})
				}
			})
		})

		ui.Dynamic(func() {
			rep := st.report.Get()
			if rep == nil {
				if !st.job.Running.Get() {
					ui.Column().Style(kit.GroupBox, s.Width(s.Fill), s.Padding(20, 20), s.Align(s.Center), s.Gap(8)).Children(func() {
						ui.Box().Style(s.Width(44), s.Height(44), s.Radius(13), s.Background(kit.ColSelected), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
							ui.Icon(kit.IcoDisk).Style(s.Width(23), s.Height(23), s.TextColor(analyzeAccent))
						})
						ui.Text(func() string {
							if st.job.Err.Get() != "" {
								return "分析失败"
							}
							return "分析目录磁盘占用"
						}).Style(s.FontSize(15), s.FontWeight(s.Bold), s.TextColor(kit.ColText))
						ui.Text(func() string {
							if e := st.job.Err.Get(); e != "" {
								return e
							}
							d := st.dir.Get()
							if d == "" {
								d = a.analyzeTarget()
							}
							return "目标目录：" + mole.ShortenHomePath(d) + " · 仅统计空间占用，不会修改或删除任何文件。"
						}).Style(kit.MutedTxt, s.Dynamic(func() s.Attr {
							if st.job.Err.Get() != "" {
								return s.TextColor(kit.ColBad)
							}
							return s.Attr{}
						}))
						ui.Box().Style(s.Height(4))
						kit.IconButton(kit.IcoScanSearch, "开始分析", true).OnClick(refresh)
					})
					return
				}
				kit.LoadingPanel(
					"正在分析磁盘占用",
					"正在统计目录大小与文件数量，目录较大时可能需要几十秒…",
					func() string { return st.job.Err.Get() },
					refresh,
				)
				return
			}

			// 面包屑导航
			labels, paths := pathBreadcrumbs(rep.Path)
			ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8)).Children(func() {
				ui.Icon(kit.IcoFolderOpen).Style(s.Width(14), s.Height(14), s.TextColor(kit.ColMuted))
				if len(labels) > 0 {
					ui.Breadcrumbs(labels, func(i int) {
						if i >= 0 && i < len(paths) {
							drill(paths[i])
						}
					}).Label("路径导航").Style(s.Grow(1), s.MinWidth(0))
				}
				if filepath.Clean(rep.Path) != "/" {
					kit.SmallIconButton(kit.IcoArrowL, "上一级").OnClick(func() {
						drill(filepath.Dir(rep.Path))
					})
				}
			})

			// 大数字：目录总占用
			ui.Column().Style(s.Gap(6), s.Padding(4, 0, 2, 0)).Children(func() {
				ui.Text(mole.FormatBytes(float64(rep.TotalSize))).Style(s.FontSize(34), s.FontWeight(s.Bold), s.TextColor(analyzeAccent), s.LetterSpacing(-0.8), kit.Tnum).ContentTransition(kit.NumericRoll)
				ui.Text(fmt.Sprintf("目录总占用 · %s 个文件", mole.FormatCount(rep.TotalFiles))).Style(kit.BigCaption)
				ui.Text("APFS 克隆与系统可清除空间可能导致统计与系统设置略有差异").Style(kit.SmallTxt)
			})

			if len(rep.Entries) == 0 {
				kit.EmptyState(kit.IcoFolder, "该目录为空")
				return
			}

			// 按路径复用矩形树色块，列表过滤或排序后仍能对上图中的目录。
			tmEntries := make([]kit.TreemapEntry, len(rep.Entries))
			for i, e := range rep.Entries {
				tmEntries[i] = kit.TreemapEntry{Name: e.Name, Path: e.Path, Size: e.Size, IsDir: e.IsDir}
			}
			tileColors := make(map[string]s.Color)
			ui.Box().Style(s.Width(s.Fill), s.Radius(8), s.Overflow(s.Clip)).Children(func() {
				tiles := kit.DrawInteractiveTreemap(rep.TotalSize, tmEntries, kit.TreemapCallbacks{
					FormatSize: mole.FormatBytes,
					OnDrill:    drill,
					OnReveal:   reveal,
					OnPreview:  preview,
					OnTrash: func(t kit.TreemapTile) {
						trashItem(t.Label, t.Path, t.Size)
					},
				})
				for _, tile := range tiles {
					if !tile.IsOther {
						tileColors[tile.Path] = tile.Color
					}
				}
			})

			// 条目列表：按大小降序，最多展示前 25 项，支持下钻、Finder 定位、预览、移入废纸篓
			const maxRows = 25
			shown := rep.Entries
			if len(shown) > maxRows {
				shown = shown[:maxRows]
			}
			ui.Column().Style(kit.GroupBox, s.Width(s.Fill)).Children(func() {
				for i, e := range shown {
					if i > 0 {
						ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(kit.ColLine))
					}
					e := e
					ratio := 0.0
					if rep.TotalSize > 0 {
						ratio = float64(e.Size) / float64(rep.TotalSize)
					}
					row := ui.Column().Style(s.Padding(7, 12), s.Gap(4), s.Hover(s.Background(kit.ColRowHover)), kit.TransitionColors).
						ContextMenu(func(m *ui.Menu) {
							if e.IsDir && e.Size > 0 {
								m.Item("进入目录").OnClick(func() { drill(e.Path) })
							}
							m.Item("在 Finder 中显示").OnClick(func() { reveal(e.Path) })
							if !e.IsDir {
								m.Item("快速查看").OnClick(func() { preview(e.Path) })
							}
							m.Separator()
							m.Item("移入废纸篓").Danger().OnClick(func() { trashItem(e.Name, e.Path, e.Size) })
						})
					row.Children(func() {
						ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8)).Children(func() {
							icon := kit.IcoFile
							if e.IsDir {
								icon = kit.IcoFolder
							}
							nameRow := ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.Grow(1), s.MinWidth(0))
							if e.IsDir && e.Size > 0 {
								nameRow = nameRow.Style(s.Cursor(s.CursorPointer)).OnClick(func() { drill(e.Path) })
							}
							nameRow.Children(func() {
								if color, ok := tileColors[e.Path]; ok {
									ui.Box().Style(s.Width(10), s.Height(10), s.Radius(3), s.Background(color), s.NoShrink(true))
								} else {
									ui.Box().Style(s.Width(10))
								}
								ui.Icon(icon).Style(s.Width(15), s.Height(15), s.TextColor(kit.ColMuted))
								ui.Text(e.Name).Style(kit.CatName, s.Shrink(1), s.MinWidth(0), s.SingleLine(true))
								ui.Show(func() bool {
									cold := st.coldPaths.Get()
									return cold != nil && cold[e.Path]
								}, func() {
									ui.Text("1年以上未动").Style(s.FontSize(11), s.FontWeight(s.Medium), s.TextColor(kit.ColWarn), s.SingleLine(true)).
										Tooltip("超过 1 年未修改，可优先评估是否清理")
								})
							})
							if rep.TotalSize > 0 {
								ui.Text(fmt.Sprintf("%.1f%%", ratio*100)).Style(kit.SmallTxt, kit.Tnum)
							}
							ui.Text(mole.FormatBytes(float64(e.Size))).Style(kit.CatSize, s.Width(92), s.TextAlign(s.End))
							if !e.IsDir {
								kit.CompactIconBtn(kit.IcoEye, "快速查看", func() { preview(e.Path) })
							}
							kit.CompactIconBtn(kit.IcoFolderOpen, "在 Finder 中显示", func() { reveal(e.Path) })
							kit.CompactIconBtn(kit.IcoTrash, "移入废纸篓", func() { trashItem(e.Name, e.Path, e.Size) })
							if e.IsDir && e.Size > 0 {
								ui.Icon(kit.IcoChevronR).Style(s.Width(14), s.Height(14), s.TextColor(kit.ColFaint))
							}
						})
						kit.MetricBar(ratio, analyzeAccent)
					})
				}
			})
			if len(rep.Entries) > maxRows {
				ui.Text(fmt.Sprintf("仅显示占用最大的 %d 项，共 %d 项", maxRows, len(rep.Entries))).Style(kit.SmallTxt)
			}
		})
	}

	kit.PageShell(kit.IcoDisk, "磁盘分析", "查看目录中哪些文件或文件夹占用了最多空间。", headerRight, body, nil)
}
