package platform

import (
	"context"
	"os/exec"
	"regexp"
	"runtime"
	"strconv"
	"time"
)

const gpuCommandTimeout = 2 * time.Second

// ReadGPUUsage 在 macOS 上通过 ioreg 读取 IOAccelerator 的设备利用率百分比。
func ReadGPUUsage(ctx context.Context) (float64, bool) {
	if runtime.GOOS != "darwin" {
		return 0, false
	}
	cmdCtx, cancel := context.WithTimeout(ctx, gpuCommandTimeout)
	defer cancel()
	out, err := exec.CommandContext(cmdCtx, "/usr/sbin/ioreg", "-r", "-c", "IOAccelerator", "-l", "-w0").Output()
	if err != nil {
		return 0, false
	}
	return ParseGPUUsage(string(out))
}

// ioreg 通常把整份 PerformanceStatistics 字典放在同一行。
var gpuUsagePattern = regexp.MustCompile(`"Device Utilization %"\s*=\s*"?([0-9]+(?:\.[0-9]+)?)"?\s*(?:[,}]|$)`)

// ParseGPUUsage 从 ioreg 输出中解析 GPU 利用率百分比（0–100）。
func ParseGPUUsage(output string) (float64, bool) {
	match := gpuUsagePattern.FindStringSubmatch(output)
	if len(match) < 2 {
		return 0, false
	}
	usage, err := strconv.ParseFloat(match[1], 64)
	if err != nil || usage > 100 {
		return 0, false
	}
	return usage, true
}
