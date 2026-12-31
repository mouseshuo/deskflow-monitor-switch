package settings

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestProfile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "设置", "profile.json")
	c := Default()
	c.Monitor = "demo"
	c.LocalLabel = "办公室"
	c.LocalName = "desk"
	if err := Save(path, c); err != nil {
		t.Fatal(err)
	}
	got, err := Load(path)
	if err != nil || got != c {
		t.Fatal(got, err)
	}
	c.Remote = c.Local
	if Save(path, c) == nil {
		t.Fatal("saved identical inputs")
	}
	if valid, err := Load(path); err != nil || valid != got {
		t.Fatal("invalid edit clobbered profile")
	}
	got.Remote = 27
	if err := Save(path, got); err != nil {
		t.Fatal("replace failed", err)
	}
	if after, err := Load(path); err != nil || after != got {
		t.Fatal("edit failed")
	}
	files, _ := os.ReadDir(filepath.Dir(path))
	if len(files) != 1 {
		t.Fatalf("temp files left behind: %v", files)
	}
}

func TestStrictConfig(t *testing.T) {
	cases := []string{
		"", "null", "[]", `{"version":2}`, `{"local":0}`, `{"remote":-1}`, `{"mode":"hover"}`,
		`{"local":256}`, `{"localName":"A","remoteName":"a"}`, `{"cooldownMs":1}`, `{"monitor":" abc"}`,
		`{"mode":"manual"} {}`, `{"mode":"manual","secret":"no"}`, `{"log":"../outside"}`,
		`{"remoteLabel":"A\nB"}`, strings.Repeat("x", Limit+1),
	}
	for _, s := range cases {
		if _, err := Parse([]byte(s)); err == nil {
			t.Errorf("accepted invalid config %.40q", s)
		}
	}
	c, err := Parse([]byte("\xef\xbb\xbf" + `{"mode":"manual","local":17}`))
	if err != nil || c.Local != 17 || c.Remote != 18 {
		t.Fatal(c, err)
	}
}

func TestINI(t *testing.T) {
	path := filepath.Join(t.TempDir(), "Deskflow.conf")
	err := os.WriteFile(path, []byte("\ufeff[core]\nfile=wrong\n[log]\nfile=\"dir/Deskflow Session.log\"\n"), 0600)
	if err != nil {
		t.Fatal(err)
	}
	if got := logFromINI(path); got != "dir/Deskflow Session.log" {
		t.Fatal(got)
	}
}
