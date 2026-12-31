package display

import (
	"bufio"
	"context"
	_ "embed"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
)

//go:embed linux_button.py
var linuxButtonHelper string

// WatchLeft observes XI2 button-down events without grabbing the pointer.
// XWayland cannot see native Wayland clients, so do not claim partial support.
func WatchLeft(ctx context.Context, emit func()) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	session := strings.ToLower(os.Getenv("XDG_SESSION_TYPE"))
	if session == "wayland" || (session != "x11" && os.Getenv("WAYLAND_DISPLAY") != "") {
		return fmt.Errorf("%w: global click detection requires X11; use a compositor shortcut or follow mode on Wayland", ErrUnsupported)
	}
	if os.Getenv("DISPLAY") == "" {
		return fmt.Errorf("%w: no X11 display; use manual confirmation or follow mode", ErrUnsupported)
	}
	if emit == nil {
		return errors.New("nil mouse button callback")
	}

	childCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	// The helper is embedded in the executable and never reads user input
	// from stdin. Its idle pipe lets it exit if the parent dies unexpectedly.
	cmd := exec.CommandContext(childCtx, "python3", "-I", "-S", "-B", "-u", "-c", linuxButtonHelper)
	cmd.WaitDelay = time.Second
	parent, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	defer parent.Close()
	out, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	defer out.Close()
	if err := cmd.Start(); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return fmt.Errorf("%w: X11 click detection needs Python 3, libX11 and libXi (%v)", ErrUnsupported, err)
	}
	ready := false
	lines := bufio.NewScanner(out)
reading:
	for lines.Scan() {
		if ctx.Err() != nil {
			break
		}
		switch {
		case !ready && lines.Text() == "ready":
			ready = true
		case ready && lines.Text() == "left":
			emit()
		default:
			cancel()
			break reading
		}
	}
	if lines.Err() != nil {
		cancel()
	}
	err = cmd.Wait()
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if !ready {
		return fmt.Errorf("%w: cannot subscribe to X11 mouse buttons; check DISPLAY, Python 3, libX11 and libXi", ErrUnsupported)
	}
	if err != nil {
		return fmt.Errorf("X11 click watcher: %w", err)
	}
	if err := lines.Err(); err != nil {
		return err
	}
	return errors.New("X11 click watcher stopped unexpectedly")
}
