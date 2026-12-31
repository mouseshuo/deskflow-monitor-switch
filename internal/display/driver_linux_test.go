package display

import (
	"context"
	"errors"
	"testing"
)

func TestLinuxUnavailableTools(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	if _, err := List(context.Background()); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("missing ddcutil should be actionable: %v", err)
	}
	t.Setenv("DISPLAY", ":1")
	t.Setenv("WAYLAND_DISPLAY", "")
	t.Setenv("XDG_SESSION_TYPE", "x11")
	if err := WatchLeft(context.Background(), func() { t.Error("unexpected click") }); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("missing Python: %v", err)
	}
}

func TestLinuxUnavailableSessions(t *testing.T) {
	for _, test := range []struct{ kind, display, wayland string }{
		{"wayland", ":1", "wayland-0"},
		{"", ":1", "wayland-0"},
		{"wayland", ":1", ""},
		{"tty", "", ""},
	} {
		t.Setenv("XDG_SESSION_TYPE", test.kind)
		t.Setenv("DISPLAY", test.display)
		t.Setenv("WAYLAND_DISPLAY", test.wayland)
		if err := WatchLeft(context.Background(), func() { t.Error("unexpected click") }); !errors.Is(err, ErrUnsupported) {
			t.Fatalf("unsupported session %v: %v", test, err)
		}
	}
}

func TestLinuxCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := List(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("list: %v", err)
	}
	if _, err := Read(ctx, "irrelevant"); !errors.Is(err, context.Canceled) {
		t.Fatalf("read: %v", err)
	}
	if err := Write(ctx, "irrelevant", 0x11); !errors.Is(err, context.Canceled) {
		t.Fatalf("write: %v", err)
	}
	if err := WatchLeft(ctx, func() { t.Error("unexpected click") }); !errors.Is(err, context.Canceled) {
		t.Fatalf("watch: %v", err)
	}
}
