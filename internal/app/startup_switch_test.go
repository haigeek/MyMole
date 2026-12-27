package app

import (
	"reflect"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/haigeek/MyMole/internal/platform"
)

func TestStartupSwitchOfflineStateAndFiltering(t *testing.T) {
	a := newTestApp()
	initial := []platform.StartupItem{
		{
			Label: "com.example.enabled", Path: "/tmp/com.example.enabled.plist",
			Program: "/usr/bin/true", Scope: "user", Kind: "LaunchAgent",
			Enabled: true, CanToggle: true,
		},
		{
			Label: "com.example.disabled", Path: "/tmp/com.example.disabled.plist",
			Program: "/usr/bin/false", Scope: "user", Kind: "LaunchAgent",
			Enabled: false, CanToggle: true,
		},
	}
	a.uninstall.startupItems.Set(append([]platform.StartupItem(nil), initial...))
	a.page.Set("uninstall")

	tt := ui.NewTester(a.view, 1120, 760)
	if err := tt.Click("开机启动项"); err != nil {
		t.Fatalf("click startup tab: %v", err)
	}
	if !tt.HasText(initial[0].Label) || !tt.HasText(initial[1].Label) {
		t.Fatalf("startup items missing, texts: %v", tt.Texts())
	}
	if got := a.uninstall.startupItems.Peek(); !reflect.DeepEqual(got, initial) {
		t.Fatalf("opening startup tab changed state: got %#v, want %#v", got, initial)
	}

	// 筛选只改变显示内容，不应触发启动项状态写入。
	a.uninstall.startupQuery.Set("disabled")
	if !tt.HasText(initial[1].Label) || tt.HasText(initial[0].Label) {
		t.Fatalf("startup filter did not apply, texts: %v", tt.Texts())
	}
	if got := a.uninstall.startupItems.Peek(); !reflect.DeepEqual(got, initial) {
		t.Fatalf("filtering changed startup state: got %#v, want %#v", got, initial)
	}

	// 用户主动点击已禁用项后，只有该项状态更新。
	tt.Advance(time.Second)
	if err := tt.Click("切换启动项 " + initial[1].Label); err != nil {
		r, _ := tt.Find("切换启动项 " + initial[1].Label)
		t.Fatalf("click disabled startup switch at %+v: %v", r, err)
	}
	want := append([]platform.StartupItem(nil), initial...)
	want[1].Enabled = true
	if got := a.uninstall.startupItems.Peek(); !reflect.DeepEqual(got, want) {
		t.Fatalf("click did not update only the selected startup item: got %#v, want %#v", got, want)
	}

	// 搜索和离开后再返回启动项页签，状态仍以 startupItems 为准。
	a.uninstall.startupQuery.Set("")
	if !tt.HasText(initial[0].Label) || !tt.HasText(initial[1].Label) {
		t.Fatalf("clearing filter did not restore startup items, texts: %v", tt.Texts())
	}
	if err := tt.Click("已安装应用"); err != nil {
		t.Fatalf("click installed apps tab: %v", err)
	}
	if err := tt.Click("开机启动项"); err != nil {
		t.Fatalf("return to startup tab: %v", err)
	}
	if got := a.uninstall.startupItems.Peek(); !reflect.DeepEqual(got, want) {
		t.Fatalf("startup state was not preserved after returning: got %#v, want %#v", got, want)
	}

	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("signals read once outside bindings: %v", u)
	}
}
