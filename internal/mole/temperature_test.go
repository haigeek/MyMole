package mole

import (
	"math"
	"slices"
	"testing"

	"github.com/haigeek/MyMole/internal/platform"
)

func TestTemperatureFallback(t *testing.T) {
	r := &StatusReport{Hardware: StatusHardware{CPUModel: "Apple M3"}, Thermal: StatusThermal{CPUTemp: 55, SystemPower: 12}}
	SupplementTemperature(r, func(cpu, gpu []string) (float64, float64) {
		if len(cpu) != 0 || len(gpu) != 6 {
			t.Fatal(cpu, gpu)
		}
		return 90, 44
	})
	if r.Thermal.CPUTemp != 55 || r.Thermal.GPUTemp != 44 || r.Thermal.SystemPower != 12 {
		t.Fatal(r.Thermal)
	}
	SupplementTemperature(r, nil)
	r.Hardware.CPUModel = "unknown"
	r.Thermal.CPUTemp = math.NaN()
	SupplementTemperature(r, nil)
	if r.Thermal.CPUTemp != 0 || r.Thermal.GPUTemp != 44 {
		t.Fatal(r.Thermal)
	}
}

func TestM4TemperatureFallback(t *testing.T) {
	for _, tc := range []struct{ model, gpuKey, otherKey string }{
		{"Apple M4", "Tg0G", "Tg1U"},
		{"Apple M4 Pro", "Tg1U", "Tg0G"},
		{"Apple M4 Max", "Tg1k", "Tg0H"},
	} {
		t.Run(tc.model, func(t *testing.T) {
			r := &StatusReport{Hardware: StatusHardware{CPUModel: tc.model}}
			values := map[string]float64{"Te05": 40, "Tp01": 60, "Tp05": -1, tc.gpuKey: 46, "Tg0K": 50, tc.otherKey: 98}
			read := func(key string) float64 { return values[key] }
			SupplementTemperature(r, func(cpu, gpu []string) (float64, float64) {
				if !slices.Contains(gpu, tc.gpuKey) || slices.Contains(gpu, tc.otherKey) {
					t.Fatalf("GPU 测点不匹配 %v", gpu)
				}
				return platform.MeanTemperature(cpu, read), platform.MeanTemperature(gpu, read)
			})
			if r.Thermal.CPUTemp != 50 || r.Thermal.GPUTemp != 48 {
				t.Fatalf("补采结果 %v", r.Thermal)
			}
			r.Thermal.CPUTemp = 0
			SupplementTemperature(r, func(cpu, gpu []string) (float64, float64) {
				if len(cpu) == 0 || len(gpu) != 0 {
					t.Fatal("只应补读 CPU")
				}
				return 0, 90
			})
			if r.Thermal.CPUTemp != 0 || r.Thermal.GPUTemp != 48 {
				t.Fatalf("无有效测点时应保留原有 GPU 温度 %v", r.Thermal)
			}
		})
	}
}
