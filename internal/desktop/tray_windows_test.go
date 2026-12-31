package desktop

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
	"unsafe"
)

func TestWindowsTrayLayout(t *testing.T) {
	// Sizes of WNDCLASSEXW, MSG, NOTIFYICONDATAW and NOTIFYICONIDENTIFIER.
	want := [4]uintptr{80, 48, 976, 40}
	if unsafe.Sizeof(uintptr(0)) == 4 {
		want = [4]uintptr{48, 32, 956, 28}
	}
	got := [4]uintptr{unsafe.Sizeof(trayClass{}), unsafe.Sizeof(trayMessage{}), unsafe.Sizeof(trayIconData{}), unsafe.Sizeof(trayIconIdentifier{})}
	if got != want {
		t.Fatalf("Win32 layout = %v, want %v", got, want)
	}
}

func TestWindowsTrayMenu(t *testing.T) {
	cases := []struct {
		state   TrayState
		actions string
	}{
		{TrayState{}, "open quit"},
		{TrayState{Armed: true}, "open quit"},
		{TrayState{Configured: true, Side: "local", Input: 15}, "open local remote pause-toggle quit"},
		{TrayState{Configured: true, Side: "remote", Armed: true, Input: 18}, "open local remote confirm pause-toggle quit"},
		{TrayState{Configured: true, Side: "remote", Armed: true, Paused: true}, "open local remote pause-toggle quit"},
	}
	for _, zh := range []bool{false, true} {
		for _, tc := range cases {
			var enabled []string
			rows := trayItems(tc.state, zh)
			for _, item := range rows {
				if item.enabled {
					enabled = append(enabled, item.action)
				}
				if item.action != "" && item.text == "" {
					t.Fatal("missing action label")
				}
				if item.action == "pause-toggle" && tc.state.Paused &&
					!strings.Contains(item.text, "Resume") && !strings.Contains(item.text, "恢复") {
					t.Fatal("missing resume command")
				}
			}
			if s := strings.Join(enabled, " "); s != tc.actions {
				t.Errorf("got %q, want %q", s, tc.actions)
			}
			if tc.state.Input == 18 && !strings.Contains(rows[0].text, "18") {
				t.Fatal("missing current input")
			}
		}
	}
	rows := trayItems(TrayState{Configured: true, Side: "untrusted\ntext", Input: 999}, false)
	if strings.Contains(rows[0].text, "untrusted") || strings.Contains(rows[0].text, "999") {
		t.Fatal("malformed status was rendered")
	}
}

func TestWindowsTrayNotificationFormats(t *testing.T) {
	if trayEventCode(false, trayID, 0x202) != 0x202 || trayEventCode(false, trayID+1, 0x202) != 0 {
		t.Fatal("legacy icon ID mismatch")
	}
	if trayEventCode(true, 12345, trayID<<16|0x400) != 0x400 || trayEventCode(true, 1, 2<<16|0x400) != 0 {
		t.Fatal("version-4 icon ID mismatch")
	}
}

func TestWindowsTrayActivation(t *testing.T) {
	var commands []string
	w := &trayWindow{modern: true, notify: func(s string) { commands = append(commands, s) }}
	w.event(0x201) // WM_LBUTTONDOWN must not switch the monitor
	w.event(0x202)
	w.event(0x400)
	w.event(0x200)
	if strings.Join(commands, ",") != "open" {
		t.Fatal(commands)
	}
	if w.ignoreUntil.Load() == 0 {
		t.Fatal("activation did not isolate the tray click")
	}
}

func TestWindowsTrayCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := RunTray(ctx, nil, nil); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if TrayOwnsClick() {
		t.Fatal("a stopped tray claimed a click")
	}
}

// Opt in to resolve Windows APIs without creating any window or notification.
func TestWindowsTraySymbols(t *testing.T) {
	if os.Getenv("DESKFLOW_SWITCH_TEST_TRAY_API") != "1" {
		t.Skip("set DESKFLOW_SWITCH_TEST_TRAY_API=1 to check system DLLs")
	}
	if err := trayReady(); err != nil {
		t.Fatal(err)
	}
}
