package desktop

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestMacTrayActions(t *testing.T) {
	var actions []string
	record := func(action string) { actions = append(actions, action) }
	quit, err := macTrayActions(context.Background(), strings.NewReader("open\nlocal\nremote\nconfirm\npause-toggle\nquit\nopen\n"), record)
	want := []string{"open", "local", "remote", "confirm", "pause-toggle", "quit"}
	if !quit || err != nil || !reflect.DeepEqual(actions, want) {
		t.Fatal(quit, err, actions)
	}
	for _, line := range []string{"", "local-other", "OPEN", "open https://invalid.example", strings.Repeat("x", 65)} {
		actions = nil
		quit, err = macTrayActions(context.Background(), strings.NewReader(line+"\n"), record)
		if quit || err == nil || len(actions) > 0 {
			t.Fatal("invalid action accepted", line)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	quit, err = macTrayActions(ctx, strings.NewReader("open\n"), record)
	if err != nil || quit || len(actions) > 0 {
		t.Fatal("action delivered after cancellation")
	}
	if err := RunTray(ctx, nil, nil); err != nil {
		t.Fatal(err)
	}
}

func TestMacTraySnapshot(t *testing.T) {
	s := TrayState{Configured: true, Paused: true, Armed: true, Side: "unknown data", Input: 999}
	got := macSnapshot(s)
	if got.Armed || !got.Configured || !got.Paused || got.Side != "unknown" || got.Input != 0 {
		t.Fatal(got)
	}
	s.Paused = false
	s.Configured = false
	if macSnapshot(s).Armed {
		t.Fatal("unconfigured switch armed")
	}
}

func TestMacTraySendsInitialAndChangedStates(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var output bytes.Buffer
	calls := 0
	err := macTrayUpdates(ctx, &output, func() TrayState {
		calls++
		if calls >= 3 {
			cancel()
			return TrayState{Configured: true, Armed: true, Side: "remote", Input: 15}
		}
		return TrayState{Configured: true, Side: "local", Input: 18}
	})
	if err != nil || calls != 3 {
		t.Fatal(err, calls)
	}
	lines := strings.Split(strings.TrimSpace(output.String()), "\n")
	if len(lines) != 2 {
		t.Fatalf("got %d snapshots, want 2", len(lines))
	}
	var state map[string]any
	if err := json.Unmarshal([]byte(lines[1]), &state); err != nil {
		t.Fatal(err)
	}
	want := map[string]any{"configured": true, "paused": false, "armed": true, "side": "remote", "input": float64(15)}
	if !reflect.DeepEqual(state, want) {
		t.Fatal(state)
	}
}

// The child simulates the menu without opening any user interface.
func TestMacTrayCompanion(t *testing.T) {
	mode := os.Getenv("GO_TEST_MAC_TRAY_COMPANION")
	if mode == "" {
		return
	}
	var s macTraySnapshot
	if err := json.NewDecoder(os.Stdin).Decode(&s); err != nil || s.Side != "local" || !s.Configured || s.Input != 17 {
		os.Exit(2)
	}
	switch mode {
	case "quit":
		_, _ = os.Stdout.WriteString("open\nquit\n")
	case "cancel":
		_, _ = os.Stdout.WriteString("open\n")
	case "invalid":
		_, _ = os.Stdout.WriteString("not-a-command\n")
	case "crash":
		os.Exit(3)
	default:
		os.Exit(4)
	}
	// A clean exit requires EOF; the test times out if the pipe leaks.
	_, _ = io.Copy(io.Discard, os.Stdin)
	os.Exit(0)
}

func TestMacTrayLifecycle(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"quit", "cancel", "invalid", "crash"} {
		t.Run(mode, func(t *testing.T) {
			t.Setenv("GO_TEST_MAC_TRAY_COMPANION", mode)
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			var actions []string
			err := runMacTray(ctx, func() TrayState { return TrayState{Configured: true, Side: "local", Input: 17} }, func(action string) {
				actions = append(actions, action)
				if mode == "cancel" {
					cancel()
				}
			}, exe, "-test.run=^TestMacTrayCompanion$")
			if errors.Is(ctx.Err(), context.DeadlineExceeded) {
				t.Fatal("companion failed to exit")
			}
			switch mode {
			case "quit":
				if err != nil || !reflect.DeepEqual(actions, []string{"open", "quit"}) {
					t.Fatal(err, actions)
				}
			case "cancel":
				if err != nil || !reflect.DeepEqual(actions, []string{"open"}) {
					t.Fatal(err, actions)
				}
			default:
				if err == nil || len(actions) != 0 {
					t.Fatal("did not reject failing helper", err, actions)
				}
			}
		})
	}
}
