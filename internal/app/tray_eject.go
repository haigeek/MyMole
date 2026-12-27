package app

import (
	"maps"
	"time"

	"github.com/egoist/mygo"
	"github.com/haigeek/MyMole/internal/platform"
	kit "github.com/haigeek/MyMole/internal/ui"
)

// 菜单状态仅由主线程修改。打开菜单时只读挂载表，设备详情与弹出操作均在后台执行。
type ejectMenu struct {
	app           *app
	items         []*mygo.MenuItem
	mounts        map[string]string
	loading, busy bool
}

func ejectDeviceGroup(d platform.EjectDevice) string {
	if len(d.Volumes) == 0 {
		return ""
	}
	v := d.Volumes[0]
	if v.ParentWholeDisk != "" {
		return v.ParentWholeDisk
	}
	return v.DeviceIdentifier
}

func (m *ejectMenu) item(devices []platform.EjectDevice, hint string) *mygo.MenuItem {
	parent := &mygo.MenuItem{ID: "eject", Label: "弹出", Icon: trayMenuIcon(kit.IcoEject)}
	for _, d := range devices {
		icon := kit.IcoDisk
		if d.Volumes[0].BusProtocol == "Disk Image" {
			icon = kit.IcoBox
		}
		row := trayAction(d.Label(), icon, func() { m.start(d) })
		row.ID = "eject-" + ejectDeviceGroup(d)
		parent.Submenu = append(parent.Submenu, row)
	}
	if hint != "" {
		parent.Submenu = append(parent.Submenu, &mygo.MenuItem{Label: hint, Disabled: true})
	}
	return parent
}

func (m *ejectMenu) update(devices []platform.EjectDevice, hint string) {
	for i, item := range m.items {
		if item.ID == "eject" {
			m.items[i] = m.item(devices, hint)
			m.app.trayMenu = mygo.NewMenu(m.items)
			return
		}
	}
}

func (m *ejectMenu) refresh() {
	if m.busy || m.loading || m.app.offline {
		return
	}
	mounts, err := platform.MountedLocalVolumes()
	if err != nil {
		m.mounts = nil
		m.update(nil, "无法读取磁盘，请重新打开菜单")
		return
	}
	if m.mounts != nil && maps.Equal(m.mounts, mounts) {
		return
	}
	m.mounts = mounts
	if len(mounts) == 0 {
		m.update(nil, "暂无可弹出的磁盘")
		return
	}
	m.loading = true
	m.update(nil, "正在读取磁盘…")
	go func() {
		devices, failed := platform.DiscoverDevices(mounts, platform.ReadVolume)
		mygo.RunOnMain(func() {
			m.loading = false
			hint := ""
			if failed {
				m.mounts = nil
				hint = "部分磁盘读取失败，重新打开菜单可重试"
			} else if len(devices) == 0 {
				hint = "暂无可弹出的磁盘"
			}
			m.update(devices, hint)
		})
	}()
}

func (m *ejectMenu) start(d platform.EjectDevice) {
	if m.app.offline || m.busy || m.loading {
		return
	}
	m.busy = true
	m.update(nil, "正在弹出「"+d.Label()+"」…")
	go func() {
		err := d.Eject(platform.ReadVolume, platform.EjectVolume)
		mygo.RunOnMain(func() {
			m.busy = false
			m.mounts = nil
			m.refresh()
			if err != nil {
				_, _ = mygo.Dialog.Message(mygo.MessageOptions{Type: mygo.MessageWarning, Message: "未能弹出「" + d.Label() + "」", Detail: err.Error(), Buttons: []string{"好"}})
				return
			}
			// 主窗口隐藏时也能看到反馈，不打断当前操作。
			m.app.tray.SetTitle(" 已弹出")
			time.AfterFunc(2*time.Second, func() { mygo.RunOnMain(func() { m.app.tray.SetTitle("") }) })
		})
	}()
}
