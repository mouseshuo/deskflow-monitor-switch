// Package panel serves a local, offline control surface. All machine, display
// and configuration operations require the current per-run capability.
package panel

import (
	"bytes"
	"context"
	"crypto/subtle"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"runtime"
	"time"

	"github.com/mouseshuo/deskflow-monitor-switch/internal/control"
	"github.com/mouseshuo/deskflow-monitor-switch/internal/desktop"
	"github.com/mouseshuo/deskflow-monitor-switch/internal/session"
	"github.com/mouseshuo/deskflow-monitor-switch/internal/settings"
)

//go:embed web/*
var assets embed.FS

type Panel struct {
	Practice  *control.Engine
	Engine    *control.Engine
	Info      session.Info
	Version   string
	Login     *desktop.Login
	Quit      context.CancelFunc
	TrayIssue func() string
}

type Status struct {
	control.State
	Running        bool   `json:"running"`
	AppVersion     string `json:"appVersion"`
	Platform       string `json:"platform"`
	AtLogin        bool   `json:"atLogin"`
	LoginAvailable bool   `json:"loginAvailable"`
	TrayIssue      string `json:"trayIssue,omitempty"`
}

func (p *Panel) Status() Status {
	s := Status{State: p.Engine.Snapshot(), Running: true, AppVersion: p.Version, Platform: runtime.GOOS}
	if p.Login != nil && !s.Demo {
		s.LoginAvailable = true
		s.AtLogin = p.Login.Enabled()
	}
	if p.TrayIssue != nil {
		s.TrayIssue = p.TrayIssue()
	}
	return s
}
func respond(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
func reject(w http.ResponseWriter, status int, err error) {
	respond(w, status, map[string]string{"error": err.Error()})
}
func request(w http.ResponseWriter, r *http.Request, target any) error {
	r.Body = http.MaxBytesReader(w, r.Body, settings.Limit)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(target); err != nil {
		return err
	}
	if dec.Decode(new(any)) != io.EOF {
		return errors.New("invalid trailing data")
	}
	return nil
}

func (p *Panel) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Set("Cache-Control", "no-store")
	h.Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self'; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("X-Frame-Options", "DENY")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("Cross-Origin-Resource-Policy", "same-origin")
	if r.Host != p.Info.Host() || (r.Header.Get("Origin") != "" && r.Header.Get("Origin") != p.Info.URL()) || r.Header.Get("Sec-Fetch-Site") == "cross-site" {
		http.Error(w, "local access only", 403)
		return
	}
	switch r.URL.Path {
	case "/", "/app.js", "/style.css", "/icon.svg":
		if r.Method != http.MethodGet {
			http.Error(w, "GET only", 405)
			return
		}
		asset := r.URL.Path
		if asset == "/" {
			asset = "/index.html"
		}
		file, err := assets.ReadFile("web" + asset)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		h.Set("Content-Type", map[string]string{"/index.html": "text/html; charset=utf-8", "/app.js": "text/javascript; charset=utf-8", "/style.css": "text/css; charset=utf-8", "/icon.svg": "image/svg+xml"}[asset])
		_, _ = w.Write(file)
		return
	}
	auth := r.Header.Get("Authorization")
	if len(p.Info.Token) != 64 || subtle.ConstantTimeCompare([]byte(auth), []byte("Bearer "+p.Info.Token)) != 1 {
		http.Error(w, "open the panel from its tray icon", 403)
		return
	}
	if r.Header.Get("X-Deskflow-Demo") == "1" {
		if p.Practice == nil || r.URL.Path == "/api/quit" || r.URL.Path == "/api/login" {
			reject(w, 409, errors.New("not available in practice mode"))
			return
		}
		isolated := *p
		isolated.Engine, isolated.Login, isolated.TrayIssue = p.Practice, nil, nil
		p = &isolated
	}
	if r.Method == http.MethodGet {
		switch r.URL.Path {
		case "/api/state":
			respond(w, 200, p.Status())
		case "/api/monitors":
			monitors, err := p.Engine.List(r.Context())
			if err != nil {
				reject(w, 409, err)
				return
			}
			respond(w, 200, map[string]any{"monitors": monitors})
		default:
			http.NotFound(w, r)
		}
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "unsupported method", 405)
		return
	}
	if r.Header.Get("Content-Type") != "application/json" {
		http.Error(w, "expected JSON", 415)
		return
	}
	var err error
	switch r.URL.Path {
	case "/api/action":
		var arg struct {
			Action string `json:"action"`
		}
		if e := request(w, r, &arg); e != nil {
			reject(w, 400, e)
			return
		}
		err = p.Engine.Action(r.Context(), arg.Action)
	case "/api/config":
		data, e := io.ReadAll(http.MaxBytesReader(w, r.Body, settings.Limit))
		if e != nil {
			reject(w, 400, e)
			return
		}
		c, e := settings.Parse(data)
		if e != nil {
			reject(w, 400, e)
			return
		}
		err = p.Engine.Configure(r.Context(), c)
	case "/api/login":
		var arg struct {
			Enabled *bool `json:"enabled"`
		}
		if e := request(w, r, &arg); e != nil || arg.Enabled == nil {
			reject(w, 400, errors.New("expected enabled flag"))
			return
		}
		if p.Login == nil || p.Engine.Snapshot().Demo {
			reject(w, 409, errors.New("login control unavailable"))
			return
		}
		err = p.Login.Set(*arg.Enabled)
	case "/api/quit":
		respond(w, 200, map[string]bool{"exiting": true})
		p.Quit()
		return
	default:
		http.NotFound(w, r)
		return
	}
	if err != nil {
		reject(w, 409, err)
		return
	}
	respond(w, 200, p.Status())
}

func (p *Panel) Server() *http.Server {
	return &http.Server{Handler: p, ReadHeaderTimeout: 3 * time.Second, ReadTimeout: 8 * time.Second, WriteTimeout: 45 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 8192}
}

func Call(ctx context.Context, info session.Info, path string, body any, out any) error {
	client := &http.Client{Timeout: 40 * time.Second, Transport: &http.Transport{Proxy: nil, DisableKeepAlives: true}, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	var payload io.Reader
	method := http.MethodGet
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		payload = bytes.NewReader(b)
		method = http.MethodPost
	}
	req, err := http.NewRequestWithContext(ctx, method, info.URL()+"/api/"+path, payload)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+info.Token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	dec := json.NewDecoder(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode != http.StatusOK {
		var problem struct {
			Error string `json:"error"`
		}
		if dec.Decode(&problem) == nil && problem.Error != "" {
			return errors.New(problem.Error)
		}
		return fmt.Errorf("local controller returned HTTP %d", resp.StatusCode)
	}
	if out == nil {
		return nil
	}
	return dec.Decode(out)
}
