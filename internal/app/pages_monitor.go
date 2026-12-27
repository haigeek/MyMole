package app

import (
	"fmt"
	"sort"
	"strings"
	"syscall"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/haigeek/MyMole/internal/mole"
	"github.com/haigeek/MyMole/internal/platform"
	kit "github.com/haigeek/MyMole/internal/ui"
)

// formatRate 把 MB/s 的速率格式化为易读文本。
func formatRate(mbs float64) string {
	switch {
	case mbs <= 0:
		return "0 KB/s"
	case mbs < 1:
		return fmt.Sprintf("%.0f KB/s", mbs*1024)
	default:
		return fmt.Sprintf("%.2f MB/s", mbs)
	}
}

// activeNetworks 过滤并排序活跃的网络接口（最多显示 4 个）。
func activeNetworks(list []mole.StatusNetwork) []mole.StatusNetwork {
	out := make([]mole.StatusNetwork, 0, len(list))
	for _, n := range list {
		if n.RxRate > 0 || n.TxRate > 0 || n.IP != "" {
			out = append(out, n)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		return out[i].RxRate+out[i].TxRate > out[j].RxRate+out[j].TxRate
	})
	if len(out) > 4 {
		out = out[:4]
	}
	return out
}

// scheduleStatusTick 在监控页可见时每 2 秒刷新一次状态，离开页面后自动停止。
func (a *app) scheduleStatusTick(c *ui.Context) {
	c.After(2*time.Second, func() {
		if a.page.Peek() != "status" || (a.mainWindow != nil && (!a.mainWindow.IsVisible() || a.mainWindow.IsMinimized() || mygo.App.IsHidden())) {
			a.monitorTicker = false
			return
		}
		if !a.status.job.IsRunning() {
			a.ensureStatus(c, true)
		}
		a.scheduleStatusTick(c)
	})
}

func (a *app) startMonitorTicker(c *ui.Context) {
	if !a.offline && a.mole.Path != "" && !a.monitorTicker {
		a.monitorTicker = true
		a.scheduleStatusTick(c)
	}
}

// monitorPage 渲染“系统监控”页面。
func (a *app) monitorPage(c *ui.Context) {
	a.ensureStatus(c, false)
	a.startMonitorTicker(c)
	headerRight := func() {
		ui.Text(func() string {
			rep := a.status.data.Get()
			if rep == nil {
				return ""
			}
			return "每 2 秒刷新 · 更新于 " + rep.FetchedAt.Format("15:04:05")
		}).Style(kit.SmallTxt)
		kit.IconButton(kit.IcoRefresh, "刷新", false).OnClick(func() { a.ensureStatus(c, true) })
	}

	body := func() {
		if a.mole.Path == "" {
			moleMissingCard()
			return
		}
		ui.Show(func() bool { return a.status.data.Get() != nil }, func() {
			a.monitorContent(c)
		}, func() {
			ui.Row().Style(kit.GroupBox, s.Direction(s.Horizontal), s.Width(s.Fill), s.Align(s.Stretch)).Children(func() {
				ui.Row().Style(s.Grow(1.25), s.Basis(0), s.MinWidth(200), s.Padding(14, 16), s.Gap(12), s.Align(s.Center)).Children(func() {
					kit.SkeletonRing(52)
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(6)).Children(func() {
						ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(6)).Children(func() {
							ui.Show(func() bool { return a.status.job.Err.Get() == "" }, func() {
								kit.LoadingIndicator(13)
							})
							ui.Text(func() string {
								if e := a.status.job.Err.Get(); e != "" {
									return e
								}
								return "正在读取系统状态…"
							}).Style(kit.MutedTxt, s.SingleLine(true), s.Dynamic(func() s.Attr {
								if a.status.job.Err.Get() != "" {
									return s.TextColor(kit.ColBad)
								}
								return s.Attr{}
							}))
						})
						kit.SkeletonSoft(96, 10)
					})
				})
				for _, col := range []struct {
					label string
					icon  *ui.SVG
					subW  float32
				}{
					{"CPU", kit.IcoCPU, 86},
					{"内存", kit.IcoMemory, 96},
					{"磁盘", kit.IcoDisk, 90},
				} {
					kit.VDivider()
					ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(120), s.Padding(14, 16), s.Gap(7)).Children(func() {
						ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(5)).Children(func() {
							ui.Icon(col.icon).Style(s.Width(13), s.Height(13), s.TextColor(kit.ColMuted))
							ui.Text(col.label).Style(kit.CardTtl)
						})
						kit.Skeleton(56, 22)
						kit.SkeletonSoft(0, 4)
						kit.SkeletonSoft(col.subW, 10)
					})
				}
			})
			ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Stretch), s.Gap(12), s.Wrap(true)).Children(func() {
				ui.Column().Style(kit.Card, s.Grow(1), s.Basis(300), s.MinWidth(260), s.Gap(10)).Children(func() {
					ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(6)).Children(func() {
						ui.Icon(kit.IcoMemory).Style(s.Width(14), s.Height(14), s.TextColor(kit.ColMuted))
						ui.Text("内存").Style(kit.CardTtl)
					})
					kit.Skeleton(128, 20)
					kit.SkeletonSoft(0, 56)
				})
				ui.Column().Style(kit.Card, s.Grow(1), s.Basis(300), s.MinWidth(260), s.Gap(10)).Children(func() {
					ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(6)).Children(func() {
						ui.Icon(kit.IcoDisk).Style(s.Width(14), s.Height(14), s.TextColor(kit.ColMuted))
						ui.Text("磁盘").Style(kit.CardTtl)
					})
					kit.Skeleton(96, 14)
					kit.SkeletonSoft(0, 4)
					kit.SkeletonSoft(140, 10)
					kit.SkeletonSoft(110, 18)
				})
			})
		})
	}

	kit.PageShell(kit.IcoPulse, "系统监控", "实时查看 CPU、内存、磁盘、网络与电池状态。", headerRight, body, nil)
}

// monitorContent 构建监控页的常驻结构：文字与数值使用绑定，只有列表区域会局部重建。
func (a *app) monitorContent(c *ui.Context) {
	repOf := func() *mole.StatusReport { return a.status.data.Get() }
	disks := func() []mole.StatusDisk {
		if r := repOf(); r != nil {
			return r.Disks
		}
		return nil
	}
	memRatio := func() float64 {
		if r := repOf(); r != nil {
			return r.Memory.UsedPercent / 100
		}
		return 0
	}
	diskRatio := func() float64 {
		if r := repOf(); r != nil && len(r.Disks) > 0 {
			return r.Disks[0].UsedPercent / 100
		}
		return 0
	}

	// 顶部四个关键指标（第一格带实时健康圆环，后三格带语义色细进度条）
	ui.Row().Style(kit.GroupBox, s.Direction(s.Horizontal), s.Width(s.Fill), s.Align(s.Stretch)).Children(func() {
		ui.Row().Style(s.Grow(1), s.Basis(0), s.MinWidth(150), s.Padding(12, 14), s.Gap(12), s.Align(s.Center)).Tooltip(func() string {
			r := repOf()
			factors := mole.HealthScoreFactors(r)
			if len(factors) == 0 {
				return "当前各项指标健康"
			}
			labels := make([]string, 0, len(factors))
			for _, f := range factors {
				labels = append(labels, f.Label)
			}
			return "影响因素：" + strings.Join(labels, " · ")
		}).Children(func() {
			kit.HealthRingLive(func() float64 {
				if r := repOf(); r != nil {
					return r.HealthScore
				}
				return 0
			}, 46)
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
				ui.Text("健康评分").Style(kit.CardTtl)
				ui.Text(func() string {
					if r := repOf(); r != nil {
						return mole.TranslateHealthMsg(r.HealthScoreMsg)
					}
					return "—"
				}).Style(s.FontSize(13), s.FontWeight(s.Medium), s.TextColor(kit.ColText), s.SingleLine(true))
			})
		})
		kit.VDivider()
		kit.MetricStripCellLive("CPU", kit.IcoCPU,
			func() string {
				if r := repOf(); r != nil {
					return fmt.Sprintf("%.1f%%", r.CPU.Usage)
				}
				return "—"
			},
			func() string {
				if r := repOf(); r != nil {
					return fmt.Sprintf("%d 物理核 / %d 逻辑核", r.CPU.PCoreCount+r.CPU.ECoreCount, r.CPU.LogicalCPU)
				}
				return ""
			},
			func() float64 {
				if r := repOf(); r != nil {
					return r.CPU.Usage / 100
				}
				return 0
			})
		kit.VDivider()
		kit.MetricStripCellLive("内存", kit.IcoMemory,
			func() string {
				if r := repOf(); r != nil {
					return fmt.Sprintf("%.0f%%", r.Memory.UsedPercent)
				}
				return "—"
			},
			func() string {
				if r := repOf(); r != nil {
					return mole.FormatBytes(r.Memory.Used) + " / " + mole.FormatBytes(r.Memory.Total)
				}
				return ""
			},
			memRatio)
		kit.VDivider()
		kit.MetricStripCellLive("磁盘", kit.IcoDisk,
			func() string {
				if r := repOf(); r != nil && len(r.Disks) > 0 {
					return fmt.Sprintf("%.0f%%", r.Disks[0].UsedPercent)
				}
				return "—"
			},
			func() string {
				if r := repOf(); r != nil && len(r.Disks) > 0 {
					return mole.FormatBytes(r.Disks[0].Used) + " / " + mole.FormatBytes(r.Disks[0].Total)
				}
				return ""
			},
			diskRatio)
	})

	// CPU 卡片
	ui.Column().Style(kit.Card).Children(func() {
		kit.CardTitle(kit.IcoCPU, "CPU", func() {
			kit.Pill(func() string { return fmt.Sprintf("最近 %d 次采样", len(a.status.samples.Get())) })
		})
		ui.Row().Style(s.Direction(s.Horizontal), s.Gap(28), s.Wrap(true)).Children(func() {
			kit.InfoStat("负载", func() string {
				if r := repOf(); r != nil {
					return fmt.Sprintf("%.2f / %.2f / %.2f", r.CPU.Load1, r.CPU.Load5, r.CPU.Load15)
				}
				return "—"
			})
			kit.InfoStat("型号", func() string {
				if r := repOf(); r != nil {
					return r.Hardware.CPUModel
				}
				return "—"
			})
			kit.InfoStat("核心数", func() string {
				if r := repOf(); r != nil {
					return fmt.Sprintf("%d 逻辑核", r.CPU.LogicalCPU)
				}
				return "—"
			})
		})
		ui.Dynamic(func() {
			r := repOf()
			ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center)).Children(func() {
				ui.Text("CPU 使用率").Style(kit.SmallTxt)
				ui.Spacer()
				ui.Text(func() string {
					if r != nil {
						return fmt.Sprintf("%.1f%%", r.CPU.Usage)
					}
					return "—"
				}).Style(s.FontSize(12), s.FontWeight(s.Semibold), s.TextColor(kit.AccentPresetByID(a.themeID.Get()).ChartPrimary), kit.Tnum)
			})
			vals := make([]float64, 0, kit.SparkSlots)
			for _, sp := range a.status.samples.Get() {
				vals = append(vals, sp.CPU)
			}
			kit.AreaSparkline(vals, 100, kit.AccentPresetByID(a.themeID.Get()).ChartPrimary)
		})
		ui.Dynamic(func() {
			r := repOf()
			if r == nil || len(r.CPU.PerCore) == 0 {
				return
			}
			cpuCol := kit.AccentPresetByID(a.themeID.Get()).ChartPrimary
			// 按核心总数均分每一行，避免最后一个核心独占一整行。
			cores := r.CPU.PerCore
			rows := (len(cores) + 7) / 8
			for row := 0; row < rows; row++ {
				start, end := row*len(cores)/rows, (row+1)*len(cores)/rows
				ui.Row().Style(s.Direction(s.Horizontal), s.Gap(8), s.Width(s.Fill)).Children(func() {
					for i := start; i < end; i++ {
						v := cores[i]
						ui.Column().Style(s.Gap(4), s.Basis(0), s.Grow(1), s.MinWidth(0)).Children(func() {
							ui.Text(fmt.Sprintf("核心 %d", i)).Style(kit.SmallTxt)
							kit.MetricBar(v/100, cpuCol)
							ui.Text(fmt.Sprintf("%.0f%%", v)).Style(kit.SmallTxt, kit.Tnum)
						})
					}
				})
			}
		})
	})

	// CPU 与 GPU 温度趋势（独立于电池卡片）。
	ui.Dynamic(func() {
		r := repOf()
		samples := a.status.samples.Get()
		cpuHasData := r != nil && platform.ValidTemperature(r.Thermal.CPUTemp)
		gpuHasData := r != nil && platform.ValidTemperature(r.Thermal.GPUTemp)
		for _, sp := range samples {
			cpuHasData = cpuHasData || platform.ValidTemperature(sp.CPUTemp)
			gpuHasData = gpuHasData || platform.ValidTemperature(sp.GPUTemp)
		}
		if !cpuHasData && !gpuHasData {
			return
		}
		ui.Column().Style(kit.Card).Children(func() {
			kit.CardTitle(kit.IcoThermo, "温度", nil)
			ui.Row().Style(s.Direction(s.Horizontal), s.Gap(20), s.Wrap(true)).Children(func() {
				if cpuHasData {
					temperatureTrend("CPU 温度", func(sp metricSample) float64 { return sp.CPUTemp }, func(r *mole.StatusReport) float64 { return r.Thermal.CPUTemp }, samples, repOf)
				}
				if gpuHasData {
					temperatureTrend("GPU 温度", func(sp metricSample) float64 { return sp.GPUTemp }, func(r *mole.StatusReport) float64 { return r.Thermal.GPUTemp }, samples, repOf)
				}
			})
		})
	})

	// 内存与磁盘
	ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Stretch), s.Gap(12), s.Wrap(true)).Children(func() {
		ui.Column().Style(kit.Card, s.Grow(1), s.Basis(300), s.MinWidth(260)).Children(func() {
			kit.CardTitle(kit.IcoMemory, "内存", func() {
				kit.Pill(func() string { return fmt.Sprintf("最近 %d 次采样", len(a.status.samples.Get())) })
			})
			ui.Text(func() string {
				if r := repOf(); r != nil {
					return mole.FormatBytes(r.Memory.Used) + " / " + mole.FormatBytes(r.Memory.Total)
				}
				return "—"
			}).Style(kit.CardVal).ContentTransition(kit.NumericRoll)
			ui.Dynamic(func() {
				r := repOf()
				ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center)).Children(func() {
					ui.Text("内存使用率").Style(kit.SmallTxt)
					ui.Spacer()
					ui.Text(func() string {
						if r != nil {
							return fmt.Sprintf("%.0f%% 已用", r.Memory.UsedPercent)
						}
						return "—"
					}).Style(s.FontSize(12), s.FontWeight(s.Semibold), s.TextColor(kit.AccentPresetByID(a.themeID.Get()).ChartSecondary), kit.Tnum)
				})
				vals := make([]float64, 0, kit.SparkSlots)
				for _, sp := range a.status.samples.Get() {
					vals = append(vals, sp.Mem)
				}
				kit.AreaSparkline(vals, 100, kit.AccentPresetByID(a.themeID.Get()).ChartSecondary)
			})
			ui.Row().Style(s.Direction(s.Horizontal), s.Gap(20), s.Wrap(true)).Children(func() {
				kit.InfoStat("已缓存", func() string {
					if r := repOf(); r != nil {
						return mole.FormatBytes(r.Memory.Cached)
					}
					return "—"
				})
				kit.InfoStat("交换分区", func() string {
					if r := repOf(); r != nil {
						return mole.FormatBytes(r.Memory.SwapUsed) + " / " + mole.FormatBytes(r.Memory.SwapTotal)
					}
					return "—"
				})
			})
		})
		ui.Column().Style(kit.Card, s.Grow(1), s.Basis(300), s.MinWidth(260)).Children(func() {
			kit.CardTitle(kit.IcoDisk, "磁盘", func() {
				kit.Pill(func() string {
					if r := repOf(); r != nil && len(r.Disks) > 0 {
						return fmt.Sprintf("%.0f%% 已用", r.Disks[0].UsedPercent)
					}
					return ""
				})
			})
			ui.Dynamic(func() {
				for _, d := range disks() {
					d := d
					ui.Column().Style(s.Gap(4), s.Padding(0, 0, 4, 0)).Children(func() {
						ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8)).Children(func() {
							ui.Text(d.Mount).Style(s.FontSize(13.5), s.FontWeight(s.Medium), s.TextColor(kit.ColText))
							ui.Spacer()
							ui.Text(mole.FormatBytes(d.Used) + " / " + mole.FormatBytes(d.Total)).Style(kit.MutedTxt)
						})
						kit.MetricBar(d.UsedPercent/100, kit.UsageColor(d.UsedPercent))
						ui.Text(fmt.Sprintf("已用 %.0f%% · %s · %s", d.UsedPercent, d.Fstype, d.Device)).Style(kit.SmallTxt)
					})
				}
			})
			ui.Row().Style(s.Direction(s.Horizontal), s.Gap(20), s.Wrap(true)).Children(func() {
				kit.InfoStat("读取", func() string {
					if r := repOf(); r != nil {
						return formatRate(r.DiskIO.ReadRate)
					}
					return "—"
				})
				kit.InfoStat("写入", func() string {
					if r := repOf(); r != nil {
						return formatRate(r.DiskIO.WriteRate)
					}
					return "—"
				})
			})
		})
	})

	// 网络、电池与功耗
	ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Stretch), s.Gap(12), s.Wrap(true)).Children(func() {
		ui.Column().Style(kit.Card, s.Grow(1), s.Basis(300), s.MinWidth(260)).Children(func() {
			kit.CardTitle(kit.IcoNetwork, "网络", func() {
				kit.Pill(func() string {
					if r := repOf(); r != nil && r.Proxy.Enabled {
						return "代理 " + r.Proxy.Type
					}
					return "直连"
				})
			})
			ui.Dynamic(func() {
				r := repOf()
				rx, tx := 0.0, 0.0
				if r != nil {
					for _, n := range r.Network {
						rx += n.RxRate
						tx += n.TxRate
					}
				}
				ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center)).Children(func() {
					ui.Text("收发总速率").Style(kit.SmallTxt)
					ui.Spacer()
					if r != nil {
						ui.Text(formatRate(rx+tx)).Style(s.FontSize(12), s.FontWeight(s.Semibold), s.TextColor(kit.AccentPresetByID(a.themeID.Get()).ChartTertiary), kit.Tnum)
					}
				})
				vals := make([]float64, 0, kit.SparkSlots)
				maxV := 0.0001
				for _, sp := range a.status.samples.Get() {
					v := sp.RX + sp.TX
					vals = append(vals, v)
					if v > maxV {
						maxV = v
					}
				}
				kit.AreaSparkline(vals, maxV*1.2, kit.AccentPresetByID(a.themeID.Get()).ChartTertiary)
			})
			ui.Dynamic(func() {
				r := repOf()
				if r == nil {
					return
				}
				for _, n := range activeNetworks(r.Network) {
					n := n
					ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8)).Children(func() {
						ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(1)).Children(func() {
							ui.Text(n.Name).Style(s.FontSize(13.5), s.FontWeight(s.Medium), s.TextColor(kit.ColText))
							if n.IP != "" {
								ui.Text(n.IP).Style(kit.SmallTxt)
							}
						})
						ui.Text("↓ " + formatRate(n.RxRate)).Style(kit.MutedTxt)
						ui.Text("↑ " + formatRate(n.TxRate)).Style(kit.MutedTxt)
					})
				}
				if r.Proxy.Enabled {
					ui.Text(fmt.Sprintf("代理：%s · %s", r.Proxy.Type, r.Proxy.Host)).Style(kit.MutedTxt)
				}
			})
		})

		ui.Column().Style(kit.Card, s.Grow(1), s.Basis(300), s.MinWidth(260)).Children(func() {
			kit.CardTitle(kit.IcoBatteryChg, "电池与功耗", func() {
				kit.Pill(func() string {
					if r := repOf(); r != nil && len(r.Batteries) > 0 {
						return mole.TranslateBatteryStatus(r.Batteries[0].Status)
					}
					return "无电池"
				})
			})
			ui.Dynamic(func() {
				r := repOf()
				if r == nil {
					return
				}
				if len(r.Batteries) > 0 {
					b := r.Batteries[0]
					ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(10)).Children(func() {
						ui.Text(fmt.Sprintf("%.0f%%", b.Percent)).Style(kit.CardVal)
						ui.Column().Style(s.Gap(1)).Children(func() {
							ui.Text(mole.TranslateBatteryStatus(b.Status)).Style(s.FontSize(13), s.TextColor(kit.ColText))
							ui.Text(fmt.Sprintf("健康度 %s · 循环 %d 次", mole.TranslateBatteryHealth(b.Health), b.CycleCount)).Style(kit.SmallTxt)
						})
					})
					batCol := kit.ColBrand
					if b.Percent <= 15 {
						batCol = kit.ColBad
					}
					kit.MetricBar(b.Percent/100, batCol)
				} else {
					ui.Text("未检测到电池").Style(kit.MutedTxt)
				}
				ui.Row().Style(s.Direction(s.Horizontal), s.Gap(20), s.Wrap(true)).Children(func() {
					if r.Thermal.SystemPower > 0 {
						kit.InfoStat("系统功耗", fmt.Sprintf("%.1f W", r.Thermal.SystemPower))
					}
					if r.Thermal.AdapterPower > 0 {
						kit.InfoStat("电源适配器", fmt.Sprintf("%.0f W", r.Thermal.AdapterPower))
					}
					if r.Thermal.FanSpeed > 0 {
						kit.InfoStat("风扇转速", fmt.Sprintf("%.0f RPM", r.Thermal.FanSpeed))
					}
				})
			})
		})
	})

	// 高占用进程（支持搜索过滤与终止进程）
	killProc := func(p mole.StatusProcess, sig syscall.Signal, label string) {
		if p.PID <= 0 {
			return
		}
		a.ask(label+"进程？",
			fmt.Sprintf("确定向进程 %s (PID %d) 发送 %s 信号吗？未保存的数据可能会丢失。", p.Name, p.PID, label),
			func() {
				if a.offline {
					return
				}
				if err := syscall.Kill(p.PID, sig); err != nil {
					c.Toast(fmt.Sprintf("结束进程失败：%v", err))
					return
				}
				c.Toast(fmt.Sprintf("已发送终止信号：%s (PID %d)", p.Name, p.PID))
				a.ensureStatus(c, true)
			})
	}

	ui.Column().Style(kit.Card).Children(func() {
		kit.CardTitle(kit.IcoList, "高占用进程", func() {
			kit.Pill(func() string {
				if r := repOf(); r != nil {
					return fmt.Sprintf("Top %d", len(r.TopProcesses))
				}
				return ""
			})
		})
		ui.TextInput(a.status.procQuery).Placeholder("搜索进程名或命令").Label("搜索进程").Style(s.Width(280), s.Radius(6))
		ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(10), s.Padding(0, 6, 2, 6)).Children(func() {
			ui.Text("进程").Style(kit.SmallTxt, s.Grow(1))
			ui.Text("PID").Style(kit.SmallTxt, s.Width(58), s.TextAlign(s.End))
			ui.Text("CPU").Style(kit.SmallTxt, s.Width(104), s.TextAlign(s.End))
			ui.Text("内存").Style(kit.SmallTxt, s.Width(56), s.TextAlign(s.End))
			ui.Box().Style(s.Width(48))
		})
		ui.Dynamic(func() {
			r := repOf()
			if r == nil {
				return
			}
			q := strings.ToLower(strings.TrimSpace(a.status.procQuery.Get()))
			var list []mole.StatusProcess
			for _, p := range r.TopProcesses {
				if q == "" || strings.Contains(strings.ToLower(p.Name), q) || strings.Contains(strings.ToLower(p.Command), q) {
					list = append(list, p)
				}
			}
			if len(list) == 0 {
				if q != "" {
					ui.Text("没有匹配的进程").Style(kit.MutedTxt)
				} else {
					ui.Text("暂无进程数据").Style(kit.MutedTxt)
				}
				return
			}
			for _, p := range list {
				p := p
				row := ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(10), s.Padding(5, 6), s.Radius(5), s.Hover(s.Background(kit.ColRowHover))).
					ContextMenu(func(m *ui.Menu) {
						m.Item("正常终止 (SIGTERM)").OnClick(func() { killProc(p, syscall.SIGTERM, "终止") })
						m.Item("强制结束 (SIGKILL)").Danger().OnClick(func() { killProc(p, syscall.SIGKILL, "强制结束") })
					})
				row.Children(func() {
					processIcon(p)
					ui.Text(p.Name).Style(s.FontSize(13), s.TextColor(kit.ColText), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
					ui.Text(fmt.Sprintf("%d", p.PID)).Style(kit.SmallTxt, s.Width(58), s.TextAlign(s.End), kit.Tnum)
					kit.MiniBar(kit.Clamp01(p.CPU/100), kit.ColBrand, 44)
					ui.Text(fmt.Sprintf("%.1f%%", p.CPU)).Style(s.FontSize(13), s.TextColor(kit.ColText), s.Width(50), s.TextAlign(s.End), kit.Tnum)
					ui.Text(fmt.Sprintf("%.1f%%", p.Memory)).Style(s.FontSize(13), s.TextColor(kit.ColText), s.Width(56), s.TextAlign(s.End), kit.Tnum)
					ui.Button("结束").Style(
						s.Width(48), s.Radius(5), s.Padding(3, 8), s.FontSize(11.5), s.FontWeight(s.Medium),
						s.TextColor(kit.ColMuted), s.Background(s.Transparent), s.BorderWidth(0),
						s.Hover(s.Background(kit.ColRowHover), s.TextColor(kit.ColBad)),
						kit.PressFeedback,
					).
						Disabled(p.PID <= 0).
						OnClick(func() { killProc(p, syscall.SIGTERM, "终止") })
				})
			}
		})
	})
}

func temperatureTrend(label string, sampleValue func(metricSample) float64, latestValue func(*mole.StatusReport) float64, samples []metricSample, repOf func() *mole.StatusReport) {
	ui.Column().Style(s.Grow(1), s.Basis(220), s.MinWidth(180), s.Gap(8)).Children(func() {
		ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center)).Children(func() {
			ui.Text(label).Style(kit.SmallTxt)
			ui.Spacer()
			ui.Text(func() string {
				if r := repOf(); r != nil && platform.ValidTemperature(latestValue(r)) {
					return fmt.Sprintf("%.0f°C", latestValue(r))
				}
				return "—"
			}).Style(s.FontSize(13), s.FontWeight(s.Semibold), s.Dynamic(func() s.Attr {
				r := repOf()
				if r == nil || !platform.ValidTemperature(latestValue(r)) {
					return s.TextColor(kit.ColMuted)
				}
				return s.TextColor(temperatureColor(latestValue(r)))
			}), kit.Tnum)
		})

		// 从末尾向前收集连续有效采样，遇到缺失值即停止，避免跨缺口连线。
		vals := make([]float64, 0, len(samples))
		for i := len(samples) - 1; i >= 0; i-- {
			v := sampleValue(samples[i])
			if !platform.ValidTemperature(v) {
				break
			}
			vals = append(vals, v)
		}
		for i, j := 0, len(vals)-1; i < j; i, j = i+1, j-1 {
			vals[i], vals[j] = vals[j], vals[i]
		}
		colorValue := 0.0
		if r := repOf(); r != nil && platform.ValidTemperature(latestValue(r)) {
			colorValue = latestValue(r)
		} else if len(vals) > 0 {
			colorValue = vals[len(vals)-1]
		}
		kit.AreaSparkline(vals, 110, temperatureColor(colorValue))
	})
}
