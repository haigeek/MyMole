package app

import (
	"bytes"
	"image/png"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/haigeek/MyMole/internal/mole"
)

func TestTrayTemplateAndAwake(t *testing.T) {
	img, err := png.Decode(bytes.NewReader(trayIconPNG()))
	if err != nil {
		t.Fatal(err)
	}
	pixels := 0
	for y := 0; y < img.Bounds().Dy(); y++ {
		for x := 0; x < img.Bounds().Dx(); x++ {
			r, g, b, a := img.At(x, y).RGBA()
			if a != 0 {
				pixels++
				if r+g+b != 0 {
					t.Fatal("菜单栏模板必须为单色")
				}
			}
		}
	}
	if pixels < 50 || pixels > 900 {
		t.Fatalf("模板有效像素数异常 %d", pixels)
	}
	a := newTestApp()
	menu := a.awakeMenu()
	for _, h := range []int{1, 2, 4, 8, 12, 0} {
		d := time.Duration(h) * time.Hour
		item := a.awake.choices[d]
		item.Click(item, nil)
		if !a.keepAwakeOn.Peek() || !item.IsChecked() || !a.awake.stop.IsEnabled() || a.awake.until.IsZero() != (h == 0) {
			t.Fatalf("常亮时长设置错误 %d", h)
		}
	}
	menu.Submenu[0].Click(menu.Submenu[0], nil)
	deadline := a.awake.until
	modes := menu.Submenu[len(menu.Submenu)-2].Submenu
	modes[1].Click(modes[1], nil)
	if !a.awake.systemOnly || !a.awake.until.Equal(deadline) {
		t.Fatal("切换模式时重置了到期时间")
	}
	a.page.Set("optimize")
	tt := ui.NewTester(a.view, 1120, 760)
	if !a.awake.until.Equal(deadline) {
		t.Fatal("打开优化页重置了倒计时")
	}
	if err := tt.Click("保持屏幕常亮"); err != nil {
		t.Fatal(err)
	}
	if a.keepAwakeOn.Peek() || a.awake.stop.IsEnabled() || !a.awake.until.IsZero() {
		t.Fatal("关闭开关没有同步菜单栏")
	}
}

func TestOverviewRetryOnlyOnFailure(t *testing.T) {
	a := newTestApp()
	a.status.data.Set(&mole.StatusReport{FetchedAt: time.Now(), HealthScore: 90})
	tt := ui.NewTester(a.view, 1120, 760)
	if tt.HasText("刷新") || tt.HasText("重试") {
		t.Fatal("概览常态不应显示刷新或重试")
	}
	a.status.job.Err.Set("读取失败")
	if !tt.HasText("重试") {
		t.Fatal("有旧快照时更新失败应允许重试")
	}
	a.status.data.Set(nil)
	if !tt.HasText("重试") {
		t.Fatal("首次读取失败应允许重试")
	}
}
