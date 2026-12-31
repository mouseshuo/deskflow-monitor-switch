package display

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"time"
)

// Finder-launched apps have a minimal PATH. Recognise both Homebrew prefixes
// and MacPorts without asking users to add a shell or an arbitrary command.
func macProgram(name string) string {
	for _, dir := range []string{"/opt/homebrew/bin", "/usr/local/bin", "/opt/local/bin", ""} {
		if p, err := exec.LookPath(filepath.Join(dir, name)); err == nil && filepath.IsAbs(p) {
			return p
		}
	}
	return ""
}

func macPointer() string {
	exe, err := os.Executable()
	if err != nil {
		return ""
	}
	p := filepath.Join(filepath.Dir(exe), "deskflow-switch-pointer")
	if _, err := exec.LookPath(p); err != nil {
		return ""
	}
	return p
}

func macRun(ctx context.Context, exe string, args ...string) ([]byte, error) {
	c, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(c, exe, args...)
	cmd.WaitDelay = time.Second
	data, err := cmd.Output()
	if c.Err() != nil {
		return nil, c.Err()
	}
	if err != nil {
		// Don't forward tool output containing display serials or host details.
		return nil, fmt.Errorf("%s command failed: %w. Check DDC/CI support for this cable and input", filepath.Base(exe), err)
	}
	return data, nil
}

func macDriver(ctx context.Context) (macBackend, error) {
	if err := ctx.Err(); err != nil {
		return macBackend{}, err
	}
	kind := os.Getenv("DESKFLOW_SWITCH_MAC_DDC")
	if kind != "" && kind != macBD && kind != macM1 {
		return macBackend{}, errors.New("DESKFLOW_SWITCH_MAC_DDC must be m1ddc or betterdisplay")
	}
	var tool, path string
	if kind != macBD && (runtime.GOARCH == "arm64" || kind == macM1) {
		tool, path = macM1, macProgram(macM1)
		// The official arm64 package contains a pinned helper. Intel Macs
		// must never attempt to execute this architecture-specific binary.
		if path == "" && runtime.GOARCH == "arm64" {
			if exe, err := os.Executable(); err == nil {
				candidate := filepath.Join(filepath.Dir(exe), "m1ddc")
				if p, e := exec.LookPath(candidate); e == nil && filepath.IsAbs(p) {
					path = p
				}
			}
		}
		if path == "" && kind == macM1 {
			return macBackend{}, fmt.Errorf("%w: install m1ddc for Apple Silicon", ErrUnsupported)
		}
	}
	if path == "" {
		// Do not launch the GUI automatically when the user has quit it.
		if _, err := macRun(ctx, "/usr/bin/pgrep", "-u", strconv.Itoa(os.Getuid()), "-x", "BetterDisplay"); err != nil {
			if ctx.Err() != nil {
				return macBackend{}, ctx.Err()
			}
			return macBackend{}, fmt.Errorf("%w: start BetterDisplay with CLI access enabled or install m1ddc on Apple Silicon", ErrUnsupported)
		}
		tool, path = macBD, macProgram("betterdisplaycli")
		if path == "" {
			const app = "/Applications/BetterDisplay.app/Contents/MacOS/BetterDisplay"
			if _, err := exec.LookPath(app); err != nil {
				return macBackend{}, fmt.Errorf("%w: enable the BetterDisplay CLI launcher", ErrUnsupported)
			}
			path = app
		}
	}
	return macBackend{tool: tool, run: func(c context.Context, args ...string) ([]byte, error) {
		return macRun(c, path, args...)
	}}, nil
}

func List(ctx context.Context) ([]Monitor, error) {
	if helper := macPointer(); helper != "" {
		data, err := macRun(ctx, helper, "--list")
		if err != nil {
			return nil, err
		}
		return macJSONList(data)
	}
	driver, err := macDriver(ctx)
	if err != nil {
		return nil, err
	}
	return driver.list(ctx)
}

func Read(ctx context.Context, id string) (int, error) {
	driver, err := macDriver(ctx)
	if err != nil {
		return 0, err
	}
	return driver.input(ctx, id, false, 0)
}

func Write(ctx context.Context, id string, source int) error {
	driver, err := macDriver(ctx)
	if err != nil {
		return err
	}
	_, err = driver.input(ctx, id, true, source)
	return err
}

func WatchLeft(ctx context.Context, emit func()) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	helper := macPointer()
	if helper == "" {
		return fmt.Errorf("%w: install deskflow-switch-pointer next to the macOS executable", ErrUnsupported)
	}
	child, cancel := context.WithCancel(ctx)
	defer cancel()
	cmd := exec.CommandContext(child, helper, "--watch-left")
	reader, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err = cmd.Start(); err != nil {
		return fmt.Errorf("%w: cannot start macOS click helper: %w", ErrUnsupported, err)
	}
	var buf [32]byte
	for {
		n, readErr := reader.Read(buf[:])
		if ctx.Err() != nil {
			break
		}
		for _, edge := range buf[:n] {
			if edge != 1 {
				cancel()
				_ = cmd.Wait()
				return errors.New("unexpected response from macOS click helper")
			}
		}
		if n > 0 {
			emit()
		}
		if readErr != nil {
			if !errors.Is(readErr, io.EOF) {
				err = readErr
			}
			break
		}
	}
	cancel()
	waitErr := cmd.Wait()
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if err != nil {
		return err
	}
	if waitErr != nil {
		return fmt.Errorf("macOS click helper stopped: %w", waitErr)
	}
	return errors.New("macOS click helper stopped unexpectedly")
}

func RemoteBusy() bool { return false }
