package app

import (
	"bytes"
	"image/color"
	"image/png"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	kit "github.com/haigeek/MyMole/internal/ui"
)

// 共用侧栏的矢量线稿，交给 macOS 根据菜单栏背景着色。
func templatePNG(icon *ui.SVG, size int) []byte {
	var out bytes.Buffer
	if err := png.Encode(&out, icon.Image(size, size, color.Black)); err != nil {
		return nil
	}
	return out.Bytes()
}

func trayIconPNG() []byte { return templatePNG(kit.IcoBrand, 36) }

func trayMenuIcon(icon *ui.SVG) *mygo.MenuIcon {
	image, _ := mygo.NewMenuIcon(templatePNG(icon, 32), true)
	return image
}
