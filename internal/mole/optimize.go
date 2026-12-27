package mole

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/haigeek/MyMole/internal/platform"
)

// OptimizeTask 是 optimize 输出中的一个优化项目。
type OptimizeTask struct {
	Action      string
	Name        string
	Description string
	Safe        bool
	Details     []string
}

// OptimizeReport 是 optimize --dry-run 的解析结果。
type OptimizeReport struct {
	Tasks      []OptimizeTask
	Count      int
	SystemSum  string
	Structured bool // 是否来自 generate_health_json（支持逐项执行）
	ScannedAt  time.Time
}

type healthJSONPayload struct {
	MemoryUsedGB  float64 `json:"memory_used_gb"`
	MemoryTotalGB float64 `json:"memory_total_gb"`
	DiskUsedGB    float64 `json:"disk_used_gb"`
	DiskTotalGB   float64 `json:"disk_total_gb"`
	UptimeDays    float64 `json:"uptime_days"`
	Optimizations []struct {
		Category    string `json:"category"`
		Name        string `json:"name"`
		Description string `json:"description"`
		Action      string `json:"action"`
		Safe        bool   `json:"safe"`
	} `json:"optimizations"`
}

// ParseOptimizeHealthJSON 解析 mole health_json.sh 输出的结构化优化项 JSON。
func ParseOptimizeHealthJSON(out string, at time.Time) (*OptimizeReport, bool) {
	idx := strings.Index(out, "{")
	if idx < 0 {
		return nil, false
	}
	var payload healthJSONPayload
	if err := json.Unmarshal([]byte(out[idx:]), &payload); err != nil {
		return nil, false
	}
	if len(payload.Optimizations) == 0 {
		return nil, false
	}
	rep := &OptimizeReport{
		ScannedAt:  at,
		Structured: true,
	}
	if payload.MemoryTotalGB > 0 && payload.DiskTotalGB > 0 {
		rep.SystemSum = fmt.Sprintf("%.0f/%.0f GB RAM | %.0f/%.0f GB Disk | Uptime %.0fd",
			payload.MemoryUsedGB, payload.MemoryTotalGB, payload.DiskUsedGB, payload.DiskTotalGB, payload.UptimeDays)
	}
	for _, it := range payload.Optimizations {
		if strings.TrimSpace(it.Action) == "" {
			continue
		}
		var details []string
		if d := strings.TrimSpace(it.Description); d != "" {
			details = append(details, d)
		}
		rep.Tasks = append(rep.Tasks, OptimizeTask{
			Action:      it.Action,
			Name:        it.Name,
			Description: it.Description,
			Safe:        it.Safe,
			Details:     details,
		})
	}
	if len(rep.Tasks) == 0 {
		return nil, false
	}
	rep.Count = len(rep.Tasks)
	return rep, true
}

// OptimizeActionsScript 生成只执行指定 action 的 optimize 脚本。
func (m *Mole) OptimizeActionsScript(actions []string) string {
	var b strings.Builder
	b.WriteString("export LC_ALL=C LANG=C\n")
	b.WriteString("export MOLE_TEST_NO_AUTH=1\n")
	b.WriteString("sudo() { return 1; }\n")
	fmt.Fprintf(&b, "source %q\n", filepath.Join(m.Harness, "bin", "optimize.sh"))
	b.WriteString("export MOLE_DRY_RUN=0\n")
	b.WriteString("set +e\n")
	b.WriteString("FIRST_ACTION=true\n")
	for _, act := range actions {
		act = strings.TrimSpace(act)
		if act == "" {
			continue
		}
		fmt.Fprintf(&b, "if declare -F execute_optimization >/dev/null 2>&1; then execute_optimization %q; fi\n", act)
	}
	return b.String()
}

// OptimizeDryRun 优先通过 harness 调用 generate_health_json 获取结构化优化列表；失败则回退 mole optimize --dry-run。
func (m *Mole) OptimizeDryRun(ctx context.Context, log func(string)) (*OptimizeReport, error) {
	if m.EnsureHarness() == nil && m.Harness != "" {
		optPath := filepath.Join(m.Harness, "bin", "optimize.sh")
		if _, err := os.Stat(optPath); err == nil {
			script := fmt.Sprintf("export LC_ALL=C LANG=C\nexport MOLE_TEST_NO_AUTH=1\nsudo() { return 1; }\nsource %q\nif declare -F generate_health_json >/dev/null 2>&1; then generate_health_json; fi\n", optPath)
			if out, err := platform.RunScript(ctx, nil, script); err == nil {
				if rep, ok := ParseOptimizeHealthJSON(out, time.Now()); ok {
					return rep, nil
				}
			}
		}
	}
	out, err := m.runCLI(ctx, log, "optimize", "--dry-run")
	rep := ParseOptimizeReport(out, time.Now())
	if rep == nil || len(rep.Tasks) == 0 {
		if err != nil {
			return nil, fmt.Errorf("优化扫描失败: %w", err)
		}
		return nil, errors.New("无法解析 mole optimize 的输出")
	}
	return rep, nil
}

// OptimizeApply 调用 mole optimize 执行系统优化。
func (m *Mole) OptimizeApply(ctx context.Context, log func(string)) (string, error) {
	return m.runCLI(ctx, log, "optimize")
}

// OptimizeRunActions 按勾选的 action 列表逐项执行优化。
func (m *Mole) OptimizeRunActions(ctx context.Context, actions []string, log func(string)) (string, error) {
	if err := m.EnsureHarness(); err != nil {
		return m.OptimizeApply(ctx, log)
	}
	optPath := filepath.Join(m.Harness, "bin", "optimize.sh")
	if _, err := os.Stat(optPath); err != nil {
		return m.OptimizeApply(ctx, log)
	}
	return platform.RunScript(ctx, log, m.OptimizeActionsScript(actions))
}

var reOptCount = regexp.MustCompile(`(?m)^Would apply\s+(\d+)\s+optimizations`)

// ParseOptimizeReport 从 optimize --dry-run 的输出中解析任务与说明。
func ParseOptimizeReport(out string, at time.Time) *OptimizeReport {
	rep := &OptimizeReport{ScannedAt: at}
	out = platform.StripANSI(out)
	for _, raw := range strings.Split(out, "\n") {
		line := strings.TrimSpace(raw)
		if strings.HasPrefix(line, "➤") {
			name := strings.TrimSpace(strings.TrimPrefix(line, "➤"))
			if name != "" {
				rep.Tasks = append(rep.Tasks, OptimizeTask{Name: name})
			}
			continue
		}
		if strings.HasPrefix(line, "→") && len(rep.Tasks) > 0 {
			d := strings.TrimSpace(strings.TrimPrefix(line, "→"))
			if d != "" {
				t := &rep.Tasks[len(rep.Tasks)-1]
				t.Details = append(t.Details, d)
			}
			continue
		}
		if strings.HasPrefix(strings.TrimSpace(raw), "⚙ System") {
			rep.SystemSum = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(raw), "⚙ System"))
		}
	}
	if mm := reOptCount.FindStringSubmatch(out); mm != nil {
		rep.Count, _ = strconv.Atoi(mm[1])
	}
	if rep.Count == 0 {
		rep.Count = len(rep.Tasks)
	}
	return rep
}
