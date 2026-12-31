package display

// The ddcutil adapter is kept portable so its parsers and hot-plug checks can
// be exercised in CI without a Linux desktop, monitor or elevated privileges.

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

type ddcutilAdapter struct {
	run      func(context.Context, ...string) ([]byte, error)
	drm      string
	readlink func(string) (string, error)
}

type ddcutilDevice struct {
	Monitor
	bus int
}

var (
	ddcDisplayLine = regexp.MustCompile("^Display[[:space:]]+[1-9][0-9]*$")
	ddcBusPath     = regexp.MustCompile("^/dev/i2c-([0-9]{1,6})$")
	ddcBusLink     = regexp.MustCompile("^i2c-([0-9]{1,6})$")
	ddcConnector   = regexp.MustCompile("^card[0-9]+-[A-Za-z0-9][A-Za-z0-9_.-]{0,63}$")
	ddcShortID     = regexp.MustCompile("^ddc-([0-9a-f]{24})$")
	ddcDRMID       = regexp.MustCompile("^drm-(card[0-9]+-[A-Za-z0-9][A-Za-z0-9_.-]{0,63})-([0-9a-f]{24})$")
)

// Do not expose EDID serial numbers in the UI, config or error messages.
func ddcFingerprint(identity []byte) string {
	digest := sha256.Sum256(identity)
	return fmt.Sprintf("%x", digest[:12])
}

// Linux exposes a per-connector symlink to its current DDC bus. Read the
// identity from the same connector before each operation instead of trusting a
// possibly stale /dev/i2c-N number or a display ordinal assigned by ddcutil.
func (d ddcutilAdapter) drmIdentity(connector string) (id string, bus int, ok bool) {
	if d.drm == "" || d.readlink == nil || !ddcConnector.MatchString(connector) {
		return "", 0, false
	}
	base := filepath.Join(d.drm, connector)
	link, err := d.readlink(filepath.Join(base, "ddc"))
	if err != nil {
		return "", 0, false
	}
	match := ddcBusLink.FindStringSubmatch(filepath.Base(link))
	if match == nil {
		return "", 0, false
	}
	raw, err := os.ReadFile(filepath.Join(base, "edid"))
	if err != nil || len(raw) < 128 || !bytes.HasPrefix(raw, []byte{0, 255, 255, 255, 255, 255, 255, 0}) {
		return "", 0, false
	}
	var checksum byte
	for _, b := range raw[:128] {
		checksum += b
	}
	if checksum != 0 {
		return "", 0, false
	}
	current, err := d.readlink(filepath.Join(base, "ddc"))
	if err != nil || current != link {
		return "", 0, false
	}
	bus, _ = strconv.Atoi(match[1])
	return "drm-" + connector + "-" + ddcFingerprint(raw[:128]), bus, true
}

type ddcutilBlock struct {
	busPath, connector, monitor string
}

func (d ddcutilAdapter) device(block ddcutilBlock) (ddcutilDevice, error) {
	match := ddcBusPath.FindStringSubmatch(block.busPath)
	if match == nil {
		return ddcutilDevice{}, errors.New("ddcutil reported an invalid I2C device")
	}
	bus, _ := strconv.Atoi(match[1])
	parts := strings.SplitN(block.monitor, ":", 3)
	if len(parts) < 2 || strings.TrimSpace(parts[0]) == "" || strings.IndexFunc(block.monitor, unicode.IsControl) != -1 {
		return ddcutilDevice{}, fmt.Errorf("ddcutil did not report a usable identity on I2C bus %d", bus)
	}
	name := strings.TrimSpace(parts[1])
	if name == "" {
		name = strings.TrimSpace(parts[0])
	}
	port := "i2c-" + strconv.Itoa(bus)
	if ddcConnector.MatchString(block.connector) {
		port = block.connector
	}
	// On older kernels or adapters without a DDC symlink, detect again for
	// each operation. Port + monitor protects against duplicate serials.
	id := "ddc-" + ddcFingerprint([]byte(port+"\x00"+block.monitor))
	if drmID, currentBus, ok := d.drmIdentity(block.connector); ok {
		if currentBus != bus {
			return ddcutilDevice{}, errors.New("DDC bus changed during discovery; list the displays again")
		}
		id = drmID
	}
	return ddcutilDevice{Monitor: Monitor{ID: id, Name: name + " (" + port + ")"}, bus: bus}, nil
}

// detect --brief uses one block per monitor. Invalid displays (including most
// laptop panels) and USB-only monitors must never become I2C targets.
func (d ddcutilAdapter) parseDevices(output []byte) ([]ddcutilDevice, error) {
	devices := make([]ddcutilDevice, 0)
	var block *ddcutilBlock
	seenBus := make(map[int]bool)
	seenID := make(map[string]bool)
	finish := func() error {
		if block == nil || block.busPath == "" {
			return nil
		}
		dev, err := d.device(*block)
		if err != nil {
			return err
		}
		if seenBus[dev.bus] || seenID[dev.ID] {
			return errors.New("ddcutil reported an ambiguous monitor or I2C bus; refusing to select a display")
		}
		seenBus[dev.bus], seenID[dev.ID] = true, true
		devices = append(devices, dev)
		return nil
	}
	for _, raw := range strings.Split(string(output), "\n") {
		line := strings.TrimSpace(raw)
		valid := ddcDisplayLine.MatchString(line)
		if valid || strings.HasPrefix(line, "Display ") || strings.HasPrefix(line, "Invalid display") {
			if err := finish(); err != nil {
				return nil, err
			}
			block = nil
			if valid {
				block = &ddcutilBlock{}
			}
			continue
		}
		if block == nil {
			continue
		}
		key, value, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		var field *string
		switch strings.TrimSpace(key) {
		case "I2C bus":
			field = &block.busPath
		case "DRM connector":
			field = &block.connector
		case "Monitor":
			field = &block.monitor
		default:
			continue
		}
		if *field != "" {
			return nil, errors.New("duplicate display field in ddcutil output")
		}
		*field = strings.TrimSpace(value)
	}
	if err := finish(); err != nil {
		return nil, err
	}
	return devices, nil
}

func (d ddcutilAdapter) discover(ctx context.Context) ([]ddcutilDevice, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	output, err := d.run(ctx, "detect", "--brief")
	if err != nil {
		return nil, err
	}
	devices, err := d.parseDevices(output)
	if err != nil {
		return nil, err
	}
	if len(devices) == 0 {
		return nil, fmt.Errorf("%w: no I2C display detected; check DDC/CI, i2c-dev and user access with ddcutil detect --brief", ErrUnsupported)
	}
	return devices, nil
}

func (d ddcutilAdapter) resolve(ctx context.Context, id string) (int, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	if match := ddcDRMID.FindStringSubmatch(id); match != nil {
		// Refuse to fall back by ordinal or name if an exact EDID match
		// disappears, even if only one other monitor remains.
		if liveID, bus, ok := d.drmIdentity(match[1]); ok && liveID == id {
			return bus, nil
		}
		return 0, errors.New("selected monitor or DDC connector changed; list the displays again")
	}
	if !ddcShortID.MatchString(id) {
		return 0, errors.New("an exact Linux monitor ID from the display list is required")
	}
	devices, err := d.discover(ctx)
	if err != nil {
		return 0, err
	}
	for _, dev := range devices {
		if dev.ID == id {
			return dev.bus, nil
		}
	}
	return 0, errors.New("selected monitor no longer present; list the displays again")
}

func (d ddcutilAdapter) read(ctx context.Context, id string) (int, error) {
	bus, err := d.resolve(ctx, id)
	if err != nil {
		return 0, err
	}
	output, err := d.run(ctx, "--bus", strconv.Itoa(bus), "getvcp", "60", "--terse")
	if err != nil {
		return 0, err
	}
	return ddcInputSource(output)
}

func (d ddcutilAdapter) write(ctx context.Context, id string, source int) error {
	if source < 1 || source > 255 {
		return errors.New("DDC input source must be between 1 and 255")
	}
	bus, err := d.resolve(ctx, id)
	if err != nil {
		return err
	}
	// ddcutil takes feature codes in hex and input values in decimal. Let
	// the caller perform readback after the monitor has had time to switch.
	_, err = d.run(ctx, "--bus", strconv.Itoa(bus), "setvcp", "60", strconv.Itoa(source), "--noverify")
	return err
}

func ddcHexByte(s string) (int, bool) {
	s = strings.ToLower(s)
	if strings.HasPrefix(s, "0x") {
		s = s[2:]
	} else {
		s = strings.TrimPrefix(s, "x")
	}
	n, err := strconv.ParseUint(s, 16, 8)
	return int(n), err == nil && len(s) <= 2
}

// Parse only the machine-readable result for feature 0x60. Never mistake
// a warning, the monitor number, or a maximum for an input code.
func ddcInputSource(output []byte) (int, error) {
	var source int
	for _, line := range strings.Split(string(output), "\n") {
		t := strings.Fields(line)
		if len(t) < 2 || t[0] != "VCP" {
			continue
		}
		if feature, ok := ddcHexByte(t[1]); !ok || feature != 0x60 {
			continue
		}
		if source != 0 {
			return 0, errors.New("ambiguous VCP 0x60 response")
		}
		var ok bool
		switch {
		case len(t) == 4 && t[2] == "SNC":
			source, ok = ddcHexByte(t[3])
		case len(t) == 7 && t[2] == "CNC":
			// Complex non-continuous output is MH ML SH SL. Input is SL.
			for _, b := range t[3:] {
				source, ok = ddcHexByte(b)
				if !ok {
					break
				}
			}
		case len(t) == 5 && t[2] == "C":
			current, e1 := strconv.ParseUint(t[3], 10, 8)
			_, e2 := strconv.ParseUint(t[4], 10, 16)
			source, ok = int(current), e1 == nil && e2 == nil
		}
		if !ok || source == 0 {
			return 0, errors.New("monitor returned an invalid or unsupported VCP 0x60 input")
		}
	}
	if source == 0 {
		return 0, errors.New("ddcutil returned no VCP 0x60 input; check monitor DDC/CI support")
	}
	return source, nil
}
