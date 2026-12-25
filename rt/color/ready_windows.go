package color

import (
	"os"
	"syscall"
	"unsafe"
)

const understand_colors = 4 // ENABLE_VIRTUAL_TERMINAL_PROCESSING

// ready asks the Windows terminal to understand colors. Old ones can't.
func ready() bool {
	kernel := syscall.NewLazyDLL("kernel32.dll")
	var mode uint32
	if ok, _, _ := kernel.NewProc("GetConsoleMode").Call(os.Stdout.Fd(), uintptr(unsafe.Pointer(&mode))); ok == 0 {
		return false
	}
	if mode&understand_colors != 0 {
		return true
	}
	ok, _, _ := kernel.NewProc("SetConsoleMode").Call(os.Stdout.Fd(), uintptr(mode|understand_colors))
	return ok != 0
}
