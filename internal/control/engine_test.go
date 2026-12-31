package control

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/mouseshuo/deskflow-monitor-switch/internal/display"
	"github.com/mouseshuo/deskflow-monitor-switch/internal/settings"
	"github.com/mouseshuo/deskflow-monitor-switch/internal/watch"
)

type testDriver struct {
	mu                         sync.Mutex
	value                      int
	writes                     []int
	failRead, failWrite, stuck bool
	first                      chan struct{}
}

func (d *testDriver) List(context.Context) ([]display.Monitor, error) {
	return []display.Monitor{{ID: "exact", Name: "Test"}}, nil
}
func (d *testDriver) Read(ctx context.Context, id string) (int, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.failRead || id != "exact" {
		return 0, errors.New("missing")
	}
	return d.value, nil
}
func (d *testDriver) Write(ctx context.Context, id string, code int) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.writes = append(d.writes, code)
	if !d.stuck {
		d.value = code
	}
	if d.first != nil {
		close(d.first)
		d.first = nil
	}
	if d.failWrite {
		return errors.New("write error")
	}
	return nil
}
func (d *testDriver) count() int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return len(d.writes)
}
func profile() settings.Config {
	return settings.Config{Version: 1, Monitor: "exact", Local: 15, Remote: 18, Mode: "click", Cooldown: 100}
}

func TestExplicitReadAndReadback(t *testing.T) {
	ctx := context.Background()
	for _, v := range []struct {
		name     string
		d        *testDriver
		target   int
		expected bool
		writes   int
	}{
		{"current", &testDriver{value: 18}, 18, true, 0},
		{"new", &testDriver{value: 15}, 18, true, 1},
		{"preflight", &testDriver{value: 15, failRead: true}, 18, false, 0},
		{"bad input", &testDriver{value: 15}, 0, false, 0},
		{"bad readback", &testDriver{value: 0}, 15, false, 0},
		{"write failed", &testDriver{value: 15, failWrite: true}, 18, false, 1},
		{"no blind retries", &testDriver{value: 15, stuck: true}, 18, false, 1},
	} {
		t.Run(v.name, func(t *testing.T) {
			b := NewBus(v.d)
			b.intervals = []time.Duration{0, 0}
			res, err := b.Select(ctx, "exact", v.target)
			if (err == nil) != v.expected || res.Verified != v.expected || v.d.count() != v.writes {
				t.Fatalf("res=%+v err=%v writes=%v", res, err, v.d.writes)
			}
		})
	}
}
func TestBusHonorsCancellation(t *testing.T) {
	d := &testDriver{value: 15}
	b := NewBus(d)
	ctx, cancel := context.WithCancel(context.Background())
	if b.lock(ctx) != nil {
		t.Fatal("cannot acquire")
	}
	cancel()
	if _, err := b.Read(ctx, "exact"); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if _, err := b.List(ctx); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	b.unlock()
	if _, err := b.Select(ctx, "exact", 18); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if _, err := b.Read(context.Background(), ""); err == nil {
		t.Fatal("empty id accepted")
	}
	if d.count() != 0 {
		t.Fatal("wrote while canceled")
	}
}
func waitUntil(t *testing.T, e *Engine, f func(State) bool) State {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		s := e.Snapshot()
		if f(s) {
			return s
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatalf("unexpected state %+v", e.Snapshot())
	return State{}
}
func fixture(t *testing.T, mode string) (*Engine, *testDriver) {
	t.Helper()
	d := &testDriver{value: 15}
	c := profile()
	c.Mode = mode
	b := NewBus(d)
	b.intervals = []time.Duration{time.Millisecond}
	e := New(context.Background(), "", c, true, b)
	t.Cleanup(e.Close)
	waitUntil(t, e, func(s State) bool { return s.Input == 15 && !s.Busy })
	return e, d
}

func TestPendingHandoffAndPause(t *testing.T) {
	e, d := fixture(t, "click")
	cmd := func(action string) {
		t.Helper()
		if err := e.Action(context.Background(), action); err != nil {
			t.Fatal(err)
		}
	}
	cmd("demo-remote")
	cmd("demo-remote")
	if !e.Snapshot().Armed || d.count() != 0 {
		t.Fatal("crossing wrote to hardware")
	}
	cmd("confirm")
	if e.Snapshot().Input != 18 || d.count() != 1 {
		t.Fatal(e.Describe())
	}
	if e.Action(context.Background(), "confirm") == nil {
		t.Fatal("duplicate confirmation")
	}
	cmd("demo-local")
	cmd("pause")
	if e.Snapshot().Armed {
		t.Fatal("pause kept arm")
	}
	cmd("resume")
	if e.Action(context.Background(), "confirm") == nil {
		t.Fatal("resume replayed a stale crossing")
	}
	cmd("local")
	cmd("local")
	if e.Snapshot().Input != 15 || d.count() != 2 {
		t.Fatal(e.Describe())
	}
	cmd("pause-toggle")
	if !e.Snapshot().Paused {
		t.Fatal("tray pause failed")
	}
	cmd("pause-toggle")
	cmd("probe")
	if e.Action(context.Background(), "bad") == nil {
		t.Fatal("invalid command")
	}
}
func TestAutomaticFollowAndManual(t *testing.T) {
	for _, mode := range []string{"manual", "follow"} {
		t.Run(mode, func(t *testing.T) {
			e, d := fixture(t, mode)
			if err := e.Action(context.Background(), "demo-remote"); err != nil {
				t.Fatal(err)
			}
			s := waitUntil(t, e, func(v State) bool { return !v.Busy })
			if mode == "follow" && (s.Input != 18 || d.count() != 1) {
				t.Fatal(s)
			}
			if mode == "manual" && (s.Armed || s.Input != 15 || d.count() != 0) {
				t.Fatal(s)
			}
		})
	}
}
func TestSupersededWriteReconcilesEvenWithStaleReadback(t *testing.T) {
	start := make(chan struct{})
	d := &testDriver{first: start, stuck: true, value: 15}
	b := NewBus(d)
	b.intervals = []time.Duration{70 * time.Millisecond}
	e := New(context.Background(), "", profile(), true, b)
	defer e.Close()
	waitUntil(t, e, func(s State) bool { return !s.Busy })
	old := make(chan error, 1)
	go func() { old <- e.Action(context.Background(), "remote") }()
	select {
	case <-start:
	case <-time.After(time.Second):
		t.Fatal("first switch not sent")
	}
	if err := e.Action(context.Background(), "local"); err != nil {
		t.Fatal(err)
	}
	if err := <-old; !errors.Is(err, context.Canceled) {
		t.Fatalf("first request not cancelled: %v", err)
	}
	if d.count() != 2 || e.Snapshot().Input != 15 {
		t.Fatalf("last request lost %+v", d.writes)
	}
}
func TestRotationAndNamedClient(t *testing.T) {
	d := &testDriver{value: 15}
	dir := t.TempDir()
	log := filepath.Join(dir, "deskflow.log")
	if err := os.WriteFile(log, []byte("INFO: leaving computer\n"), 0600); err != nil {
		t.Fatal(err)
	}
	cfg := profile()
	cfg.Mode = "follow"
	cfg.RemoteName = "client"
	cfg.LocalName = "host"
	cfg.Log = log
	b := NewBus(d)
	b.intervals = []time.Duration{0}
	e := New(context.Background(), filepath.Join(dir, "profile.json"), settings.Config{}, false, b)
	defer e.Close()
	e.legacyActive = func() bool { return false }
	e.blockRemote = func() bool { return false }
	if err := e.Configure(context.Background(), cfg); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, e, func(s State) bool { return s.LogReady && !s.Busy })
	if d.count() != 0 {
		t.Fatal("startup replayed an old event")
	}
	appendLog := func(text string) {
		f, err := os.OpenFile(log, os.O_APPEND|os.O_WRONLY, 0600)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := f.WriteString(text); err != nil {
			t.Fatal(err)
		}
		if err := f.Close(); err != nil {
			t.Fatal(err)
		}
		e.mu.Lock()
		e.refresh()
		e.mu.Unlock()
	}
	appendLog("INFO: switch from \"host\" to \"other\" at 99,99\nINFO: leaving computer\n")
	if e.Snapshot().Side != watch.Unknown || d.count() != 0 {
		t.Fatal("unknown peer was accepted")
	}
	appendLog("INFO: switch from \"host\" to \"client\" at 1,1\nINFO: leaving computer\n")
	waitUntil(t, e, func(s State) bool { return s.Input == 18 && !s.Busy })
	appendLog("INFO: disconnected from server\n")
	if s := e.Snapshot(); s.Side != watch.Unknown || s.Armed || d.count() != 1 {
		t.Fatal(s)
	}
	appendLog("INFO: switch from \"client\" to \"host\" at 2,2\n")
	waitUntil(t, e, func(s State) bool { return s.Input == 15 && !s.Busy })
	if d.count() != 2 {
		t.Fatal("return lost")
	}
}
func TestFailClosed(t *testing.T) {
	e, d := fixture(t, "click")
	cfg := profile()
	cfg.Monitor = "wrong"
	if e.Configure(context.Background(), cfg) == nil {
		t.Fatal("missing monitor accepted")
	}
	if e.Snapshot().Config.Monitor != "exact" {
		t.Fatal("mutated profile on failure")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if !errors.Is(e.Action(ctx, "local"), context.Canceled) {
		t.Fatal("ignored cancelled command")
	}
	if d.count() != 0 {
		t.Fatal("unexpected write")
	}
}

func TestGuardAndLegacy(t *testing.T) {
	e, d := fixture(t, "click")
	e.mu.Lock()
	e.state.Demo = false
	e.state.Config.Guard = true
	e.blockRemote = func() bool { return true }
	e.legacyActive = func() bool { return false }
	e.crossing(watch.Event{Side: watch.Remote, Crossing: true})
	e.mu.Unlock()
	if s := e.Snapshot(); s.Armed || s.Result != "guarded" {
		t.Fatal(s)
	}
	e.mu.Lock()
	e.state.Legacy = true
	e.mu.Unlock()
	if e.Action(context.Background(), "remote") == nil || d.count() != 0 {
		t.Fatal("legacy conflict allowed")
	}
}

func TestCancelledWriteStillEnforcesCooldown(t *testing.T) {
	d := &testDriver{value: 15}
	b := NewBus(d)
	b.intervals = []time.Duration{0}
	// An earlier, unverified write might still be changing the panel.
	b.lastAttempt = time.Now()
	b.unsettled = "exact"
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	if _, err := b.selectInput(ctx, "exact", 18, 2*time.Second, nil); !errors.Is(err, context.DeadlineExceeded) || d.count() != 0 {
		t.Fatalf("cooldown lost: err=%v writes=%d", err, d.count())
	}
}

func TestGuardAtWriteBoundary(t *testing.T) {
	d := &testDriver{value: 15}
	b := NewBus(d)
	denied := errors.New("remote viewer is active")
	res, err := b.selectInput(context.Background(), "exact", 18, 0, func() error { return denied })
	if !errors.Is(err, denied) || res.Input != 15 || res.Written || d.count() != 0 {
		t.Fatalf("late guard failed: result=%+v err=%v", res, err)
	}
}
