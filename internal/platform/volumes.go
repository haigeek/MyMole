package platform

import (
	"path/filepath"
	"regexp"
	"strings"
)

// PD 的共享盘可能显示为普通 FUSE 卷，同时识别盘符前缀和文件系统类型。
// 保留名称仅含 Windows 的真实外接盘和 SMB 共享。
var parallelsDrive = regexp.MustCompile(`(?i)^\[[a-z]\]\s*windows(?:\b|[0-9])`)

// HiddenVolume 判断挂载卷是否应从列表和快捷入口中隐藏。
func HiddenVolume(mount, fsType, source string) bool {
	name := filepath.Base(mount)
	if parallelsDrive.MatchString(name) || strings.HasSuffix(strings.ToLower(name), ".hidden") {
		return true
	}
	for _, id := range []string{fsType, source} {
		id = strings.ToLower(strings.TrimPrefix(id, "/dev/"))
		if strings.HasPrefix(id, "prl_fs") || strings.HasPrefix(id, "prlfs") || strings.HasPrefix(id, "prl_fuse") || strings.HasPrefix(id, "parallels") {
			return true
		}
	}
	return false
}
