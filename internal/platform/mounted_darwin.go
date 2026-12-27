//go:build darwin

package platform

import (
	"bytes"
	"regexp"
	"strings"

	"golang.org/x/sys/unix"
)

// MountedLocalVolumes 返回 /Volumes 下可浏览的本地磁盘卷挂载点及其设备路径。
func MountedLocalVolumes() (map[string]string, error) {
	return MountedVolumes(true)
}

// MountedVolumes 返回 /Volumes 下可浏览的卷。
// 磁盘分析允许可浏览的网络共享，弹出菜单只接收本地磁盘设备。
func MountedVolumes(localOnly bool) (map[string]string, error) {
	count, err := unix.Getfsstat(nil, unix.MNT_NOWAIT)
	if err != nil {
		return nil, err
	}
	if count == 0 {
		return nil, nil
	}

	stats := make([]unix.Statfs_t, count)
	n, err := unix.Getfsstat(stats, unix.MNT_NOWAIT)
	if err != nil {
		return nil, err
	}
	if n > len(stats) {
		n = len(stats)
	}

	return filterMountedVolumes(stats[:n], localOnly), nil
}

func filterMountedVolumes(stats []unix.Statfs_t, localOnly bool) map[string]string {
	volumes := make(map[string]string)
	for _, stat := range stats {
		mount := unixFieldString(stat.Mntonname[:])
		source := unixFieldString(stat.Mntfromname[:])
		if mount == "" || source == "" || stat.Flags&unix.MNT_DONTBROWSE != 0 {
			continue
		}
		if !strings.HasPrefix(mount, "/Volumes/") || strings.Contains(strings.TrimPrefix(mount, "/Volumes/"), "/") {
			continue
		}
		if strings.HasPrefix(mount, "/Volumes/.") || (localOnly && !diskNode.MatchString(source)) {
			continue
		}
		if HiddenVolume(mount, unixFieldString(stat.Fstypename[:]), source) {
			continue
		}
		volumes[mount] = source
	}
	return volumes
}

// 同时兼容整盘格式化的 U 盘和带分区的设备。
var diskNode = regexp.MustCompile(`^/dev/disk[0-9]+(s[0-9]+)?$`)

func unixFieldString(field []byte) string {
	if i := bytes.IndexByte(field, 0); i >= 0 {
		field = field[:i]
	}
	return string(field)
}
