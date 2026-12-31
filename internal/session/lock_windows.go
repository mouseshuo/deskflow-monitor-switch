package session

import (
	"os"
	"syscall"
	"unsafe"
)

func tryLock(file *os.File) error {
	var ov syscall.Overlapped
	proc := syscall.NewLazyDLL("kernel32.dll").NewProc("LockFileEx")
	// LOCKFILE_FAIL_IMMEDIATELY | LOCKFILE_EXCLUSIVE_LOCK
	ok, _, err := proc.Call(file.Fd(), 3, 0, 1, 0, uintptr(unsafe.Pointer(&ov)))
	if ok != 0 {
		return nil
	}
	if err == syscall.Errno(33) {
		return ErrRunning
	}
	return err
}
