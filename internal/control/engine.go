package control

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/mouseshuo/deskflow-monitor-switch/internal/desktop"
	"github.com/mouseshuo/deskflow-monitor-switch/internal/display"
	"github.com/mouseshuo/deskflow-monitor-switch/internal/settings"
	"github.com/mouseshuo/deskflow-monitor-switch/internal/watch"
)

type State struct {
	Config      settings.Config `json:"config"`
	Demo        bool            `json:"demo"`
	Paused      bool            `json:"paused"`
	Legacy      bool            `json:"legacy"`
	Side        watch.Side      `json:"side"`
	Armed       bool            `json:"armed"`
	LogReady    bool            `json:"logReady"`
	LogError    string          `json:"logError,omitempty"`
	ClickError  string          `json:"clickError,omitempty"`
	HotkeyError string          `json:"hotkeyError,omitempty"`
	Input       int             `json:"input"`
	Busy        bool            `json:"busy"`
	Target      int             `json:"target"`
	Result      string          `json:"result"`
	Detail      string          `json:"detail,omitempty"`
	VerifiedAt  time.Time       `json:"verifiedAt"`
}

type job struct {
	ctx    context.Context
	cancel context.CancelFunc
	done   chan struct{}
	err    error
	input  int
	manual bool
}

type Engine struct {
	mu           sync.Mutex
	root         context.Context
	profile      string
	bus          *Bus
	state        State
	tail         watch.Tail
	stop         context.CancelFunc
	generation   uint64
	current      *job
	blockRemote  func() bool
	legacyActive func() bool
	wg           sync.WaitGroup
}

func New(ctx context.Context, path string, cfg settings.Config, demo bool, bus *Bus) *Engine {
	e := &Engine{profile: path, bus: bus, root: ctx, blockRemote: display.RemoteBusy, legacyActive: display.LegacyActive}
	e.state.Demo = demo
	e.mu.Lock()
	e.install(cfg)
	e.mu.Unlock()
	return e
}
func (e *Engine) Snapshot() State {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.state
}

func (e *Engine) Close() {
	e.mu.Lock()
	if e.stop != nil {
		e.stop()
	}
	if e.current != nil {
		e.current.cancel()
	}
	e.generation++
	e.mu.Unlock()
	e.wg.Wait()
}

func (e *Engine) List(ctx context.Context) ([]display.Monitor, error) { return e.bus.List(ctx) }
func (e *Engine) Configure(ctx context.Context, c settings.Config) error {
	if err := c.Validate(); err != nil {
		return err
	}
	if c.Monitor == "" {
		return errors.New("choose a monitor first")
	}
	list, err := e.List(ctx)
	if err != nil {
		return err
	}
	found := 0
	for _, d := range list {
		if d.ID == c.Monitor {
			found++
		}
	}
	if found != 1 {
		return errors.New("monitor unavailable or ambiguous, scan again")
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := e.root.Err(); err != nil {
		return err
	}
	if !e.state.Demo {
		if err := settings.Save(e.profile, c); err != nil {
			return err
		}
	}
	e.install(c)
	return nil
}

func (e *Engine) install(c settings.Config) {
	if e.stop != nil {
		e.stop()
	}
	if e.current != nil {
		e.current.cancel()
		e.current = nil
	}
	e.generation++
	gen := e.generation
	ctx, stop := context.WithCancel(e.root)
	e.stop = stop
	demo := e.state.Demo
	paused := e.state.Paused
	e.state = State{Demo: demo, Config: c, Paused: paused, Side: watch.Unknown, Result: "idle"}
	e.tail = watch.Tail{Path: c.Log, LocalName: c.LocalName, RemoteName: c.RemoteName}
	if c.Monitor == "" {
		return
	}
	e.state.Legacy = !demo && e.legacyActive()
	if demo {
		e.state.LogReady = true
		e.state.Side = watch.Local
	}
	if !demo && !e.state.Legacy && c.Mode != "manual" {
		e.refresh()
		e.goWork(func() {
			t := time.NewTicker(60 * time.Millisecond)
			defer t.Stop()
			for {
				select {
				case <-ctx.Done():
					return
				case <-t.C:
					e.mu.Lock()
					if gen == e.generation {
						e.refresh()
					}
					e.mu.Unlock()
				}
			}
		})
		if c.Mode == "click" {
			e.watchButtons(ctx, gen, false)
		}
	}
	if !demo && !e.state.Legacy && c.Hotkeys {
		e.watchButtons(ctx, gen, true)
	}
	e.start(0, true)
}

func (e *Engine) goWork(fn func()) {
	e.wg.Add(1)
	go func() { defer e.wg.Done(); fn() }()
}

// Registration is performed off the event loop. A changed profile can replace
// a running watcher, so allow the previous OS registration time to unwind.
func (e *Engine) watchButtons(ctx context.Context, gen uint64, hotkeys bool) {
	e.goWork(func() {
		send := func(cmd string) {
			if cmd == "confirm" && desktop.TrayOwnsClick() {
				return
			}
			e.mu.Lock()
			defer e.mu.Unlock()
			if gen != e.generation || ctx.Err() != nil {
				return
			}
			if cmd == "confirm" {
				if e.state.Paused {
					return
				}
				e.refresh()
				if !e.state.Armed {
					return
				}
			}
			e.command(cmd)
		}
		var err error
		for i := 0; i < 2; i++ {
			if i == 1 && wait(ctx, 350*time.Millisecond) != nil {
				return
			}
			if hotkeys {
				err = display.WatchHotkeys(ctx, func(local bool) {
					if local {
						send("local")
					} else {
						send("remote")
					}
				})
			} else {
				err = display.WatchLeft(ctx, func() { send("confirm") })
			}
			if ctx.Err() != nil {
				return
			}
			if errors.Is(err, display.ErrUnsupported) {
				break
			}
		}
		if err == nil {
			err = errors.New("OS input watcher stopped")
		}
		e.mu.Lock()
		defer e.mu.Unlock()
		if gen != e.generation {
			return
		}
		if hotkeys {
			e.state.HotkeyError = err.Error()
		} else {
			e.state.ClickError = err.Error()
		}
	})
}

// refresh and crossing run under mu. The click path reads through the tail
// immediately so a click just after an edge is matched to the correct side.
func (e *Engine) refresh() {
	if e.state.Demo || e.state.Legacy || e.state.Config.Mode == "manual" {
		return
	}
	events, err := e.tail.Read()
	if err != nil {
		if e.state.LogReady {
			e.crossing(watch.Event{Side: watch.Unknown})
		}
		e.state.LogReady = false
		if errors.Is(err, os.ErrNotExist) {
			e.state.LogError = "missing"
		} else {
			e.state.LogError = err.Error()
		}
		return
	}
	e.state.LogReady = true
	e.state.LogError = ""
	// Collapse rapid crossings seen in one poll. Do not switch on an
	// intermediate screen or on an out-of-date side after a disconnect.
	if len(events) > 0 {
		e.crossing(events[len(events)-1])
	}
}

func (e *Engine) crossing(event watch.Event) {
	s := &e.state
	if event.Side == s.Side && event.Crossing {
		return
	}
	s.Side = event.Side
	s.Armed = false
	if e.current != nil && !e.current.manual {
		e.current.cancel()
	}
	if !event.Crossing || s.Paused || s.Config.Mode == "manual" || s.Legacy {
		return
	}
	if !s.Demo && s.Config.Guard && e.blockRemote() {
		s.Result = "guarded"
		s.Detail = ""
		return
	}
	if s.Config.Mode == "click" {
		s.Armed = true
		return
	}
	e.start(e.desired(), false)
}
func (e *Engine) desired() int {
	if e.state.Side == watch.Remote {
		return e.state.Config.Remote
	}
	return e.state.Config.Local
}

func (e *Engine) Action(ctx context.Context, cmd string) error {
	e.mu.Lock()
	if e.root.Err() != nil {
		e.mu.Unlock()
		return context.Canceled
	}
	if ctx.Err() != nil {
		e.mu.Unlock()
		return ctx.Err()
	}
	if cmd == "confirm" {
		e.refresh()
	}
	j, err := e.command(cmd)
	e.mu.Unlock()
	if j == nil || err != nil {
		return err
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-j.done:
		return j.err
	}
}

func (e *Engine) command(cmd string) (*job, error) {
	s := &e.state
	if cmd == "pause-toggle" {
		cmd = "pause"
		if s.Paused {
			cmd = "resume"
		}
	}
	switch cmd {
	case "pause", "resume":
		s.Paused = cmd == "pause"
		s.Armed = false
		if e.current != nil && !e.current.manual {
			e.current.cancel()
		}
		return nil, nil
	case "demo-local", "demo-remote":
		if !s.Demo {
			return nil, errors.New("simulation is disabled")
		}
		side := watch.Local
		if cmd == "demo-remote" {
			side = watch.Remote
		}
		e.crossing(watch.Event{Side: side, Crossing: true})
		return nil, nil
	}
	if s.Config.Monitor == "" {
		return nil, errors.New("choose a monitor first")
	}
	if cmd == "probe" {
		if e.current != nil {
			return e.current, nil
		}
		return e.start(0, true), nil
	}
	if s.Legacy || (!s.Demo && e.legacyActive()) {
		return nil, errors.New("another KTC controller is active, exit its tray first")
	}
	switch cmd {
	case "confirm":
		if !s.Armed || s.Paused || s.Side == watch.Unknown || s.Config.Mode != "click" {
			return nil, errors.New("no pending handoff")
		}
		s.Armed = false
		if !s.Demo && s.Config.Guard && e.blockRemote() {
			s.Result = "guarded"
			s.Detail = ""
			return nil, errors.New("remote control window in foreground")
		}
		return e.start(e.desired(), false), nil
	case "remote", "local":
		s.Armed = false
		target := s.Config.Local
		if cmd == "remote" {
			target = s.Config.Remote
		}
		return e.start(target, true), nil
	default:
		return nil, errors.New("unknown command")
	}
}

// start never waits on DDC. New intent supersedes pending verification,
// while Bus serializes hardware access including uncancellable native calls.
func (e *Engine) start(input int, manual bool) *job {
	if prev := e.current; prev != nil {
		if prev.input == input && prev.ctx.Err() == nil {
			if manual {
				prev.manual = true
			}
			return prev
		}
		prev.cancel()
	}
	c := e.state.Config
	ctx, cancel := context.WithTimeout(e.root, 32*time.Second)
	j := &job{ctx: ctx, cancel: cancel, input: input, manual: manual, done: make(chan struct{})}
	e.current = j
	e.state.Busy = true
	e.state.Target = input
	e.state.Detail = ""
	e.state.Result = "working"
	cooldown := time.Duration(c.Cooldown) * time.Millisecond
	demo := e.state.Demo
	e.goWork(func() {
		var res Result
		var err error
		if input == 0 {
			res.Input, err = e.bus.Read(ctx, c.Monitor)
			res.Verified = err == nil
		} else {
			// Check the foreground again after any wait or slow DDC read.
			// The active window can change while the display is waking up.
			res, err = e.bus.selectInput(ctx, c.Monitor, input, cooldown, func() error {
				if !demo && e.legacyActive() {
					return errors.New("another KTC controller is active, exit its tray first")
				}
				if !demo && !manual && c.Guard && e.blockRemote() {
					return errors.New("remote control window in foreground")
				}
				return nil
			})
		}
		e.mu.Lock()
		defer e.mu.Unlock()
		defer close(j.done)
		defer cancel()
		j.err = err
		if e.current != j {
			j.err = context.Canceled
			return
		}
		e.current = nil
		s := &e.state
		s.Busy = false
		s.Target = 0
		switch {
		case errors.Is(err, context.Canceled):
			s.Result = "idle"
			if res.Written {
				s.Input = 0
			}
		case err != nil:
			s.Result = "error"
			if res.Written {
				s.Result = "unverified"
			}
			s.Detail = err.Error()
			s.Input = 0
		default:
			s.Input = res.Input
			s.VerifiedAt = time.Now()
			s.Result = "read"
			if input != 0 {
				s.Result = "unchanged"
			}
			if res.Written {
				s.Result = "switched"
			}
		}
	})
	return j
}

func (e *Engine) Describe() string {
	s := e.Snapshot()
	return fmt.Sprintf("input=%d focus=%s pending=%t paused=%t result=%s", s.Input, s.Side, s.Armed, s.Paused, s.Result)
}
