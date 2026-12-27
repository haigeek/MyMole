package ui

import (
	"fmt"
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SparkSlots 是趋势图横轴的固定采样槽位数。
const SparkSlots = 48

// Clamp01 将浮点数限制在 [0, 1] 区间内。
func Clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

// DrawArc 构建从 12 点钟方向顺时针的圆弧路径。
func DrawArc(p *ui.Painter, cx, cy, r, frac, width float32, color s.Color) {
	if frac <= 0 {
		return
	}
	if frac > 1 {
		frac = 1
	}
	steps := int(math.Ceil(float64(frac) * 56))
	if steps < 4 {
		steps = 4
	}
	var path ui.Path
	path.Cap(ui.RoundCap)
	start := -math.Pi / 2
	total := float64(frac) * 2 * math.Pi
	for i := 0; i <= steps; i++ {
		ang := start + total*float64(i)/float64(steps)
		sn, cs := math.Sincos(ang)
		x := cx + float32(cs)*r
		y := cy + float32(sn)*r
		if i == 0 {
			path.MoveTo(x, y)
		} else {
			path.LineTo(x, y)
		}
	}
	p.StrokePath(&path, width, color)
}

// ScanSweepRing 绘制呼应品牌磁盘扫除意象的极简脉冲扫频环。
func ScanSweepRing(size float32) ui.Element {
	stroke := size * 0.13
	if stroke < 2.2 {
		stroke = 2.2
	}
	return ui.Box().Style(s.Width(size), s.Height(size), s.NoShrink(true)).Draw(func(p *ui.Painter, r ui.Rect) {
		cx, cy := r.X+r.W/2, r.Y+r.H/2
		rad := (min(r.W, r.H) - stroke) / 2
		var track ui.Path
		track.Circle(cx, cy, rad)
		p.StrokePath(&track, stroke, ColTrack)

		t := float64(p.Now().UnixNano()) / 1e9
		angle := -math.Pi / 2
		pulse := float32(1.0)
		if !p.ReduceMotion() {
			angle = math.Mod(t*3.8, 2*math.Pi)
			pulse = 0.72 + 0.28*float32(0.5+0.5*math.Sin(t*5.2))
			p.AnimationFrame()
		}
		var arc ui.Path
		arc.Cap(ui.RoundCap)
		const steps = 32
		const sweep = 1.33 * math.Pi // ~240° 扫除圆弧
		for i := 0; i <= steps; i++ {
			a := angle + sweep*float64(i)/float64(steps)
			sn, cs := math.Sincos(a)
			x := cx + float32(cs)*rad
			y := cy + float32(sn)*rad
			if i == 0 {
				arc.MoveTo(x, y)
			} else {
				arc.LineTo(x, y)
			}
		}
		p.StrokePath(&arc, stroke, ColBrand)

		dotR := (size * 0.14) * pulse
		if dotR < 1.8 {
			dotR = 1.8
		}
		p.Fill(ui.Rect{X: cx - dotR, Y: cy - dotR, W: dotR * 2, H: dotR * 2}, ColBrand, dotR)
	})
}

// HealthRing 绘制静态健康评分圆环仪表（首次出现时弹性扫入）。
func HealthRing(score float64, size float32) ui.Element {
	if score < 0 {
		score = 0
	}
	if score > 100 {
		score = 100
	}
	stroke := size * 0.085
	if stroke < 3.5 {
		stroke = 3.5
	}
	anim := ui.NewAnimated(0, ui.Smooth)
	anim.Set(float32(score))
	return ui.Box().Style(s.Width(size), s.Height(size), s.NoShrink(true)).Draw(func(p *ui.Painter, r ui.Rect) {
		cur := float64(anim.Get())
		if cur < 0 {
			cur = 0
		}
		if cur > 100 {
			cur = 100
		}
		cx, cy := r.X+r.W/2, r.Y+r.H/2
		rad := (min(r.W, r.H) - stroke) / 2
		var track ui.Path
		track.Circle(cx, cy, rad)
		p.StrokePath(&track, stroke, ColTrack)
		DrawArc(p, cx, cy, rad, float32(cur/100.0), stroke, HealthColor(score))
	}).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			numSize := size * 0.30
			if numSize < 13 {
				numSize = 13
			}
			ui.Text(fmt.Sprintf("%.0f", score)).Style(s.FontSize(numSize), s.FontWeight(s.Bold), s.TextColor(ColText), s.LetterSpacing(-0.5), Tnum)
			if size >= 64 {
				ui.Text("健康分").Style(s.FontSize(9.5), s.TextColor(ColFaint))
			}
		})
	})
}

// HealthRingLive 绘制动态绑定的健康评分圆环仪表（弧度与数字均平滑过渡）。
func HealthRingLive(score func() float64, size float32) ui.Element {
	stroke := size * 0.095
	if stroke < 3.5 {
		stroke = 3.5
	}
	anim := ui.AnimateTo(func() float32 { return float32(score()) }, ui.Smooth)
	return ui.Box().Style(s.Width(size), s.Height(size), s.NoShrink(true)).Draw(func(p *ui.Painter, r ui.Rect) {
		sc := float64(anim.Get())
		if sc < 0 {
			sc = 0
		}
		if sc > 100 {
			sc = 100
		}
		cx, cy := r.X+r.W/2, r.Y+r.H/2
		rad := (min(r.W, r.H) - stroke) / 2
		var track ui.Path
		track.Circle(cx, cy, rad)
		p.StrokePath(&track, stroke, ColTrack)
		DrawArc(p, cx, cy, rad, float32(sc/100.0), stroke, HealthColor(sc))
	}).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			ui.Text(func() string { return fmt.Sprintf("%.0f", score()) }).
				Style(s.FontSize(size*0.31), s.FontWeight(s.Bold), s.TextColor(ColText), Tnum).
				ContentTransition(NumericRoll)
		})
	})
}

// MetricBar 绘制带语义色的 4px 细进度条。
func MetricBar(frac float64, color s.Color) ui.Element {
	return ui.Box().Style(s.Width(s.Fill), s.Height(4)).Draw(func(p *ui.Painter, r ui.Rect) {
		p.Fill(r, ColTrack, 2)
		f := Clamp01(frac)
		if f <= 0 {
			return
		}
		w := r.W * float32(f)
		if w < 3 {
			w = 3
		}
		p.Fill(ui.Rect{X: r.X, Y: r.Y, W: w, H: r.H}, color, 2)
	})
}

// MetricBarLive 绘制动态绑定的语义色 4px 细进度条（弹性伸缩）。
func MetricBarLive(frac func() float64, color func() s.Color) ui.Element {
	anim := ui.AnimateTo(func() float32 { return float32(Clamp01(frac())) }, ui.Smooth)
	return ui.Box().Style(s.Width(s.Fill), s.Height(4)).Draw(func(p *ui.Painter, r ui.Rect) {
		p.Fill(r, ColTrack, 2)
		f := Clamp01(float64(anim.Get()))
		if f <= 0 {
			return
		}
		w := r.W * float32(f)
		if w < 3 {
			w = 3
		}
		p.Fill(ui.Rect{X: r.X, Y: r.Y, W: w, H: r.H}, color(), 2)
	})
}

// AreaSparkline 绘制带水平参考线、垂直渐变填充与实时末点的精密趋势图。
func AreaSparkline(vals []float64, maxVal float64, color s.Color) ui.Element {
	return ui.Box().Style(s.Width(s.Fill), s.Height(56)).Draw(func(p *ui.Painter, r ui.Rect) {
		if maxVal <= 0 {
			maxVal = 1
		}
		// 极淡参考线（33% / 66% / 基线）
		p.Fill(ui.Rect{X: r.X, Y: r.Y + r.H*0.33, W: r.W, H: 1}, ColLine, 0)
		p.Fill(ui.Rect{X: r.X, Y: r.Y + r.H*0.66, W: r.W, H: 1}, ColLine, 0)
		p.Fill(ui.Rect{X: r.X, Y: r.Y + r.H - 1, W: r.W, H: 1}, ColTrack, 0)

		slot := r.W / float32(SparkSlots-1)
		xAt := func(i int) float32 { return r.X + float32(i)*slot }
		yAt := func(v float64) float32 {
			if v < 0 {
				v = 0
			}
			frac := v / maxVal
			if frac > 1 {
				frac = 1
			}
			return r.Y + r.H - 2 - (r.H-8)*float32(frac)
		}

		type pt struct{ x, y float32 }
		var pts []pt
		for i := 0; i < SparkSlots; i++ {
			idx := len(vals) - SparkSlots + i
			if idx < 0 {
				continue
			}
			pts = append(pts, pt{xAt(i), yAt(vals[idx])})
		}
		if len(pts) == 0 {
			return
		}
		if len(pts) == 1 {
			last := pts[0]
			p.Fill(ui.Rect{X: last.x - 5, Y: last.y - 5, W: 10, H: 10}, color.Alpha(0.18), 5)
			p.Fill(ui.Rect{X: last.x - 2.5, Y: last.y - 2.5, W: 5, H: 5}, color, 2.5)
			return
		}

		var stroke, fill ui.Path
		stroke.Cap(ui.RoundCap)
		stroke.MoveTo(pts[0].x, pts[0].y)
		fill.MoveTo(pts[0].x, r.Y+r.H-1)
		fill.LineTo(pts[0].x, pts[0].y)
		for i := 1; i < len(pts); i++ {
			stroke.LineTo(pts[i].x, pts[i].y)
			fill.LineTo(pts[i].x, pts[i].y)
		}
		last := pts[len(pts)-1]
		fill.LineTo(last.x, r.Y+r.H-1)
		fill.Close()

		p.FillPathGradient(&fill, ui.LinearGradient{
			From:  color.Alpha(0.24),
			To:    color.Alpha(0.0),
			Angle: 180,
		})
		p.StrokePath(&stroke, 1.7, color)

		// 末尾实时指示点 + 柔和光晕
		p.Fill(ui.Rect{X: last.x - 5, Y: last.y - 5, W: 10, H: 10}, color.Alpha(0.18), 5)
		p.Fill(ui.Rect{X: last.x - 2.5, Y: last.y - 2.5, W: 5, H: 5}, color, 2.5)
	})
}

// MiniBar 返回一个细小的水平进度条（用于进程 CPU 占比等）。
func MiniBar(frac float64, color s.Color, width float32) ui.Element {
	return ui.Box().Style(s.Width(width), s.Height(4)).Draw(func(p *ui.Painter, r ui.Rect) {
		p.Fill(r, ColTrack, 2)
		if frac <= 0 {
			return
		}
		if frac > 1 {
			frac = 1
		}
		w := r.W * float32(frac)
		if w < 3 {
			w = 3
		}
		p.Fill(ui.Rect{X: r.X, Y: r.Y, W: w, H: r.H}, color, 2)
	})
}
