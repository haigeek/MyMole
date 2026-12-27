package app

import (
	"context"
	"fmt"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/haigeek/MyMole/internal/mole"
	"github.com/haigeek/MyMole/internal/platform"
	kit "github.com/haigeek/MyMole/internal/ui"
)

// ensureStatus 在需要时异步获取系统状态（mole status --json）。
func (a *app) ensureStatus(c *ui.Context, force bool) {
	if a.offline || a.mole.Path == "" {
		return
	}
	if a.status.job.IsRunning() {
		return
	}
	if !force {
		rep := a.status.data.Peek()
		if rep != nil && !rep.FetchedAt.IsZero() && time.Since(rep.FetchedAt) < 30*time.Second {
			return
		}
	}
	panelOpen := a.panel != nil
	kit.StartJob(c, a.status.job,
		func(ctx context.Context, log func(string)) (*mole.StatusReport, error) {
			rep, err := a.mole.Status(ctx, nil)
			if err == nil && rep != nil {
				mole.SupplementTemperature(rep, platform.ReadTemperatures)
				if panelOpen {
					mole.SupplementPanelGPU(ctx, rep)
				}
				a.status.icons.load(ctx, rep.TopProcesses)
			}
			return rep, err
		},
		func(rep *mole.StatusReport, err error) {
			if err != nil {
				a.status.job.Err.Set(err.Error())
				return
			}
			if rep != nil {
				a.applyStatus(rep)
			}
		},
	)
}

// applyStatus 接收状态快照并追加一条趋势采样。
func (a *app) applyStatus(rep *mole.StatusReport) {
	samples := append([]metricSample(nil), a.status.samples.Peek()...)
	var rx, tx float64
	for _, n := range rep.Network {
		rx += n.RxRate
		tx += n.TxRate
	}
	gpu := -1.0
	if len(rep.GPU) > 0 {
		gpu = rep.GPU[0].Usage
	}
	samples = append(samples, metricSample{CPUTemp: rep.Thermal.CPUTemp, GPUTemp: rep.Thermal.GPUTemp, GPU: gpu, CPU: rep.CPU.Usage, Mem: rep.Memory.UsedPercent, RX: rx, TX: tx})
	if len(samples) > kit.SparkSlots {
		samples = samples[len(samples)-kit.SparkSlots:]
	}
	a.status.samples.Set(samples)
	a.status.data.Set(rep)
}

// heroMetricCol 渲染概览页下方的轻量指标。
func heroMetricCol(label string, icon *ui.SVG, value, sub string, ratio float64) {
	ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(100), s.Padding(12, 14), s.Gap(5), s.Justify(s.Center)).Children(func() {
		ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(5)).Children(func() {
			ui.Icon(icon).Style(s.Width(13), s.Height(13), s.TextColor(kit.ColMuted))
			ui.Text(label).Style(kit.CardTtl)
		})
		ui.Text(value).Style(s.FontSize(20), s.FontWeight(s.Bold), s.TextColor(kit.ColText), s.LetterSpacing(-0.5), kit.Tnum)
		kit.MetricBar(ratio, kit.UsageColor(ratio*100))
		ui.Text(sub).Style(kit.SmallTxt, s.SingleLine(true), kit.Tnum)
	})
}

func moleMissingCard() {
	ui.Row().Style(kit.WarnBannerCard).Children(func() {
		ui.Icon(kit.IcoAlert).Style(s.Width(16), s.Height(16), s.TextColor(kit.ColWarn))
		ui.Text("内置 Mole 不可用，请重新安装 MyMole。").Style(kit.MutedTxt)
	})
}

// overviewPage 渲染沉浸式系统概览与可折叠的本机详情。
func (a *app) overviewPage(c *ui.Context) {
	a.ensureStatus(c, false)
	detailsOpen := ui.NewSignal(true)
	kit.PageShell(kit.IcoGrid, "概览", "系统健康状态", nil, func() {
		ui.Show(func() bool { return !a.fdaOK.Get() }, func() {
			kit.FDABanner(a.fdaDismissed, func() { a.openFDASettings(c) })
		})
		if a.mole.Path == "" {
			moleMissingCard()
			return
		}

		ui.Dynamic(func() {
			rep := a.status.data.Get()
			running, statusErr := a.status.job.Running.Get(), a.status.job.Err.Get()
			ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Justify(s.Center), s.Padding(12, 16), s.Gap(9)).Children(func() {
				if rep == nil {
					mode := kit.RadarIdle
					if running {
						mode = kit.RadarScanning
					}
					kit.RadarGauge(mode, 206, 0)
					if err := statusErr; err != "" {
						ui.Text(err).Style(kit.MutedTxt, s.TextAlign(s.Center), s.TextColor(kit.ColBad))
						kit.IconButton(kit.IcoRefresh, "重试", false).OnClick(func() { a.ensureStatus(c, true) })
					} else {
						ui.Text("正在读取系统状态…").Style(kit.MutedTxt, s.TextAlign(s.Center))
					}
				} else {
					kit.RadarGauge(kit.RadarHealth, 206, rep.HealthScore)
					if err := statusErr; err != "" {
						ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
							ui.Text("更新失败："+err).Style(kit.SmallTxt, s.TextColor(kit.ColBad))
							kit.IconButton(kit.IcoRefresh, "重试", false).OnClick(func() { a.ensureStatus(c, true) })
						})
					}
					msg := mole.TranslateHealthMsg(rep.HealthScoreMsg)
					if msg == "" {
						msg = "状态良好"
					}
					ui.Text(msg).Style(s.FontSize(18), s.FontWeight(s.Bold), s.TextColor(kit.ColText), s.TextAlign(s.Center))
					if device := strings.Trim(strings.Join([]string{rep.Hardware.Model, rep.Hardware.CPUModel}, " · "), " ·"); device != "" {
						ui.Text(device).Style(kit.SmallTxt, s.TextAlign(s.Center), s.SingleLine(true))
					}
					if factors := mole.HealthScoreFactors(rep); len(factors) > 0 {
						labels := make([]string, 0, len(factors))
						hasSevere := false
						for _, f := range factors {
							labels = append(labels, f.Label)
							hasSevere = hasSevere || f.Severe
						}
						fc := kit.ColMuted
						if hasSevere {
							fc = kit.ColWarn
						}
						ui.Text("影响因素："+strings.Join(labels, " · ")).Style(s.FontSize(11.5), s.TextColor(fc), s.TextAlign(s.Center))
					}
				}
				kit.IconButton(kit.IcoBroom, "快速扫描垃圾", true).Style(kit.HeroButtonStyle).Disabled(func() bool { return a.clean.runJob.Running.Get() || a.mole.Libexec == "" }).OnClick(func() {
					a.clean.tab.Set("junk")
					a.goPage("clean")
					a.ensureCleanScan(c, true)
				})
			})

			if rep != nil {
				ui.Row().Style(kit.GroupBox, s.Direction(s.Horizontal), s.Width(s.Fill), s.MinWidth(0), s.Wrap(true), s.Align(s.Stretch)).Children(func() {
					if len(rep.Disks) > 0 {
						d := rep.Disks[0]
						heroMetricCol("磁盘", kit.IcoDisk, fmt.Sprintf("%.0f%%", d.UsedPercent), mole.FormatBytes(d.Used)+" / "+mole.FormatBytes(d.Total), d.UsedPercent/100)
					}
					heroMetricCol("内存", kit.IcoMemory, fmt.Sprintf("%.0f%%", rep.Memory.UsedPercent), mole.FormatBytes(rep.Memory.Used)+" / "+mole.FormatBytes(rep.Memory.Total), rep.Memory.UsedPercent/100)
					heroMetricCol("CPU", kit.IcoCPU, fmt.Sprintf("%.1f%%", rep.CPU.Usage), fmt.Sprintf("%d 逻辑核", rep.CPU.LogicalCPU), rep.CPU.Usage/100)
				})
			}
		})

		ui.Column().Style(s.Width(s.Fill), s.Gap(8), s.Padding(8, 0, 0, 0)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Cursor(s.CursorPointer), s.Padding(8, 0)).OnClick(func() { detailsOpen.Set(!detailsOpen.Get()) }).Children(func() {
				ui.Text("本机详细信息").Style(kit.MutedTxt)
				ui.Spacer()
				ui.Text(func() string {
					if r := a.status.data.Get(); r != nil {
						return r.Hardware.OSVersion
					}
					return ""
				}).Style(kit.SmallTxt, s.Padding(0, 8, 0, 0))
				ui.Icon(kit.IcoChevronR).Style(s.Width(14), s.Height(14), s.TextColor(kit.ColMuted), s.When(detailsOpen.Get, s.Rotate(90)), kit.TransitionRotate)
			})
			ui.Show(detailsOpen, func() {
				ui.Dynamic(func() {
					rep := a.status.data.Get()
					ui.Column().Style(s.Width(s.Fill), s.Gap(12), s.Padding(12, 0, 0, 0), s.BorderWidth(1, 0, 0, 0), s.BorderColor(kit.ColLine)).Children(func() {
						if rep == nil {
							ui.Text(func() string {
								if err := a.status.job.Err.Get(); err != "" {
									return err
								}
								return "正在读取本机信息…"
							}).Style(kit.MutedTxt)
							return
						}
						ui.Row().Style(s.Direction(s.Horizontal), s.Gap(30), s.Wrap(true)).Children(func() {
							kit.InfoStat("设备", rep.Hardware.Model)
							kit.InfoStat("处理器", rep.Hardware.CPUModel)
							kit.InfoStat("内存", rep.Hardware.TotalRAM)
							kit.InfoStat("运行时间", rep.Uptime)
							kit.InfoStat("进程数", mole.FormatCount(int64(rep.Procs)))
							if len(rep.Batteries) > 0 {
								b := rep.Batteries[0]
								kit.InfoStat("电池", fmt.Sprintf("%.0f%% · %s", b.Percent, mole.TranslateBatteryStatus(b.Status)))
							}
						})
						ui.Text(func() string {
							if r := a.clean.report.Get(); r != nil {
								return fmt.Sprintf("上次清理扫描：预计可释放 %s", mole.FormatKB(r.TotalKB))
							}
							return "尚未扫描系统垃圾"
						}).Style(kit.SmallTxt, kit.Tnum)
					})
				})
			})
		})
	}, nil)
}
