// Package display provides per-platform DDC/CI and left-click adapters.
package display

import "errors"

type Monitor struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

var ErrUnsupported = errors.New("feature unavailable on this desktop")

// Implement each of these in the corresponding GOOS files.
// func List(ctx context.Context) ([]Monitor, error)
// func Read(ctx context.Context, id string) (int, error)
// func Write(ctx context.Context, id string, source int) error
// func WatchLeft(ctx context.Context, emit func()) error
// func RemoteBusy() bool
// Non-empty monitor IDs must match exactly, never redirect to a different display.
// The driver deals only with the selected monitor and VCP code 0x60.
// WatchLeft blocks until cancellation, reporting only button-down edges, never keys.
// RemoteBusy returns true only when a known remote-control app is in the foreground.
