package platform

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// VolumeInfo 描述一个挂载卷的 diskutil 元数据。
// Internal 缺失时无法确认是外接设备，不能按 false 处理。
type VolumeInfo struct {
	MountPoint, DeviceNode, DeviceIdentifier, ParentWholeDisk   string
	VolumeUUID, DiskUUID, BusProtocol, RecoveryDeviceIdentifier string
	Internal                                                    *bool
	SystemImage                                                 bool
}

// ReadVolume 读取指定挂载点的 diskutil 信息。
func ReadVolume(ctx context.Context, path string) (VolumeInfo, error) {
	var info VolumeInfo
	plist, err := exec.CommandContext(ctx, "/usr/sbin/diskutil", "info", "-plist", path).Output()
	if err != nil {
		return info, err
	}
	convert := exec.CommandContext(ctx, "/usr/bin/plutil", "-convert", "json", "-o", "-", "-")
	convert.Stdin = bytes.NewReader(plist)
	data, err := convert.Output()
	if err != nil {
		return info, err
	}
	err = json.Unmarshal(data, &info)
	return info, err
}

func (v VolumeInfo) eligible(path, node string) bool {
	return v.Internal != nil && !*v.Internal && !v.SystemImage && v.DeviceIdentifier != "" && v.DeviceIdentifier != v.RecoveryDeviceIdentifier &&
		v.MountPoint == path && filepath.Dir(path) == "/Volumes" && v.DeviceNode == node && node == "/dev/"+v.DeviceIdentifier && strings.HasPrefix(node, "/dev/disk")
}

func (v VolumeInfo) group() string {
	if v.ParentWholeDisk != "" {
		return v.ParentWholeDisk
	}
	return v.DeviceIdentifier
}

// EjectDevice 表示可作为一个整体安全弹出的外接磁盘设备。
type EjectDevice struct {
	Volumes []VolumeInfo
}

// Label 返回用于展示的卷名列表。
func (d EjectDevice) Label() string {
	names := make([]string, len(d.Volumes))
	for i, v := range d.Volumes {
		names[i] = filepath.Base(v.MountPoint)
	}
	return strings.Join(names, "、")
}

// DiscoverDevices 将多个分区按所属物理磁盘合并，只显示一次并列出会同时卸载的卷。
func DiscoverDevices(mounts map[string]string, read func(context.Context, string) (VolumeInfo, error)) ([]EjectDevice, bool) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	groups := map[string][]VolumeInfo{}
	failed := false
	for path, node := range mounts {
		info, err := read(ctx, path)
		if err != nil {
			failed = true
			continue
		}
		if info.eligible(path, node) {
			groups[info.group()] = append(groups[info.group()], info)
		}
	}
	var devices []EjectDevice
	for _, vols := range groups {
		sort.Slice(vols, func(i, j int) bool { return vols[i].MountPoint < vols[j].MountPoint })
		devices = append(devices, EjectDevice{Volumes: vols})
	}
	sort.Slice(devices, func(i, j int) bool { return devices[i].Label() < devices[j].Label() })
	return devices, failed
}

// EjectVolume 调用 diskutil 正常弹出指定卷。
func EjectVolume(ctx context.Context, path string) error {
	// 只做正常弹出。由 macOS 检查打开的文件和正在使用的卷。
	return exec.CommandContext(ctx, "/usr/sbin/diskutil", "eject", path).Run()
}

// Eject 在重新核对设备身份后安全弹出设备。
func (d EjectDevice) Eject(read func(context.Context, string) (VolumeInfo, error), run func(context.Context, string) error) error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if len(d.Volumes) == 0 {
		return fmt.Errorf("设备已移除")
	}
	for _, old := range d.Volumes {
		v, err := read(ctx, old.MountPoint)
		if err != nil || !v.eligible(old.MountPoint, old.DeviceNode) || v.group() != old.group() || v.VolumeUUID != old.VolumeUUID || v.DiskUUID != old.DiskUUID || v.BusProtocol != old.BusProtocol {
			return fmt.Errorf("设备已移除或发生变化，请重新打开菜单确认。")
		}
	}
	if err := run(ctx, d.Volumes[0].MountPoint); err != nil {
		if ctx.Err() != nil {
			return fmt.Errorf("操作超时，请在访达确认设备状态后再拔出。")
		}
		return fmt.Errorf("请关闭正在使用此磁盘的文件或应用后重试。请勿直接拔出设备。")
	}
	return nil
}
