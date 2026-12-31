//go:build linux || darwin

package desktop

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"github.com/mouseshuo/deskflow-monitor-switch/internal/settings"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

func TrayOwnsClick() bool      { return false }
func PrepareConsole()          {}
func StartupError(error)       {}
func openWindows(string) error { return errors.New("not Windows") }

func (l Login) path() (string, error) {
	if runtime.GOOS == "darwin" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		return filepath.Join(home, "Library", "LaunchAgents", "org.deskflow-switch."+l.id+".plist"), nil
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "autostart", l.id+".desktop"), nil
}

func desktopArg(s string) string {
	// Desktop Entry has two escaping layers: Exec quoting and string escaping.
	escaped := strings.NewReplacer(`\`, `\\`, `"`, `\"`, "`", "\\`", "$", `\$`, "%", "%%").Replace(s)
	return `"` + strings.ReplaceAll(escaped, `\`, `\\`) + `"`
}
func (l Login) data(macos bool) []byte {
	var buf bytes.Buffer
	if macos {
		fmt.Fprintln(&buf, `<?xml version="1.0" encoding="UTF-8"?>`)
		fmt.Fprintln(&buf, `<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">`)
		fmt.Fprintf(&buf, `<plist version="1.0"><dict><key>Label</key><string>org.deskflow-switch.%s</string><key>ProgramArguments</key><array>`, l.id)
		for _, arg := range l.args() {
			buf.WriteString("<string>")
			_ = xml.EscapeText(&buf, []byte(arg))
			buf.WriteString("</string>")
		}
		buf.WriteString("</array><key>RunAtLoad</key><true/><key>LimitLoadToSessionType</key><string>Aqua</string></dict></plist>\n")
	} else {
		args := l.args()
		for i := range args {
			args[i] = desktopArg(args[i])
		}
		fmt.Fprintf(&buf, "[Desktop Entry]\nType=Application\nName=%s\nExec=%s\nTerminal=false\nX-DeskflowSwitch-Profile=%s\n", settings.AppName, strings.Join(args, " "), l.id)
	}
	return buf.Bytes()
}

func (l Login) Enabled() bool {
	path, err := l.path()
	if err != nil {
		return false
	}
	b, err := os.ReadFile(path)
	return err == nil && bytes.Equal(b, l.data(runtime.GOOS == "darwin"))
}
func (l Login) Set(enable bool) error {
	path, err := l.path()
	if err != nil {
		return err
	}
	if st, e := os.Lstat(path); e == nil {
		if !st.Mode().IsRegular() {
			return errors.New("unexpected login entry type")
		}
		b, e := os.ReadFile(path)
		if e != nil {
			return e
		}
		if !bytes.Contains(b, []byte(l.id)) {
			return errors.New("another app owns the login entry")
		}
		if !enable {
			return os.Remove(path)
		}
	} else if !errors.Is(e, os.ErrNotExist) {
		return e
	}
	if enable {
		return settings.WritePrivate(path, l.data(runtime.GOOS == "darwin"))
	}
	return nil
}
