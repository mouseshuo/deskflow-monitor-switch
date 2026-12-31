package desktop

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"
)

const (
	trayTitle      = "Deskflow Monitor Switch"
	trayID         = 1
	trayEvent      = 0x8000 + 19 // WM_APP
	trayWake       = trayEvent + 1
	trayAdd        = 0
	trayModify     = 1
	trayDelete     = 2
	traySetFocus   = 3
	traySetVersion = 4
)

// Standard Win32 entry points, loaded only when a tray is explicitly started.
// Resolve Shell32 and User32 from the system directory, never from a download.
var trayProc = map[string]*syscall.LazyProc{}
var trayReady = sync.OnceValue(func() error {
	var dir [32768]uint16
	kernel := syscall.NewLazyDLL("kernel32.dll")
	n, _, _ := kernel.NewProc("GetSystemDirectoryW").Call(uintptr(unsafe.Pointer(&dir[0])), uintptr(len(dir)))
	if n == 0 || n >= uintptr(len(dir)) {
		return errors.New("cannot locate Windows system directory")
	}
	for dll, names := range map[string]string{
		"kernel32.dll": "GetUserDefaultUILanguage GetModuleHandleW",
		"shell32.dll":  "Shell_NotifyIconW Shell_NotifyIconGetRect",
		"user32.dll": "RegisterClassExW UnregisterClassW RegisterWindowMessageW CreateWindowExW DestroyWindow " +
			"DefWindowProcW GetMessageW DispatchMessageW PostMessageW GetCursorPos LoadImageW LoadIconW " +
			"GetSystemMetrics SetTimer KillTimer CreatePopupMenu AppendMenuW DestroyMenu SetForegroundWindow " +
			"SetMenuDefaultItem TrackPopupMenuEx EndMenu",
	} {
		module := syscall.NewLazyDLL(filepath.Join(syscall.UTF16ToString(dir[:n]), dll))
		for _, name := range strings.Fields(names) {
			fn := module.NewProc(name)
			if err := fn.Find(); err != nil {
				return fmt.Errorf("Windows tray requires %s: %w", name, err)
			}
			trayProc[name] = fn
		}
	}
	return nil
})

type trayClass struct {
	Size, Style                   uint32
	WndProc                       uintptr
	ClassExtra, WindowExtra       int32
	Instance, Icon, Cursor, Brush uintptr
	MenuName, ClassName           *uint16
	SmallIcon                     uintptr
}
type trayPoint struct{ X, Y int32 }
type trayRect struct{ Left, Top, Right, Bottom int32 }
type trayMessage struct {
	Hwnd           uintptr
	Code           uint32
	WParam, LParam uintptr
	Time           uint32
	Point          trayPoint
	Private        uint32
}
type trayIconData struct {
	Size               uint32
	Hwnd               uintptr
	ID, Flags, Message uint32
	Icon               uintptr
	Tip                [128]uint16
	State, StateMask   uint32
	Info               [256]uint16
	Version            uint32
	Title              [64]uint16
	InfoFlags          uint32
	GUID               [16]byte
	Balloon            uintptr
}
type trayIconIdentifier struct {
	Size uint32
	Hwnd uintptr
	ID   uint32
	GUID [16]byte
}
type trayItem struct {
	action, text string
	enabled      bool
}

func trayItems(s TrayState, zh bool) []trayItem {
	label := func(en, cn string) string {
		if zh {
			return cn
		}
		return en
	}
	status := label("Choose a monitor in the control panel", "请先在控制面板选择显示器")
	if s.Configured {
		status = label("Pointer location unknown", "光标位置未知")
		switch s.Side {
		case "local":
			status = label("Pointer on this computer", "光标在本机")
		case "remote":
			status = label("Pointer on the other computer", "光标在另一台电脑")
		}
		if s.Input > 0 && s.Input <= 255 {
			status += fmt.Sprintf(label("  ·  Input %d", "  ·  输入源 %d"), s.Input)
		}
	}
	pause := label("Pause automatic switching", "暂停自动切换")
	if s.Paused {
		pause = label("Resume automatic switching", "恢复自动切换")
	}
	return []trayItem{
		{"", status, false},
		{"open", label("Open control panel", "打开控制面板"), true},
		{},
		{"local", label("Switch to this computer", "切到本机"), s.Configured},
		{"remote", label("Switch to the other computer", "切到另一台电脑"), s.Configured},
		{"confirm", label("Confirm pending switch", "确认切屏"), s.Configured && s.Armed && !s.Paused},
		{"pause-toggle", pause, s.Configured},
		{},
		{"quit", label("Quit Deskflow Monitor Switch", "退出 Deskflow Monitor Switch"), true},
	}
}

type trayWindow struct {
	ctx            context.Context
	state          func() TrayState
	notify         func(string)
	icon           trayIconData
	zh, modern     bool
	taskbarCreated uint32
	retries        int
	failure        error
	lastOpen       time.Time
	menuOpen       atomic.Bool
	ignoreUntil    atomic.Int64
}

var trayLock sync.Mutex
var trayCurrent atomic.Pointer[trayWindow]
var trayEpoch = time.Now()

func (w *trayWindow) protectClick() {
	w.ignoreUntil.Store(int64(time.Since(trayEpoch) + 200*time.Millisecond))
}

func (w *trayWindow) rect() (trayRect, bool) {
	id := trayIconIdentifier{Hwnd: w.icon.Hwnd, ID: trayID}
	id.Size = uint32(unsafe.Sizeof(id))
	var r trayRect
	result, _, _ := trayProc["Shell_NotifyIconGetRect"].Call(uintptr(unsafe.Pointer(&id)), uintptr(unsafe.Pointer(&r)))
	return r, int32(result) >= 0 && r.Right > r.Left && r.Bottom > r.Top
}

func trayCursor() (trayPoint, bool) {
	var p trayPoint
	ok, _, _ := trayProc["GetCursorPos"].Call(uintptr(unsafe.Pointer(&p)))
	return p, ok != 0
}

// TrayOwnsClick excludes this icon and its popup from click-to-confirm. Query
// only our own Shell icon. No other window or taskbar region is inspected.
func TrayOwnsClick() bool {
	w := trayCurrent.Load()
	if w == nil {
		return false
	}
	if w.menuOpen.Load() || int64(time.Since(trayEpoch)) < w.ignoreUntil.Load() {
		return true
	}
	p, ok := trayCursor()
	if !ok {
		return false
	}
	r, ok := w.rect()
	return ok && p.X >= r.Left && p.X < r.Right && p.Y >= r.Top && p.Y < r.Bottom
}

func (w *trayWindow) shell(op uintptr) bool {
	result, _, _ := trayProc["Shell_NotifyIconW"].Call(op, uintptr(unsafe.Pointer(&w.icon)))
	return result != 0
}

// Explorer may start after a login app, restart, or re-create its taskbar
// on a display change. A hidden top-level window receives TaskbarCreated.
func (w *trayWindow) show() {
	const retryTimer = 1
	if w.shell(trayAdd) || w.shell(trayModify) {
		w.icon.Version = 4
		w.modern = w.shell(traySetVersion)
		trayProc["KillTimer"].Call(w.icon.Hwnd, retryTimer)
		w.retries = 0
		return
	}
	timer, _, _ := trayProc["SetTimer"].Call(w.icon.Hwnd, retryTimer, 1500, 0)
	w.retries++
	if timer == 0 || w.retries >= 10 {
		w.failure = errors.New("Windows Explorer did not accept the tray icon")
	}
}

func (w *trayWindow) popup() {
	if !w.menuOpen.CompareAndSwap(false, true) {
		return
	}
	defer func() { w.protectClick(); w.menuOpen.Store(false) }()
	menu, _, _ := trayProc["CreatePopupMenu"].Call()
	if menu == 0 {
		return
	}
	defer trayProc["DestroyMenu"].Call(menu)
	items := trayItems(w.state(), w.zh)
	for i, item := range items {
		const disabled, sep = 3, 0x800
		flags := uintptr(0)
		if item.text == "" {
			flags = sep
		} else if !item.enabled {
			flags = disabled
		}
		text, _ := syscall.UTF16PtrFromString(item.text)
		ok, _, _ := trayProc["AppendMenuW"].Call(menu, flags, uintptr(i+1), uintptr(unsafe.Pointer(text)))
		if ok == 0 {
			return
		}
		if item.action == "open" {
			trayProc["SetMenuDefaultItem"].Call(menu, uintptr(i+1), 0)
		}
	}
	var pos trayPoint
	if r, ok := w.rect(); ok {
		pos = trayPoint{(r.Left + r.Right) / 2, (r.Top + r.Bottom) / 2}
	} else {
		var valid bool
		if pos, valid = trayCursor(); !valid {
			return
		}
	}
	// TPM_RETURNCMD | TPM_NONOTIFY | TPM_RIGHTBUTTON | TPM_BOTTOMALIGN
	const menuFlags = 0x100 | 0x80 | 2 | 0x20
	trayProc["SetForegroundWindow"].Call(w.icon.Hwnd)
	choice, _, _ := trayProc["TrackPopupMenuEx"].Call(menu, menuFlags, uintptr(pos.X), uintptr(pos.Y), w.icon.Hwnd, 0)
	trayProc["PostMessageW"].Call(w.icon.Hwnd, 0, 0, 0) // WM_NULL lets Explorer dismiss the menu
	if choice == 0 {
		w.shell(traySetFocus)
		return
	}
	if choice > uintptr(len(items)) || w.ctx.Err() != nil {
		return
	}
	item := items[choice-1]
	if item.enabled && item.action != "" {
		w.notify(item.action)
	}
}

// Version 4 puts the icon ID in HIWORD(lParam). The old format uses wParam.
func trayEventCode(modern bool, wp, lp uintptr) uint16 {
	if modern {
		if uint16(lp>>16) != trayID {
			return 0
		}
	} else if wp != trayID {
		return 0
	}
	return uint16(lp)
}

func (w *trayWindow) event(code uint16) {
	const (
		leftDown    = 0x201
		leftUp      = 0x202
		rightUp     = 0x205
		contextMenu = 0x7b
		selectIcon  = 0x400
		selectKey   = 0x401
	)
	switch {
	case code == leftDown:
		w.protectClick()
	case code == selectIcon || code == selectKey || code == leftUp:
		// Some Shell versions post WM_LBUTTONUP as well as NIN_SELECT.
		// One activation should open exactly one panel.
		w.protectClick()
		if now := time.Now(); now.Sub(w.lastOpen) >= 250*time.Millisecond {
			w.lastOpen = now
			w.notify("open")
		}
	case code == contextMenu || (!w.modern && code == rightUp):
		w.popup()
	}
}

// Reuse a single callback trampoline across controller restarts.
var trayWndProc = syscall.NewCallback(func(h, msg, wp, lp uintptr) uintptr {
	if w := trayCurrent.Load(); w != nil && h == w.icon.Hwnd {
		const wmTimer, wmCancelMode, wmClose = 0x113, 0x1f, 0x10
		switch uint32(msg) {
		case trayEvent:
			if w.ctx.Err() == nil {
				w.event(trayEventCode(w.modern, wp, lp))
			}
			return 0
		case w.taskbarCreated:
			w.show()
			return 0
		case wmTimer:
			if wp == 1 && w.retries != 0 {
				w.show()
			}
			return 0
		case wmCancelMode:
			if w.menuOpen.Load() {
				trayProc["EndMenu"].Call()
			}
		case wmClose:
			if w.ctx.Err() == nil {
				w.notify("quit")
			}
			return 0
		case trayWake:
			return 0
		}
	}
	result, _, _ := trayProc["DefWindowProcW"].Call(h, msg, wp, lp)
	return result
})

func trayLoadIcon(instance uintptr) uintptr {
	w, _, _ := trayProc["GetSystemMetrics"].Call(49) // SM_CXSMICON
	h, _, _ := trayProc["GetSystemMetrics"].Call(50) // SM_CYSMICON
	// IMAGE_ICON, resource ID 1, LR_SHARED. Both results are shared icons.
	icon, _, _ := trayProc["LoadImageW"].Call(instance, 1, 1, w, h, 0x8000)
	if icon == 0 {
		icon, _, _ = trayProc["LoadIconW"].Call(0, 32512)
	} // IDI_APPLICATION
	return icon
}

// RunTray keeps a native message loop on a dedicated OS thread. notify must
// enqueue work without blocking. Hotkeys and raw input belong to display.
func RunTray(ctx context.Context, state func() TrayState, notify func(string)) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if state == nil || notify == nil {
		return errors.New("missing tray callback")
	}
	if !trayLock.TryLock() {
		return errors.New("Windows tray already running")
	}
	defer trayLock.Unlock()
	if err := trayReady(); err != nil {
		return err
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	inst, _, _ := trayProc["GetModuleHandleW"].Call(0)
	icon := trayLoadIcon(inst)
	if inst == 0 || icon == 0 {
		return errors.New("cannot load the Windows tray icon")
	}
	name, _ := syscall.UTF16PtrFromString(fmt.Sprintf("DeskflowMonitorSwitch.Tray.%d", os.Getpid()))
	wc := trayClass{Instance: inst, WndProc: trayWndProc, ClassName: name, Icon: icon, SmallIcon: icon}
	wc.Size = uint32(unsafe.Sizeof(wc))
	atom, _, err := trayProc["RegisterClassExW"].Call(uintptr(unsafe.Pointer(&wc)))
	if atom == 0 {
		return fmt.Errorf("register tray window: %w", err)
	}
	defer trayProc["UnregisterClassW"].Call(atom, inst)
	msgName, _ := syscall.UTF16PtrFromString("TaskbarCreated")
	created, _, _ := trayProc["RegisterWindowMessageW"].Call(uintptr(unsafe.Pointer(msgName)))
	if created == 0 {
		return errors.New("cannot subscribe to TaskbarCreated")
	}
	const toolWindow, popup = 0x80, 0x80000000
	h, _, err := trayProc["CreateWindowExW"].Call(toolWindow, atom, 0, popup, 0, 0, 0, 0, 0, 0, inst, 0)
	if h == 0 {
		return fmt.Errorf("create tray window: %w", err)
	}
	defer trayProc["DestroyWindow"].Call(h)
	lang, _, _ := trayProc["GetUserDefaultUILanguage"].Call()
	w := &trayWindow{ctx: ctx, state: state, notify: notify, zh: lang&0x3ff == 4, taskbarCreated: uint32(created)}
	// NIF_MESSAGE | NIF_ICON | NIF_TIP | NIF_SHOWTIP
	w.icon = trayIconData{Hwnd: h, ID: trayID, Flags: 0x87, Message: trayEvent, Icon: icon}
	w.icon.Size = uint32(unsafe.Sizeof(w.icon))
	tip, _ := syscall.UTF16FromString(trayTitle)
	copy(w.icon.Tip[:], tip)
	trayCurrent.Store(w)
	defer trayCurrent.Store(nil)
	defer w.shell(trayDelete)
	defer trayProc["KillTimer"].Call(h, 1)
	w.show()
	// Wake GetMessage and dismiss any modal menu. Wait for the cancellation
	// callback before destroying the HWND so it can never address a reused ID.
	done := make(chan struct{})
	stop := context.AfterFunc(ctx, func() {
		defer close(done)
		trayProc["PostMessageW"].Call(h, 0x1f, 0, 0) // WM_CANCELMODE
		trayProc["PostMessageW"].Call(h, trayWake, 0, 0)
	})
	defer func() {
		if !stop() {
			<-done
		}
	}()
	var msg trayMessage
	for w.failure == nil && ctx.Err() == nil {
		n, _, err := trayProc["GetMessageW"].Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(n) < 0 {
			return fmt.Errorf("tray message loop: %w", err)
		}
		if n == 0 {
			return nil
		}
		trayProc["DispatchMessageW"].Call(uintptr(unsafe.Pointer(&msg)))
	}
	if w.failure != nil {
		return w.failure
	}
	return ctx.Err()
}
