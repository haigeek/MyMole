//go:build !darwin

package platform

// ReadTemperatures 在非 Darwin 平台不读取温度。
func ReadTemperatures(cpu, gpu []string) (float64, float64) { return 0, 0 }
