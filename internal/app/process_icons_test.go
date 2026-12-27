package app

import (
	"bytes"
	"context"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/haigeek/MyMole/internal/mole"
	"github.com/haigeek/MyMole/internal/platform"
)

func TestProcessIconResolution(t *testing.T) {
	if runtime.GOOS == "darwin" {
		if path := platform.ProcessExecutable(os.Getpid()); !filepath.IsAbs(path) {
			t.Fatalf("当前进程路径未解析 %q", path)
		}
	}
	if platform.ProcessExecutable(0) != "" {
		t.Fatal("无效 PID 应返回空路径")
	}
	const bundle = "/Applications/Example Studio.app"
	command := bundle + "/Contents/Frameworks/Helper.app/Contents/MacOS/Helper"
	if processBundle(command) != bundle || processBundle("/usr/sbin/coreaudiod") != "" {
		t.Fatal("应用与系统服务的图标路径识别错误")
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 4, 4))); err != nil {
		t.Fatal(err)
	}
	bitmap, err := ui.DecodeBitmapScaled(buf.Bytes(), 64)
	if err != nil {
		t.Fatal(err)
	}
	cache := processIconCache{bundle: bitmap}
	list := []mole.StatusProcess{{Command: command}, {Command: bundle + "/Contents/MacOS/Studio"}, {Name: "WindowServer"}}
	cache.load(context.Background(), list)
	if list[0].Icon != bitmap || list[1].Icon != bitmap || list[2].Icon != nil {
		t.Fatal("辅助进程与宿主应用应复用缓存图标，系统服务应使用备用图标")
	}
}
