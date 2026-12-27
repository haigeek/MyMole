package app

import (
	"testing"

	"github.com/haigeek/MyMole/internal/platform"
)

func TestEjectMenu(t *testing.T) {
	external := false
	devices := []platform.EjectDevice{
		{Volumes: []platform.VolumeInfo{
			{MountPoint: "/Volumes/Data", DeviceNode: "/dev/disk8s2", DeviceIdentifier: "disk8s2", ParentWholeDisk: "disk8", Internal: &external},
			{MountPoint: "/Volumes/My Drive", DeviceNode: "/dev/disk8s1", DeviceIdentifier: "disk8s1", ParentWholeDisk: "disk8", Internal: &external},
		}},
		{Volumes: []platform.VolumeInfo{
			{MountPoint: "/Volumes/Installer", DeviceNode: "/dev/disk5", DeviceIdentifier: "disk5", Internal: &external, BusProtocol: "Disk Image"},
		}},
	}
	menu := (&ejectMenu{app: newTestApp()}).item(devices, "")
	if len(menu.Submenu) != 2 || menu.Label != "弹出" || menu.Icon == nil {
		t.Fatal("弹出菜单不完整")
	}
}
