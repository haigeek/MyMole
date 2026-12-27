package mole

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/haigeek/MyMole/internal/platform"
)

// 仅加载测试目录内的替身。模拟引擎只会移动当前测试创建的空目录。
func fakeUninstallEngine(t *testing.T) (*Mole, func(string) AppInfo) {
	t.Helper()
	root := t.TempDir()
	t.Setenv("MYMOLE_TEST_ROOT", root)
	bin := filepath.Join(root, "bin")
	if err := os.Mkdir(bin, 0700); err != nil {
		t.Fatal(err)
	}
	const fixture = `set -euo pipefail
batch_uninstall_applications() {
    for record in "${selected_apps[@]}"; do
        case "$record" in *'|Admin|'*) echo 'Admin access denied'; return 1;; esac
    done
    for record in "${selected_apps[@]}"; do
        IFS='|' read -r _ path name _ <<< "$record"
        [[ "$path" == "$MYMOLE_TEST_ROOT/$name.app" ]] || exit 9
        case "$name" in
          Busy) echo 'Failed: Busy is still running'; continue ;;
          Broken) echo 'unexpected error' >&2; exit 7 ;;
          Silent) continue ;;
          Slow) (sleep 2 >/dev/null 2>&1; :) & disown $! ;;
        esac
        /bin/mv "$path" "$path.moved"
        echo "Removed 1 app: $name"
    done
}
`
	for _, name := range []string{"clean.sh", "uninstall.sh"} {
		if err := os.WriteFile(filepath.Join(bin, name), []byte(fixture), 0600); err != nil {
			t.Fatal(err)
		}
	}
	return &Mole{Harness: root, Libexec: root}, func(name string) AppInfo {
		path := filepath.Join(root, name+".app")
		if err := os.Mkdir(path, 0700); err != nil {
			t.Fatal(err)
		}
		return AppInfo{Name: name, Path: path, BundleID: "test.fake"}
	}
}

func TestUninstallChildDoesNotHoldPipe(t *testing.T) {
	m, create := fakeUninstallEngine(t)
	app := create("Slow")
	cmd := exec.CommandContext(t.Context(), "/bin/bash", "-s")
	cmd.Stdin = strings.NewReader(m.UninstallScript([]AppInfo{app}, false))
	cmd.WaitDelay = 300 * time.Millisecond
	out, err := cmd.CombinedOutput()
	if err != nil || !strings.Contains(string(out), "Removed 1 app") {
		t.Fatalf("%v: %s", err, out)
	}
}

func TestUninstallVerifiedOutcomes(t *testing.T) {
	m, create := fakeUninstallEngine(t)
	removed := create("测试 App's $HOME `echo foo`")
	remaining := create("Silent")
	apps := []AppInfo{removed, remaining}
	result, err := m.UninstallApps(t.Context(), nil, apps, false)
	if err == nil || !strings.Contains(err.Error(), "Silent") || !result.Removed[removed.Path] || result.Removed[remaining.Path] {
		t.Fatalf("不能仅根据退出码判断结果 %+v %v", result, err)
	}
	if _, err := CheckUninstallOutcome(apps[:1], "", exec.ErrWaitDelay); err != nil {
		t.Fatalf("已移除的应用不应报告管道超时 %v", err)
	}
	if _, err := CheckUninstallOutcome(apps, "", exec.ErrWaitDelay); err == nil {
		t.Fatal("部分应用仍在磁盘上")
	}
	if _, err := CheckUninstallOutcome(apps[:1], "", context.Canceled); !errors.Is(err, context.Canceled) {
		t.Fatal("不能忽略真实的操作中断")
	}
	if _, err := CheckUninstallOutcome(apps[:1], "@@MYMOLE_UNINSTALL@@|0|7\n", nil); err == nil {
		t.Fatal("不得掩盖卸载后的残留清理错误")
	}
}

func TestUninstallMixedBatchScript(t *testing.T) {
	m, create := fakeUninstallEngine(t)
	apps := []AppInfo{create("Admin"), create("Demo"), create("Busy"), create("Broken"), create("Last")}
	out, err := platform.RunScript(t.Context(), nil, m.UninstallScript(apps, false))
	if err != nil {
		t.Fatal(err)
	}
	for _, output := range []string{out, strings.ReplaceAll(out, "\n", "\r")} {
		result, failure := CheckUninstallOutcome(apps, output, nil)
		if failure == nil || !strings.Contains(failure.Error(), "3 个未卸载") || !strings.Contains(failure.Error(), "Busy（仍在运行）") || !strings.Contains(failure.Error(), "退出码 7") {
			t.Fatalf("未准确报告失败项 %v", failure)
		}
		if len(result.Admin) != 1 || result.Admin[0].Name != "Admin" || len(result.Removed) != 2 {
			t.Fatalf("错误的重试或成功项 %+v", result)
		}
	}
	for _, text := range []string{"Admin access denied", "Removed 1 app: Demo", "Failed: Busy", "unexpected error", "Removed 1 app: Last"} {
		if !strings.Contains(out, text) {
			t.Fatalf("丢失结果 %q: %v %q", text, err, out)
		}
	}
	for _, i := range []int{1, 4} {
		if _, err := os.Lstat(apps[i].Path); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("未继续处理 %s", apps[i].Name)
		}
	}
}
