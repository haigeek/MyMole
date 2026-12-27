//go:build darwin

package platform

import (
	"encoding/binary"
	"math"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
)

// AppleSMC 用户客户端的结构体按系统 ABI 对齐，输入和输出各 80 字节。
// 这里只使用读取键属性 (9) 和读取数值 (5) 两条命令。
type smcPacket struct {
	Key                     uint32
	_                       [24]byte
	Size, Format            uint32
	_                       [4]byte
	Result, Status, Command uint8
	_                       [5]byte
	Bytes                   [32]byte
}

type smcAPI struct {
	match   func(string) uintptr
	service func(uint32, uintptr) uint32
	release func(uint32) int32
	task    func() uint32
	open    func(uint32, uint32, uint32, *uint32) int32
	close   func(uint32) int32
	call    func(uint32, uint32, *smcPacket, uintptr, *smcPacket, *uintptr) int32
}

var loadSMC = sync.OnceValue(func() (api *smcAPI) {
	lib, err := purego.Dlopen("/System/Library/Frameworks/IOKit.framework/IOKit", purego.RTLD_NOW|purego.RTLD_LOCAL)
	if err != nil {
		return nil
	}
	// 系统版本不支持接口时保持温度不可用，其他状态信息仍可刷新。
	defer func() {
		if recover() != nil {
			purego.Dlclose(lib)
			api = nil
		}
	}()
	a := new(smcAPI)
	purego.RegisterLibFunc(&a.match, lib, "IOServiceMatching")
	purego.RegisterLibFunc(&a.service, lib, "IOServiceGetMatchingService")
	purego.RegisterLibFunc(&a.release, lib, "IOObjectRelease")
	purego.RegisterLibFunc(&a.task, purego.RTLD_DEFAULT, "mach_task_self")
	purego.RegisterLibFunc(&a.open, lib, "IOServiceOpen")
	purego.RegisterLibFunc(&a.close, lib, "IOServiceClose")
	purego.RegisterLibFunc(&a.call, lib, "IOConnectCallStructMethod")
	return a
})

// ReadTemperatures 通过 AppleSMC 只读读取指定 CPU / GPU 测点键的平均摄氏温度。
func ReadTemperatures(cpu, gpu []string) (float64, float64) {
	a := loadSMC()
	if a == nil {
		return 0, 0
	}
	dict := a.match("AppleSMC")
	if dict == 0 {
		return 0, 0
	}
	device := a.service(0, dict)
	if device == 0 {
		return 0, 0
	}
	defer a.release(device)
	var conn uint32
	if a.open(device, a.task(), 0, &conn) != 0 {
		return 0, 0
	}
	defer a.close(conn)
	query := func(in smcPacket) (smcPacket, bool) {
		var out smcPacket
		const packetSize = unsafe.Sizeof(smcPacket{})
		size := packetSize
		ret := a.call(conn, 2, &in, packetSize, &out, &size)
		return out, ret == 0 && size == packetSize && out.Result == 0
	}
	read := func(key string) float64 {
		if len(key) != 4 {
			return 0
		}
		req := smcPacket{Key: binary.BigEndian.Uint32([]byte(key)), Command: 9}
		info, ok := query(req)
		// 仅解析 flt 格式的摄氏温度。
		if !ok || info.Size != 4 || info.Format != 0x666c7420 {
			return 0
		}
		req.Command = 5
		req.Size = info.Size
		result, ok := query(req)
		if !ok {
			return 0
		}
		return float64(math.Float32frombits(binary.LittleEndian.Uint32(result.Bytes[:])))
	}
	return MeanTemperature(cpu, read), MeanTemperature(gpu, read)
}
