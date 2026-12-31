package session

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

// Keep the lease and publication real. Inject only the intermittent read
// result, as a file system or filter can complete an exclusive read directly.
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
	for _, tc := range []struct {
		errno     syscall.Errno
		wantReads int
	}{
		{syscall.Errno(32), 3}, // ERROR_SHARING_VIOLATION
		{syscall.Errno(33), 3}, // ERROR_LOCK_VIOLATION
		{syscall.ERROR_ACCESS_DENIED, 1},
	} {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		reads := 0
		duplicate, info, gotErr := connect(ctx, path, func(name string) (Info, error) {
			reads++
			if reads < 3 {
				return Info{}, &os.PathError{Op: "open", Path: name + ".json", Err: tc.errno}
			}
			return Load(name)
		})
		cancel()
		if duplicate != nil || reads != tc.wantReads {
			t.Fatalf("errno %d: reads=%d, want %d, err=%v", tc.errno, reads, tc.wantReads, gotErr)
		}
		if tc.wantReads == 1 {
			if !errors.Is(gotErr, tc.errno) {
				t.Fatalf("permission error changed: %v", gotErr)
			}
		} else if gotErr != nil || info != expected {
			t.Fatalf("failed to retry descriptor read: %v", gotErr)
		}
	}
}
