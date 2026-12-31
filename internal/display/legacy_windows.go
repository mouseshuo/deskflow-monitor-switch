package display

import (
	"syscall"
	"unsafe"
)

// The optional legacy Windows tray already owns the automatic handoff. Never
// start a second automatic controller while that instance is running.
func LegacyActive() bool {
	name, _ := syscall.UTF16PtrFromString("KtcDeskflowSwitch - input v2")
	handle, _, _ := findLegacyWindow.Call(^uintptr(2), 0, 0, uintptr(unsafe.Pointer(name)))
	return handle != 0
}

var findLegacyWindow = syscall.NewLazyDLL("user32.dll").NewProc("FindWindowExW")
