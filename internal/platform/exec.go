package platform

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"syscall"
	"time"
)

var reANSI = regexp.MustCompile(`\x1b\[[0-9;]*[A-Za-z]`)

const maxLogLineRunes = 280

// AppSupportDir 返回应用数据目录。刻意不使用 ~/Library/Caches：
// mole 清理用户缓存时会把整个 Caches 子目录清掉，而这里存放着运行脚本。
func AppSupportDir() string {
	if cfg, err := os.UserConfigDir(); err == nil && cfg != "" {
		return filepath.Join(cfg, "MyMole")
	}
	if home, err := os.UserHomeDir(); err == nil {
		return filepath.Join(home, "Library", "Application Support", "MyMole")
	}
	return filepath.Join(os.TempDir(), "MyMole")
}

// LineWriter 一边收集命令输出，一边按行把去掉 ANSI 的内容回调出去。
type LineWriter struct {
	mu   sync.Mutex
	all  strings.Builder
	rest []byte
	log  func(string)
}

// NewLineWriter 创建一个带可选行回调的 LineWriter。
func NewLineWriter(log func(string)) *LineWriter {
	return &LineWriter{log: log}
}

func (w *LineWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.all.Write(p)
	w.rest = append(w.rest, p...)
	for {
		i, sep := -1, 1
		for j, b := range w.rest {
			if b == '\n' || b == '\r' {
				i = j
				if b == '\r' && j+1 < len(w.rest) && w.rest[j+1] == '\n' {
					sep = 2
				}
				break
			}
		}
		if i < 0 {
			break
		}
		raw := string(w.rest[:i])
		w.rest = w.rest[i+sep:]
		w.emit(raw)
	}
	// 进度类输出可能长时间不换行，超过上限后先输出并截断，避免无限累积
	if len(w.rest) > maxLogLineRunes*4 {
		w.emit(string(w.rest))
		w.rest = nil
	}
	return len(p), nil
}

// emit 输出去掉 ANSI 的一行（过长的行会截断）。
func (w *LineWriter) emit(raw string) {
	if w.log == nil {
		return
	}
	line := strings.TrimSpace(StripANSI(raw))
	if line == "" {
		return
	}
	if r := []rune(line); len(r) > maxLogLineRunes {
		line = string(r[:maxLogLineRunes]) + "…"
	}
	w.log(line)
}

func (w *LineWriter) String() string {
	w.mu.Lock()
	defer w.mu.Unlock()
	s := w.all.String()
	if len(w.rest) > 0 {
		s += StripANSI(string(w.rest))
	}
	return StripANSI(s)
}

// StripANSI 去掉文本中的 ANSI 转义序列。
func StripANSI(s string) string {
	return reANSI.ReplaceAllString(s, "")
}

// RunCommand 执行命令并流式回传输出行，默认脱离父进程组与控制终端，避免子进程触发 SIGTTIN 挂起应用。
func RunCommand(ctx context.Context, log func(string), stdin string, name string, args ...string) (string, error) {
	return RunCommandOpts(ctx, log, stdin, true, name, args...)
}

// RunCommandOpts 执行外部命令；detachTTY 为 true 时创建独立会话并在取消时终止整棵子进程树。
func RunCommandOpts(ctx context.Context, log func(string), stdin string, detachTTY bool, name string, args ...string) (string, error) {
	w := NewLineWriter(log)
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Env = append(os.Environ(),
		"LC_ALL=C",
		"LANG=C",
		"TERM=dumb",
		"SUDO_ASKPASS=/usr/bin/false",
		"GIT_TERMINAL_PROMPT=0",
		"MOLE_NON_INTERACTIVE=1",
	)
	if detachTTY {
		cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
		cmd.Cancel = func() error {
			if cmd.Process != nil {
				return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
			}
			return nil
		}
	}
	cmd.Stdout = w
	cmd.Stderr = w
	cmd.WaitDelay = 5 * time.Second
	if stdin != "" {
		cmd.Stdin = strings.NewReader(stdin)
	}
	err := cmd.Run()
	return w.String(), err
}

// RunScript 用 bash 执行一段脚本（通过标准输入传入），并流式回传输出。
func RunScript(ctx context.Context, log func(string), script string) (string, error) {
	return RunCommand(ctx, log, script, "/bin/bash", "-s")
}
