package app

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/haigeek/MyMole/internal/platform"
	kit "github.com/haigeek/MyMole/internal/ui"
)

func temperatureColor(v float64) s.Color {
	color, _ := temperatureStyle(v)
	return color
}

// 仅用于显示分级，不代表系统的热压力状态。
func temperatureStyle(v float64) (s.Color, string) {
	switch {
	case !platform.ValidTemperature(v):
		return kit.ColMuted, ""
	case math.Round(v) >= 95:
		return kit.ColBad, " 高温"
	case math.Round(v) >= 80:
		return kit.ColWarn, " 偏热"
	default:
		return panelGreen, ""
	}
}
