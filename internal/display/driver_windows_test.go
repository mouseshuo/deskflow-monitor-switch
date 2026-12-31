package display

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
	"unsafe"
)

func TestWinMonitorIdentity(t *testing.T) {
	const device = "\\\\.\\DISPLAY5"
	const path = "\\\\?\\DISPLAY#ABC1234#5&ABC&0&UID1#{e6f07b5f-ee97-4a90-b076-33f57bf4eaa7}"
	one, ok := winIdentity(path, device)
	if !ok || !strings.HasPrefix(one.ID, "win:ABC1234:") || strings.Contains(one.ID, "UID") ||
		!strings.Contains(one.Name, "DISPLAY5") {
		t.Fatalf("unexpected identity: %+v", one)
	}
	same, ok := winIdentity(strings.ToLower(path), "\\\\.\\DISPLAY6")
	if !ok || same.ID != one.ID {
		t.Fatal("GDI renumbering changed ID")
	}
	second, ok := winIdentity(strings.Replace(path, "UID1", "UID2", 1), device)
	if !ok || second.ID == one.ID {
		t.Fatal("same-model displays collided")
	}
	for _, bad := range []string{"", device, strings.Replace(path, "ABC1234", "", 1),
		strings.Replace(path, "ABC1234", "A:B", 1), strings.Replace(path, "UID1#", "", 1), path[:len(path)-1]} {
		if _, ok := winIdentity(bad, device); ok {
			t.Errorf("accepted malformed device interface %q", bad)
		}
	}
}

func TestWinDDCRejectsUnsafeInputs(t *testing.T) {
	ctx := context.Background()
	if err := Write(ctx, "", 17); err == nil {
		t.Fatal("empty monitor selector allowed")
	}
	for _, source := range []int{-1, 0, 256, 65536} {
		if err := Write(ctx, "test:no-device", source); err == nil {
			t.Fatalf("allowed source %d", source)
		}
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := List(cancelled); !errors.Is(err, context.Canceled) {
		t.Fatalf("list cancellation: %v", err)
	}
	if _, err := Read(cancelled, "test:no-device"); !errors.Is(err, context.Canceled) {
		t.Fatalf("read cancellation: %v", err)
	}
	if err := Write(cancelled, "test:no-device", 17); !errors.Is(err, context.Canceled) {
		t.Fatalf("write cancellation: %v", err)
	}
}

func TestWinDDCStructLayout(t *testing.T) {
	if unsafe.Sizeof(winMonitorInfoEx{}) != 104 || unsafe.Sizeof(winDevice{}) != 840 ||
		unsafe.Sizeof(winPhysical{}) != unsafe.Sizeof(uintptr(0))+256 {
		t.Error("unexpected Windows ABI layout")
	}
}

// Opt in only on a real desk. This probe never changes the selected input.
func TestWinReadOnlyProbe(t *testing.T) {
	if os.Getenv("DESKFLOW_SWITCH_TEST_DDC") != "1" {
		t.Skip("set DESKFLOW_SWITCH_TEST_DDC=1 to probe DDC/CI hardware")
	}
	ctx := context.Background()
	monitors, err := List(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range monitors {
		source, err := Read(ctx, m.ID)
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("%s: VCP 0x60 = %d", m.Name, source)
	}
	if _, err := Read(ctx, "win:incomplete"); err == nil {
		t.Fatal("unexpected monitor ID fallback")
	}
}
