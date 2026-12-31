// Package watch follows Deskflow server logs without replaying old crossings.
package watch

import (
	"bytes"
	"errors"
	"os"
	"regexp"
	"strings"
	"time"
)

type Side string

const (
	Unknown Side = "unknown"
	Local   Side = "local"
	Remote  Side = "remote"
)

// Event distinguishes an invalidated session from an actual return to the host.
type Event struct {
	Side     Side
	Crossing bool
}

var switchLine = regexp.MustCompile(`(?i)^(?:switch|jump) from "([^"]+)" to "([^"]+)"(?: at .*)?$`)
var prefix = regexp.MustCompile(`(?i)^(?:\[[^\]\r\n]{1,80}\]\s*)?(?:(?:info|note|warning|error|debug|critical):\s*)?`)
var disconnect = regexp.MustCompile(`(?i)^(?:client|computer|server) "[^"]+" (?:has )?disconnected(?:$|[ :])`)

// A configured remote name restricts automatic switching to that peer. Generic
// "leaving computer" lines cannot override an unknown named destination.
func Parse(line, local, remote string) (Event, bool) {
	line = strings.TrimSpace(strings.TrimPrefix(line, "\ufeff"))
	line = line[len(prefix.FindString(line)):]
	if m := switchLine.FindStringSubmatch(line); m != nil {
		from, to := m[1], m[2]
		if strings.EqualFold(from, to) {
			return Event{}, false
		}
		if strings.HasPrefix(strings.ToLower(line), "jump ") {
			return Event{Side: Unknown}, true
		}
		if local != "" && strings.EqualFold(to, local) {
			if remote != "" && !strings.EqualFold(from, remote) {
				return Event{Side: Unknown}, true
			}
			return Event{Local, true}, true
		}
		if remote != "" {
			if strings.EqualFold(to, remote) {
				return Event{Remote, true}, true
			}
			if local == "" && strings.EqualFold(from, remote) {
				return Event{Local, true}, true
			}
			return Event{Side: Unknown}, true
		}
		if local != "" && strings.EqualFold(from, local) {
			return Event{Remote, true}, true
		}
		return Event{Side: Unknown}, true
	}
	text := strings.ToLower(line)
	switch text {
	case "leaving screen", "leaving computer":
		if remote == "" {
			return Event{Remote, true}, true
		}
	case "entering screen", "entering computer":
		if remote == "" {
			return Event{Local, true}, true
		}
	case "stopped server", "starting server", "starting core", "quitting", "core stopped successfully", "disconnected from server":
		return Event{Side: Unknown}, true
	}
	if strings.HasPrefix(text, "local layouts:") || strings.HasPrefix(text, "disconnecting client ") || strings.HasPrefix(text, "disconnected from server:") || disconnect.MatchString(text) {
		return Event{Side: Unknown}, true
	}
	return Event{}, false
}

const maxChunk = 256 << 10
const maxLine = 8192

type Tail struct {
	Path, LocalName, RemoteName string
	info                        os.FileInfo
	offset                      int64
	mod                         time.Time
	anchor                      []byte
	partial                     []byte
	skip                        bool
}

func (t *Tail) Reset() {
	t.info = nil
	t.offset = 0
	t.anchor = nil
	t.partial = nil
	t.skip = false
}

func readAt(f *os.File, off int64, n int) ([]byte, error) {
	if n == 0 {
		return nil, nil
	}
	b := make([]byte, n)
	_, err := f.ReadAt(b, off)
	return b, err
}

// Read must be called serially. On rotation, truncation or a large backlog,
// forget any armed handoff and seek to the next fresh, complete line.
func (t *Tail) Read() ([]Event, error) {
	if t.Path == "" {
		t.Reset()
		return nil, errors.New("Deskflow log path is empty")
	}
	fi, err := os.Stat(t.Path)
	if err != nil {
		t.Reset()
		return nil, err
	}
	if !fi.Mode().IsRegular() {
		t.Reset()
		return nil, errors.New("Deskflow log must be a regular file")
	}
	if t.info != nil && fi.Size() == t.offset && fi.ModTime().Equal(t.mod) && os.SameFile(fi, t.info) {
		return nil, nil
	}
	f, err := os.Open(t.Path)
	if err != nil {
		t.Reset()
		return nil, err
	}
	defer f.Close()
	fi, err = f.Stat()
	if err != nil {
		t.Reset()
		return nil, err
	}
	end := fi.Size()
	reset := t.info == nil || !os.SameFile(t.info, fi) || end < t.offset || end-t.offset > maxChunk
	if !reset && len(t.anchor) > 0 {
		b, e := readAt(f, t.offset-int64(len(t.anchor)), len(t.anchor))
		reset = e != nil || !bytes.Equal(t.anchor, b)
	}
	n := int(min(end, 64))
	anchor, err := readAt(f, end-int64(n), n)
	if err != nil {
		t.Reset()
		return nil, err
	}
	old := t.offset
	t.info, t.offset, t.mod, t.anchor = fi, end, fi.ModTime(), anchor
	if reset {
		t.partial = nil
		t.skip = len(anchor) > 0 && anchor[len(anchor)-1] != '\n'
		return []Event{{Side: Unknown}}, nil
	}
	b, err := readAt(f, old, int(end-old))
	// A concurrent truncate can produce a short read. Do not interpret the
	// partial contents as a handoff, even when the prefix forms a full line.
	if err != nil {
		t.Reset()
		return nil, err
	}
	return t.feed(b), nil
}

func (t *Tail) feed(b []byte) []Event {
	var out []Event
	for len(b) > 0 {
		line, tail, done := bytes.Cut(b, []byte{'\n'})
		b = tail
		if !t.skip && len(t.partial)+len(line) > maxLine {
			t.skip = true
			t.partial = nil
		}
		if !t.skip {
			t.partial = append(t.partial, line...)
		}
		if !done {
			break
		}
		if !t.skip {
			if event, ok := Parse(string(t.partial), t.LocalName, t.RemoteName); ok {
				out = append(out, event)
			}
		}
		t.partial = t.partial[:0]
		t.skip = false
	}
	return out
}
