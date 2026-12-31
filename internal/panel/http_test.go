package panel

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/mouseshuo/deskflow-monitor-switch/internal/control"
	"github.com/mouseshuo/deskflow-monitor-switch/internal/session"
	"github.com/mouseshuo/deskflow-monitor-switch/internal/settings"
)

func mockPanel(t *testing.T) *Panel {
	ctx, cancel := context.WithCancel(context.Background())
	c := settings.Config{Version: 1, Monitor: control.DemoID, Local: 15, Remote: 18, Mode: "click", Cooldown: 100}
	model := func() *control.Engine {
		return control.New(ctx, "", c, true, control.NewBus(&control.Virtual{Input: 15}))
	}
	p := &Panel{Engine: model(), Practice: model(), Version: "test", Info: session.Info{Port: 63149, Token: strings.Repeat("a", 64)}, Quit: cancel}
	t.Cleanup(func() { cancel(); p.Engine.Close(); p.Practice.Close() })
	return p
}
func hit(p *Panel, path, method, body string, update func(*http.Request)) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, p.Info.URL()+path, strings.NewReader(body))
	r.Header.Set("Authorization", "Bearer "+p.Info.Token)
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("Origin", p.Info.URL())
	if update != nil {
		update(r)
	}
	w := httptest.NewRecorder()
	p.ServeHTTP(w, r)
	return w
}
func TestRejectUntrustedRequests(t *testing.T) {
	p := mockPanel(t)
	for name, mod := range map[string]func(*http.Request){
		"missing token": func(r *http.Request) { r.Header.Del("Authorization") },
		"foreign token": func(r *http.Request) { r.Header.Set("Authorization", "Bearer "+strings.Repeat("b", 64)) },
		"other origin":  func(r *http.Request) { r.Header.Set("Origin", "https://example.com") },
		"other host":    func(r *http.Request) { r.Host = "example.com" },
		"cross-site":    func(r *http.Request) { r.Header.Set("Sec-Fetch-Site", "cross-site") },
	} {
		t.Run(name, func(t *testing.T) {
			if r := hit(p, "/api/action", "POST", `{"action":"remote"}`, mod); r.Code != 403 {
				t.Fatal(r.Code)
			}
		})
	}
	for _, f := range []struct {
		path, method, data string
		want               int
	}{
		{"/api/action", "POST", `{"action":"remote","x":1}`, 400},
		{"/api/action", "POST", `{"action":"remote"} {}`, 400},
		{"/api/action", "POST", `{"action":"root"}`, 409},
		{"/api/quit", "GET", "", 404},
		{"/api/login", "POST", `{"enabled":true}`, 409},
		{"/api/login", "POST", "{}", 400},
		{"/api/state", "DELETE", "", 405},
		{"/api/config", "POST", strings.Repeat("x", settings.Limit+1), 400},
		{"/api/config", "POST", `{"monitor":"other"}`, 409},
		{"/api/unknown", "POST", "{}", 404},
		{"/../go.mod", "GET", "", 404},
	} {
		if r := hit(p, f.path, f.method, f.data, nil); r.Code != f.want {
			t.Errorf("%q %q = %d want %d", f.method, f.path, r.Code, f.want)
		}
	}
	if r := hit(p, "/api/action", "POST", "{}", func(r *http.Request) { r.Header.Set("Content-Type", "text/plain") }); r.Code != 415 {
		t.Fatal(r.Code)
	}
	if p.Engine.Snapshot().Input == 18 {
		t.Fatal("unexpected write")
	}
}
func TestStaticFiles(t *testing.T) {
	p := mockPanel(t)
	for _, path := range []string{"/", "/app.js", "/style.css", "/icon.svg"} {
		r := hit(p, path, "GET", "", func(r *http.Request) { r.Header.Del("Authorization") })
		if r.Code != 200 || r.Body.Len() < 100 || strings.Contains(r.Body.String(), p.Info.Token) || r.Header().Get("Cache-Control") != "no-store" || !strings.Contains(r.Header().Get("Content-Security-Policy"), "frame-ancestors 'none'") {
			t.Fatalf("invalid resource %s", path)
		}
	}
}
func TestDemoIsolation(t *testing.T) {
	p := mockPanel(t)
	demo := func(r *http.Request) { r.Header.Set("X-Deskflow-Demo", "1") }
	for _, cmd := range []string{"demo-remote", "confirm"} {
		r := hit(p, "/api/action", "POST", `{"action":"`+cmd+`"}`, demo)
		if r.Code != 200 {
			t.Fatal(r.Body)
		}
	}
	if p.Practice.Snapshot().Input != 18 || p.Engine.Snapshot().Input == 18 {
		t.Fatal("demo was not isolated")
	}
	if hit(p, "/api/quit", "POST", "{}", demo).Code == 200 {
		t.Fatal("preview stopped controller")
	}
	c := p.Engine.Snapshot().Config
	c.Remote = 27
	c.Mode = "manual"
	raw, _ := json.Marshal(c)
	if hit(p, "/api/config", "POST", string(raw), demo).Code != 200 || p.Practice.Snapshot().Config.Remote != 27 || p.Engine.Snapshot().Config.Remote != 18 {
		t.Fatal("profile leaked from preview")
	}
}

func TestLocalClientRoundTrip(t *testing.T) {
	p := mockPanel(t)
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	p.Info.Port = ln.Addr().(*net.TCPAddr).Port
	server := p.Server()
	go server.Serve(ln)
	defer server.Close()
	ctx := context.Background()
	var got Status
	if err = Call(ctx, p.Info, "state", nil, &got); err != nil || got.AppVersion != "test" {
		t.Fatal(err)
	}
	if err = Call(ctx, p.Info, "action", map[string]string{"action": "remote"}, &got); err != nil || got.Input != 18 {
		t.Fatal(err)
	}
	if err = Call(ctx, p.Info, "action", map[string]string{"action": "confirm"}, &got); err == nil {
		t.Fatal("unarmed confirmation")
	}
	if err = Call(ctx, p.Info, "monitors", nil, &map[string]any{}); err != nil {
		t.Fatal(err)
	}
	if err = Call(ctx, p.Info, "quit", struct{}{}, nil); err != nil {
		t.Fatal(err)
	}
}
