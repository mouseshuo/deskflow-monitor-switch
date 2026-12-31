// Command deskflow-switch runs the local controller or talks to a running instance.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/mouseshuo/deskflow-monitor-switch"
	"github.com/mouseshuo/deskflow-monitor-switch/internal/control"
	"github.com/mouseshuo/deskflow-monitor-switch/internal/desktop"
	"github.com/mouseshuo/deskflow-monitor-switch/internal/display"
	"github.com/mouseshuo/deskflow-monitor-switch/internal/panel"
	"github.com/mouseshuo/deskflow-monitor-switch/internal/session"
	"github.com/mouseshuo/deskflow-monitor-switch/internal/settings"
)

var version = "dev"

const help = `Deskflow Monitor Switch
  deskflow-switch [flags] [open]     Start or open the control panel
  deskflow-switch [flags] run        Run with a tray, without opening the browser
  deskflow-switch [flags] demo       Open an isolated virtual monitor
  deskflow-switch [flags] list       List external displays and their exact IDs
  deskflow-switch [flags] configure --monitor ID [--local 15 --remote 18]
                           [--mode click|follow|manual] [--log PATH]
                           [--local-name NAME] [--remote-name NAME]
  deskflow-switch [flags] switch local|remote   Select an explicit input
  deskflow-switch [flags] confirm    Confirm a pending handoff
  deskflow-switch [flags] probe      Read current input, never write
  deskflow-switch [flags] status     Show active configuration and result
  deskflow-switch [flags] pause|resume|stop
  deskflow-switch [flags] login on|off|status
  deskflow-switch [flags] doctor     Check log discovery, monitor access and conflicts
  deskflow-switch [flags] url        Show this user's private control URL
  deskflow-switch [flags] licenses    Print open-source licenses
  deskflow-switch [flags] version

Flags precede the command:
  --config PATH   Use a separate JSON profile
  --demo          Address the demo instance (demo-local / demo-remote move its pointer)
  --json          Print structured output
  --no-browser    Do not open a browser on start
  --no-tray       Avoid desktop integration, e.g. for a headless session

Only the Deskflow server computer needs this app. Start with demo or list.
No monitor is selected by default. Keep the private control URL to yourself.
`

type options struct {
	profile                         string
	demo, asJSON, noTray, noBrowser bool
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "deskflow-switch:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	var o options
	flags := flag.NewFlagSet("deskflow-switch", flag.ContinueOnError)
	flags.Usage = func() { fmt.Print(help) }
	flags.StringVar(&o.profile, "config", "", "profile path")
	flags.BoolVar(&o.demo, "demo", false, "demo session")
	flags.BoolVar(&o.asJSON, "json", false, "JSON output")
	flags.BoolVar(&o.noTray, "no-tray", false, "disable tray")
	flags.BoolVar(&o.noBrowser, "no-browser", false, "disable browser")
	printVersion := flags.Bool("version", false, "show version")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	argv := flags.Args()
	command := "open"
	if len(argv) > 0 {
		command, argv = argv[0], argv[1:]
	}
	if *printVersion || command == "version" {
		fmt.Println(settings.AppName, version, runtime.GOOS+"/"+runtime.GOARCH)
		return nil
	}
	if command == "licenses" {
		fmt.Print(notices.Text())
		return nil
	}
	if command == "help" {
		fmt.Print(help)
		return nil
	}
	if command == "demo" {
		o.demo = true
		command = "open"
	}
	if (command != "login" && command != "switch" && command != "configure" && len(argv) != 0) || (command == "login" || command == "switch") && len(argv) != 1 {
		return errors.New("unexpected arguments, see --help")
	}
	if command == "switch" && argv[0] != "local" && argv[0] != "remote" {
		return errors.New("choose local or remote")
	}
	if command == "login" && argv[0] != "on" && argv[0] != "off" && argv[0] != "status" {
		return errors.New("choose login on, off or status")
	}
	var err error
	o.profile, err = settings.FilePath(o.profile)
	if err != nil {
		return err
	}
	path, err := session.Location(o.profile, o.demo)
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if command == "open" || command == "run" {
		desktop.PrepareConsole()
		interactive := command == "open" && !o.noBrowser
		err := start(ctx, path, o, interactive)
		if err != nil && interactive {
			desktop.StartupError(err)
		}
		return err
	}
	if command == "login" {
		if o.demo {
			return errors.New("login is disabled in demo mode")
		}
		l, err := desktop.LoginFor(o.profile)
		if err != nil {
			return err
		}
		if argv[0] != "status" {
			if err := l.Set(argv[0] == "on"); err != nil {
				return err
			}
		}
		return output(o.asJSON, map[string]bool{"enabled": l.Enabled()}, fmt.Sprintf("Start at login: %t", l.Enabled()))
	}

	lease, info, err := session.Connect(ctx, path)
	if err != nil {
		return err
	}
	running := lease == nil
	if !running {
		defer lease.Close()
	}
	ctx, cancel := context.WithTimeout(ctx, 40*time.Second)
	defer cancel()
	if command == "url" {
		if !running {
			return errors.New("controller is not running")
		}
		fmt.Println(info.Panel())
		return nil
	}
	if command == "stop" {
		if !running {
			return nil
		}
		return panel.Call(ctx, info, "quit", struct{}{}, nil)
	}
	if command == "list" {
		var list []display.Monitor
		if running {
			var res struct {
				Monitors []display.Monitor `json:"monitors"`
			}
			err = panel.Call(ctx, info, "monitors", nil, &res)
			list = res.Monitors
		} else {
			list, err = newBus(o.demo).List(ctx)
		}
		if err != nil {
			return err
		}
		if list == nil {
			list = []display.Monitor{}
		}
		if o.asJSON {
			return output(true, list, "")
		}
		if len(list) == 0 {
			fmt.Println("No compatible external monitor detected. Check DDC/CI and the display cable.")
		}
		for _, m := range list {
			fmt.Printf("%s\t%s\n", m.ID, m.Name)
		}
		return nil
	}
	if command == "doctor" {
		cfg, err := readProfile(o)
		if err != nil {
			return err
		}
		return doctor(ctx, o, cfg, running, info)
	}
	if command == "configure" {
		cfg, err := readProfile(o)
		if err != nil {
			return err
		}
		if running {
			var current panel.Status
			if err = panel.Call(ctx, info, "state", nil, &current); err != nil {
				return err
			}
			cfg = current.Config
		}
		if err = edit(&cfg, argv); err != nil {
			return err
		}
		if running {
			var s panel.Status
			if err = panel.Call(ctx, info, "config", cfg, &s); err != nil {
				return err
			}
		} else {
			if o.demo {
				return errors.New("start demo first")
			}
			monitors, err := newBus(false).List(ctx)
			if err != nil {
				return err
			}
			matches := 0
			for _, m := range monitors {
				if m.ID == cfg.Monitor {
					matches++
				}
			}
			if matches != 1 {
				return errors.New("select a single detected monitor using its exact ID from list")
			}
			if err := settings.Save(o.profile, cfg); err != nil {
				return err
			}
		}
		return output(o.asJSON, cfg, "Saved. Use open or run to start automatic switching.")
	}
	if command == "switch" {
		command = argv[0]
	}
	switch command {
	case "local", "remote", "confirm", "probe", "status", "pause", "resume", "demo-local", "demo-remote":
	default:
		return errors.New("unknown command, see --help")
	}
	if !running {
		if o.demo && command != "status" {
			return errors.New("start demo first")
		}
		cfg, err := readProfile(o)
		if err != nil {
			return err
		}
		if command == "status" {
			return output(o.asJSON, map[string]any{"running": false, "config": cfg, "demo": o.demo}, "Stopped")
		}
		if command != "probe" && command != "local" && command != "remote" {
			return errors.New("controller is not running")
		}
		b := newBus(false)
		if command == "probe" {
			code, err := b.Read(ctx, cfg.Monitor)
			if err != nil {
				return err
			}
			return output(o.asJSON, map[string]int{"input": code}, fmt.Sprintf("Input: %d", code))
		}
		if display.LegacyActive() {
			return errors.New("exit the legacy KTC tray before controlling this monitor")
		}
		target := cfg.Local
		if command == "remote" {
			target = cfg.Remote
		}
		res, err := b.Select(ctx, cfg.Monitor, target)
		if err != nil {
			return err
		}
		return output(o.asJSON, res, fmt.Sprintf("Confirmed input %d", res.Input))
	}
	var state panel.Status
	if command == "status" {
		err = panel.Call(ctx, info, "state", nil, &state)
	} else {
		err = panel.Call(ctx, info, "action", map[string]string{"action": command}, &state)
	}
	if err != nil {
		return err
	}
	return output(o.asJSON, state, fmt.Sprintf("Running: input=%d focus=%s pending=%t paused=%t result=%s %s", state.Input, state.Side, state.Armed, state.Paused, state.Result, state.Detail))
}

func output(asJSON bool, value any, line string) error {
	if asJSON {
		return json.NewEncoder(os.Stdout).Encode(value)
	}
	fmt.Println(line)
	return nil
}

func newBus(demo bool) *control.Bus {
	if demo {
		return control.NewBus(&control.Virtual{Input: 15})
	}
	return control.NewBus(control.Native{})
}

func readProfile(o options) (settings.Config, error) {
	if !o.demo {
		return settings.Load(o.profile)
	}
	return settings.Config{Version: 1, Monitor: control.DemoID, Local: 15, Remote: 18, LocalName: "local", RemoteName: "peer", Mode: "click", Cooldown: 150}, nil
}

func edit(c *settings.Config, args []string) error {
	f := flag.NewFlagSet("configure", flag.ContinueOnError)
	f.StringVar(&c.Monitor, "monitor", c.Monitor, "exact ID from list")
	f.IntVar(&c.Local, "local", c.Local, "local VCP value")
	f.IntVar(&c.Remote, "remote", c.Remote, "other VCP value")
	f.StringVar(&c.LocalLabel, "local-label", c.LocalLabel, "local label")
	f.StringVar(&c.RemoteLabel, "remote-label", c.RemoteLabel, "other label")
	f.StringVar(&c.Mode, "mode", c.Mode, "click, follow or manual")
	f.StringVar(&c.LocalName, "local-name", c.LocalName, "Deskflow server name")
	f.StringVar(&c.RemoteName, "remote-name", c.RemoteName, "optional Deskflow client name filter")
	f.StringVar(&c.Log, "log", c.Log, "Deskflow server log file")
	f.IntVar(&c.Cooldown, "cooldown", c.Cooldown, "ms between completed writes")
	f.BoolVar(&c.Guard, "guard", c.Guard, "avoid UU remote control windows")
	f.BoolVar(&c.Hotkeys, "hotkeys", c.Hotkeys, "register Windows Ctrl+Alt+F11/F12")
	if err := f.Parse(args); err != nil {
		return err
	}
	if f.NArg() != 0 {
		return errors.New("unknown configure argument")
	}
	if c.Log != "" {
		p, err := settings.FilePath(c.Log)
		if err != nil {
			return err
		}
		c.Log = p
	}
	if c.Monitor == "" {
		return errors.New("choose --monitor using an exact ID from list")
	}
	return c.Validate()
}
func doctor(ctx context.Context, o options, c settings.Config, running bool, info session.Info) error {
	lines := []string{settings.AppName + " " + version + " " + runtime.GOOS + "/" + runtime.GOARCH, fmt.Sprintf("Controller running: %t", running)}
	if !o.demo {
		lines = append(lines, fmt.Sprintf("Legacy tray active: %t", display.LegacyActive()))
		if _, err := os.Stat(c.Log); err != nil {
			lines = append(lines, "Log unavailable. Set Deskflow server file logging to Info.")
		} else {
			lines = append(lines, "Log file found.")
		}
	}
	var err error
	var monitors []display.Monitor
	b := newBus(o.demo)
	if running {
		var res struct {
			Monitors []display.Monitor `json:"monitors"`
		}
		err = panel.Call(ctx, info, "monitors", nil, &res)
		monitors = res.Monitors
	} else {
		monitors, err = b.List(ctx)
	}
	if err != nil {
		lines = append(lines, err.Error())
	} else {
		lines = append(lines, fmt.Sprintf("Displays detected: %d", len(monitors)))
	}
	if c.Monitor != "" && err == nil {
		var code int
		if running {
			var s panel.Status
			err = panel.Call(ctx, info, "action", map[string]string{"action": "probe"}, &s)
			code = s.Input
		} else {
			code, err = b.Read(ctx, c.Monitor)
		}
		if err != nil {
			lines = append(lines, err.Error())
		} else {
			lines = append(lines, fmt.Sprintf("Selected display reports input %d", code))
		}
	}
	if err := output(o.asJSON, map[string]any{"checks": lines, "ok": err == nil}, strings.Join(lines, "\n")); err != nil {
		return err
	}
	if err != nil {
		return errors.New("one or more checks failed")
	}
	return nil
}

func start(ctx context.Context, path string, o options, open bool) error {
	lease, existing, err := session.Connect(ctx, path)
	if err != nil {
		return err
	}
	if lease == nil {
		if !open {
			return nil
		}
		var state panel.Status
		if err := panel.Call(ctx, existing, "state", nil, &state); err != nil {
			return fmt.Errorf("profile in use, controller did not answer: %w", err)
		}
		return desktop.Open(existing.Panel())
	}
	defer lease.Close()
	cfg, err := readProfile(o)
	if err != nil {
		return fmt.Errorf("profile: %w", err)
	}
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return err
	}
	defer ln.Close()
	info, err := lease.Publish(ln.Addr().(*net.TCPAddr).Port)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	engine := control.New(ctx, o.profile, cfg, o.demo, newBus(o.demo))
	defer engine.Close()
	var mu sync.Mutex
	issue := ""
	view := &panel.Panel{Engine: engine, Info: info, Quit: cancel, Version: version, TrayIssue: func() string { mu.Lock(); defer mu.Unlock(); return issue }}
	if !o.demo {
		demoConfig, _ := readProfile(options{demo: true})
		view.Practice = control.New(ctx, "", demoConfig, true, newBus(true))
		defer view.Practice.Close()
		if login, err := desktop.LoginFor(o.profile); err == nil {
			view.Login = &login
		}
	}
	server := view.Server()
	stopped := make(chan error, 1)
	go func() { stopped <- server.Serve(ln) }()
	show := func() {
		if err := desktop.Open(info.Panel()); err != nil {
			fmt.Fprintln(os.Stderr, "Use the url command to open the panel:", err)
		}
	}
	var tray sync.WaitGroup
	if !o.noTray {
		tray.Add(1)
		go func() {
			defer tray.Done()
			err := desktop.RunTray(ctx, func() desktop.TrayState {
				s := engine.Snapshot()
				return desktop.TrayState{Configured: s.Config.Monitor != "" && !s.Legacy, Paused: s.Paused, Armed: s.Armed, Side: string(s.Side), Input: s.Input}
			}, func(cmd string) {
				switch cmd {
				case "quit":
					cancel()
				case "open":
					go show()
				case "local", "remote", "confirm", "pause-toggle":
					go func() { _ = engine.Action(ctx, cmd) }()
				}
			})
			if err != nil && ctx.Err() == nil {
				mu.Lock()
				issue = err.Error()
				mu.Unlock()
				fmt.Fprintln(os.Stderr, "Tray:", err)
			}
		}()
	}
	if open {
		go show()
	}
	select {
	case <-ctx.Done():
	case err = <-stopped:
		cancel()
		if errors.Is(err, http.ErrServerClosed) {
			err = nil
		}
	}
	shutdown, done := context.WithTimeout(context.Background(), 3*time.Second)
	defer done()
	if e := server.Shutdown(shutdown); e != nil {
		_ = server.Close()
	}
	tray.Wait()
	return err
}
