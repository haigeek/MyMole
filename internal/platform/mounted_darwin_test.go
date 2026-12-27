//go:build darwin

package platform

import (
	"fmt"
	"maps"
	"testing"

	"golang.org/x/sys/unix"
)

func TestVolumeShortcutsHideParallels(t *testing.T) {
	var stats []unix.Statfs_t
	add := func(name, fs, source string, flags uint32) {
		var stat unix.Statfs_t
		copy(stat.Mntonname[:], "/Volumes/"+name)
		copy(stat.Fstypename[:], fs)
		copy(stat.Mntfromname[:], source)
		stat.Flags = flags
		stats = append(stats, stat)
	}
	add("[C] Windows 11.hidden", "macfuse", "disk", 0)
	for i := 1; i <= 14; i++ {
		add(fmt.Sprintf("[C] Windows 11-%d.hidden", i), "macfuse", "disk", 0)
	}
	add("[C] Windows 11", "macfuse", "/dev/disk7s1", 0)
	add("[D] Windows 10-1", "smbfs", "share", 0)
	add("[E] Data", "prl_fs", "share", 0)
	add("虚拟机", "macfuse", "prl_fsd", 0)
	add("Recovery", "apfs", "/dev/disk3s3", unix.MNT_DONTBROWSE)
	add(".private", "apfs", "/dev/disk3s4", 0)
	add("Windows Backup", "exfat", "/dev/disk4s1", 0)
	add("共享文件", "smbfs", "//server/files", 0)
	want := map[string]string{"/Volumes/Windows Backup": "/dev/disk4s1", "/Volumes/共享文件": "//server/files"}
	if got := filterMountedVolumes(stats, false); !maps.Equal(got, want) {
		t.Fatalf("磁盘分析快捷入口 %v", got)
	}
	delete(want, "/Volumes/共享文件")
	if got := filterMountedVolumes(stats, true); !maps.Equal(got, want) {
		t.Fatalf("弹出菜单 %v", got)
	}
}
