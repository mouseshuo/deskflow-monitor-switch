package desktop

import (
	"errors"
	"net"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"unicode"

	"github.com/mouseshuo/deskflow-monitor-switch/internal/session"
	"github.com/mouseshuo/deskflow-monitor-switch/internal/settings"
)

type Login struct {
	profile    string
	executable string
	id         string
}

func LoginFor(profile string) (Login, error) {
	exe, err := os.Executable()
	if err != nil {
		return Login{}, err
	}
	if real, evalErr := filepath.EvalSymlinks(exe); evalErr == nil {
		exe = real
	}
	if !filepath.IsAbs(profile) || !filepath.IsAbs(exe) || strings.IndexFunc(profile+exe, unicode.IsControl) >= 0 {
		return Login{}, errors.New("invalid login path")
	}
	return Login{profile: profile, executable: exe, id: "deskflow-switch-" + session.ID(profile, false)}, nil
}
func (l Login) args() []string { return []string{l.executable, "--config", l.profile, "run"} }

func Open(raw string) error {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "http" || u.Hostname() != "127.0.0.1" || u.User != nil || u.Port() == "" || u.Host != net.JoinHostPort("127.0.0.1", u.Port()) {
		return errors.New("expected the local panel URL")
	}
	if runtime.GOOS == "windows" {
		return openWindows(raw)
	}
	opener := "xdg-open"
	if runtime.GOOS == "darwin" {
		opener = "/usr/bin/open"
	}
	cmd := exec.Command(opener, raw)
	if err := cmd.Start(); err != nil {
		return err
	}
	go cmd.Wait()
	return nil
}

func (l Login) Name() string { return settings.AppName + " (" + l.id + ")" }
