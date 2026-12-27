//go:build trayintegration

package app

import (
	"os"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/apptest"
	"github.com/egoist/mygo/ui"
)

// 独立启动 MyGo 的模拟桌面，不修改真实的系统电源状态。
func TestMain(m *testing.M) { os.Exit(apptest.Run(m)) }

func TestTrayDesktop(t *testing.T) {
	a := newTestApp()
	var err error
	mygo.RunOnMain(func() {
		a.mainWindow = mygo.NewWindow(mygo.WindowOptions{Title: "MyMole", Width: 1120, Height: 760, Content: ui.View(a.view)})
		err = a.installTray()
	})
	if err != nil {
		t.Fatal(err)
	}
	w := a.mainWindow
	w.Close()
	if w.IsVisible() {
		t.Fatal("关闭按钮没有隐藏窗口")
	}
	mygo.RunOnMain(func() {
		a.toggleStatusPanel()
		if a.panel == nil || !a.panel.IsVisible() || w.IsVisible() {
			t.Error("左键面板应独立于隐藏的主窗口")
			return
		}
		a.openTrayTools(&ejectMenu{app: a})
		if a.panel != nil || a.trayMenu == nil || len(a.trayMenu.Items()) == 0 {
			t.Error("右键应关闭面板并保留工具菜单")
			return
		}
		a.toggleStatusPanel()
		if a.panel == nil || !a.panel.IsVisible() {
			t.Error("右键后不能再打开状态面板")
			return
		}
		a.toggleStatusPanel()
		if a.panel != nil || w.IsVisible() {
			t.Error("再次点击应仅关闭面板")
		}
	})
	mygo.RunOnMain(func() { a.showMain("clean") })
	var open bool
	for i := 0; i < 50; i++ {
		mygo.RunOnMain(func() { open = w.IsVisible() && a.page.Peek() == "clean" })
		if open {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if !open {
		t.Fatal("菜单栏未能重新打开清理页面")
	}
	mygo.RunOnMain(func() { a.offline = false; a.setAwake(true, 40*time.Millisecond); a.setAwake(true, 0) })
	time.Sleep(100 * time.Millisecond)
	mygo.RunOnMain(func() {
		if !a.keepAwakeOn.Peek() {
			t.Error("旧定时器提前关闭了不限时常亮")
		}
		a.setAwake(true, 40*time.Millisecond)
	})
	var ended bool
	for i := 0; i < 50; i++ {
		mygo.RunOnMain(func() { ended = !a.keepAwakeOn.Peek() && a.keepAwakeRelease == nil })
		if ended {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if !ended {
		t.Fatal("定时结束后没有释放电源断言")
	}
}
