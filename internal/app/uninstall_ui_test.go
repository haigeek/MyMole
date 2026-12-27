package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/haigeek/MyMole/internal/mole"
)

func TestUninstallPartialFailureAndAdminRetry(t *testing.T) {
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
	m := &mole.Mole{Harness: root, Libexec: root}
	create := func(name string) mole.AppInfo {
		path := filepath.Join(root, name+".app")
		if err := os.Mkdir(path, 0700); err != nil {
			t.Fatal(err)
		}
		return mole.AppInfo{Name: name, Path: path, BundleID: "test.fake"}
	}
	apps := []mole.AppInfo{create("First"), create("Admin"), create("Busy"), create("Last")}
	var lines []string
	result, err := m.UninstallApps(t.Context(), func(line string) { lines = append(lines, line) }, apps, false)
	if err == nil || strings.Contains(strings.Join(lines, " "), "@@MYMOLE") {
		t.Fatalf("卸载结果或日志异常 %v %v", err, lines)
	}
	a := newTestApp()
	a.uninstall.apps.Set(apps)
	for _, app := range apps {
		a.selectedAppSig(app.Path).Set(true)
	}
	a.page.Set("uninstall")
	tt := ui.NewTester(a.view, 940, 620)
	a.finishUninstall(a.mainUI, result, err)
	tt.Frame()
	if len(a.uninstall.apps.Peek()) != 2 || len(a.selectedApps()) != 2 || !tt.HasText("使用管理员权限重试") || !containsAnyText(tt.Texts(), "上次卸载：2 个应用") {
		t.Fatalf("列表和重试操作未正确刷新 %v", tt.Texts())
	}
	if err := tt.Click("使用管理员权限重试"); err != nil {
		t.Fatal(err)
	}
	if !a.confirmOpen.Peek() || !strings.HasSuffix(a.confirmMessage.Peek(), "：Admin") {
		t.Fatalf("重试范围错误 %q", a.confirmMessage.Peek())
	}
	if err := tt.Click("取消"); err != nil {
		t.Fatal(err)
	}
}
