package mole

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/haigeek/MyMole/internal/platform"
)

// AppInfo 描述一个已安装的应用。
type AppInfo struct {
	Name     string
	Path     string
	BundleID string
	Version  string
	SizeKB   float64
	// Icon 是应用的真实图标（可能为 nil，此时界面显示首字母占位）。
	Icon *ui.Bitmap
}

// ScanApps 扫描 /Applications 与 ~/Applications 下的应用，读取名称、版本、体积与图标。
func ScanApps(ctx context.Context, log func(string)) ([]AppInfo, error) {
	dirs := []string{"/Applications"}
	if home, err := os.UserHomeDir(); err == nil {
		dirs = append(dirs, filepath.Join(home, "Applications"))
	}
	var paths []string
	for _, dir := range dirs {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, e := range entries {
			name := e.Name()
			if !strings.HasSuffix(strings.ToLower(name), ".app") {
				continue
			}
			paths = append(paths, filepath.Join(dir, name))
		}
	}

	apps := make([]AppInfo, len(paths))
	sem := make(chan struct{}, 6)
	var wg sync.WaitGroup
	for i, p := range paths {
		wg.Add(1)
		go func(i int, p string) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			a := AppInfo{Name: strings.TrimSuffix(filepath.Base(p), ".app"), Path: p}
			if id, name, ver := readAppPlist(ctx, p); true {
				if name != "" {
					a.Name = name
				}
				a.BundleID = id
				a.Version = ver
			}
			a.SizeKB = DirSizeKB(ctx, p)
			apps[i] = a
		}(i, p)
	}
	wg.Wait()

	// 批量提取应用图标（带缓存），并解码为位图
	ApplyAppIcons(ctx, apps)

	sort.SliceStable(apps, func(i, j int) bool {
		if apps[i].SizeKB != apps[j].SizeKB {
			return apps[i].SizeKB > apps[j].SizeKB
		}
		return apps[i].Name < apps[j].Name
	})
	if log != nil {
		log(fmt.Sprintf("共发现 %d 个应用", len(apps)))
	}
	return apps, nil
}

// readAppPlist 通过 plutil 读取 Info.plist 中的 Bundle ID、显示名与版本。
func readAppPlist(ctx context.Context, appPath string) (id, name, version string) {
	plist := filepath.Join(appPath, "Contents", "Info.plist")
	if _, err := os.Stat(plist); err != nil {
		return "", "", ""
	}
	cmd := exec.CommandContext(ctx, "/usr/bin/plutil", "-convert", "json", "-o", "-", plist)
	out, err := cmd.Output()
	if err != nil {
		return "", "", ""
	}
	var info map[string]any
	if err := json.Unmarshal(out, &info); err != nil {
		return "", "", ""
	}
	str := func(keys ...string) string {
		for _, k := range keys {
			if v, ok := info[k].(string); ok && v != "" {
				return v
			}
		}
		return ""
	}
	return str("CFBundleIdentifier"), str("CFBundleDisplayName", "CFBundleName"), str("CFBundleShortVersionString", "CFBundleVersion")
}

// DirSizeKB 使用 du 计算应用包或目录占用的磁盘空间（KB）。
func DirSizeKB(ctx context.Context, path string) float64 {
	out, err := exec.CommandContext(ctx, "/usr/bin/du", "-sk", path).Output()
	if err != nil {
		return 0
	}
	fields := strings.Fields(string(out))
	if len(fields) == 0 {
		return 0
	}
	v, _ := strconv.ParseFloat(fields[0], 64)
	return v
}

// appIconPath 返回某应用的图标缓存路径。
func appIconPath(appPath string) string {
	sum := sha1.Sum([]byte(appPath))
	return filepath.Join(platform.AppSupportDir(), "icons", hex.EncodeToString(sum[:8])+".png")
}

// ApplyAppIcons 优先从磁盘缓存读取应用图标（纯后台读盘解码，不占用主线程）；
// 仅对未命中的图标串行调用 mygo.Shell.FileIcon 并间隔让出主线程，避免 AppKit 事件循环卡死。
func ApplyAppIcons(ctx context.Context, apps []AppInfo) {
	if len(apps) == 0 {
		return
	}
	iconDir := filepath.Join(platform.AppSupportDir(), "icons")
	_ = os.MkdirAll(iconDir, 0o755)

	// 1. 识别缓存未命中或已过期的应用
	var staleIdx []int
	for i := range apps {
		dest := appIconPath(apps[i].Path)
		iconMtime := int64(0)
		if info, err := os.Stat(dest); err == nil {
			iconMtime = info.ModTime().Unix()
		}
		appMtime := int64(0)
		if info, err := os.Stat(apps[i].Path); err == nil {
			appMtime = info.ModTime().Unix()
		}
		if iconMtime > 0 && iconMtime >= appMtime {
			continue
		}
		staleIdx = append(staleIdx, i)
	}

	// 2. 串行导出未命中图标并让出主线程（FileIcon 内部会在主线程绘制 NSImage）
	for _, i := range staleIdx {
		if ctx.Err() != nil {
			return
		}
		data, err := mygo.Shell.FileIcon(apps[i].Path, 128)
		if err == nil && len(data) > 0 {
			_ = os.WriteFile(appIconPath(apps[i].Path), data, 0o644)
			if bmp, decErr := ui.DecodeBitmapScaled(data, 128); decErr == nil {
				apps[i].Icon = bmp
			}
		}
		time.Sleep(12 * time.Millisecond)
	}

	// 3. 并发解码已命中缓存的 PNG（不经过主线程）
	var wg sync.WaitGroup
	sem := make(chan struct{}, 6)
	for i := range apps {
		if apps[i].Icon != nil {
			continue
		}
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			if ctx.Err() != nil {
				return
			}
			sem <- struct{}{}
			defer func() { <-sem }()
			data, err := os.ReadFile(appIconPath(apps[i].Path))
			if err != nil {
				return
			}
			if bmp, err := ui.DecodeBitmapScaled(data, 128); err == nil {
				apps[i].Icon = bmp
			}
		}(i)
	}
	wg.Wait()
}
