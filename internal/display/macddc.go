package display

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"unicode"
)

// Keep the grammars and the selector checks platform-independent so they can
// be exercised in CI without hardware. Both tools use the macOS display UUID.
type macBackend struct {
	tool string
	run  func(context.Context, ...string) ([]byte, error)
}

const (
	macM1 = "m1ddc"
	macBD = "betterdisplay"
)

func macUUID(s string) bool {
	if len(s) != 36 || s == "00000000-0000-0000-0000-000000000000" {
		return false
	}
	for i := 0; i < len(s); i++ {
		switch i {
		case 8, 13, 18, 23:
			if s[i] != '-' {
				return false
			}
		default:
			c := s[i]
			if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F') {
				return false
			}
		}
	}
	return true
}

type macPanel struct {
	UUID, Name, DeviceType, ProductName string
}

func macPanels(rows []macPanel) ([]Monitor, error) {
	seen := make(map[string]bool)
	monitors := make([]Monitor, 0, len(rows))
	for _, row := range rows {
		if row.DeviceType != "" && !strings.EqualFold(row.DeviceType, "Display") {
			continue
		}
		// BetterDisplay may advertise an unavailable UUID as UNKNOWN. It
		// ignores unavailable selectors, which could affect multiple screens.
		if !macUUID(row.UUID) {
			continue
		}
		id := strings.ToUpper(row.UUID)
		if seen[id] {
			return nil, errors.New("multiple displays share a UUID; refusing ambiguous selection")
		}
		seen[id] = true
		name := row.Name
		if name == "" {
			name = row.ProductName
		}
		name = strings.TrimSpace(strings.Map(func(r rune) rune {
			if unicode.IsControl(r) {
				return ' '
			}
			return r
		}, name))
		if name == "" {
			name = "Display"
		}
		monitors = append(monitors, Monitor{ID: id, Name: name})
	}
	return monitors, nil
}

// BetterDisplay can emit comma-separated objects without enclosing brackets.
// Accept these, standalone JSON values, and the native helper's array. Always
// decode complete JSON so commas and braces in monitor names are harmless.
func macJSONList(data []byte) ([]Monitor, error) {
	data = bytes.TrimSpace(data)
	if len(data) > 0 && data[0] == '{' {
		array := append(append([]byte{'['}, data...), ']')
		if json.Valid(array) {
			data = array
		}
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	var rows []macPanel
	for {
		var raw json.RawMessage
		if err := dec.Decode(&raw); err == io.EOF {
			break
		} else if err != nil {
			return nil, fmt.Errorf("invalid display list: %w", err)
		}
		switch raw[0] {
		case '[':
			var a []macPanel
			if err := json.Unmarshal(raw, &a); err != nil {
				return nil, err
			}
			rows = append(rows, a...)
		case '{':
			var p macPanel
			if err := json.Unmarshal(raw, &p); err != nil {
				return nil, err
			}
			rows = append(rows, p)
		default:
			return nil, errors.New("expected a list of displays")
		}
	}
	return macPanels(rows)
}

// A display number can change after a hot-plug. Only use the final UUID in
// a line like "[1] Model (USB-C) (xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx)".
func macM1List(data []byte) ([]Monitor, error) {
	var rows []macPanel
	for _, item := range strings.Split(string(data), "\n") {
		line := strings.TrimSpace(item)
		if line == "" {
			continue
		}
		index, label, ok := strings.Cut(line, "] ")
		if !ok || !strings.HasPrefix(index, "[") || !strings.HasSuffix(label, ")") {
			return nil, errors.New("unexpected m1ddc display list")
		}
		n, err := strconv.ParseUint(index[1:], 10, 32)
		sep := strings.LastIndex(label, " (")
		if err != nil || n == 0 || sep < 0 {
			return nil, errors.New("invalid m1ddc display entry")
		}
		id := label[sep+2 : len(label)-1]
		if !macUUID(id) {
			return nil, errors.New("m1ddc returned an invalid display UUID")
		}
		rows = append(rows, macPanel{UUID: id, Name: label[:sep]})
	}
	return macPanels(rows)
}

func (b macBackend) list(ctx context.Context) ([]Monitor, error) {
	switch b.tool {
	case macM1:
		data, err := b.run(ctx, "display", "list")
		if err != nil {
			return nil, err
		}
		return macM1List(data)
	case macBD:
		data, err := b.run(ctx, "get", "-type=Display", "-identifiers")
		if err != nil {
			return nil, err
		}
		return macJSONList(data)
	default:
		return nil, ErrUnsupported
	}
}

func macInput(data []byte) (int, error) {
	s := strings.TrimSpace(string(data))
	base := 10
	if strings.HasPrefix(s, "0x") || strings.HasPrefix(s, "0X") {
		s, base = s[2:], 16
	}
	value, err := strconv.ParseUint(s, base, 8)
	if err != nil || value == 0 {
		return 0, errors.New("display returned no valid VCP 0x60 input code")
	}
	return int(value), nil
}

func (b macBackend) input(ctx context.Context, id string, set bool, source int) (int, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	if !macUUID(id) || id != strings.ToUpper(id) {
		return 0, errors.New("use the exact display UUID returned by list")
	}
	if set && (source < 1 || source > 255) {
		return 0, errors.New("input code must be 1 to 255")
	}
	// A stale numeric ID or a partial name must never reach a write command.
	monitors, err := b.list(ctx)
	if err != nil {
		return 0, err
	}
	found := false
	for _, m := range monitors {
		if m.ID == id {
			found = true
			break
		}
	}
	if !found {
		return 0, errors.New("display UUID not present in the DDC backend; run list again")
	}
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	mode := "get"
	if set {
		mode = "set"
	}
	var args []string
	switch b.tool {
	case macM1:
		args = []string{"display", id, mode, "input"}
		if set {
			args = append(args, strconv.Itoa(source))
		}
	case macBD:
		ddc := "-ddc"
		if set {
			ddc += "=" + strconv.Itoa(source)
		}
		args = []string{mode, "-type=Display", "-UUID=" + id, ddc, "-vcp=inputSelect"}
	default:
		return 0, ErrUnsupported
	}
	out, err := b.run(ctx, args...)
	if err != nil {
		return 0, err
	}
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	if set {
		status := strings.ToLower(strings.TrimSpace(string(out)))
		if strings.HasPrefix(status, "failed") || strings.HasPrefix(status, "error") {
			return 0, errors.New("display rejected the DDC input command")
		}
		return source, nil
	}
	return macInput(out)
}
