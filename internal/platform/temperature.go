package platform

import "strings"

// TemperatureKeys 返回已知 Apple Silicon 芯片对应的 SMC 温度键列表。
// 不同芯片的同名 SMC 键可能指向不同部件，只采用已知的芯片映射。
// M3、M4 基础款的传感器编号与同代 Pro / Max 不同。
// https://lapsely.github.io/fixstat/models/mac15-12.html
// https://github.com/exelban/stats/blob/master/Modules/Sensors/values.swift
func TemperatureKeys(model string) (cpu, gpu []string) {
	fields := strings.Fields(strings.TrimPrefix(strings.TrimSpace(model), "Apple "))
	if len(fields) == 0 {
		return
	}
	switch fields[0] {
	case "M3":
		if len(fields) == 1 {
			cpu = strings.Fields("Te05 Te0L Tp01 Tp05 Tp09 Tp0D Tp0H Tp0L Tp0P Tp0T Tp0X Tp0b Tp0f Tp0j Tp0n Tp0r Tp0v Tp0z Tp13 Tp17")
			gpu = strings.Fields("Tg0D Tg0P Tg0X Tg0b Tg0j Tg0v")
			return
		}
		if fields[1] != "Pro" && fields[1] != "Max" {
			return
		}
		cpu = strings.Fields("Te05 Te0L Te0P Te0S Tf04 Tf09 Tf0A Tf0B Tf0D Tf0E Tf44 Tf49 Tf4A Tf4B Tf4D Tf4E")
		gpu = strings.Fields("Tf14 Tf18 Tf19 Tf1A Tf24 Tf28 Tf29 Tf2A")
	case "M4":
		// 两组 GPU 专用测点不同，其余测点共用，只统计硬件实际返回的有效值。
		switch {
		case len(fields) == 1:
			gpu = []string{"Tg0G", "Tg0H"}
		case fields[1] == "Pro" || fields[1] == "Max":
			gpu = []string{"Tg1U", "Tg1k"}
		default:
			return
		}
		gpu = append(gpu, "Tg0K", "Tg0L", "Tg0d", "Tg0e", "Tg0j", "Tg0k")
		cpu = strings.Fields("Te05 Te0S Te09 Te0H Tp01 Tp05 Tp09 Tp0D Tp0V Tp0Y Tp0b Tp0e")
	}
	return
}

// ValidTemperature 判断摄氏温度读数是否落在合理区间内。
func ValidTemperature(v float64) bool { return v >= 5 && v <= 125 }

// MeanTemperature 计算一组传感器键中所有有效读数的平均值。
func MeanTemperature(keys []string, read func(string) float64) float64 {
	var sum float64
	count := 0
	for _, key := range keys {
		if v := read(key); ValidTemperature(v) {
			sum += v
			count++
		}
	}
	if count == 0 {
		return 0
	}
	return sum / float64(count)
}
