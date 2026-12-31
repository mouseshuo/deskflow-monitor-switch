package display

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"time"
)

var linuxDDC = ddcutilAdapter{run: runDDCUtil, drm: "/sys/class/drm", readlink: os.Readlink}

func runDDCUtil(ctx context.Context, args ...string) ([]byte, error) {
	// All arguments are constants or validated decimal numbers. No shell or
	// privilege escalation. Keep ddcutil's normal per-user timing settings.
	cmd := exec.CommandContext(ctx, "ddcutil", args...)
	cmd.Env = append(os.Environ(), "LC_ALL=C")
	cmd.WaitDelay = time.Second
	out, err := cmd.Output()
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if errors.Is(err, exec.ErrNotFound) {
		return nil, fmt.Errorf("%w: install ddcutil to control Linux monitors", ErrUnsupported)
	}
	var status *exec.ExitError
	if errors.As(err, &status) {
		// ddcutil diagnostics may contain unredacted serial numbers.
		msg := bytes.ToLower(append(out, status.Stderr...))
		if bytes.Contains(msg, []byte("permission denied")) || bytes.Contains(msg, []byte("insufficient permissions")) {
			return nil, errors.New("ddcutil cannot access the I2C bus; check your distribution's ddcutil udev rules")
		}
		return nil, fmt.Errorf("ddcutil %w; check DDC/CI and run ddcutil detect --brief", err)
	}
	return out, err
}

func List(ctx context.Context) ([]Monitor, error) {
	devices, err := linuxDDC.discover(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]Monitor, 0, len(devices))
	for _, dev := range devices {
		result = append(result, dev.Monitor)
	}
	return result, nil
}

func Read(ctx context.Context, id string) (int, error) {
	return linuxDDC.read(ctx, id)
}

func Write(ctx context.Context, id string, source int) error {
	return linuxDDC.write(ctx, id, source)
}

// There is no portable foreground-application API on Linux/Wayland.
func RemoteBusy() bool { return false }
