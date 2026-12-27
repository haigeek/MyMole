package platform

import (
	"context"
	"errors"
	"testing"
)

func TestEjectDevices(t *testing.T) {
	internal, external := true, false
	volumes := []VolumeInfo{
		{MountPoint: "/Volumes/Recovery", DeviceNode: "/dev/disk3s3", DeviceIdentifier: "disk3s3", Internal: &internal},
		{MountPoint: "/Volumes/My Drive", DeviceNode: "/dev/disk8s1", DeviceIdentifier: "disk8s1", ParentWholeDisk: "disk8", Internal: &external, VolumeUUID: "first"},
		{MountPoint: "/Volumes/Data", DeviceNode: "/dev/disk8s2", DeviceIdentifier: "disk8s2", ParentWholeDisk: "disk8", Internal: &external},
		{MountPoint: "/Volumes/Installer", DeviceNode: "/dev/disk5", DeviceIdentifier: "disk5", Internal: &external, BusProtocol: "Disk Image"},
		{MountPoint: "/Volumes/System", DeviceNode: "/dev/disk9s1", DeviceIdentifier: "disk9s1", Internal: &external, SystemImage: true},
		{MountPoint: "/Volumes/Unknown", DeviceNode: "/dev/disk6s1", DeviceIdentifier: "disk6s1"},
	}
	mounts := map[string]string{}
	for _, v := range volumes {
		mounts[v.MountPoint] = v.DeviceNode
	}
	read := func(_ context.Context, path string) (VolumeInfo, error) {
		for _, v := range volumes {
			if v.MountPoint == path {
				return v, nil
			}
		}
		return VolumeInfo{}, errors.New("removed")
	}
	devices, failed := DiscoverDevices(mounts, read)
	if failed || len(devices) != 2 || devices[0].Label() != "Data、My Drive" || devices[1].Label() != "Installer" {
		t.Fatalf("unexpected device groups: %+v", devices)
	}
	var ejected string
	if err := devices[1].Eject(read, func(_ context.Context, path string) error { ejected = path; return nil }); err != nil || ejected != "/Volumes/Installer" {
		t.Fatalf("模拟镜像弹出失败 %q %v", ejected, err)
	}
	calls := 0
	run := func(_ context.Context, path string) error {
		calls++
		if path != "/Volumes/Data" {
			t.Fatalf("意外路径 %q", path)
		}
		return errors.New("busy")
	}
	if err := devices[0].Eject(read, run); err == nil || calls != 1 {
		t.Fatal("占用时不应强制重试")
	}
	volumes[1].VolumeUUID = "replaced"
	if err := devices[0].Eject(read, run); err == nil || calls != 1 {
		t.Fatal("同名卷身份变化后不能弹出")
	}
	volumes[3].Internal = &internal
	if err := devices[1].Eject(read, run); err == nil || calls != 1 {
		t.Fatal("不能弹出内部磁盘")
	}
}
