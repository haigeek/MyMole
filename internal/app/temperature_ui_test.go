package app

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/haigeek/MyMole/internal/mole"
)

func TestTemperatureViews(t *testing.T) {
	a := newTestApp()
	a.mole.Path = "mock"
	a.page.Set("status")
	for _, temp := range []float64{58, 0, 83} {
		a.applyStatus(&mole.StatusReport{Thermal: mole.StatusThermal{CPUTemp: temp, GPUTemp: 49}})
	}
	tt := ui.NewTester(a.view, 1120, 860)
	tt.Advance(time.Second)
	for _, s := range []string{"CPU 温度", "GPU 温度", "83°C", "49°C"} {
		if !tt.HasText(s) {
			t.Fatalf("缺失 %q %v", s, tt.Texts())
		}
	}
	panel := ui.NewTester(a.statusPanel, panelWidth, panelHeight)
	panel.Advance(time.Second)
	if !panel.HasText("CPU 偏热") {
		t.Fatal(panel.Texts())
	}
	a.applyStatus(&mole.StatusReport{Thermal: mole.StatusThermal{GPUTemp: 96}})
	panel.Advance(time.Second)
	if !panel.HasText("GPU 高温") || panel.HasText("0°C") {
		t.Fatal(panel.Texts())
	}
}
