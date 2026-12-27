package app

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/haigeek/MyMole/internal/mole"
	kit "github.com/haigeek/MyMole/internal/ui"
)

// panelCores 绘制性能核与能效核的紧凑利用率柱图。
func panelCores(cpu mole.StatusCPU) ui.Element {
	return ui.Box().Style(s.Width(s.Fill), s.Height(22)).Draw(func(p *ui.Painter, r ui.Rect) {
		count := len(cpu.PerCore)
		if count == 0 || r.W <= 0 {
			return
		}
		gap := float32(2)
		barW := (r.W - gap*float32(count-1)) / float32(count)
		if barW <= 0 {
			return
		}
		for i, usage := range cpu.PerCore {
			frac := float32(kit.Clamp01(usage / 100))
			if frac <= 0 {
				continue
			}
			color := s.LightDark(s.Hex("#3678C8"), s.Hex("#70A8F0"))
			if i >= cpu.PCoreCount && i < cpu.PCoreCount+cpu.ECoreCount {
				color = s.LightDark(s.Hex("#2F8A68"), s.Hex("#67C69A"))
			}
			x := r.X + float32(i)*(barW+gap)
			h := r.H * frac
			p.Fill(ui.Rect{X: x, Y: r.Y + r.H - h, W: barW, H: h}, color, min(float32(3), barW/2, h/2))
		}
	})
}

// panelTrend 绘制主趋势及可选的次趋势折线和渐变面积。
func panelTrend(values, secondary []float64, ceiling float64, primary, secondaryColor s.Color) ui.Element {
	return ui.Box().Style(s.Width(s.Fill), s.Height(22)).Draw(func(p *ui.Painter, r ui.Rect) {
		if r.W <= 0 || r.H <= 0 || len(values) == 0 && len(secondary) == 0 {
			return
		}
		if ceiling <= 0 {
			for _, series := range [][]float64{values, secondary} {
				for _, value := range series {
					if value > ceiling {
						ceiling = value
					}
				}
			}
			if ceiling <= 0 {
				ceiling = 1
			}
		}
		draw := func(series []float64, color s.Color) {
			if len(series) == 0 {
				return
			}
			top := r.Y + 1
			bottom := r.Y + r.H - 1
			point := func(i int, value float64) (float32, float32) {
				frac := value / ceiling
				if frac < 0 {
					frac = 0
				}
				if frac > 1 {
					frac = 1
				}
				x := r.X
				if len(series) > 1 {
					x += r.W * float32(i) / float32(len(series)-1)
				}
				return x, bottom - (bottom-top)*float32(frac)
			}
			if len(series) == 1 {
				x, y := point(0, series[0])
				p.Fill(ui.Rect{X: x - 2, Y: y - 2, W: 4, H: 4}, color.Alpha(0.22), 2)
				p.Fill(ui.Rect{X: x - 1, Y: y - 1, W: 2, H: 2}, color, 1)
				return
			}
			var line, area ui.Path
			yBase := bottom
			x0, y0 := point(0, series[0])
			line.Cap(ui.RoundCap)
			line.MoveTo(x0, y0)
			area.MoveTo(x0, yBase)
			area.LineTo(x0, y0)
			for i := 1; i < len(series); i++ {
				x, y := point(i, series[i])
				line.LineTo(x, y)
				area.LineTo(x, y)
			}
			xLast, _ := point(len(series)-1, series[len(series)-1])
			area.LineTo(xLast, yBase)
			area.Close()
			p.FillPathGradient(&area, ui.LinearGradient{From: color.Alpha(0.2), To: color.Alpha(0), Angle: 180})
			p.StrokePath(&line, 1.35, color)
		}
		draw(values, primary)
		draw(secondary, secondaryColor)
	})
}

// panelBar 绘制 8px 高的圆角水平占用条。
func panelBar(fraction float64, color s.Color) ui.Element {
	return ui.Box().Style(s.Width(s.Fill), s.Height(22)).Draw(func(p *ui.Painter, r ui.Rect) {
		h := float32(8)
		y := r.Y + (r.H-h)/2
		track := ui.Rect{X: r.X, Y: y, W: r.W, H: h}
		p.Fill(track, kit.ColTrack, h/2)
		frac := float32(kit.Clamp01(fraction))
		if frac <= 0 {
			return
		}
		w := r.W * frac
		p.Fill(ui.Rect{X: r.X, Y: y, W: w, H: h}, color, h/2)
	})
}
