package session

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestLease(t *testing.T) {
	path := filepath.Join(t.TempDir(), "client")
	l, err := Acquire(path)
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	if _, err := Acquire(path); !errors.Is(err, ErrRunning) {
		t.Fatal("lease did not exclude duplicate", err)
	}
	a, err := l.Publish(35723)
	if err != nil {
		t.Fatal(err)
	}
	b, err := Load(path)
	if err != nil || a != b || b.URL() != "http://127.0.0.1:35723" {
		t.Fatal("endpoint mismatch", err)
	}
	if f, _ := os.Stat(path + ".json"); runtime.GOOS != "windows" && f.Mode().Perm()&0077 != 0 {
		t.Fatal("world-readable session")
	}
	if err = l.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err = Load(path); !os.IsNotExist(err) {
		t.Fatal("stale session", err)
	}
	next, err := Acquire(path)
	if err != nil {
		t.Fatal(err)
	}
	defer next.Close()
	c, _ := next.Publish(35724)
	if c.Token == a.Token {
		t.Fatal("token reuse")
	}
	if ID(path, true) == ID(path, false) {
		t.Fatal("demo shares a profile lease")
	}
}
func TestInvalidDescriptor(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bad")
	if err := os.WriteFile(path+".json", []byte(`{"port":443,"token":"0"}`), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err == nil {
		t.Fatal("accepted broken descriptor")
	}
}

func TestStartupReadiness(t *testing.T) {
	path := filepath.Join(t.TempDir(), "race")
	if err := os.WriteFile(path+".json", []byte("expired"), 0600); err != nil {
		t.Fatal(err)
	}
	lease, err := Acquire(path)
	if err != nil {
		t.Fatal(err)
	}
	defer lease.Close()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, _, err = Connect(ctx, path); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { time.Sleep(100 * time.Millisecond); _, err := lease.Publish(49155); done <- err }()
	other, data, err := Connect(context.Background(), path)
	if publishErr := <-done; publishErr != nil {
		t.Fatal(publishErr)
	}
	if err != nil || other != nil || data.Port != 49155 {
		t.Fatal(err)
	}
}

func TestLaunchDuringTransientCLI(t *testing.T) {
	path := filepath.Join(t.TempDir(), "query")
	transient, err := Acquire(path)
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { time.Sleep(70 * time.Millisecond); done <- transient.Close() }()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	lease, info, err := Connect(ctx, path)
	if closeErr := <-done; closeErr != nil {
		t.Fatal(closeErr)
	}
	if err != nil || lease == nil || info.Port != 0 {
		t.Fatalf("could not start after a one-shot query: %v", err)
	}
	defer lease.Close()
}
