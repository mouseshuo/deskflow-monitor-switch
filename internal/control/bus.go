// Package control serializes monitor operations and ties fresh handoffs to input sources.
package control

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/mouseshuo/deskflow-monitor-switch/internal/display"
)

type Driver interface {
	List(context.Context) ([]display.Monitor, error)
	Read(context.Context, string) (int, error)
	Write(context.Context, string, int) error
}

type Native struct{}

func (Native) List(ctx context.Context) ([]display.Monitor, error) { return display.List(ctx) }
func (Native) Read(ctx context.Context, id string) (int, error)    { return display.Read(ctx, id) }
func (Native) Write(ctx context.Context, id string, code int) error {
	return display.Write(ctx, id, code)
}

// Virtual never reaches a real display, even if given a real monitor identifier.
type Virtual struct{ Input int }

const DemoID = "virtual:practice"

func (*Virtual) List(context.Context) ([]display.Monitor, error) {
	return []display.Monitor{{ID: DemoID, Name: "Virtual 27″"}}, nil
}
func (v *Virtual) Read(_ context.Context, id string) (int, error) {
	if id != DemoID {
		return 0, errors.New("no such virtual monitor")
	}
	return v.Input, nil
}
func (v *Virtual) Write(_ context.Context, id string, code int) error {
	if id != DemoID {
		return errors.New("no such virtual monitor")
	}
	v.Input = code
	return nil
}

type Result struct {
	Input     int  `json:"input"`
	Requested int  `json:"requested,omitempty"`
	Written   bool `json:"written"`
	Verified  bool `json:"verified"`
}

type Bus struct {
	driver    Driver
	gate      chan struct{}
	intervals []time.Duration
	// A cancelled write might already be changing the monitor. In that case,
	// an immediate read of the old value cannot prove the next intent succeeded.
	unsettled   string
	lastAttempt time.Time
}

func NewBus(d Driver) *Bus {
	intervals := []time.Duration{190 * time.Millisecond, 450 * time.Millisecond, 850 * time.Millisecond, 1300 * time.Millisecond, 1600 * time.Millisecond}
	if _, ok := d.(*Virtual); ok {
		intervals = []time.Duration{25 * time.Millisecond}
	}
	return &Bus{driver: d, gate: make(chan struct{}, 1), intervals: intervals}
}

func (b *Bus) lock(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case b.gate <- struct{}{}:
		if err := ctx.Err(); err != nil {
			b.unlock()
			return err
		}
		return nil
	}
}
func (b *Bus) unlock() { <-b.gate }
func (b *Bus) List(ctx context.Context) ([]display.Monitor, error) {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	if err := b.lock(ctx); err != nil {
		return nil, err
	}
	defer b.unlock()
	return b.driver.List(ctx)
}

func (b *Bus) read(ctx context.Context, id string) (int, error) {
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	code, err := b.driver.Read(ctx, id)
	if err == nil && (code < 1 || code > 255) {
		return 0, fmt.Errorf("invalid VCP 0x60 readback %d", code)
	}
	return code, err
}

func (b *Bus) Read(ctx context.Context, id string) (int, error) {
	if id == "" {
		return 0, errors.New("choose a monitor first")
	}
	if err := b.lock(ctx); err != nil {
		return 0, err
	}
	defer b.unlock()
	return b.read(ctx, id)
}

func wait(ctx context.Context, delay time.Duration) error {
	t := time.NewTimer(delay)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

// Select verifies an explicit input. Never guess an output, never repeat a
// successful write just because a monitor stopped replying after switching.
func (b *Bus) Select(ctx context.Context, id string, target int) (Result, error) {
	return b.selectInput(ctx, id, target, 0, nil)
}

// The gate also covers the cool-down. A superseded request may have reached
// the monitor before cancellation, so track writes here, not in the UI job.
func (b *Bus) selectInput(ctx context.Context, id string, target int, cooldown time.Duration, permit func() error) (result Result, err error) {
	result.Requested = target
	if id == "" || target < 1 || target > 255 {
		return result, errors.New("select one monitor and a valid input")
	}
	if err = b.lock(ctx); err != nil {
		return
	}
	defer b.unlock()
	delay := time.Until(b.lastAttempt.Add(cooldown))
	if b.unsettled == id {
		delay = max(delay, 220*time.Millisecond)
	}
	if delay > 0 {
		if err = wait(ctx, delay); err != nil {
			return
		}
	}
	current, err := b.read(ctx, id)
	if err != nil {
		return result, fmt.Errorf("preflight read failed: %w", err)
	}
	result.Input = current
	if err = ctx.Err(); err != nil {
		return
	}
	if current == target && b.unsettled != id {
		result.Verified = true
		return result, nil
	}
	if permit != nil {
		if err = permit(); err != nil {
			return result, err
		}
	}
	b.unsettled = id
	writeCtx, stop := context.WithTimeout(ctx, 8*time.Second)
	err = b.driver.Write(writeCtx, id, target)
	b.lastAttempt = time.Now()
	stop()
	if err != nil {
		return result, fmt.Errorf("DDC write failed: %w", err)
	}
	result.Written = true
	var lastErr error
	for _, delay := range b.intervals {
		if err = wait(ctx, delay); err != nil {
			return
		}
		var code int
		code, lastErr = b.read(ctx, id)
		if lastErr != nil {
			continue
		}
		result.Input = code
		if code == target {
			result.Verified = true
			b.unsettled = ""
			return result, nil
		}
	}
	if lastErr != nil {
		return result, fmt.Errorf("switch sent, readback unavailable: %w", lastErr)
	}
	return result, fmt.Errorf("monitor reported input %d after requesting %d", result.Input, target)
}
