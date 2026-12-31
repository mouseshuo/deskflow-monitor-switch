package main

import (
	"context"
	"github.com/mouseshuo/deskflow-monitor-switch/internal/control"
	"github.com/mouseshuo/deskflow-monitor-switch/internal/session"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestDemoProfile(t *testing.T) {
	o := options{profile: filepath.Join(t.TempDir(), "not-real.json"), demo: true}
	c, err := readProfile(o)
	if err != nil || c.Monitor != control.DemoID || c.Log != "" {
		t.Fatal(c, err)
	}
	if err = edit(&c, []string{"--local", "17", "--remote", "27", "--mode", "manual", "--local-label", "My PC"}); err != nil {
		t.Fatal(err)
	}
	if c.Local != 17 || c.Remote != 27 || c.Mode != "manual" || c.LocalLabel != "My PC" {
		t.Fatal(c)
	}
	if edit(&c, []string{"--local", "27"}) == nil {
		t.Fatal("equal input values")
	}
	if _, err = os.Stat(o.profile); !os.IsNotExist(err) {
		t.Fatal("demo created a profile")
	}
}
func TestRejectInvalidCLI(t *testing.T) {
	t.Setenv("LOCALAPPDATA", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	config := filepath.Join(t.TempDir(), "demo.json")
	for _, args := range [][]string{{"switch"}, {"switch", "unexpected"}, {"switch", "local", "remote"}, {"login"}, {"login", "x"}, {"stop", "x"}, {"arbitrary-command"}, {"configure", "--local", "0"}, {"confirm"}, {"--demo", "login", "on"}} {
		if run(append([]string{"--config", config}, args...)) == nil {
			t.Errorf("accepted %v", args)
		}
	}
}
func TestSessionLifecycle(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", dir)
	t.Setenv("LOCALAPPDATA", dir)
	t.Setenv("HOME", dir)
	o := options{profile: filepath.Join(dir, "preview.json"), noBrowser: true, noTray: true, demo: true}
	path, err := session.Location(o.profile, true)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- start(ctx, path, o, false) }()
	for attempts := 0; attempts < 150; attempts++ {
		if _, err := session.Load(path); err == nil {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if _, err := session.Load(path); err != nil {
		t.Fatal(err)
	}
	call := func(cmd ...string) {
		t.Helper()
		if err := run(append([]string{"--demo", "--config", o.profile}, cmd...)); err != nil {
			t.Errorf("command %v: %v", cmd, err)
		}
	}
	call("status")
	call("list")
	call("probe")
	call("run")
	call("demo-remote")
	call("confirm")
	call("switch", "local")
	call("pause")
	call("resume")
	call("configure", "--mode", "manual")
	call("doctor")
	call("stop")
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("controller didn't stop")
	}
	if _, err = os.Stat(path + ".json"); !os.IsNotExist(err) {
		t.Fatal("session left behind")
	}
	if _, err = os.Stat(o.profile); !os.IsNotExist(err) {
		t.Fatal("demo wrote real profile")
	}
}
