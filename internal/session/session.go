// Package session coordinates a single local controller per profile. The
// discovery file lives in the user's cache, never alongside shared profiles.
package session

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/mouseshuo/deskflow-monitor-switch/internal/settings"
)

var ErrRunning = errors.New("this profile is already running")

type Info struct {
	Port  int    `json:"port"`
	Token string `json:"token"`
}

func ID(profile string, demo bool) string {
	path := filepath.Clean(profile)
	if runtime.GOOS == "windows" {
		path = strings.ToLower(path)
	}
	if demo {
		path += "\x00demo"
	}
	hash := sha256.Sum256([]byte(path))
	return hex.EncodeToString(hash[:12])
}
func Location(profile string, demo bool) (string, error) {
	cache, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(cache, settings.AppName, "sessions", ID(profile, demo)), nil
}
func (i Info) Host() string  { return net.JoinHostPort("127.0.0.1", strconv.Itoa(i.Port)) }
func (i Info) URL() string   { return "http://" + i.Host() }
func (i Info) Panel() string { return i.URL() + "/#" + i.Token }

type Lease struct {
	file *os.File
	path string
}

func (l *Lease) Close() error {
	if l.file == nil {
		return nil
	}
	os.Remove(l.path + ".json")
	err := l.file.Close()
	l.file = nil
	return err
}

func Acquire(path string) (*Lease, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(path+".lock", os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	if err = tryLock(f); err != nil {
		f.Close()
		return nil, err
	}
	// The lock is authoritative after an unclean exit. Do not expose a
	// previous process's endpoint while the listener is being initialized.
	if err = os.Remove(path + ".json"); err != nil && !errors.Is(err, os.ErrNotExist) {
		f.Close()
		return nil, err
	}
	return &Lease{file: f, path: path}, nil
}
func (l *Lease) Publish(port int) (Info, error) {
	var key [32]byte
	if _, err := rand.Read(key[:]); err != nil {
		return Info{}, err
	}
	info := Info{Port: port, Token: hex.EncodeToString(key[:])}
	b, err := json.Marshal(info)
	if err != nil {
		return Info{}, err
	}
	return info, settings.WritePrivate(l.path+".json", b)
}
func Load(path string) (Info, error) {
	var i Info
	b, err := os.ReadFile(path + ".json")
	if err != nil {
		return i, err
	}
	if err = json.Unmarshal(b, &i); err != nil {
		return Info{}, err
	}
	if _, err = hex.DecodeString(i.Token); err != nil || len(i.Token) != 64 || i.Port <= 0 || i.Port > 65535 {
		return Info{}, fmt.Errorf("invalid local session data")
	}
	return i, nil
}

// Connect returns either an exclusive lease or a running controller's
// descriptor. Another CLI invocation may hold the lock temporarily without
// starting a server, including a status check racing the very first launch.
func Connect(ctx context.Context, path string) (*Lease, Info, error) {
	return connect(ctx, path, Load)
}

func connect(ctx context.Context, path string, readInfo func(string) (Info, error)) (*Lease, Info, error) {
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	tick := time.NewTicker(35 * time.Millisecond)
	defer tick.Stop()
	for {
		if err := ctx.Err(); err != nil {
			return nil, Info{}, fmt.Errorf("waiting for the local controller: %w", err)
		}
		lease, err := Acquire(path)
		if err == nil {
			return lease, Info{}, nil
		}
		if errors.Is(err, ErrRunning) {
			info, loadErr := readInfo(path)
			if loadErr == nil {
				return nil, info, nil
			}
			if !errors.Is(loadErr, os.ErrNotExist) && !sharingConflict(loadErr) {
				return nil, Info{}, loadErr
			}
		} else if !sharingConflict(err) {
			return nil, Info{}, err
		}
		select {
		case <-ctx.Done():
		case <-tick.C:
		}
	}
}
