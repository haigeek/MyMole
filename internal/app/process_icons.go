package app

import (
	"context"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/haigeek/MyMole/internal/mole"
	"github.com/haigeek/MyMole/internal/platform"
	kit "github.com/haigeek/MyMole/internal/ui"
)

// 只在状态采集任务中更新。不同 PID 的辅助进程复用同一份应用图标。
type processIconCache map[string]*ui.Bitmap

func processBundle(path string) string {
	if !strings.HasPrefix(path, "/") {
		return ""
	}
	// 嵌套的 Helper.app 应使用外层应用的图标。
	if i := strings.Index(path, ".app/Contents/"); i >= 0 {
		return path[:i+4]
	}
	return ""
}

func (cache *processIconCache) load(ctx context.Context, list []mole.StatusProcess) {
	paths := make([]string, len(list))
	next := make(processIconCache)
	var missing []mole.AppInfo
	for i, p := range list {
		path := processBundle(platform.ProcessExecutable(p.PID))
		if path == "" {
			path = processBundle(p.Command)
		}
		if path == "" {
			continue
		}
		paths[i] = path
		if _, ok := next[path]; ok {
			continue
		}
		next[path] = (*cache)[path]
		if next[path] == nil {
			missing = append(missing, mole.AppInfo{Path: path})
		}
	}
	mole.ApplyAppIcons(ctx, missing)
	for _, app := range missing {
		next[app.Path] = app.Icon
	}
	for i, path := range paths {
		list[i].Icon = next[path]
	}
	*cache = next
}

var processIconStyle = s.Of(s.Width(18), s.Height(18), s.NoShrink(true), s.TextColor(kit.ColMuted))

func processIcon(p mole.StatusProcess) {
	if p.Icon != nil {
		ui.Image(p.Icon).Style(processIconStyle)
		return
	}
	icon := kit.IcoTerminal
	switch {
	case strings.Contains(p.Name, "WebKit"):
		icon = kit.IcoGlobe
	case p.Name == "WindowServer":
		icon = kit.IcoMonitor
	case strings.HasPrefix(p.Name, "com.apple.") || strings.HasSuffix(p.Name, "d"):
		icon = kit.IcoCPU
	}
	ui.Icon(icon).Style(processIconStyle)
}
