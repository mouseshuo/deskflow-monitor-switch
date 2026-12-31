// Package settings owns the user configuration. Never infer a monitor to write to.
package settings

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"unicode"
	"unicode/utf8"
)

const AppName = "Deskflow Monitor Switch"
const Limit = 32 << 10

type Config struct {
	Version     int    `json:"version"`
	Monitor     string `json:"monitor"`
	Local       int    `json:"local"`
	Remote      int    `json:"remote"`
	LocalLabel  string `json:"localLabel"`
	RemoteLabel string `json:"remoteLabel"`
	Mode        string `json:"mode"`
	Log         string `json:"log"`
	LocalName   string `json:"localName"`
	RemoteName  string `json:"remoteName"`
	Guard       bool   `json:"guard"`
	Hotkeys     bool   `json:"hotkeys"`
	Cooldown    int    `json:"cooldownMs"`
}

func Default() Config {
	host, _ := os.Hostname()
	if runtime.GOOS == "darwin" {
		host = strings.TrimSuffix(host, ".local") + ".local"
	}
	return Config{Version: 1, Local: 15, Remote: 18, Mode: "click", LocalName: host, Log: FindLog(), Guard: true, Cooldown: 450}
}

func DefaultPath() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, AppName, "config.json"), nil
}

func FilePath(raw string) (string, error) {
	if raw == "" {
		return DefaultPath()
	}
	if strings.HasPrefix(raw, "~/") || strings.HasPrefix(raw, `~\`) {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		raw = filepath.Join(home, raw[2:])
	}
	return filepath.Abs(raw)
}

func (c Config) Validate() error {
	if c.Version != 1 {
		return errors.New("unsupported profile version, expected 1")
	}
	if c.Local < 1 || c.Local > 255 || c.Remote < 1 || c.Remote > 255 || c.Local == c.Remote {
		return errors.New("select two different input codes from 1 to 255")
	}
	if c.Mode != "click" && c.Mode != "follow" && c.Mode != "manual" {
		return errors.New("mode must be click, follow or manual")
	}
	if c.Cooldown < 100 || c.Cooldown > 10000 {
		return errors.New("cooldownMs must be 100 to 10000")
	}
	for _, f := range []struct {
		name, value string
		max         int
	}{
		{"monitor", c.Monitor, 512}, {"log", c.Log, 4096}, {"localLabel", c.LocalLabel, 48}, {"remoteLabel", c.RemoteLabel, 48},
		{"localName", c.LocalName, 255}, {"remoteName", c.RemoteName, 255},
	} {
		if !utf8.ValidString(f.value) || utf8.RuneCountInString(f.value) > f.max || strings.IndexFunc(f.value, unicode.IsControl) >= 0 || strings.TrimSpace(f.value) != f.value {
			return fmt.Errorf("invalid %s, check length, spaces and control characters", f.name)
		}
	}
	if c.Log != "" && (!filepath.IsAbs(c.Log) || (runtime.GOOS == "windows" && strings.HasPrefix(c.Log, `\\`))) {
		return errors.New("select an absolute local Deskflow log path")
	}
	if c.RemoteName != "" && strings.EqualFold(c.RemoteName, c.LocalName) {
		return errors.New("Deskflow computer names must be different")
	}
	if strings.ContainsAny(c.LocalName+c.RemoteName, `"`) {
		return errors.New("invalid quote in computer name")
	}
	if c.Hotkeys && runtime.GOOS != "windows" {
		return errors.New("built-in global hotkeys are available on Windows only")
	}
	return nil
}

func Parse(b []byte) (Config, error) {
	if len(b) > Limit {
		return Config{}, errors.New("profile exceeds 32 KiB")
	}
	b = bytes.TrimPrefix(b, []byte{0xef, 0xbb, 0xbf})
	if !utf8.Valid(b) {
		return Config{}, errors.New("profile must be UTF-8")
	}
	c := Default()
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if len(bytes.TrimSpace(b)) == 0 || bytes.TrimSpace(b)[0] != '{' {
		return Config{}, errors.New("expected a JSON profile object")
	}
	if err := dec.Decode(&c); err != nil {
		return Config{}, err
	}
	if dec.Decode(new(any)) != io.EOF {
		return Config{}, errors.New("unexpected content after profile")
	}
	return c, c.Validate()
}

func Load(path string) (Config, error) {
	f, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return Default(), nil
	}
	if err != nil {
		return Config{}, err
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, Limit+1))
	if err != nil {
		return Config{}, err
	}
	return Parse(b)
}

func Save(path string, c Config) error {
	if err := c.Validate(); err != nil {
		return err
	}
	b, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return WritePrivate(path, append(b, '\n'))
}

// WritePrivate stages a complete replacement in the destination directory.
func WritePrivate(path string, data []byte) error {
	parent := filepath.Dir(path)
	if err := os.MkdirAll(parent, 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(parent, ".deskflow-switch-*")
	if err != nil {
		return err
	}
	tmp := f.Name()
	defer os.Remove(tmp)
	if _, err = f.Write(data); err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(tmp, path)
}

func FindLog() string {
	dir, _ := os.UserConfigDir()
	home, _ := os.UserHomeDir()
	dirs := []string{filepath.Join(dir, "Deskflow"), filepath.Join(dir, "deskflow")}
	if runtime.GOOS == "darwin" {
		dirs = append([]string{filepath.Join(home, "Library", "Deskflow")}, dirs...)
	}
	if runtime.GOOS == "windows" && os.Getenv("LOCALAPPDATA") != "" {
		dirs = append(dirs, filepath.Join(os.Getenv("LOCALAPPDATA"), "Deskflow"))
	}
	var candidates []string
	for _, d := range dirs {
		for _, file := range []string{"Deskflow.conf", "deskflow.conf"} {
			if conf := logFromINI(filepath.Join(d, file)); conf != "" {
				if !filepath.IsAbs(conf) {
					conf = filepath.Join(d, conf)
				}
				if runtime.GOOS == "windows" && strings.HasPrefix(conf, `\\`) {
					continue
				}
				candidates = append(candidates, filepath.Clean(conf))
			}
		}
	}
	for _, d := range dirs {
		candidates = append(candidates, filepath.Join(d, "deskflow.log"))
	}
	candidates = append(candidates, filepath.Join(home, "deskflow.log"))
	for _, path := range candidates {
		if st, err := os.Stat(path); err == nil && st.Mode().IsRegular() {
			return path
		}
	}
	return candidates[0]
}

func logFromINI(name string) string {
	f, err := os.Open(name)
	if err != nil {
		return ""
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, 256<<10))
	if err != nil {
		return ""
	}
	section := ""
	for _, line := range strings.Split(strings.TrimPrefix(string(raw), "\ufeff"), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "[") {
			section = strings.ToLower(line)
			continue
		}
		key, val, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.ToLower(strings.TrimSpace(key))
		if (section == "[log]" && key == "file") || key == "logfile" || key == "logfilename" {
			value := strings.Trim(strings.TrimSpace(val), `"`)
			return strings.ReplaceAll(value, `\\`, `\`)
		}
	}
	return ""
}
