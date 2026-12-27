package mole

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"
)

// AnalyzeEntry 是磁盘分析中的一个条目。
type AnalyzeEntry struct {
	Name  string `json:"name"`
	Path  string `json:"path"`
	Size  int64  `json:"size"`
	IsDir bool   `json:"is_dir"`
}

// AnalyzeReport 是 mole analyze --json 的输出。
type AnalyzeReport struct {
	Path       string         `json:"path"`
	Entries    []AnalyzeEntry `json:"entries"`
	TotalSize  int64          `json:"total_size"`
	TotalFiles int64          `json:"total_files"`
	AnalyzedAt time.Time      `json:"-"`
}

// Analyze 分析指定目录的磁盘占用。
func (m *Mole) Analyze(ctx context.Context, log func(string), dir string) (*AnalyzeReport, error) {
	out, err := m.runCLI(ctx, log, "analyze", "--json", dir)
	if err != nil {
		return nil, fmt.Errorf("磁盘分析失败: %w", err)
	}
	// mole 的脚本可能在 JSON 之前输出少量内容，从第一个 { 开始解析
	if i := strings.Index(out, "{"); i > 0 {
		out = out[i:]
	}
	var rep AnalyzeReport
	if err := json.Unmarshal([]byte(out), &rep); err != nil {
		return nil, fmt.Errorf("无法解析磁盘分析结果: %w", err)
	}
	sort.SliceStable(rep.Entries, func(i, j int) bool {
		return rep.Entries[i].Size > rep.Entries[j].Size
	})
	rep.AnalyzedAt = time.Now()
	return &rep, nil
}
