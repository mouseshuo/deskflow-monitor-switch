package desktop

import (
	"bufio"
	"context"
	_ "embed"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"time"
)

//go:embed linux_tray.py
var linuxTrayHelper string

// Send a compact record of preset flags. The helper never receives log lines,
// URLs, monitor names or other untrusted strings from the controller.
func linuxTrayFrame(s TrayState) string {
	if s.Side != "local" && s.Side != "remote" {
		s.Side = "unknown"
	}
	if s.Input < 0 || s.Input > 255 {
		s.Input = 0
	}
	s.Armed = s.Configured && !s.Paused && s.Armed && s.Side != "unknown"
	return fmt.Sprintf("%t %t %t %s %d\n", s.Configured, s.Paused, s.Armed, s.Side, s.Input)
}

func linuxTrayStartupError(signal string) error {
	switch signal {
	case "no-display":
		return errors.New("Linux tray needs a graphical desktop; use the control panel")
	case "no-gtk":
		return errors.New("Linux tray needs Python 3, PyGObject and GTK 3; use the control panel")
	case "no-indicator":
		return errors.New("Linux tray needs AyatanaAppIndicator3 or AppIndicator3; use the control panel")
	default:
		return errors.New("Linux tray could not start; use the control panel")
	}
}

func RunTray(ctx context.Context, state func() TrayState, notify func(string)) error {
	if ctx.Err() != nil {
		return nil
	}
	if os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "" {
		return linuxTrayStartupError("no-display")
	}
	if state == nil || notify == nil {
		return errors.New("Linux tray callbacks required")
	}

	return runLinuxTrayProcess(ctx, state, notify, func(child context.Context) *exec.Cmd {
		// Keep system packages for GI, ignoring PYTHONPATH, the current
		// directory, and per-user site packages.
		return exec.CommandContext(child, "python3", "-I", "-B", "-u", "-c", linuxTrayHelper)
	})
}

func runLinuxTrayProcess(ctx context.Context, state func() TrayState, notify func(string), command func(context.Context) *exec.Cmd) error {
	child, cancel := context.WithCancel(ctx)
	defer cancel()
	cmd := command(child)
	in, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	defer out.Close()
	// Close the state pipe first so GTK can withdraw its indicator. If it
	// is stuck opening a display, the Go runtime stops it after WaitDelay.
	cmd.Cancel = in.Close
	cmd.WaitDelay = 1500 * time.Millisecond
	if err := cmd.Start(); err != nil {
		if ctx.Err() != nil {
			return nil
		}
		return linuxTrayStartupError("no-gtk")
	}
	defer func() {
		cancel()
		_ = out.Close()
		_ = cmd.Wait()
	}()
	lines := make(chan string)
	go func() {
		defer close(lines)
		scanner := bufio.NewScanner(out)
		scanner.Buffer(make([]byte, 128), 128)
		for scanner.Scan() {
			select {
			case lines <- scanner.Text():
			case <-child.Done():
				return
			}
		}
	}()
	err = runLinuxTrayProtocol(ctx, lines, in, state, notify)
	if ctx.Err() != nil {
		return nil
	}
	return err
}

// Keep the protocol one-way for each pipe. The controller owns all actions
// and application state, including whether an armed handoff is still valid.
func runLinuxTrayProtocol(ctx context.Context, lines <-chan string, in io.Writer, state func() TrayState, notify func(string)) error {
	timer := time.NewTimer(8 * time.Second)
	defer timer.Stop()
	last := ""
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-timer.C:
			if last == "" {
				return linuxTrayStartupError("")
			}
		case action, open := <-lines:
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if last == "" {
				if !open || action != "ready" {
					return linuxTrayStartupError(action)
				}
			} else {
				if !open {
					return errors.New("Linux tray closed; the control panel is still available")
				}
				switch action {
				case "open", "local", "remote", "confirm", "pause-toggle", "quit":
					notify(action)
					if action == "quit" {
						return nil
					}
				default:
					return errors.New("invalid message from Linux tray")
				}
			}
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		frame := linuxTrayFrame(state())
		if frame != last {
			if _, err := io.WriteString(in, frame); err != nil {
				if ctx.Err() != nil {
					return ctx.Err()
				}
				return fmt.Errorf("update Linux tray: %w", err)
			}
			last = frame
		}
		timer.Reset(time.Second)
	}
}
