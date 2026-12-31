package display

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"
)

var (
	winCreateWindow, winDestroyWindow, winWait, winPeek, winDispatch *syscall.LazyProc
	winRegisterMouse, winGetRawInput, winAsyncState                  *syscall.LazyProc
	winRegisterHotkey, winFreeHotkey                                 *syscall.LazyProc
	winForeground, winWindowPID                                      *syscall.LazyProc
	winImageName                                                     = winKernel.NewProc("QueryFullProcessImageNameW")
	winLeftActive, winHotkeysActive                                  atomic.Bool
)

var winInputReady = sync.OnceValue(func() error {
	return winResolve("user32.dll", map[string]**syscall.LazyProc{
		"CreateWindowExW":             &winCreateWindow,
		"DestroyWindow":               &winDestroyWindow,
		"MsgWaitForMultipleObjectsEx": &winWait,
		"PeekMessageW":                &winPeek,
		"DispatchMessageW":            &winDispatch,
		"RegisterRawInputDevices":     &winRegisterMouse,
		"GetRawInputData":             &winGetRawInput,
		"GetAsyncKeyState":            &winAsyncState,
		"RegisterHotKey":              &winRegisterHotkey,
		"UnregisterHotKey":            &winFreeHotkey,
		"GetForegroundWindow":         &winForeground,
		"GetWindowThreadProcessId":    &winWindowPID,
	})
})

type winMSG struct {
	Window         uintptr
	Message        uint32
	WParam, LParam uintptr
	Time           uint32
	Point          [2]int32
	Private        uint32
}

// Each message-only window and its registrations stay on the same OS thread.
// The system STATIC class owns default message processing, including WM_INPUT
// cleanup. No keyboard device is registered.
func winWithWindow(ctx context.Context, active *atomic.Bool, run func(uintptr) error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if !active.CompareAndSwap(false, true) {
		return errors.New("Windows input watcher already running")
	}
	defer active.Store(false)
	if err := winInputReady(); err != nil {
		return err
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	cls, _ := syscall.UTF16PtrFromString("STATIC")
	const hwndMessage = ^uintptr(2)
	h, _, e := winCreateWindow.Call(0, uintptr(unsafe.Pointer(cls)), 0, 0, 0, 0, 0, 0, hwndMessage, 0, 0, 0)
	if h == 0 {
		return winCallError("CreateWindowExW", e)
	}
	defer winDestroyWindow.Call(h)
	return run(h)
}

func winPump(ctx context.Context, h uintptr, handle func(winMSG), poll func()) error {
	const (
		remove   = 1      // PM_REMOVE
		allInput = 0x04ff // QS_ALLINPUT
		existing = 4      // MWMO_INPUTAVAILABLE
		wmQuit   = 0x0012
	)
	timeout := uintptr(100)
	if poll != nil {
		timeout = 15
	}
	var msg winMSG
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		// A bounded drain gives cancellation and the state fallback a turn
		// even under a sustained high-rate stream of movement reports.
		for range 128 {
			more, _, _ := winPeek.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0, remove)
			if more == 0 {
				break
			}
			if msg.Message == wmQuit {
				return nil
			}
			if msg.Window == h && ctx.Err() == nil {
				handle(msg)
			}
			winDispatch.Call(uintptr(unsafe.Pointer(&msg)))
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if poll != nil {
			poll()
		}
		status, _, e := winWait.Call(0, 0, timeout, allInput, existing)
		if uint32(status) == ^uint32(0) {
			return winCallError("MsgWaitForMultipleObjectsEx", e)
		}
	}
}

type winMouseDevice struct {
	Page, Usage uint16
	Flags       uint32
	Window      uintptr
}

type winRawHeader struct {
	Kind, Size     uint32
	Device, WParam uintptr
}

// The RAWMOUSE button union is DWORD-aligned at offset 4. Only the first
// button flag is used. Movement and other input are neither stored nor logged.
type winMousePacket struct {
	Header                        winRawHeader
	Flags, Padding, Buttons, Data uint16
	Unused                        [4]uint32
}

func winSetMouseSink(h uintptr) bool {
	const remove, inputSink = 1, 0x100
	d := winMouseDevice{Page: 1, Usage: 2, Flags: inputSink, Window: h}
	if h == 0 {
		d.Flags = remove
	}
	ok, _, _ := winRegisterMouse.Call(uintptr(unsafe.Pointer(&d)), 1, unsafe.Sizeof(d))
	return ok != 0
}

func (p *winMousePacket) pressed(n uintptr) bool {
	const mouse, leftDown = 0, 1
	return uint32(n) == uint32(unsafe.Sizeof(*p)) && p.Header.Kind == mouse && p.Buttons&leftDown != 0
}

func winLeftDown() bool {
	const vkLButton = 1
	value, _, _ := winAsyncState.Call(vkLButton)
	return value&0x8000 != 0
}

type winClick struct {
	held bool
	last time.Time
}

func (c *winClick) report(down, raw bool, now time.Time) bool {
	edge := down && (raw || !c.held)
	c.held = down
	if !edge || (!c.last.IsZero() && now.Sub(c.last) < 45*time.Millisecond) {
		return false
	}
	c.last = now
	return true
}

// WatchLeft uses raw mouse down events even when Deskflow is consuming
// desktop clicks. The physical button's state provides an independent fallback.
// emit should enqueue work without blocking the window thread.
func WatchLeft(ctx context.Context, emit func()) error {
	if emit == nil {
		return errors.New("missing click callback")
	}
	return winWithWindow(ctx, &winLeftActive, func(h uintptr) error {
		if winSetMouseSink(h) {
			defer winSetMouseSink(0)
		}
		clicks := winClick{held: winLeftDown()}
		var packet winMousePacket
		var size uint32
		var nextPoll time.Time
		return winPump(ctx, h, func(msg winMSG) {
			const wmInput, ridInput = 0x00ff, 0x10000003
			if msg.Message != wmInput {
				return
			}
			size = uint32(unsafe.Sizeof(packet))
			n, _, _ := winGetRawInput.Call(msg.LParam, ridInput, uintptr(unsafe.Pointer(&packet)),
				uintptr(unsafe.Pointer(&size)), unsafe.Sizeof(packet.Header))
			if packet.pressed(n) && clicks.report(true, true, time.Now()) {
				emit()
			}
		}, func() {
			now := time.Now()
			if now.Before(nextPoll) {
				return
			}
			nextPoll = now.Add(12 * time.Millisecond)
			if clicks.report(winLeftDown(), false, now) {
				emit()
			}
		})
	})
}

const (
	winRemoteKey       = 1
	winLocalKey        = 2
	winCtrlAltNoRepeat = 0x4003
	winF11             = 0x7a
)

func (msg winMSG) hotkey() (local, ok bool) {
	const wmHotkey = 0x0312
	if msg.Message != wmHotkey || (msg.WParam != winLocalKey && msg.WParam != winRemoteKey) {
		return false, false
	}
	// Compare the four modifier bits only. MOD_NOREPEAT is a registration flag.
	if msg.LParam&0xf != 3 || msg.LParam>>16 != winF11+msg.WParam-winRemoteKey {
		return false, false
	}
	return msg.WParam == winLocalKey, true
}

// WatchHotkeys reserves only the two requested chords while the watcher is
// running. A conflicting registration rolls the pair back atomically.
func WatchHotkeys(ctx context.Context, action func(local bool)) error {
	if action == nil {
		return errors.New("missing hotkey callback")
	}
	return winWithWindow(ctx, &winHotkeysActive, func(h uintptr) error {
		for id := uintptr(winRemoteKey); id <= winLocalKey; id++ {
			ok, _, e := winRegisterHotkey.Call(h, id, winCtrlAltNoRepeat, winF11+id-winRemoteKey)
			if ok == 0 {
				return winCallError(fmt.Sprintf("register Ctrl+Alt+F%d", 10+id), e)
			}
			defer winFreeHotkey.Call(h, id)
		}
		return winPump(ctx, h, func(msg winMSG) {
			if local, ok := msg.hotkey(); ok {
				action(local)
			}
		}, nil)
	})
}

func winIsViewer(path string) bool {
	switch strings.ToLower(filepath.Base(path)) {
	case "gameviewer.exe", "gameviewerplayer.exe", "uuremote.exe":
		return true
	default:
		return false
	}
}

// RemoteBusy checks only the foreground executable. Background UU services
// and windows belonging to other processes leave normal switching enabled.
func RemoteBusy() bool {
	if winInputReady() != nil || winImageName.Find() != nil {
		return false
	}
	h, _, _ := winForeground.Call()
	if h == 0 {
		return false
	}
	var pid uint32
	winWindowPID.Call(h, uintptr(unsafe.Pointer(&pid)))
	if pid == 0 {
		return false
	}
	const queryLimitedInformation = 0x1000
	process, err := syscall.OpenProcess(queryLimitedInformation, false, pid)
	if err != nil {
		return false
	}
	defer syscall.CloseHandle(process)
	var path [1024]uint16
	size := uint32(len(path))
	ok, _, _ := winImageName.Call(uintptr(process), 0, uintptr(unsafe.Pointer(&path[0])), uintptr(unsafe.Pointer(&size)))
	if ok == 0 || size > uint32(len(path)) || !winIsViewer(syscall.UTF16ToString(path[:size])) {
		return false
	}
	current, _, _ := winForeground.Call()
	return h == current
}
