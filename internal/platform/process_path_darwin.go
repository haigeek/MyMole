//go:build darwin

package platform

import (
	"strings"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
)

var (
	procPIDPathOnce sync.Once
	procPIDPathFunc func(pid int32, buffer unsafe.Pointer, bufferSize uint32) int32
)

// ProcessExecutable 返回指定 PID 的可执行文件路径。
func ProcessExecutable(pid int) (path string) {
	defer func() {
		if recover() != nil {
			path = ""
		}
	}()

	procPIDPathOnce.Do(initProcPIDPath)
	if procPIDPathFunc == nil || pid <= 0 {
		return ""
	}

	var buffer [4096]byte
	n := procPIDPathFunc(int32(pid), unsafe.Pointer(&buffer[0]), uint32(len(buffer)))
	if n <= 0 || int(n) > len(buffer) {
		return ""
	}
	return strings.TrimRight(string(buffer[:n]), "\x00")
}

func initProcPIDPath() {
	lib, err := purego.Dlopen("/usr/lib/libSystem.B.dylib", purego.RTLD_NOW|purego.RTLD_GLOBAL)
	if err != nil {
		return
	}
	if _, err := purego.Dlsym(lib, "proc_pidpath"); err != nil {
		return
	}
	defer func() {
		if recover() != nil {
			procPIDPathFunc = nil
		}
	}()
	purego.RegisterLibFunc(&procPIDPathFunc, lib, "proc_pidpath")
}
