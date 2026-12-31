package display

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"syscall"
	"unsafe"
)

// Avoid searching the program directory for optional DLLs. kernel32 is a KnownDLL.
var winKernel = syscall.NewLazyDLL("kernel32.dll")
var winSystemDir = sync.OnceValues(func() (string, error) {
	var buf [32768]uint16
	n, _, err := winKernel.NewProc("GetSystemDirectoryW").Call(uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	if n == 0 || n >= uintptr(len(buf)) {
		return "", winCallError("GetSystemDirectoryW", err)
	}
	return syscall.UTF16ToString(buf[:n]), nil
})

// Resolve every entry point before use so missing optional components do not
// panic on headless and Server Core installations.
func winResolve(name string, imports map[string]**syscall.LazyProc) error {
	dir, err := winSystemDir()
	if err != nil {
		return err
	}
	dll := syscall.NewLazyDLL(filepath.Join(dir, name))
	for symbol, dest := range imports {
		fn := dll.NewProc(symbol)
		if err := fn.Find(); err != nil {
			return fmt.Errorf("%w: %s in %s: %v", ErrUnsupported, symbol, name, err)
		}
		*dest = fn
	}
	return nil
}

func winCallError(op string, err error) error {
	if err == nil || err == syscall.Errno(0) {
		return fmt.Errorf("%s failed", op)
	}
	return fmt.Errorf("%s: %w", op, err)
}

var (
	winEnumMonitors, winMonitorInfo, winEnumDevices   *syscall.LazyProc
	winCountPhysical, winGetPhysical, winFreePhysical *syscall.LazyProc
	winGetVCP, winSetVCP                              *syscall.LazyProc
)

var winDDCReady = sync.OnceValue(func() error {
	if err := winResolve("user32.dll", map[string]**syscall.LazyProc{
		"EnumDisplayMonitors": &winEnumMonitors,
		"GetMonitorInfoW":     &winMonitorInfo,
		"EnumDisplayDevicesW": &winEnumDevices,
	}); err != nil {
		return err
	}
	return winResolve("dxva2.dll", map[string]**syscall.LazyProc{
		"GetNumberOfPhysicalMonitorsFromHMONITOR": &winCountPhysical,
		"GetPhysicalMonitorsFromHMONITOR":         &winGetPhysical,
		"DestroyPhysicalMonitors":                 &winFreePhysical,
		"GetVCPFeatureAndVCPFeatureReply":         &winGetVCP,
		"SetVCPFeature":                           &winSetVCP,
	})
})

type winMonitorInfoEx struct {
	Size       uint32
	Rect, Work [4]int32
	Flags      uint32
	Device     [32]uint16
}

type winDevice struct {
	Size        uint32
	Name        [32]uint16
	Description [128]uint16
	Flags       uint32
	ID, Key     [128]uint16
}

type winPhysical struct {
	Handle      uintptr
	Description [128]uint16
}

type winTarget struct {
	Monitor
	logical uintptr
}

// The GDI DISPLAYn number is a label, not a persistent identity. Use the
// complete PnP monitor interface path so identical models on separate outputs
// stay distinct without exposing the raw instance path in saved settings.
func winIdentity(path, device string) (Monitor, bool) {
	path = strings.ToUpper(path)
	parts := strings.Split(path, "#")
	if len(parts) != 4 || parts[0] != "\\\\?\\DISPLAY" || parts[1] == "" || parts[2] == "" ||
		parts[3] != "{E6F07B5F-EE97-4A90-B076-33F57BF4EAA7}" {
		return Monitor{}, false
	}
	for _, r := range parts[1] {
		if (r < 'A' || r > 'Z') && (r < '0' || r > '9') && r != '_' && r != '-' {
			return Monitor{}, false
		}
	}
	sum := sha256.Sum256([]byte(path))
	return Monitor{
		ID:   fmt.Sprintf("win:%s:%x", parts[1], sum[:8]),
		Name: fmt.Sprintf("%s (%s)", parts[1], strings.TrimPrefix(device, "\\\\.\\")),
	}, true
}

// Reject cloned/ambiguous mappings instead of assuming that the order returned
// by EnumDisplayDevices matches the order returned by Dxva2.
func winDescribe(h uintptr) (Monitor, bool) {
	var info winMonitorInfoEx
	info.Size = uint32(unsafe.Sizeof(info))
	ok, _, _ := winMonitorInfo.Call(h, uintptr(unsafe.Pointer(&info)))
	if ok == 0 {
		return Monitor{}, false
	}
	var selected Monitor
	const active, interfaceName = 1, 1 // DISPLAY_DEVICE_ACTIVE, EDD_GET_DEVICE_INTERFACE_NAME
	for index := uintptr(0); ; index++ {
		var dev winDevice
		dev.Size = uint32(unsafe.Sizeof(dev))
		ok, _, _ := winEnumDevices.Call(uintptr(unsafe.Pointer(&info.Device[0])), index,
			uintptr(unsafe.Pointer(&dev)), interfaceName)
		if ok == 0 {
			break
		}
		if dev.Flags&active == 0 {
			continue
		}
		if selected.ID != "" {
			return Monitor{}, false
		}
		item, valid := winIdentity(syscall.UTF16ToString(dev.ID[:]), syscall.UTF16ToString(info.Device[:]))
		if !valid {
			return Monitor{}, false
		}
		selected = item
	}
	return selected, selected.ID != ""
}

// A callback uses a non-reclaimable Windows trampoline. Register only once,
// passing per-call storage through EnumDisplayMonitors' synchronous LPARAM.
var winCollectMonitor = syscall.NewCallback(func(h, _, _ uintptr, arg unsafe.Pointer) uintptr {
	handles := (*[]uintptr)(arg)
	*handles = append(*handles, h)
	return 1
})

// Serialize DDC calls within this process. A native driver call already in
// progress cannot be interrupted, so cancel at each safe boundary.
var winDDCGate = make(chan struct{}, 1)

func winEnumerate(ctx context.Context, visit func([]winTarget) error) error {
	select {
	case winDDCGate <- struct{}{}:
		defer func() { <-winDDCGate }()
	case <-ctx.Done():
		return ctx.Err()
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := winDDCReady(); err != nil {
		return err
	}
	var handles []uintptr
	ok, _, err := winEnumMonitors.Call(0, 0, winCollectMonitor, uintptr(unsafe.Pointer(&handles)))
	if ok == 0 {
		return winCallError("EnumDisplayMonitors", err)
	}
	var targets []winTarget
	seen := make(map[string]bool)
	for _, h := range handles {
		if err := ctx.Err(); err != nil {
			return err
		}
		mon, valid := winDescribe(h)
		if !valid {
			continue
		}
		if seen[mon.ID] {
			return fmt.Errorf("ambiguous Windows display %q, use extended desktop mode", mon.ID)
		}
		seen[mon.ID] = true
		targets = append(targets, winTarget{Monitor: mon, logical: h})
	}
	return visit(targets)
}

const winInputSourceVCP = 0x60

func (t winTarget) access(ctx context.Context, source int) (int, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	var count uint32
	ok, _, e := winCountPhysical.Call(t.logical, uintptr(unsafe.Pointer(&count)))
	if ok == 0 {
		return 0, winCallError("GetNumberOfPhysicalMonitorsFromHMONITOR", e)
	}
	if count != 1 {
		return 0, fmt.Errorf("expected one physical display for %q, found %d", t.ID, count)
	}
	var p winPhysical
	ok, _, e = winGetPhysical.Call(t.logical, 1, uintptr(unsafe.Pointer(&p)))
	if ok == 0 {
		return 0, winCallError("GetPhysicalMonitorsFromHMONITOR", e)
	}
	defer winFreePhysical.Call(1, uintptr(unsafe.Pointer(&p)))
	// DXVA2 can return a zero-valued opaque handle on success. The API's
	// BOOL result, not the numeric handle, determines whether it is valid.
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	if source != 0 {
		// Check identity again after acquiring the physical monitor. Hot-plug
		// can change a logical mapping in the middle of an operation.
		if m, valid := winDescribe(t.logical); !valid || m.ID != t.ID {
			return 0, errors.New("display changed before write, run list again")
		}
		if err := ctx.Err(); err != nil {
			return 0, err
		}
		ok, _, e = winSetVCP.Call(p.Handle, winInputSourceVCP, uintptr(source))
		if ok == 0 {
			return 0, winCallError("SetVCPFeature(0x60)", e)
		}
		return source, nil
	}
	var current, maximum uint32
	ok, _, e = winGetVCP.Call(p.Handle, winInputSourceVCP, 0, uintptr(unsafe.Pointer(&current)), uintptr(unsafe.Pointer(&maximum)))
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	if ok == 0 {
		return 0, winCallError("GetVCPFeature(0x60)", e)
	}
	if current == 0 || current > 255 {
		return 0, fmt.Errorf("invalid DDC/CI input source %d", current)
	}
	return int(current), nil
}

// List only offers screens that respond to a read-only input-source probe.
// In particular a laptop panel should not become the default external screen.
func List(ctx context.Context) ([]Monitor, error) {
	monitors := make([]Monitor, 0)
	err := winEnumerate(ctx, func(targets []winTarget) error {
		for _, t := range targets {
			_, err := t.access(ctx, 0)
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if err == nil {
				monitors = append(monitors, t.Monitor)
			}
		}
		if len(monitors) == 0 {
			return fmt.Errorf("%w: no unique display answered VCP 0x60. Enable DDC/CI in the monitor menu, use extended mode and check the cable or dock", ErrUnsupported)
		}
		sort.Slice(monitors, func(i, j int) bool { return monitors[i].ID < monitors[j].ID })
		return nil
	})
	if err != nil {
		return nil, err
	}
	return monitors, nil
}

func winWithTarget(ctx context.Context, id string, source int) (int, error) {
	if id == "" {
		return 0, errors.New("select a complete monitor ID from list")
	}
	var value int
	err := winEnumerate(ctx, func(targets []winTarget) error {
		for _, t := range targets {
			if t.ID == id {
				var e error
				value, e = t.access(ctx, source)
				return e
			}
		}
		return fmt.Errorf("display %q not found or no longer uniquely mapped, run list again", id)
	})
	return value, err
}

func Read(ctx context.Context, id string) (int, error) {
	return winWithTarget(ctx, id, 0)
}

func Write(ctx context.Context, id string, source int) error {
	if source < 1 || source > 255 {
		return errors.New("input source must be between 1 and 255")
	}
	_, err := winWithTarget(ctx, id, source)
	return err
}
