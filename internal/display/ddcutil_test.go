package display

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const ddcFixture = `Invalid display
   I2C bus: /dev/i2c-0
   Monitor: LCD:Internal panel:
   DDC communication failed

Display 1
   I2C bus:          /dev/i2c-7
   DRM connector:    card0-DP-1
   drm_connector_id: 315
   Monitor:          DEL:Wide display:TEST_SERIAL_1

Display 2
   I2C bus: /dev/i2c-12
   DRM connector: card1-HDMI-A-2
   Monitor: DEL:Wide display:TEST_SERIAL_2

Display 3
   USB bus/device: 1.2
   Monitor: USB:Unsupported:
`

func TestDDCDiscovery(t *testing.T) {
	d := ddcutilAdapter{}
	devices, err := d.parseDevices([]byte(strings.ReplaceAll(ddcFixture, "\n", "\r\n")))
	if err != nil || len(devices) != 2 {
		t.Fatalf("devices: %+v, err: %v", devices, err)
	}
	if devices[0].ID == devices[1].ID || devices[0].bus != 7 || devices[1].bus != 12 {
		t.Fatalf("wrong identities: %+v", devices)
	}
	if devices[0].Name != "Wide display (card0-DP-1)" || !ddcShortID.MatchString(devices[0].ID) {
		t.Fatalf("wrong display: %+v", devices[0])
	}
	for _, item := range devices {
		if strings.Contains(item.Name+item.ID, "TEST_SERIAL") {
			t.Fatal("serial exposed")
		}
	}

	for _, invalid := range []string{
		strings.Replace(ddcFixture, "i2c-12", "i2c-7", 1),
		strings.Replace(ddcFixture, "i2c-12", "i2c-12 --bus 5", 1),
		strings.Replace(ddcFixture, "TEST_SERIAL_1", "TEST_SERIAL_1\x1b[99m", 1),
		ddcFixture + "\nDisplay 4\n I2C bus: /dev/i2c-1\n  Monitor: DEL:Wide display:TEST_SERIAL_1\n DRM connector: card0-DP-1",
		"Display 1\n I2C bus: /dev/i2c-2\n Monitor: Unknown",
		"Display 1\n I2C bus: /dev/i2c-2\n I2C bus: /dev/i2c-3\n Monitor: ABC:Screen:",
	} {
		if _, err := d.parseDevices([]byte(invalid)); err == nil {
			t.Errorf("accepted ambiguous or invalid display list: %q", invalid)
		}
	}

	for _, empty := range []string{"No displays found", "Invalid display\n I2C bus: /dev/i2c-1\n Monitor: ABC:Screen:\n", "Display 2 (phantom)\n I2C bus: /dev/i2c-2"} {
		if items, err := d.parseDevices([]byte(empty)); err != nil || len(items) != 0 {
			t.Errorf("unexpected display: %q: %+v %v", empty, items, err)
		}
	}
}

func TestDDCInputSource(t *testing.T) {
	for _, sample := range []struct {
		raw  string
		want int
	}{
		{"VCP 60 SNC x11\n", 17},
		{"warning: retrying on bus 10\nVCP 60 SNC x0f\n", 15},
		{"VCP 10 C 50 100\r\nVCP 0x60  SNC 0x12\r\n", 18},
		{"VCP 60 SNC 0F", 15},
		{"VCP 60 CNC x00 xff x00 x12", 18},
		{"VCP 60 C 17 255", 17},
		{"VCP 60 SNC xFF", 255},
	} {
		got, err := ddcInputSource([]byte(sample.raw))
		if err != nil || got != sample.want {
			t.Errorf("%q: got %d %v, want %d", sample.raw, got, err, sample.want)
		}
	}
	for _, raw := range []string{"", "VCP 10 C 17 18", "VCP 60", "VCP 60 ERR", "VCP 60 SNC x00", "VCP 60 SNC x123", "VCP 60 SNC xZZ", "VCP 60 SNC 0xx11", "VCP 60 SNC x11\nVCP 60 SNC x12", "VCP 60 C 256 512", "VCP 60 C 17 invalid", "VCP 60 CNC xXX xff x00 x12", "VCP 60 CNC x00 xff x00"} {
		if got, err := ddcInputSource([]byte(raw)); err == nil {
			t.Errorf("accepted %q as %d", raw, got)
		}
	}
}

func TestDDCSelectsSamePortAfterBusChange(t *testing.T) {
	ctx := context.Background()
	var calls [][]string
	attached := ddcFixture
	d := ddcutilAdapter{run: func(ctx context.Context, args ...string) ([]byte, error) {
		calls = append(calls, args)
		if args[0] == "detect" {
			return []byte(attached), nil
		}
		return []byte("VCP 60 SNC x0f"), nil
	}}
	list, err := d.discover(ctx)
	if err != nil || len(list) != 2 {
		t.Fatal("discover", list, err)
	}
	id := list[1].ID
	attached = strings.ReplaceAll(strings.ReplaceAll(ddcFixture, "i2c-12", "i2c-9"), "Display 2", "Display 5")
	if val, err := d.read(ctx, id); err != nil || val != 15 {
		t.Fatalf("read: %d %v", val, err)
	}
	if err := d.write(ctx, id, 18); err != nil {
		t.Fatal(err)
	}
	want := [][]string{{"detect", "--brief"}, {"detect", "--brief"}, {"--bus", "9", "getvcp", "60", "--terse"}, {"detect", "--brief"}, {"--bus", "9", "setvcp", "60", "18", "--noverify"}}
	if !reflect.DeepEqual(calls, want) {
		t.Fatalf("wrong calls: %v", calls)
	}

	for _, bad := range []string{"", " ", "1", "/dev/i2c-7", "drm-../../other-4f5dc8be7ef4b9049ffdf2af", strings.ToUpper(id)} {
		if err := d.write(ctx, bad, 18); err == nil {
			t.Errorf("accepted %q", bad)
		}
	}
	for _, bad := range []int{-1, 0, 256, 65536} {
		if err := d.write(ctx, id, bad); err == nil {
			t.Errorf("accepted %d", bad)
		}
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if err := d.write(cancelled, id, 15); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancellation: %v", err)
	}
	if len(calls) != len(want) {
		t.Fatalf("unexpected command after invalid input: %v", calls[len(want):])
	}

	for _, different := range []string{
		"No displays found",
		strings.ReplaceAll(ddcFixture, "TEST_SERIAL_2", "TEST_REPLACEMENT"),
		strings.ReplaceAll(ddcFixture, "HDMI-A-2", "DP-2"),
		strings.ReplaceAll(ddcFixture, "i2c-12", "i2c-7"),
	} {
		calls = nil
		attached = different
		if err := d.write(ctx, id, 17); err == nil {
			t.Fatal("unexpected success after display change")
		}
		if len(calls) != 1 || calls[0][0] != "detect" {
			t.Fatalf("unexpected command with uncertain identity: %v", calls)
		}
	}
}

func TestDDCLegacyIdentityBindsBus(t *testing.T) {
	d := ddcutilAdapter{}
	one, err := d.device(ddcutilBlock{busPath: "/dev/i2c-0", monitor: "ACM:Monitor:"})
	if err != nil {
		t.Fatal(err)
	}
	two, err := d.device(ddcutilBlock{busPath: "/dev/i2c-1", monitor: "ACM:Monitor:"})
	if err != nil || one.ID == two.ID || one.Name == two.Name {
		t.Fatalf("duplicate legacy IDs: %v %v %v", one, two, err)
	}
}

func TestDDCDRMRevalidatesBeforeWriting(t *testing.T) {
	root := t.TempDir()
	monitor := filepath.Join(root, "card0-DP-1")
	if err := os.Mkdir(monitor, 0700); err != nil {
		t.Fatal(err)
	}
	var link = "i2c-7"
	readlink := func(name string) (string, error) {
		if name != filepath.Join(monitor, "ddc") || link == "" {
			return "", os.ErrNotExist
		}
		return filepath.Join(root, link), nil
	}
	edid := func(sn byte, broken bool) {
		t.Helper()
		raw := make([]byte, 128)
		copy(raw, []byte{0, 255, 255, 255, 255, 255, 255, 0})
		raw[12] = sn
		for _, b := range raw[:127] {
			raw[127] -= b
		}
		if broken {
			raw[5] = 0
		}
		if err := os.WriteFile(filepath.Join(monitor, "edid"), raw, 0600); err != nil {
			t.Fatal(err)
		}
	}
	edid(1, false)
	var calls [][]string
	d := ddcutilAdapter{drm: root, readlink: readlink, run: func(_ context.Context, args ...string) ([]byte, error) {
		calls = append(calls, args)
		return []byte("VCP 60 SNC x12"), nil
	}}
	list, err := d.parseDevices([]byte(ddcFixture))
	if err != nil || len(list) != 2 || !ddcDRMID.MatchString(list[0].ID) {
		t.Fatalf("DRM discovery: %+v %v", list, err)
	}
	id := list[0].ID
	link = "i2c-22"
	if err := d.write(context.Background(), id, 18); err != nil {
		t.Fatal(err)
	}
	if len(calls) != 1 || calls[0][1] != "22" || calls[0][2] != "setvcp" {
		t.Fatalf("wrong fast-path call: %v", calls)
	}
	if _, err := d.parseDevices([]byte(ddcFixture)); err == nil {
		t.Fatal("allowed inconsistent connector and bus")
	}
	edid(2, false)
	if err := d.write(context.Background(), id, 18); err == nil {
		t.Fatal("wrote to new monitor on reused port")
	}
	edid(1, true)
	if err := d.write(context.Background(), id, 18); err == nil {
		t.Fatal("wrote using invalid EDID")
	}
	link = ""
	if _, err := d.read(context.Background(), id); err == nil {
		t.Fatal("read by ordinal after connector disappeared")
	}
	if len(calls) != 1 {
		t.Errorf("wrong fallback triggered: %v", calls)
	}
}

func TestDDCDiscoveryError(t *testing.T) {
	ctx := context.Background()
	d := ddcutilAdapter{run: func(context.Context, ...string) ([]byte, error) {
		return []byte("No displays detected\n"), nil
	}}
	if _, err := d.discover(ctx); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("missing display: %v", err)
	}
	d.run = func(context.Context, ...string) ([]byte, error) { return nil, context.DeadlineExceeded }
	if _, err := d.discover(ctx); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("timeout: %v", err)
	}
}

func TestDDCBusRace(t *testing.T) {
	// A disconnect while an EDID is being read must invalidate the fast path.
	root := t.TempDir()
	port := filepath.Join(root, "card0-HDMI-A-1")
	if err := os.Mkdir(port, 0700); err != nil {
		t.Fatal(err)
	}
	edid := make([]byte, 128)
	copy(edid, []byte{0, 255, 255, 255, 255, 255, 255, 0})
	edid[127] = 6
	if err := os.WriteFile(filepath.Join(port, "edid"), edid, 0600); err != nil {
		t.Fatal(err)
	}
	links := []string{"i2c-14", "i2c-15"}
	d := ddcutilAdapter{drm: root, readlink: func(string) (string, error) {
		value := links[0]
		links = links[1:]
		return value, nil
	}}
	if _, _, ok := d.drmIdentity("card0-HDMI-A-1"); ok {
		t.Fatal("accepted changing DDC bus")
	}
	if len(links) != 0 {
		t.Fatal("did not recheck the DDC symlink")
	}
}
