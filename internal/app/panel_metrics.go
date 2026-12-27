package app

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/haigeek/MyMole/internal/mole"
	"github.com/haigeek/MyMole/internal/platform"
	kit "github.com/haigeek/MyMole/internal/ui"
)

func panelMetric(icon *ui.SVG, color s.Color, title, badge, value, caption string, chart func()) {
	ui.Column().Style(panelCard, s.Grow(1), s.Basis(0), s.MinWidth(0), s.Height(110), s.Justify(s.SpaceBetween), s.Gap(2)).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(4), s.Height(17)).Children(func() {
			ui.Icon(icon).Style(s.Width(12), s.Height(12), s.TextColor(color))
			ui.Text(title).Style(panelCaption)
			ui.Spacer()
			panelBadge(badge)
		})
		num, unit, _ := strings.Cut(value, " ")
		ui.Row().Style(s.Align(s.Center), s.Gap(3)).Children(func() {
			ui.Text(num).Style(s.FontSize(20), s.FontWeight(s.Semibold), s.TextColor(kit.ColText), kit.Tnum)
			if unit != "" {
				ui.Text(unit).Style(panelCaption)
			}
		})
		chart()
		ui.Text(caption).Style(panelCaption)
	})
}

func panelTemp(v float64) string {
	if !platform.ValidTemperature(v) {
		return ""
	}
	return fmt.Sprintf("%.0f°C", v)
}

func panelLoad(v float64) string {
	if v >= 80 {
		return "高负载"
	}
	if v >= 45 {
		return "中负载"
	}
	return "低负载"
}

func panelMetrics(r *mole.StatusReport, samples []metricSample) {
	var gpu, mem, rx, tx []float64
	for _, v := range samples {
		if v.GPU >= 0 {
			gpu = append(gpu, v.GPU)
		}
		mem = append(mem, v.Mem)
		rx = append(rx, v.RX)
		tx = append(tx, v.TX)
	}
	row := func(content func()) { ui.Row().Style(s.Width(s.Fill), s.Gap(8)).Children(content) }
	row(func() {
		cpu := r.CPU
		desc := panelLoad(cpu.Usage)
		if cores := max(cpu.LogicalCPU, cpu.CoreCount, len(cpu.PerCore)); cores > 0 {
			desc += fmt.Sprintf(" · %d 核", cores)
		}
		panelMetric(kit.IcoCPU, panelGreen, "CPU", panelTemp(r.Thermal.CPUTemp), fmt.Sprintf("%.0f %%", cpu.Usage), desc, func() {
			if len(cpu.PerCore) > 0 {
				panelCores(cpu)
			} else {
				panelBar(cpu.Usage/100, panelGreen)
			}
		})
		value, caption := "—", "暂无数据"
		if len(r.GPU) > 0 {
			g := r.GPU[0]
			if g.Usage >= 0 {
				value = fmt.Sprintf("%.0f %%", g.Usage)
				caption = panelLoad(g.Usage)
			}
			if g.CoreCount > 0 {
				caption += fmt.Sprintf(" · %d 核", g.CoreCount)
			}
		}
		panelMetric(kit.IcoAppWindow, panelOrange, "GPU", panelTemp(r.Thermal.GPUTemp), value, caption, func() { panelTrend(gpu, nil, 100, panelOrange, panelOrange) })
	})
	row(func() {
		m := r.Memory
		pressure := map[string]string{"normal": "压力正常", "warning": "压力偏高", "warn": "压力偏高", "critical": "压力高"}[strings.ToLower(m.Pressure)]
		caption := "暂无数据"
		value := "—"
		if m.Total > 0 {
			caption = fmt.Sprintf("%.2f GB / %.0f GB", m.Used/(1<<30), m.Total/(1<<30))
			value = fmt.Sprintf("%.0f %%", m.UsedPercent)
		}
		panelMetric(kit.IcoMemory, panelGold, "内存", pressure, value, caption, func() { panelTrend(mem, nil, 100, panelGold, panelGold) })
		var disk mole.StatusDisk
		for _, d := range r.Disks {
			if disk.Total == 0 || d.Mount == "/" {
				disk = d
			}
			if d.Mount == "/" {
				break
			}
		}
		total, free, used := "", "—", "暂无数据"
		if disk.Total > 0 {
			total = panelSize(disk.Total)
			free = panelSize(max(0, disk.Total-disk.Used))
			used = fmt.Sprintf("已用 %s · %.0f%%", panelSize(disk.Used), disk.UsedPercent)
		}
		panelMetric(kit.IcoDisk, panelBlue, "可用空间", total, free, used, func() { panelBar(disk.UsedPercent/100, panelBlue) })
	})
	row(func() {
		var down, up float64
		for _, n := range r.Network {
			down += n.RxRate
			up += n.TxRate
		}
		iface := ""
		if list := activeNetworks(r.Network); len(list) > 0 {
			iface = list[0].Name
		}
		panelMetric(kit.IcoGlobe, panelBlue, "网络", iface, formatRate(down), "上传 "+formatRate(up), func() { panelTrend(rx, tx, 0, panelGreen, panelBlue) })
		t := r.Thermal
		current := t.CPUTemp
		badge := "CPU"
		caption := strings.TrimPrefix(r.Hardware.CPUModel, "Apple ")
		if !platform.ValidTemperature(current) && platform.ValidTemperature(t.GPUTemp) {
			current, badge = t.GPUTemp, "GPU"
		} else if platform.ValidTemperature(t.GPUTemp) {
			caption = "GPU " + panelTemp(t.GPUTemp) + " · " + caption
		}
		value := panelTemp(current)
		color, level := temperatureStyle(current)
		badge += level
		if value == "" {
			badge = ""
			value = "—"
			caption = "暂无温度数据"
			if t.SystemPower > 0 {
				caption = fmt.Sprintf("系统功耗 %.1f W", t.SystemPower)
			}
		}
		panelMetric(kit.IcoThermo, color, "温度", badge, value, caption, func() { panelBar(current/100, color) })
	})
}

func panelSize(bytes float64) string {
	if bytes >= 1<<40 {
		return fmt.Sprintf("%.1f TB", bytes/(1<<40))
	}
	if bytes >= 1<<30 {
		return fmt.Sprintf("%.0f GB", bytes/(1<<30))
	}
	return mole.FormatBytes(bytes)
}
