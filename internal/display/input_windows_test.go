package display

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"
	"unsafe"
)

func TestWinInputStructLayout(t *testing.T) {
	p := unsafe.Sizeof(uintptr(0))
	header := 8 + 2*p
	var packet winMousePacket
	if unsafe.Sizeof(winMouseDevice{}) != 8+p || unsafe.Sizeof(winRawHeader{}) != header ||
		unsafe.Sizeof(packet) != header+24 || unsafe.Offsetof(packet.Buttons) != header+4 {
		t.Fatal("unexpected raw mouse layout")
	}
	if unsafe.Sizeof(winMSG{}) != 4*p+16 {
		t.Fatal("unexpected MSG layout")
	}
}

func TestWinLeftOnly(t *testing.T) {
	var packet winMousePacket
	size := unsafe.Sizeof(packet)
	packet.Buttons = 1
	if !packet.pressed(size) {
		t.Fatal("missed button down")
	}
	packet.Buttons = 0x401
	if !packet.pressed(size) {
		t.Fatal("missed combined button flags")
	}
	if packet.pressed(size-1) || packet.pressed(0xffffffff) {
		t.Fatal("invalid packet size")
	}
	packet.Header.Kind = 1
	if packet.pressed(size) {
		t.Fatal("non-mouse packet")
	}
	packet.Header.Kind = 0
	for _, flags := range []uint16{0, 2, 4, 8, 0x0400, 0x800} {
		packet.Buttons = flags
		if packet.pressed(size) {
			t.Fatalf("unexpected button 0x%x", flags)
		}
	}
}

func TestWinClickDeduplication(t *testing.T) {
	c := winClick{held: true}
	start := time.Unix(100, 0)
	events := []struct {
		ms              int
		down, raw, emit bool
	}{
		{0, true, false, false}, // held at startup
		{20, false, false, false},
		{30, true, true, true},
		{39, true, false, false},  // fallback duplicates a raw event
		{120, true, false, false}, // dragging
		{140, false, false, false},
		{155, true, false, true}, // fallback fires first
		{161, true, true, false},
		{170, false, false, false},
		{190, true, true, false}, // debounce a second report
		{210, true, true, true},  // OS state suppressed, raw report delivered
	}
	for _, e := range events {
		if got := c.report(e.down, e.raw, start.Add(time.Duration(e.ms)*time.Millisecond)); got != e.emit {
			t.Errorf("at %d ms got %v, want %v", e.ms, got, e.emit)
		}
	}
}

func TestWinHotkeys(t *testing.T) {
	for _, tc := range []struct {
		id, combo uintptr
		local, ok bool
	}{
		{1, 0x007a0003, false, true},
		{2, 0x007b0003, true, true},
		{2, 0x007b4003, true, true},
		{1, 0x007b0003, false, false},
		{2, 0x007b0002, false, false},
		{3, 0x007c0003, false, false},
	} {
		msg := winMSG{Message: 0x312, WParam: tc.id, LParam: tc.combo}
		if local, ok := msg.hotkey(); ok != tc.ok || local != tc.local {
			t.Errorf("id %d combo %x: got (%v,%v)", tc.id, tc.combo, local, ok)
		}
		msg.Message = 0xff
		if _, ok := msg.hotkey(); ok {
			t.Fatal("non-hotkey message accepted")
		}
	}
}

func TestWinUUViewer(t *testing.T) {
	for _, exe := range []string{"C:\\Apps\\GameViewer.exe", "gameviewerplayer.EXE", "UURemote.exe"} {
		if !winIsViewer(exe) {
			t.Error("missed", exe)
		}
	}
	for _, exe := range []string{"GameViewerService.exe", "GameViewerServer.exe", "C:\\GameViewer.exe\\other.exe", "explorer.exe", ""} {
		if winIsViewer(exe) {
			t.Error("false positive", exe)
		}
	}
}

func TestWinWatchCancelledBeforeRegistration(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := WatchLeft(ctx, func() { t.Error("unexpected click") }); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if err := WatchHotkeys(ctx, func(bool) { t.Error("unexpected hotkey") }); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

// This optional smoke test exercises message-only window setup and cleanup.
// It does not simulate events, bind any global shortcut, or record input.
func TestWinMouseWindow(t *testing.T) {
	if os.Getenv("DESKFLOW_SWITCH_TEST_MOUSE") != "1" {
		t.Skip("set DESKFLOW_SWITCH_TEST_MOUSE=1 on an interactive Windows desktop")
	}
	for range 2 {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		err := winWithWindow(ctx, &winLeftActive, func(h uintptr) error {
			if !winSetMouseSink(h) {
				return errors.New("raw mouse registration failed")
			}
			defer winSetMouseSink(0)
			return winPump(ctx, h, func(winMSG) {}, cancel)
		})
		cancel()
		if !errors.Is(err, context.Canceled) {
			t.Fatal(err)
		}
		if winLeftActive.Load() {
			t.Fatal("watcher was not released")
		}
	}
}
