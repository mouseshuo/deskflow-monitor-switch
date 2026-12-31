package watch

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	tests := []struct {
		line, filter string
		side         Side
		cross        bool
	}{
		{`[2026-12-31T12:00:00.991] INFO: switch from "SERVER" to "laptop.local" at 2047,56`, "", Remote, true},
		{`NOTE: switch from "laptop.local" to "server" at -1,0`, "laptop.local", Local, true},
		{`switch from "server" to "desktop2"`, "laptop.local", Unknown, false},
		{`INFO: jump from "old" to "server" at 0,0`, "", Unknown, false},
		{"entering computer", "", Local, true}, {"[time] INFO: leaving computer", "", Remote, true},
		{"leaving screen", "", Remote, true}, {"entering screen", "", Local, true},
		{"leaving computer", "laptop.local", "", false},
		{`INFO: local layouts: en,zh`, "", Unknown, false}, {"WARNING: disconnected from server: software caused connection abort", "", Unknown, false},
		{`INFO: client "Laptop" has disconnected`, "", Unknown, false},
		{`INFO: disconnecting client "user"`, "", Unknown, false},
		{"INFO: stopped server", "", Unknown, false}, {"core stopped successfully", "", Unknown, false},
		{"a clipboard update saying leaving computer", "", "", false}, {"INFO: entering computer elsewhere", "", "", false},
		{`INFO: switch from "A" to "A"`, "", "", false},
		{`[timestamp] INFO: computer "leaving computer" updated clipboard 1`, "", "", false},
	}
	for _, v := range tests {
		e, ok := Parse(v.line, "server", v.filter)
		if (v.side != "") != ok || e.Side != v.side || e.Crossing != v.cross {
			t.Errorf("%q: got %+v, ok=%v", v.line, e, ok)
		}
	}
}

func TestTail(t *testing.T) {
	path := filepath.Join(t.TempDir(), "log")
	w := Tail{Path: path, LocalName: "server"}
	if _, err := w.Read(); !os.IsNotExist(err) {
		t.Fatal(err)
	}
	write := func(s string, appendMode bool) {
		t.Helper()
		mode := os.O_WRONLY | os.O_CREATE
		if appendMode {
			mode |= os.O_APPEND
		} else {
			mode |= os.O_TRUNC
		}
		f, err := os.OpenFile(path, mode, 0600)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := f.WriteString(s); err != nil {
			t.Fatal(err)
		}
		if err := f.Close(); err != nil {
			t.Fatal(err)
		}
	}
	check := func(want ...Side) {
		t.Helper()
		got, err := w.Read()
		if err != nil || len(got) != len(want) {
			t.Fatalf("read=%+v, want=%v err=%v", got, want, err)
		}
		for i, v := range want {
			if got[i].Side != v {
				t.Fatalf("read=%v want=%v", got, want)
			}
		}
	}
	write("leaving computer\nentering scre", false)
	check(Unknown)
	check()
	write("en\nleaving comp", true)
	check()
	write("uter\r\nentering screen\n", true)
	check(Remote, Local)
	write("leaving screen\n", false)
	check(Unknown)
	write(strings.Repeat("x", 128)+"\nleaving screen\n", false)
	check(Unknown)
	write("INFO: leaving screen\n", true)
	check(Remote)
	if err := os.Rename(path, path+".old"); err != nil {
		t.Fatal(err)
	}
	write("leaving screen\n", false)
	check(Unknown)
	write(strings.Repeat("x", maxLine+12), true)
	check()
	write("leaving computer\nentering computer\n", true)
	check(Local)
	write(strings.Repeat("y", maxChunk+1)+"\nleaving screen\n", true)
	check(Unknown)
	if len(w.partial) > maxLine {
		t.Fatal("unbounded partial line")
	}
}

func TestSplitUTF8AcrossReads(t *testing.T) {
	w := Tail{LocalName: "工作站", RemoteName: "便携机"}
	msg := []byte("INFO: switch from \"工作站\" to \"便携机\" at 9,12\r\n")
	for _, b := range msg[:len(msg)-1] {
		if len(w.feed([]byte{b})) != 0 {
			t.Fatal("accepted incomplete line")
		}
	}
	if v := w.feed([]byte{'\n'}); len(v) != 1 || v[0].Side != Remote {
		t.Fatal(v)
	}
}
