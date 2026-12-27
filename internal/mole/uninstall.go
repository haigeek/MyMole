package mole

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/haigeek/MyMole/internal/platform"
)

// ResidualFile 描述卸载预览时发现的一个关联残留文件或目录。
type ResidualFile struct {
	Path     string
	SizeKB   float64
	IsSystem bool
}

// UninstallScript 生成调用 mole 卸载引擎的脚本。
func (m *Mole) UninstallScript(apps []AppInfo, dry bool) string {
	return m.UninstallScriptMode(apps, dry, false)
}

// UninstallScriptMode 按指定模式（dry-run / 管理员提权）生成卸载脚本。
func (m *Mole) UninstallScriptMode(apps []AppInfo, dry, elevated bool) string {
	var b strings.Builder
	b.WriteString(`set -e
export LC_ALL=C LANG=C
__mymole_one() {
    local index="$1" entry="$2" path="$3" rc=0
    if [[ ! -e "$path" && ! -L "$path" ]]; then
        printf '\n@@MYMOLE_UNINSTALL@@|%s|66\n' "$index"
        return
    fi
    __mymole_uout=$(/usr/bin/mktemp "${TMPDIR:-/tmp}/mymole-uninstall.XXXXXX")
    trap '/bin/rm -f "$__mymole_uout"' EXIT
    /bin/bash -c '
        set -e
`)
	if !elevated {
		b.WriteString("        export MOLE_TEST_NO_AUTH=1\n        sudo() { return 1; }\n")
	}
	b.WriteString(`        source "$1"
        selected_apps=("$2")
`)
	if dry {
		b.WriteString("        export MOLE_DRY_RUN=1\n")
	} else {
		b.WriteString("        export MOLE_DRY_RUN=0\n")
	}
	// 在启动独立 Bash 前重定向输出，避免 Dock 刷新进程继承 Go 的管道。
	// 外层脚本在子进程失败时也要回传日志并继续处理下一项。
	b.WriteString(`        batch_uninstall_applications
    ' mymole "$__mymole_engine" "$entry" </dev/null >"$__mymole_uout" 2>&1 || rc=$?
    /bin/cat "$__mymole_uout"
    /bin/rm -f "$__mymole_uout"
    trap - EXIT
    printf '\n@@MYMOLE_UNINSTALL@@|%s|%s\n' "$index" "$rc"
}
`)
	if elevated {
		if home, err := os.UserHomeDir(); err == nil && home != "" {
			fmt.Fprintf(&b, "export HOME=%s\n", bashLiteral(home))
		}
	}
	fmt.Fprintf(&b, "__mymole_engine=%s\n", bashLiteral(filepath.Join(m.Harness, "bin", "uninstall.sh")))
	// Mole 在整批执行前检查权限，逐项调用避免受限应用阻塞其他应用。
	for i, a := range apps {
		if strings.ContainsAny(a.Path+a.Name+a.BundleID, "|\r\n\x00") {
			fmt.Fprintf(&b, "echo '@@MYMOLE_UNINSTALL@@|%d|65'\n", i)
			continue
		}
		entry := fmt.Sprintf("0|%s|%s|%s|%s|-|%d", a.Path, a.Name, a.BundleID, FormatKB(a.SizeKB), int64(a.SizeKB))
		fmt.Fprintf(&b, "__mymole_one %d %s %s\n", i, bashLiteral(entry), bashLiteral(a.Path))
	}
	return b.String()
}

// InspectAppResiduals 调用 mole 的残留查找函数预览某应用的关联残留文件。
func (m *Mole) InspectAppResiduals(ctx context.Context, app AppInfo) ([]ResidualFile, error) {
	if err := m.EnsureHarness(); err != nil {
		return nil, fmt.Errorf("mole 安装不完整：%w", err)
	}
	var b strings.Builder
	b.WriteString("export LC_ALL=C LANG=C\n")
	fmt.Fprintf(&b, "source %s\n", bashLiteral(filepath.Join(m.Harness, "bin", "uninstall.sh")))
	b.WriteString("set +e\n")
	fmt.Fprintf(&b, "if declare -F find_app_files >/dev/null 2>&1; then find_app_files %s %s | sed 's/^/U|/'; fi\n", bashLiteral(app.BundleID), bashLiteral(app.Name))
	fmt.Fprintf(&b, "if declare -F find_app_system_files >/dev/null 2>&1; then find_app_system_files %s %s | sed 's/^/S|/'; fi\n", bashLiteral(app.BundleID), bashLiteral(app.Name))
	out, err := platform.RunScript(ctx, nil, b.String())
	if err != nil && strings.TrimSpace(out) == "" {
		return nil, fmt.Errorf("扫描残留失败: %w", err)
	}
	seen := map[string]bool{app.Path: true}
	var files []ResidualFile
	// 应用本体放在第一行便于展示总计
	files = append(files, ResidualFile{Path: app.Path, SizeKB: app.SizeKB, IsSystem: false})
	for _, raw := range strings.Split(out, "\n") {
		line := strings.TrimSpace(raw)
		if !strings.HasPrefix(line, "U|") && !strings.HasPrefix(line, "S|") {
			continue
		}
		isSys := strings.HasPrefix(line, "S|")
		p := strings.TrimSpace(line[2:])
		if p == "" || seen[p] {
			continue
		}
		if _, err := os.Lstat(p); err != nil {
			continue
		}
		seen[p] = true
		files = append(files, ResidualFile{
			Path:     p,
			SizeKB:   DirSizeKB(ctx, p),
			IsSystem: isSys,
		})
	}
	return files, nil
}

// UninstallResult 汇总一次卸载后核对的成功项与需要管理员重试的项。
type UninstallResult struct {
	Removed map[string]bool
	Admin   []AppInfo
}

var uninstallMarker = regexp.MustCompile(`(?m)^@@MYMOLE_UNINSTALL@@\|([0-9]+)\|([0-9]+)$`)

// CheckUninstallOutcome 依据磁盘实际存在状态和标记输出核对每个应用的卸载结果。
func CheckUninstallOutcome(apps []AppInfo, out string, runErr error) (UninstallResult, error) {
	res := UninstallResult{Removed: make(map[string]bool)}
	// osascript 会把换行转换为回车。每个标记前的日志仅属于该应用。
	out = strings.ReplaceAll(out, "\r", "\n")
	markers := uninstallMarker.FindAllStringSubmatchIndex(out, -1)
	var failed []string
	var warning bool
	start := 0
	for i, app := range apps {
		code, detail := -1, ""
		if i < len(markers) {
			p := markers[i]
			if out[p[2]:p[3]] == strconv.Itoa(i) {
				code, _ = strconv.Atoi(out[p[4]:p[5]])
				detail = strings.ToLower(out[start:p[0]])
			}
			start = p[1]
		}
		_, statErr := os.Lstat(app.Path)
		if errors.Is(statErr, os.ErrNotExist) {
			res.Removed[app.Path] = true
			if code > 0 || strings.Contains(detail, "uninstall incomplete") {
				warning = true
			}
			continue
		}
		reason := "未能移除"
		switch {
		case code == 65:
			reason = "名称或路径含不支持的字符"
		case code == -1:
			reason = "未完成"
		case strings.Contains(detail, "admin access denied"), strings.Contains(detail, "permission denied"), strings.Contains(detail, "try with sudo"), strings.Contains(detail, "parent directory not writable"):
			reason = "需要管理员权限"
			if statErr == nil {
				res.Admin = append(res.Admin, app)
			}
		case strings.Contains(detail, "still running"):
			reason = "仍在运行"
		case strings.Contains(detail, "brew uninstall failed"):
			reason = "Homebrew 卸载失败"
		case statErr != nil:
			reason = "无法确认应用状态"
		case code != 0:
			reason = fmt.Sprintf("卸载脚本退出码 %d", code)
		}
		failed = append(failed, app.Name+"（"+reason+"）")
	}
	// WaitDelay 表示进程正常退出；只有所有应用都已消失才可视为成功。
	if runErr != nil && !errors.Is(runErr, exec.ErrWaitDelay) {
		return res, fmt.Errorf("卸载中断：%w", runErr)
	}
	if len(failed) > 0 {
		return res, fmt.Errorf("%d 个未卸载：%s", len(failed), strings.Join(failed, "、"))
	}
	if warning {
		return res, errors.New("应用已移除，部分残留文件可能未清理，请查看日志")
	}
	return res, nil
}

// UninstallApps 独立执行每个应用的卸载，管理员模式仍只发起一次 macOS 授权。
func (m *Mole) UninstallApps(ctx context.Context, log func(string), apps []AppInfo, elevated bool) (UninstallResult, error) {
	if err := m.EnsureHarness(); err != nil {
		return UninstallResult{}, fmt.Errorf("内置 Mole 不可用：%w", err)
	}
	timeout := time.Duration(max(1, len(apps))) * 2 * time.Minute
	run := platform.RunScript
	if elevated {
		run = platform.RunElevatedScript
		timeout += time.Minute
	}
	uCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	out, err := run(uCtx, func(line string) {
		if log != nil && !strings.HasPrefix(line, "@@MYMOLE_UNINSTALL@@|") {
			log(line)
		}
	}, m.UninstallScriptMode(apps, false, elevated))
	if uCtx.Err() != nil {
		err = uCtx.Err()
	}
	return CheckUninstallOutcome(apps, out, err)
}
