package mole

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var reHumanSize = regexp.MustCompile(`^([0-9]+(?:\.[0-9]+)?)\s*(B|KB|MB|GB|TB)$`)

// HumanSizeToKB 把 "12.27GB"、"41.7 MB" 等文本转换为 KB。
func HumanSizeToKB(s string) (float64, bool) {
	s = strings.TrimSpace(s)
	s = strings.TrimSuffix(s, " dry")
	s = strings.TrimPrefix(s, "at least ")
	s = strings.TrimSpace(s)
	m := reHumanSize.FindStringSubmatch(strings.ToUpper(s))
	if m == nil {
		return 0, false
	}
	v, err := strconv.ParseFloat(m[1], 64)
	if err != nil {
		return 0, false
	}
	switch m[2] {
	case "B":
		return v / 1024, true
	case "KB":
		return v, true
	case "MB":
		return v * 1024, true
	case "GB":
		return v * 1024 * 1024, true
	case "TB":
		return v * 1024 * 1024 * 1024, true
	}
	return 0, false
}

// FormatKB 把 KB 数值格式化为界面显示的大小文本。
func FormatKB(kb float64) string {
	if kb <= 0 {
		return "0 KB"
	}
	switch {
	case kb >= 1024*1024*1024:
		return fmt.Sprintf("%.2f TB", kb/(1024*1024*1024))
	case kb >= 1024*1024:
		return fmt.Sprintf("%.2f GB", kb/(1024*1024))
	case kb >= 1024:
		return fmt.Sprintf("%.1f MB", kb/1024)
	default:
		return fmt.Sprintf("%.0f KB", kb)
	}
}

// FormatBytes 把字节数格式化为界面显示的大小文本。
func FormatBytes(b float64) string {
	return FormatKB(b / 1024)
}
