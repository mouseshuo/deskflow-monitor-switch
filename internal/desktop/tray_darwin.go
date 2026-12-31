package desktop

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

// The menu receives only this small snapshot. Names, paths, credentials and
// the Deskflow log are never sent to the companion process.
type macTraySnapshot struct {
	Configured bool   `json:"configured"`
	Paused     bool   `json:"paused"`
	Armed      bool   `json:"armed"`
	Side       string `json:"side"`
	Input      int    `json:"input"`
}

func macSnapshot(s TrayState) macTraySnapshot {
	if s.Side != "local" && s.Side != "remote" {
		s.Side = "unknown"
	}
	if s.Input < 0 || s.Input > 255 {
		s.Input = 0
	}
	return macTraySnapshot{s.Configured, s.Paused, s.Configured && !s.Paused && s.Armed, s.Side, s.Input}
}

func macTrayUpdates(ctx context.Context, out io.Writer, state func() TrayState) error {
	tick := time.NewTicker(250 * time.Millisecond)
	defer tick.Stop()
	enc := json.NewEncoder(out)
	var last macTraySnapshot
	first := true
	for ctx.Err() == nil {
		next := macSnapshot(state())
		if first || next != last {
			if err := enc.Encode(next); err != nil {
				return err
			}
			first, last = false, next
		}
		select {
		case <-ctx.Done():
			return nil
		case <-tick.C:
		}
	}
	return nil
}

func macTrayActions(ctx context.Context, in io.Reader, notify func(string)) (bool, error) {
	scanner := bufio.NewScanner(in)
	scanner.Buffer(make([]byte, 64), 64)
	for scanner.Scan() {
		if ctx.Err() != nil {
			return false, nil
		}
		action := scanner.Text()
		switch action {
		case "open", "local", "remote", "confirm", "pause-toggle", "quit":
			notify(action)
			if action == "quit" {
				return true, nil
			}
		default:
			return false, errors.New("unrecognized macOS menu action")
		}
	}
	return false, scanner.Err()
}

func RunTray(ctx context.Context, state func() TrayState, notify func(string)) error {
	if ctx.Err() != nil {
		return nil
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	path, err := exec.LookPath(filepath.Join(filepath.Dir(exe), "deskflow-switch-tray"))
	if err != nil {
		return errors.New("macOS menu companion deskflow-switch-tray is missing or not executable")
	}
	return runMacTray(ctx, state, notify, path)
}

func runMacTray(ctx context.Context, state func() TrayState, notify func(string), path string, args ...string) error {
	child, cancel := context.WithCancel(ctx)
	defer cancel()
	cmd := exec.CommandContext(child, path, args...)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	defer stdin.Close()
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	defer stdout.Close()
	// The helper removes its menu item when stdin reaches EOF. Allow it to
	// shut down gracefully but never block the controller on a stalled GUI.
	cmd.Cancel = stdin.Close
	cmd.WaitDelay = 2 * time.Second
	if err = cmd.Start(); err != nil {
		return fmt.Errorf("start macOS menu: %w", err)
	}
	sent := make(chan error, 1)
	go func() {
		sent <- macTrayUpdates(child, stdin, state)
		cancel()
	}()
	quit, readErr := macTrayActions(child, stdout, notify)
	cancel()
	writeErr := <-sent
	waitErr := cmd.Wait()
	if ctx.Err() != nil || quit {
		return nil
	}
	if readErr != nil {
		return fmt.Errorf("read macOS menu: %w", readErr)
	}
	if writeErr != nil {
		return fmt.Errorf("update macOS menu: %w", writeErr)
	}
	if waitErr != nil {
		return fmt.Errorf("macOS menu: %w", waitErr)
	}
	return errors.New("macOS menu closed unexpectedly")
}
