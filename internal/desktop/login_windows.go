package desktop

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"syscall"
	"unsafe"
)

var (
	userShell        = syscall.NewLazyDLL("shell32.dll").NewProc("ShellExecuteW")
	getConsoles      = syscall.NewLazyDLL("kernel32.dll").NewProc("GetConsoleProcessList")
	getConsoleWindow = syscall.NewLazyDLL("kernel32.dll").NewProc("GetConsoleWindow")
	consoleShow      = syscall.NewLazyDLL("user32.dll").NewProc("ShowWindow")
	registry         = syscall.NewLazyDLL("advapi32.dll")
	setRun           = registry.NewProc("RegSetValueExW")
	deleteRun        = registry.NewProc("RegDeleteValueW")
)

func PrepareConsole() {
	// Preserve an existing terminal. Hide only a private console from Explorer.
	var ids [2]uint32
	n, _, _ := getConsoles.Call(uintptr(unsafe.Pointer(&ids[0])), uintptr(len(ids)))
	if n == 1 && ids[0] == uint32(os.Getpid()) {
		hwnd, _, _ := getConsoleWindow.Call()
		if hwnd != 0 {
			consoleShow.Call(hwnd, 0)
		}
	}
}

// Explorer launches have no visible stderr. Explain startup errors in the
// user's session without opening a dialog for login or CLI invocations.
func StartupError(err error) {
	if err == nil {
		return
	}
	user32 := syscall.NewLazyDLL("user32.dll")
	lang, _, _ := syscall.NewLazyDLL("kernel32.dll").NewProc("GetUserDefaultUILanguage").Call()
	text := "Could not start the control panel. Check that your user account can access the application and local settings folders."
	if lang&0x3ff == 4 {
		text = "无法打开控制面板。请确认当前用户能访问程序和本地设置目录。"
	}
	title, _ := syscall.UTF16PtrFromString("Deskflow Monitor Switch")
	msg, _ := syscall.UTF16PtrFromString(text + "\r\n\r\n" + strings.ReplaceAll(err.Error(), "\x00", ""))
	user32.NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(msg)), uintptr(unsafe.Pointer(title)), 0x10)
}

func openWindows(raw string) error {
	op, _ := syscall.UTF16PtrFromString("open")
	path, err := syscall.UTF16PtrFromString(raw)
	if err != nil {
		return err
	}
	code, _, _ := userShell.Call(0, uintptr(unsafe.Pointer(op)), uintptr(unsafe.Pointer(path)), 0, 0, 1)
	if code <= 32 {
		return fmt.Errorf("cannot open default browser (%d)", code)
	}
	return nil
}

const runPath = `Software\Microsoft\Windows\CurrentVersion\Run`

func (l Login) command() string {
	return `"` + l.executable + `" --config "` + l.profile + `" run`
}
func (l Login) open(access uint32) (syscall.Handle, *uint16, error) {
	if strings.ContainsAny(l.executable+l.profile, `"`) {
		return 0, nil, errors.New("invalid quote in path")
	}
	p, _ := syscall.UTF16PtrFromString(runPath)
	k, _ := syscall.UTF16PtrFromString(l.id)
	var h syscall.Handle
	err := syscall.RegOpenKeyEx(syscall.HKEY_CURRENT_USER, p, 0, access, &h)
	return h, k, err
}

func (l Login) Enabled() bool {
	h, k, err := l.open(syscall.KEY_QUERY_VALUE)
	if err != nil {
		return false
	}
	defer syscall.RegCloseKey(h)
	var data [1024]uint16
	n := uint32(len(data) * 2)
	var t uint32
	err = syscall.RegQueryValueEx(h, k, nil, &t, (*byte)(unsafe.Pointer(&data[0])), &n)
	return err == nil && t == syscall.REG_SZ && syscall.UTF16ToString(data[:]) == l.command()
}
func (l Login) Set(yes bool) error {
	h, k, err := l.open(syscall.KEY_SET_VALUE)
	if err != nil {
		return err
	}
	defer syscall.RegCloseKey(h)
	var rc uintptr
	if yes {
		data, err := syscall.UTF16FromString(l.command())
		if err != nil {
			return err
		}
		if len(data) > 260 {
			return errors.New("choose a shorter path for Windows login")
		}
		rc, _, _ = setRun.Call(uintptr(h), uintptr(unsafe.Pointer(k)), 0, syscall.REG_SZ, uintptr(unsafe.Pointer(&data[0])), uintptr(2*len(data)))
	} else {
		rc, _, _ = deleteRun.Call(uintptr(h), uintptr(unsafe.Pointer(k)))
		if rc == uintptr(syscall.ERROR_FILE_NOT_FOUND) {
			return nil
		}
	}
	if rc != 0 {
		return syscall.Errno(rc)
	}
	return nil
}
