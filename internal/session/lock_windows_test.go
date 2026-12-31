package session

import (
	"context"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func TestConnectDuringSharingConflict(t *testing.T) {
	path := filepath.Join(t.TempDir(), "profile")
	lease, err := Acquire(path)
	if err != nil {
		t.Fatal(err)
	}
	defer lease.Close()
	expected, err := lease.Publish(47321)
	if err != nil {
		t.Fatal(err)
	}
	name, err := syscall.UTF16PtrFromString(path + ".json")
	if err != nil {
		t.Fatal(err)
	}
	// Simulate an exclusive Windows handle on an otherwise valid descriptor.
	h, err := syscall.CreateFile(name, syscall.GENERIC_READ, 0, nil, syscall.OPEN_EXISTING, syscall.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = Load(path); !sharingConflict(err) {
		syscall.CloseHandle(h)
		t.Fatalf("expected sharing violation, got %v", err)
	}
	done := make(chan error, 1)
	time.AfterFunc(110*time.Millisecond, func() { done <- syscall.CloseHandle(h) })
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	duplicate, info, err := Connect(ctx, path)
	if closeErr := <-done; closeErr != nil {
		t.Fatal(closeErr)
	}
	if err != nil || duplicate != nil || info != expected {
		t.Fatalf("failed to retry descriptor read: %v", err)
	}
	if sharingConflict(os.ErrPermission) || sharingConflict(syscall.ERROR_ACCESS_DENIED) {
		t.Fatal("access denied should fail immediately")
	}
}
