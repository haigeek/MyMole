package ui

import (
	"fmt"
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RadarMode 控制雷达仪表的显示状态。
type RadarMode int

const (
	RadarIdle RadarMode = iota
	RadarScanning
	RadarComplete
	RadarHealth
)

const (
	// 雷达扫描动画周期。
	radarPeriod = 2400 * time.Millisecond
	// 扫描扇面张角（度）。
	radarSweepDeg = 95.0
	// 彗星尾环张角（度）。
	radarCometDeg = 290.0
	// 静态默认相位（约 48.6°，与品牌图标右上 45° 指针呼应）。
	radarIdlePhase = 0.135
)

// RadarGauge 绘制磁光罗盘（Orbital Lens）风格仪表盘：悬浮柔光圆盘 + 无缝彗星尾环 + 扫描余辉 + 目标点 + 指针。
// 概览与清理共用；只有扫描中持续重绘，静态评分只做一次入场动画。
func RadarGauge(mode RadarMode, size float32, score float64) ui.Element {
	value := min(100.0, max(0.0, score))
	var entered time.Time
	return ui.Box().Style(s.Width(size), s.Height(size), s.NoShrink(true)).Draw(func(p *ui.Painter, r ui.Rect) {
		cx, cy := r.X+r.W/2, r.Y+r.H/2
		unit := min(r.W, r.H)
		radius, stroke := unit*0.40, unit*0.028
		th := p.Theme()
		isDark := th.Dark
		brand := th.Resolve(ColBrand)
		cardBg := th.Resolve(ColCardBg)
		track := th.Resolve(ColTrack)
		faint := th.Resolve(ColFaint)
		reduced := p.ReduceMotion()
		now := p.Now()

		// 指针默认停在 48.6°（右上），扫描时匀速顺时针旋转。
		phase, pulse := radarIdlePhase, float32(0)
		if mode == RadarScanning && !reduced {
			t := float64(now.UnixNano()) / float64(time.Second)
			phase = math.Mod(t/radarPeriod.Seconds(), 1)
			pulse = float32(0.5 + 0.5*math.Sin(phase*2*math.Pi*2))
			p.AnimationFrameRate(30)
			p.AnimationFrame()
		}
		sw := phase * 2 * math.Pi
		swDeg := math.Mod(sw*180/math.Pi, 360)

		// 共享的悬浮光学圆盘底座。
		radarDialPlate(p, cx, cy, radius, unit, mode, isDark, brand, cardBg, track, faint, pulse)

		switch mode {
		case RadarHealth:
			color := HealthColor(value)
			if value >= 40 && value < 75 {
				color = ColWarn
			}
			fraction := float32(value / 100)
			if !reduced {
				if entered.IsZero() {
					entered = now
				}
				t := min(1.0, max(0.0, now.Sub(entered).Seconds()/0.6))
				fraction *= float32(1 - math.Pow(1-t, 3))
				if t < 1 {
					p.AnimationFrame()
				}
			}
			DrawArc(p, cx, cy, radius, fraction, stroke*2.4, color.Alpha(0.16))
			DrawArc(p, cx, cy, radius, fraction, stroke, color)
			if fraction > 0.005 {
				ang := float64(fraction) * 2 * math.Pi
				ex := cx + float32(math.Sin(ang))*radius
				ey := cy - float32(math.Cos(ang))*radius
				dot := stroke * 0.82
				p.Fill(ui.Rect{X: ex - dot, Y: ey - dot, W: dot * 2, H: dot * 2}, color, dot)
			}
		case RadarComplete:
			disc := radius * 0.86
			p.Fill(ui.Rect{X: cx - disc, Y: cy - disc, W: disc * 2, H: disc * 2}, ColGood.Alpha(0.08), disc)
			DrawArc(p, cx, cy, radius, 1, stroke*2.4, ColGood.Alpha(0.16))
			DrawArc(p, cx, cy, radius, 1, stroke, ColGood)
			var check ui.Path
			check.Cap(ui.RoundCap)
			check.MoveTo(cx-unit*0.12, cy+unit*0.005)
			check.LineTo(cx-unit*0.035, cy+unit*0.085)
			check.LineTo(cx+unit*0.135, cy-unit*0.095)
			p.StrokePath(&check, stroke*1.05, ColGood)
		case RadarScanning:
			radarSweepSector(p, cx, cy, radius, brand, isDark, swDeg, 1.0)
			radarCometOrbit(p, cx, cy, radius, unit, brand, sw, swDeg, 1.0)
			radarPingBlips(p, cx, cy, radius, unit, brand, sw)
			radarNeedle(p, cx, cy, radius, unit, brand, sw, swDeg, 0.86, 1.0)
			radarHub(p, cx, cy, unit, brand, cardBg, pulse)
		default: // RadarIdle
			radarSweepSector(p, cx, cy, radius, brand, isDark, swDeg, 0.55)
			radarCometOrbit(p, cx, cy, radius, unit, brand, sw, swDeg, 0.58)
			radarNeedle(p, cx, cy, radius, unit, brand, sw, swDeg, 0.76, 0.72)
			radarHub(p, cx, cy, unit, brand, cardBg, 0)
		}
	}).Children(func() {
		if mode != RadarHealth {
			return
		}
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(1)).Children(func() {
			ui.Text(fmt.Sprintf("%.0f", value)).Style(s.FontSize(size*0.265), s.FontWeight(s.Semibold), s.TextColor(ColText), s.LetterSpacing(-0.8), Tnum)
			ui.Text("健康评分").Style(MutedTxt)
		})
	})
}

// radarDialPlate 绘制悬浮光学圆盘底座：柔光背晕、阴影圆盘、微光内层、外圈轨道与四向微刻度。
func radarDialPlate(p *ui.Painter, cx, cy, R, unit float32, mode RadarMode, isDark bool, brand, cardBg, track, faint s.Color, pulse float32) {
	// 1. 扫描/待机时的环境呼吸光晕。
	if mode == RadarScanning || mode == RadarIdle {
		glowR := R * 1.28
		var glowAlpha float32
		if mode == RadarScanning {
			glowAlpha = float32(0.11 + 0.04*pulse)
			if isDark {
				glowAlpha = float32(0.16 + 0.05*pulse)
			}
		} else {
			glowAlpha = 0.06
			if isDark {
				glowAlpha = 0.09
			}
		}
		p.FillRadialGradient(
			ui.Rect{X: cx - glowR, Y: cy - glowR, W: glowR * 2, H: glowR * 2},
			ui.RadialGradient{
				Stops: []ui.GradientStop{
					{Color: brand.Alpha(glowAlpha), At: 0},
					{Color: brand.Alpha(glowAlpha * 0.35), At: 0.52},
					{Color: brand.Alpha(0), At: 1},
				},
			},
			glowR,
		)
	}

	// 2. 悬浮磨砂圆盘与轻盈投影。
	plate := ui.Rect{X: cx - R, Y: cy - R, W: R * 2, H: R * 2}
	shadowCol := s.RGBA(15, 23, 42, 0.085)
	if isDark {
		shadowCol = s.RGBA(0, 0, 0, 0.42)
	}
	p.Shadow(plate, R, 0, unit*0.018, unit*0.075, -unit*0.01, shadowCol)
	p.Fill(plate, cardBg, R)

	// 微妙的内侧径向光泽，评分态保持极淡以确保数字清晰。
	sheenColor := brand
	sheenCenter, sheenEdge := float32(0.06), float32(0.015)
	if isDark {
		sheenCenter, sheenEdge = 0.09, 0.02
	}
	switch mode {
	case RadarComplete:
		sheenColor = p.Theme().Resolve(ColGood)
	case RadarHealth:
		sheenCenter, sheenEdge = 0.03, 0
	}
	p.FillRadialGradient(plate, ui.RadialGradient{
		Stops: []ui.GradientStop{
			{Color: sheenColor.Alpha(sheenCenter), At: 0},
			{Color: sheenColor.Alpha(sheenEdge), At: 1},
		},
	}, R)

	// 外圈轨道。
	trackStroke := unit * 0.022
	var outerTrack ui.Path
	outerTrack.Circle(cx, cy, R)
	p.StrokePath(&outerTrack, trackStroke, track)

	// 3. 扫描/待机时叠加细内参考环。
	if mode == RadarIdle || mode == RadarScanning {
		var innerRing ui.Path
		innerRing.Circle(cx, cy, R*0.56)
		ringAlpha := float32(0.14)
		if isDark {
			ringAlpha = 0.22
		}
		p.StrokePath(&innerRing, max(float32(1), unit*0.007), brand.Alpha(ringAlpha))
	}

	// 四向（12/3/6/9 点）精密微刻度。
	tickW := max(float32(1.3), unit*0.013)
	tickCol := faint.Alpha(0.55)
	if isDark {
		tickCol = faint.Alpha(0.62)
	}
	for i := 0; i < 4; i++ {
		ang := float64(i) * math.Pi / 2
		sn, cs := math.Sincos(ang)
		p.Line(
			cx+float32(sn)*R*0.83, cy-float32(cs)*R*0.83,
			cx+float32(sn)*R*0.90, cy-float32(cs)*R*0.90,
			tickW, tickCol,
		)
	}
}

// radarSweepSector 绘制跟随指针拖尾的 95° 渐隐扫描扇面。
func radarSweepSector(p *ui.Painter, cx, cy, R float32, brand s.Color, isDark bool, swDeg float64, strength float32) {
	span := float32(radarSweepDeg / 360.0)
	beamR := R * 0.94
	beamPeak := float32(0.20) * strength
	if isDark {
		beamPeak = 0.28 * strength
	}
	p.FillConicGradient(
		ui.Rect{X: cx - beamR, Y: cy - beamR, W: beamR * 2, H: beamR * 2},
		ui.ConicGradient{
			Angle: float32(swDeg - radarSweepDeg),
			Stops: []ui.GradientStop{
				{Color: brand.Alpha(0), At: 0},
				{Color: brand.Alpha(beamPeak * 0.28), At: span * 0.45},
				{Color: brand.Alpha(beamPeak * 0.72), At: span * 0.82},
				{Color: brand.Alpha(beamPeak), At: span},
				{Color: brand.Alpha(0), At: span + 0.004},
				{Color: brand.Alpha(0), At: 1},
			},
		},
		beamR,
	)
}

// radarCometOrbit 绘制外圈 290° 无缝彗星尾环与前沿光点。
func radarCometOrbit(p *ui.Painter, cx, cy, R, unit float32, brand s.Color, sw, swDeg float64, strength float32) {
	cometSpan := float32(radarCometDeg / 360.0)
	cometStroke := unit * 0.033
	var cometPath ui.Path
	cometPath.Circle(cx, cy, R)
	p.StrokePathConicGradient(&cometPath, cometStroke, ui.ConicGradient{
		Angle: float32(swDeg - radarCometDeg),
		Stops: []ui.GradientStop{
			{Color: brand.Alpha(0), At: 0},
			{Color: brand.Alpha(0.10 * strength), At: cometSpan * 0.32},
			{Color: brand.Alpha(0.32 * strength), At: cometSpan * 0.64},
			{Color: brand.Alpha(0.75 * strength), At: cometSpan * 0.88},
			{Color: brand.Alpha(strength), At: cometSpan},
			{Color: brand.Alpha(0), At: cometSpan + 0.004},
			{Color: brand.Alpha(0), At: 1},
		},
	})

	// 前沿圆头光点，保证尾环收口顺滑。
	hx := cx + float32(math.Sin(sw))*R
	hy := cy - float32(math.Cos(sw))*R
	headR := cometStroke * 0.56
	if strength >= 0.99 {
		p.Fill(ui.Rect{X: hx - headR*1.9, Y: hy - headR*1.9, W: headR * 3.8, H: headR * 3.8}, brand.Alpha(0.22), headR*1.9)
	}
	p.Fill(ui.Rect{X: hx - headR, Y: hy - headR, W: headR * 2, H: headR * 2}, brand.Alpha(strength), headR)
}

// radarPingBlips 绘制被扫描波掠过后逐渐淡出的两个脉冲目标点。
func radarPingBlips(p *ui.Painter, cx, cy, R, unit float32, brand s.Color, sw float64) {
	blips := []struct {
		rFrac float32
		ang   float64
	}{
		{0.65, 0.05 * 2 * math.Pi},
		{0.39, 0.88 * 2 * math.Pi},
	}
	const maxLag = 140.0 * math.Pi / 180.0
	for _, b := range blips {
		delta := math.Mod(sw-b.ang+2*math.Pi, 2*math.Pi)
		if delta <= maxLag {
			fade := float32(1 - delta/maxLag)
			fade *= fade
			alpha := 0.78 * fade
			bx := cx + float32(math.Sin(b.ang))*R*b.rFrac
			by := cy - float32(math.Cos(b.ang))*R*b.rFrac
			hr := unit * 0.036 * (0.7 + 0.4*(1-fade))
			p.Fill(ui.Rect{X: bx - hr, Y: by - hr, W: hr * 2, H: hr * 2}, brand.Alpha(alpha*0.26), hr)
			dr := unit * 0.015
			p.Fill(ui.Rect{X: bx - dr, Y: by - dr, W: dr * 2, H: dr * 2}, brand.Alpha(alpha), dr)
		}
	}
}

// radarNeedle 绘制从中心轮毂边缘延伸出的渐变柔光指针。
func radarNeedle(p *ui.Painter, cx, cy, R, unit float32, brand s.Color, sw, swDeg float64, reach, strength float32) {
	hubR := unit * 0.070
	nStart := hubR + unit*0.008
	nEnd := R * reach
	sx := cx + float32(math.Sin(sw))*nStart
	sy := cy - float32(math.Cos(sw))*nStart
	ex := cx + float32(math.Sin(sw))*nEnd
	ey := cy - float32(math.Cos(sw))*nEnd

	var glow ui.Path
	glow.Cap(ui.RoundCap)
	glow.MoveTo(sx, sy)
	glow.LineTo(ex, ey)
	p.StrokePath(&glow, unit*0.052, brand.Alpha(0.14*strength))

	var needle ui.Path
	needle.Cap(ui.RoundCap)
	needle.MoveTo(sx, sy)
	needle.LineTo(ex, ey)
	p.StrokePathGradient(&needle, unit*0.024, ui.LinearGradient{
		From:  brand.Alpha(0.32 * strength),
		To:    brand.Alpha(strength),
		Angle: float32(swDeg),
	})
}

// radarHub 绘制呼应应用图标的中心空心轮毂与呼吸瞳点。
func radarHub(p *ui.Painter, cx, cy, unit float32, brand, cardBg s.Color, pulse float32) {
	hubR := unit * 0.070
	hubRect := ui.Rect{X: cx - hubR, Y: cy - hubR, W: hubR * 2, H: hubR * 2}
	p.Fill(hubRect, cardBg, hubR)
	var hubRing ui.Path
	hubRing.Circle(cx, cy, hubR)
	p.StrokePath(&hubRing, unit*0.022, brand)

	pupilR := unit * 0.027 * (0.94 + 0.08*pulse)
	p.Fill(ui.Rect{X: cx - pupilR, Y: cy - pupilR, W: pupilR * 2, H: pupilR * 2}, brand, pupilR)
}
