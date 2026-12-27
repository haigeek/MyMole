package main

import (
	_ "embed"

	"github.com/haigeek/MyMole/internal/app"
)

//go:embed resources/icon.png
var appIconPNG []byte

func main() {
	app.Run(appIconPNG)
}
