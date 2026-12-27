package platform

import "testing"

func TestParseGPUUsage(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want float64
		ok   bool
	}{
		{name: "ioreg dictionary", in: `  | "PerformanceStatistics" = {"Bytes"=32,"Device Utilization %"=19,"Other"=2}`, want: 19, ok: true},
		{name: "integer", in: `   "Device Utilization %"=11`, want: 11, ok: true},
		{name: "decimal", in: `"Device Utilization %"=42.5`, want: 42.5, ok: true},
		{name: "quoted value", in: `"Device Utilization %"="7.25"`, want: 7.25, ok: true},
		{name: "zero", in: `"Device Utilization %"=0`, want: 0, ok: true},
		{name: "missing", in: `"Some Other Key"=11`, ok: false},
		{name: "invalid", in: `"Device Utilization %"=busy`, ok: false},
		{name: "negative", in: `"Device Utilization %"=-1`, ok: false},
		{name: "over 100", in: `"Device Utilization %"=101`, ok: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := ParseGPUUsage(tt.in)
			if ok != tt.ok || (ok && got != tt.want) {
				t.Fatalf("ParseGPUUsage(%q) = (%v, %v), want (%v, %v)", tt.in, got, ok, tt.want, tt.ok)
			}
		})
	}
}
