package app

import (
	"image/png"
	"math"
	"os"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/haigeek/MyMole/internal/mole"
)

func TestPanelStatus(t *testing.T) {
	a := newTestApp()
	a.mole.Path = "mock"
	rep := mole.StatusReport{HealthScore: 94, HealthScoreMsg: "Good: Restart Recommended", Hardware: mole.StatusHardware{CPUModel: "Apple M3", TotalRAM: "24.0 GB", OSVersion: "macOS 27.2.1"}, Uptime: "31d 21h", CPU: mole.StatusCPU{Usage: 39, CoreCount: 8, PCoreCount: 4, ECoreCount: 4, PerCore: []float64{40, 35, 28, 21, 44, 36, 24, 11}}, Memory: mole.StatusMemory{Pressure: "normal", Total: 24 << 30, Used: 19 << 30, UsedPercent: 79}, Disks: []mole.StatusDisk{{Mount: "/", Used: 373 << 30, Total: 494 << 30, UsedPercent: 75.5}}, Thermal: mole.StatusThermal{CPUTemp: 76, GPUTemp: 74, AdapterPower: 55}, Batteries: []mole.StatusBattery{{Status: "AC", CycleCount: 89, Percent: 80, Capacity: 91}}, TopProcesses: []mole.StatusProcess{{Name: "Google Chrome", Memory: 13.6, CPU: .6}, {Name: "OrbStack", Memory: 5.8, CPU: 1.1}, {Name: "WindowServer", Memory: 6.5, CPU: 44.7}, {Name: "com.apple.WebKit.WebContent", Memory: 4.2, CPU: 98.5}, {Name: "MyMole", Memory: .2, CPU: 2.3}}, FetchedAt: time.Date(2026, 4, 1, 12, 30, 12, 0, time.Local)}
	for i := 0; i < 45; i++ {
		v := rep
		f := float64(i)
		v.Memory.UsedPercent += math.Sin(f*.25) * .8
		v.Network = []mole.StatusNetwork{{Name: "en0", RxRate: .012 + .009*math.Sin(f*.37) + .2*math.Exp(-math.Pow((f-36)/2, 2)), TxRate: .004 + .003*math.Sin(f*.3)}}
		v.GPU = []mole.StatusGPU{{Usage: 6 + 2*math.Sin(f*.5) + 12*math.Exp(-math.Pow((f-32)/2, 2)), CoreCount: 10}}
		a.applyStatus(&v)
	}
	for _, mode := range []string{"light", "dark"} {
		tt := ui.NewTester(a.statusPanel, panelWidth, panelHeight)
		tt.SetDark(mode == "dark")
		tt.Advance(time.Second)
		for _, text := range []string{"GPU", "可用空间", "电池", "高占用进程", "Google Chrome", "76°C", "健康 91%"} {
			if !tt.HasText(text) {
				t.Fatalf("缺少 %s %v", text, tt.Texts())
			}
		}
		if os.Getenv("MYMOLE_PANEL_PREVIEW") == "1" {
			f, e := os.Create("build/previews/mymole-panel-" + mode + ".png")
			if e != nil {
				t.Fatal(e)
			}
			if e = png.Encode(f, tt.Image()); e != nil {
				t.Fatal(e)
			}
			f.Close()
		}
	}
	rep.Batteries = nil
	rep.Thermal = mole.StatusThermal{}
	a.applyStatus(&rep)
	tt := ui.NewTester(a.statusPanel, panelWidth, 540)
	tt.Advance(time.Second)
	if tt.HasText("电池") || tt.HasText("0°C") || !tt.HasText("暂无温度数据") {
		t.Fatal(tt.Texts())
	}
}
