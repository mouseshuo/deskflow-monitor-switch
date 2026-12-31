package desktop

import (
	"bytes"
	"context"
	"io"
	"os"
	"os/exec"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestLinuxTrayFrames(t *testing.T) {
	for _, tc := range []struct {
		state TrayState
		want  string
	}{
		{TrayState{}, "false false false unknown 0\n"},
		{TrayState{Configured: true, Armed: true, Side: "remote", Input: 18}, "true false true remote 18\n"},
		{TrayState{Configured: true, Paused: true, Side: "local", Input: 15}, "true true false local 15\n"},
		{TrayState{Side: "remote\nquit", Input: -5}, "false false false unknown 0\n"},
		{TrayState{Input: 256}, "false false false unknown 0\n"},
	} {
		if got := linuxTrayFrame(tc.state); got != tc.want {
			t.Fatalf("unexpected state: %q, want %q", got, tc.want)
		}
	}
}

// A fake helper exercises the entire message contract without a GUI
// session. No real screens, monitors or application menus are touched.
func TestLinuxTrayProtocol(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var updates bytes.Buffer
	var actions []string
	state := TrayState{Configured: true, Side: "remote", Armed: true, Input: 15}
	want := []string{"open", "local", "remote", "confirm", "pause-toggle", "quit"}
	incoming := make(chan string, 1+len(want))
	incoming <- "ready"
	for _, a := range want {
		incoming <- a
	}
	close(incoming)
	err := runLinuxTrayProtocol(ctx, incoming, &updates, func() TrayState { return state }, func(action string) {
		actions = append(actions, action)
		switch action {
		case "pause-toggle":
			state.Paused = true
		case "quit":
			cancel()
		}
	})
	if err != nil {
		t.Fatalf("did not stop on quit: %v", err)
	}
	if !reflect.DeepEqual(actions, want) {
		t.Fatalf("actions %v", actions)
	}
	if got := updates.String(); got != "true false true remote 15\ntrue true false remote 15\n" {
		t.Fatalf("expected initial and changed states only, got %q", got)
	}
}

func TestLinuxTrayInvalidMessages(t *testing.T) {
	for _, messages := range [][]string{{}, {"no-display"}, {"no-indicator"}, {"no-gtk"}, {"quit"}, {"ready"}, {"ready", "ready"}, {"ready", "unknown"}, {"ready", "open arbitrary.URL"}} {
		lines := make(chan string, len(messages))
		for _, s := range messages {
			lines <- s
		}
		close(lines)
		err := runLinuxTrayProtocol(context.Background(), lines, io.Discard, func() TrayState { return TrayState{} }, func(action string) { t.Fatalf("unexpected action %s", action) })
		if err == nil || strings.Contains(err.Error(), "arbitrary.URL") {
			t.Fatalf("did not reject %v safely: %v", messages, err)
		}
	}
}

func TestLinuxTrayNoDesktop(t *testing.T) {
	t.Setenv("DISPLAY", "")
	t.Setenv("WAYLAND_DISPLAY", "")
	if err := RunTray(context.Background(), func() TrayState { return TrayState{} }, func(string) {}); err == nil || !strings.Contains(err.Error(), "panel") {
		t.Fatalf("no fallback: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := RunTray(ctx, nil, nil); err != nil {
		t.Fatalf("expected early cancel, got %v", err)
	}
	t.Setenv("DISPLAY", ":1")
	t.Setenv("PATH", t.TempDir())
	if err := RunTray(context.Background(), func() TrayState { return TrayState{} }, func(string) {}); err == nil || !strings.Contains(err.Error(), "Python") {
		t.Fatalf("missing Python: %v", err)
	}
}

// This is the test executable standing in for the optional indicator process.
// Exit 0 requires both a valid initial snapshot and EOF on its parent pipe.
func TestLinuxTrayStub(t *testing.T) {
	mode := os.Getenv("DESKFLOW_SWITCH_TEST_HELPER")
	if mode == "" {
		return
	}
	_, _ = os.Stdout.WriteString("ready\n")
	want := "true false false local 17\n"
	frame := make([]byte, len(want))
	if _, err := io.ReadFull(os.Stdin, frame); err != nil || string(frame) != want {
		os.Exit(2)
	}
	switch mode {
	case "quit":
		_, _ = os.Stdout.WriteString("open\nquit\nremote\n")
	case "cancel":
		_, _ = os.Stdout.WriteString("open\n")
	case "invalid":
		_, _ = os.Stdout.WriteString("unknown\n")
	default:
		os.Exit(3)
	}
	if remainder, err := io.ReadAll(os.Stdin); err != nil || len(remainder) > 0 {
		os.Exit(4)
	}
	os.Exit(0)
}

func TestLinuxTrayProcessExit(t *testing.T) {
	for _, mode := range []string{"quit", "cancel", "invalid"} {
		t.Run(mode, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			var cmd *exec.Cmd
			start := func(ctx context.Context) *exec.Cmd {
				cmd = exec.CommandContext(ctx, os.Args[0], "-test.run=^TestLinuxTrayStub$")
				cmd.Env = append(os.Environ(), "DESKFLOW_SWITCH_TEST_HELPER="+mode)
				return cmd
			}
			var actions []string
			state := func() TrayState { return TrayState{Configured: true, Side: "local", Input: 17} }
			notify := func(action string) {
				actions = append(actions, action)
				if mode == "cancel" {
					cancel()
				}
			}
			err := runLinuxTrayProcess(ctx, state, notify, start)
			if (err != nil) != (mode == "invalid") {
				t.Fatalf("unexpected result: %v", err)
			}
			if cmd.ProcessState == nil || !cmd.ProcessState.Success() {
				t.Fatalf("helper did not stop cleanly: %v", cmd.ProcessState)
			}
			want := map[string]string{"quit": "open quit", "cancel": "open"}[mode]
			if strings.Join(actions, " ") != want {
				t.Fatalf("unexpected actions: %v", actions)
			}
		})
	}
}
