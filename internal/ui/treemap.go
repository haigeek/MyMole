package ui

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TreemapEntry 描述矩形树输入的单个条目。
type TreemapEntry struct {
	Name  string
	Path  string
	Size  int64
	IsDir bool
}

// TreemapTile 是磁盘分析矩形树中的一个分块。
type TreemapTile struct {
	Label   string
	Path    string
	Size    int64
	Percent float64
	Color   s.Color
	IsDir   bool
	IsOther bool
	Count   int
}

// TreemapCallbacks 定义可交互矩形树的格式化与交互回调。
type TreemapCallbacks struct {
	FormatSize func(float64) string
	OnDrill    func(path string)
	OnReveal   func(path string)
	OnPreview  func(path string)
	OnTrash    func(tile TreemapTile)
}

// BuildTreemapTiles 把分析结果整理为矩形树分块：前 5 大条目 + 其余合并。
func BuildTreemapTiles(totalSize int64, entries []TreemapEntry) []TreemapTile {
	return BuildTreemapTilesMax(totalSize, entries, 6)
}

// BuildTreemapTilesMax 把分析结果整理为最多 maxTiles 个矩形树分块。
func BuildTreemapTilesMax(totalSize int64, entries []TreemapEntry, maxTiles int) []TreemapTile {
	if totalSize <= 0 || maxTiles < 2 {
		return nil
	}
	var items []TreemapEntry
	for _, e := range entries {
		if e.Size > 0 {
			items = append(items, e)
		}
	}
	if len(items) == 0 {
		return nil
	}
	var tiles []TreemapTile
	var rest int64
	restCount := 0
	for i, e := range items {
		if i < maxTiles-1 {
			tiles = append(tiles, TreemapTile{
				Label:   e.Name,
				Path:    e.Path,
				Size:    e.Size,
				Percent: float64(e.Size) * 100 / float64(totalSize),
				IsDir:   e.IsDir,
				Color:   TreemapColors[len(tiles)%len(TreemapColors)],
			})
		} else {
			rest += e.Size
			restCount++
		}
	}
	if restCount > 0 {
		tiles = append(tiles, TreemapTile{
			Label:   fmt.Sprintf("其他 %d 项", restCount),
			Size:    rest,
			Percent: float64(rest) * 100 / float64(totalSize),
			Color:   TreemapColors[len(tiles)%len(TreemapColors)],
			IsOther: true,
			Count:   restCount,
		})
	}
	return tiles
}

// DrawInteractiveTreemap 绘制可交互的响应式矩形树（支持点击下钻、悬停提示与右键菜单）。
func DrawInteractiveTreemap(totalSize int64, entries []TreemapEntry, cb TreemapCallbacks) []TreemapTile {
	tiles := BuildTreemapTilesMax(totalSize, entries, 10)
	if len(tiles) == 0 {
		return nil
	}
	ui.Box().Style(s.Width(s.Fill), s.Height(256)).Children(func() {
		tmNode(tiles, true, 1, cb)
	})
	return tiles
}

// tmNode 递归布局一组分块。
func tmNode(tiles []TreemapTile, horizontal bool, grow float32, cb TreemapCallbacks) {
	if len(tiles) == 1 {
		tmTileView(tiles[0], grow, cb)
		return
	}
	total := int64(0)
	for _, t := range tiles {
		total += t.Size
	}
	acc := int64(0)
	split := 1
	for i, t := range tiles {
		acc += t.Size
		if i > 0 && acc*2 >= total {
			split = i + 1
			break
		}
	}
	if split >= len(tiles) {
		split = len(tiles) - 1
	}
	if split < 1 {
		split = 1
	}
	left, right := tiles[:split], tiles[split:]
	var lw, rw int64
	for _, t := range left {
		lw += t.Size
	}
	for _, t := range right {
		rw += t.Size
	}
	if lw <= 0 {
		lw = 1
	}
	if rw <= 0 {
		rw = 1
	}
	dir := s.Direction(s.Vertical)
	if horizontal {
		dir = s.Direction(s.Horizontal)
	}
	ui.Box().Style(dir, s.Gap(3), s.Grow(grow), s.Basis(0), s.MinWidth(0), s.MinHeight(0)).Children(func() {
		tmNode(left, !horizontal, float32(lw), cb)
		tmNode(right, !horizontal, float32(rw), cb)
	})
}

// tmTileView 渲染单个可交互矩形树分块（左上对齐排版，信息清晰不挤压）。
func tmTileView(t TreemapTile, grow float32, cb TreemapCallbacks) {
	formatSize := cb.FormatSize
	if formatSize == nil {
		formatSize = func(b float64) string { return fmt.Sprintf("%.0f B", b) }
	}
	tip := fmt.Sprintf("%s · %s (%.1f%%)", t.Label, formatSize(float64(t.Size)), t.Percent)
	el := ui.Column().Style(
		s.Grow(grow), s.Basis(0), s.MinWidth(0), s.MinHeight(0),
		s.Background(t.Color), s.Radius(4), s.Overflow(s.Clip),
		s.Align(s.Start), s.Justify(s.Start), s.Gap(3), s.Padding(8, 10),
		s.BorderWidth(1), s.BorderColor(s.Transparent),
		s.Hover(s.BorderColor(ColTileText.Alpha(0.45))),
		TransitionColors,
	).Tooltip(tip)

	if !t.IsOther && t.Path != "" {
		if t.IsDir && cb.OnDrill != nil {
			el = el.Style(s.Cursor(s.CursorPointer)).OnClick(func() {
				cb.OnDrill(t.Path)
			})
		}
		el = el.ContextMenu(func(m *ui.Menu) {
			if t.IsDir && cb.OnDrill != nil {
				m.Item("进入目录").OnClick(func() { cb.OnDrill(t.Path) })
			}
			if cb.OnReveal != nil {
				m.Item("在 Finder 中显示").OnClick(func() { cb.OnReveal(t.Path) })
			}
			if !t.IsDir && cb.OnPreview != nil {
				m.Item("快速查看").OnClick(func() { cb.OnPreview(t.Path) })
			}
			if cb.OnTrash != nil {
				m.Separator()
				m.Item("移入废纸篓").Danger().OnClick(func() { cb.OnTrash(t) })
			}
		})
	}

	el.Children(func() {
		ui.Row().Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(5), s.MinWidth(0), s.Width(s.Fill)).Children(func() {
			icon := IcoFile
			if t.IsDir || t.IsOther {
				icon = IcoFolder
			}
			ui.Icon(icon).Style(s.Width(12.5), s.Height(12.5), s.TextColor(ColTileText.Alpha(0.72)), s.NoShrink(true))
			ui.Text(t.Label).Style(s.FontSize(12.5), s.FontWeight(s.Medium), s.TextColor(ColTileText), s.SingleLine(true), s.Grow(1), s.MinWidth(0))
		})
		ui.Text(fmt.Sprintf("%s · %.1f%%", formatSize(float64(t.Size)), t.Percent)).
			Style(s.FontSize(11), s.TextColor(ColTileText.Alpha(0.75)), s.SingleLine(true), Tnum)
	})
}
