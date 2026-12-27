package app

import (
	"strconv"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/haigeek/MyMole/internal/mole"
)

func TestOptimizeTaskButtonsShareRightEdge(t *testing.T) {
	widths := []struct {
		width  int
		height int
	}{
		{width: 940, height: 620},
		{width: 1120, height: 760},
	}

	for _, size := range widths {
		t.Run(strconv.Itoa(size.width), func(t *testing.T) {
			a := newTestApp()
			a.applyOptimizeReport(&mole.OptimizeReport{
				Structured: true,
				Count:      3,
				Tasks: []mole.OptimizeTask{
					{Action: "cache_refresh", Name: "Cache Refresh", Details: []string{"Cache refreshed"}, Safe: true},
					{Action: "dock_refresh", Name: "Dock Refresh", Details: []string{"Dock refreshed"}, Safe: true},
					{Action: "font_cache_rebuild", Name: "Font Cache Rebuild", Details: []string{"Font cache rebuilt"}, Safe: true},
				},
				ScannedAt: time.Now(),
			})
			a.page.Set("optimize")

			tt := ui.NewTester(a.view, float32(size.width), float32(size.height))
			first, ok := tt.Find("执行 缓存刷新")
			if !ok {
				t.Fatalf("first task button missing, texts: %v", tt.Texts())
			}
			third, ok := tt.Find("执行 字体缓存重建")
			if !ok {
				t.Fatalf("third task button missing, texts: %v", tt.Texts())
			}

			firstRight := first.X + first.W
			thirdRight := third.X + third.W
			if firstRight != thirdRight {
				t.Errorf("task button right edges differ at width %d: first=%g third=%g (rects: %+v, %+v)", size.width, firstRight, thirdRight, first, third)
			}
		})
	}
}
