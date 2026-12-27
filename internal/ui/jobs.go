package ui

import (
	"context"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo/ui"
)

const (
	maxJobLogLines = 400
	maxJobLogRunes = 280
	// 日志合并刷新的间隔：避免清理/扫描时大量日志逐行触发界面重排。
	logFlushInterval = 80 * time.Millisecond
)

// Job 表示一个后台任务：保存运行状态、日志与错误，界面通过信号绑定展示。
type Job struct {
	mu      sync.Mutex
	running bool
	cancel  context.CancelFunc

	Running *ui.Signal[bool]
	Logs    *ui.Signal[[]string]
	Err     *ui.Signal[string]
	DoneAt  *ui.Signal[int64]
}

// NewJob 创建一个新的后台任务状态对象。
func NewJob() *Job {
	return &Job{
		Running: ui.NewSignal(false),
		Logs:    ui.NewSignalFunc([]string(nil), nil),
		Err:     ui.NewSignal(""),
		DoneAt:  ui.NewSignal(int64(0)),
	}
}

// IsRunning 返回任务是否正在执行。
func (j *Job) IsRunning() bool {
	if j == nil {
		return false
	}
	j.mu.Lock()
	defer j.mu.Unlock()
	return j.running
}

// StartJob 在后台 goroutine 中执行 work，log 会合并后写入日志信号；
// work 结束后通过 c.Post 回到主线程执行 apply（可安全写信号）。
func StartJob[T any](c *ui.Context, j *Job, work func(ctx context.Context, log func(string)) (T, error), apply func(T, error)) {
	if j == nil {
		return
	}
	j.mu.Lock()
	if j.running {
		j.mu.Unlock()
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	j.running = true
	j.cancel = cancel
	j.mu.Unlock()

	c.Post(func() {
		j.Err.Set("")
		j.Logs.Set([]string{})
		j.Running.Set(true)
	})

	// 日志先进入缓冲，每 logFlushInterval 合并 Post 一次，
	// 这样即使 mole 输出大量进度行，主线程也不会被逐行刷新拖慢。
	var logMu sync.Mutex
	var pending []string
	scheduled := false

	flush := func() {
		logMu.Lock()
		batch := pending
		pending = nil
		scheduled = false
		logMu.Unlock()
		if len(batch) == 0 {
			return
		}
		c.Post(func() {
			j.Logs.Update(func(v []string) []string {
				v = append(v, batch...)
				if len(v) > maxJobLogLines {
					v = v[len(v)-maxJobLogLines:]
				}
				return append([]string(nil), v...)
			})
		})
	}

	logf := func(line string) {
		line = strings.TrimSpace(line)
		if line == "" {
			return
		}
		if r := []rune(line); len(r) > maxJobLogRunes {
			line = string(r[:maxJobLogRunes]) + "…"
		}
		logMu.Lock()
		if len(pending) == 0 || pending[len(pending)-1] != line {
			pending = append(pending, line)
		}
		if len(pending) > maxJobLogLines {
			pending = pending[len(pending)-maxJobLogLines:]
		}
		schedule := !scheduled
		if schedule {
			scheduled = true
		}
		logMu.Unlock()
		if schedule {
			time.AfterFunc(logFlushInterval, flush)
		}
	}

	go func() {
		res, err := work(ctx, logf)
		// 先把剩余日志冲刷出去，再提交最终结果，保证顺序。
		flush()
		c.Post(func() {
			if apply != nil {
				apply(res, err)
			} else if err != nil {
				j.Err.Set(err.Error())
			}
			j.Running.Set(false)
			j.DoneAt.Set(time.Now().UnixNano())
			j.mu.Lock()
			j.running = false
			j.cancel = nil
			j.mu.Unlock()
		})
	}()
}

// Stop 取消正在执行的任务。
func (j *Job) Stop() {
	if j == nil {
		return
	}
	j.mu.Lock()
	cancel := j.cancel
	j.mu.Unlock()
	if cancel != nil {
		cancel()
	}
}
