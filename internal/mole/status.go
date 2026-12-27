package mole

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/haigeek/MyMole/internal/platform"
)

// StatusHardware 是硬件信息。
type StatusHardware struct {
	Model      string `json:"model"`
	CPUModel   string `json:"cpu_model"`
	TotalRAM   string `json:"total_ram"`
	DiskSize   string `json:"disk_size"`
	OSVersion  string `json:"os_version"`
	RefreshRat string `json:"refresh_rate"`
}

// StatusCPU 是 CPU 使用情况。
type StatusCPU struct {
	Usage      float64   `json:"usage"`
	PerCore    []float64 `json:"per_core"`
	Load1      float64   `json:"load1"`
	Load5      float64   `json:"load5"`
	Load15     float64   `json:"load15"`
	CoreCount  int       `json:"core_count"`
	LogicalCPU int       `json:"logical_cpu"`
	PCoreCount int       `json:"p_core_count"`
	ECoreCount int       `json:"e_core_count"`
}

// StatusGPU 是 GPU 使用情况。
type StatusGPU struct {
	Name      string  `json:"name"`
	Usage     float64 `json:"usage"`
	CoreCount int     `json:"core_count"`
}

// StatusMemory 是内存使用情况（字节）。
type StatusMemory struct {
	Pressure    string  `json:"pressure"`
	Used        float64 `json:"used"`
	Total       float64 `json:"total"`
	UsedPercent float64 `json:"used_percent"`
	SwapUsed    float64 `json:"swap_used"`
	SwapTotal   float64 `json:"swap_total"`
	Cached      float64 `json:"cached"`
}

// StatusDisk 是一个挂载磁盘的使用情况（字节）。
type StatusDisk struct {
	Mount       string  `json:"mount"`
	Device      string  `json:"device"`
	Used        float64 `json:"used"`
	Total       float64 `json:"total"`
	UsedPercent float64 `json:"used_percent"`
	Fstype      string  `json:"fstype"`
	External    bool    `json:"external"`
}

// StatusDiskIO 是磁盘读写速率。
type StatusDiskIO struct {
	ReadRate  float64 `json:"read_rate"`
	WriteRate float64 `json:"write_rate"`
}

// StatusNetwork 是一个网络接口的状态。
type StatusNetwork struct {
	Name   string  `json:"name"`
	RxRate float64 `json:"rx_rate_mbs"`
	TxRate float64 `json:"tx_rate_mbs"`
	IP     string  `json:"ip"`
}

// StatusProxy 是代理状态。
type StatusProxy struct {
	Enabled bool   `json:"enabled"`
	Type    string `json:"type"`
	Host    string `json:"host"`
}

// StatusBattery 是电池状态。
type StatusBattery struct {
	Percent    float64 `json:"percent"`
	Status     string  `json:"status"`
	TimeLeft   string  `json:"time_left"`
	Health     string  `json:"health"`
	CycleCount int     `json:"cycle_count"`
	Capacity   float64 `json:"capacity"`
}

// StatusThermal 是温度、风扇与功耗信息。
type StatusThermal struct {
	CPUTemp      float64 `json:"cpu_temp"`
	GPUTemp      float64 `json:"gpu_temp"`
	FanSpeed     float64 `json:"fan_speed"`
	FanCount     int     `json:"fan_count"`
	SystemPower  float64 `json:"system_power"`
	AdapterPower float64 `json:"adapter_power"`
	BatteryPower float64 `json:"battery_power"`
}

// StatusProcess 是一个高占用进程。
type StatusProcess struct {
	Icon    *ui.Bitmap `json:"-"`
	PID     int        `json:"pid"`
	PPID    int        `json:"ppid"`
	Name    string     `json:"name"`
	Command string     `json:"command"`
	CPU     float64    `json:"cpu"`
	Memory  float64    `json:"memory"` // 占物理内存的百分比
}

// StatusNetworkHistory 是网络速率的历史采样（MB/s）。
type StatusNetworkHistory struct {
	RxHistory []float64 `json:"rx_history"`
	TxHistory []float64 `json:"tx_history"`
}

// StatusReport 是 mole status --json 的输出。
type StatusReport struct {
	CollectedAt    string               `json:"collected_at"`
	Host           string               `json:"host"`
	Platform       string               `json:"platform"`
	Uptime         string               `json:"uptime"`
	UptimeSeconds  float64              `json:"uptime_seconds"`
	Procs          int                  `json:"procs"`
	Hardware       StatusHardware       `json:"hardware"`
	HealthScore    float64              `json:"health_score"`
	HealthScoreMsg string               `json:"health_score_msg"`
	CPU            StatusCPU            `json:"cpu"`
	GPU            []StatusGPU          `json:"gpu"`
	Memory         StatusMemory         `json:"memory"`
	Disks          []StatusDisk         `json:"disks"`
	DiskIO         StatusDiskIO         `json:"disk_io"`
	Network        []StatusNetwork      `json:"network"`
	NetworkHistory StatusNetworkHistory `json:"network_history"`
	Proxy          StatusProxy          `json:"proxy"`
	Batteries      []StatusBattery      `json:"batteries"`
	Thermal        StatusThermal        `json:"thermal"`
	TopProcesses   []StatusProcess      `json:"top_processes"`
	FetchedAt      time.Time            `json:"-"`
}

// Status 调用 mole status --json 并解析。
func (m *Mole) Status(ctx context.Context, log func(string)) (*StatusReport, error) {
	out, err := m.runCLI(ctx, log, "status", "--json")
	if err != nil {
		return nil, fmt.Errorf("获取系统状态失败: %w", err)
	}
	if i := strings.Index(out, "{"); i > 0 {
		out = out[i:]
	}
	var rep StatusReport
	if err := json.Unmarshal([]byte(out), &rep); err != nil {
		return nil, fmt.Errorf("无法解析系统状态: %w", err)
	}
	rep.Disks = slices.DeleteFunc(rep.Disks, func(d StatusDisk) bool {
		return platform.HiddenVolume(d.Mount, d.Fstype, d.Device)
	})
	rep.FetchedAt = time.Now()
	return &rep, nil
}

// SupplementTemperature 在 Mole 未提供有效温度时，通过传入的读取函数按芯片 SMC 键补采 CPU/GPU 温度。
func SupplementTemperature(rep *StatusReport, read func([]string, []string) (float64, float64)) {
	t := &rep.Thermal
	cpu, gpu := platform.TemperatureKeys(rep.Hardware.CPUModel)
	if platform.ValidTemperature(t.CPUTemp) {
		cpu = nil
	} else {
		t.CPUTemp = 0
	}
	if platform.ValidTemperature(t.GPUTemp) {
		gpu = nil
	} else {
		t.GPUTemp = 0
	}
	if len(cpu)+len(gpu) == 0 {
		return
	}
	c, g := read(cpu, gpu)
	if len(cpu) > 0 && platform.ValidTemperature(c) {
		t.CPUTemp = c
	}
	if len(gpu) > 0 && platform.ValidTemperature(g) {
		t.GPUTemp = g
	}
}

// SupplementPanelGPU 在系统状态未提供 GPU 利用率时读取 macOS 加速器使用率。
func SupplementPanelGPU(ctx context.Context, rep *StatusReport) {
	if rep == nil || (len(rep.GPU) > 0 && rep.GPU[0].Usage >= 0) {
		return
	}
	usage, ok := platform.ReadGPUUsage(ctx)
	if !ok {
		return
	}
	gpu := StatusGPU{Name: "GPU", Usage: usage}
	if len(rep.GPU) == 0 {
		rep.GPU = append(rep.GPU, gpu)
	} else {
		rep.GPU[0].Usage = usage
	}
}
