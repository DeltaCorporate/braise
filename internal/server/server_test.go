package server_test

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/base32"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	"github.com/coder/websocket"

	"github.com/DeltaCorporate/braise/internal/auth"
	"github.com/DeltaCorporate/braise/internal/backup"
	"github.com/DeltaCorporate/braise/internal/clock"
	"github.com/DeltaCorporate/braise/internal/core"
	"github.com/DeltaCorporate/braise/internal/proto"
	"github.com/DeltaCorporate/braise/internal/server"
	"github.com/DeltaCorporate/braise/internal/store"
	"github.com/DeltaCorporate/braise/internal/vault"
)

const password = "a fake test password"

var start = time.Date(2026, 12, 24, 14, 0, 0, 0, time.UTC)

type site struct {
	t      *testing.T
	clock  *clock.Fake
	auth   *auth.Service
	web    *httptest.Server
	client *http.Client
	csrf   string
	secret []byte
}

func open(t *testing.T, change func(*server.Config)) *site {
	t.Helper()
	dir := t.TempDir()
	v, _ := vault.New(bytes.Repeat([]byte{5}, vault.KeySize))
	db, err := store.Open(store.DefaultPath(dir), v)
	if err != nil {
		t.Fatal(err)
	}
	c := clock.NewFake(start)
	a, err := auth.New(db, c)
	if err != nil {
		t.Fatal(err)
	}
	hub := server.NewHub(c)
	svc := core.New(db, c, hub)
	b, err := backup.New(db, c, filepath.Join(dir, "backups"))
	if err != nil {
		t.Fatal(err)
	}
	cfg := server.Config{
		Hosts:    []string{"127.0.0.1"},
		Networks: []netip.Prefix{netip.MustParsePrefix("127.0.0.0/8")},
		Files:    fstest.MapFS{"index.html": {Data: []byte("<!doctype html>")}, "assets/a.js": {Data: []byte("1")}, ".gitkeep": {}},
		CA:       []byte("fake ca"),
	}
	if change != nil {
		change(&cfg)
	}
	web := httptest.NewTLSServer(server.New(cfg, a, svc, b, hub, c))
	client := web.Client()
	client.Jar, _ = cookiejar.New(nil)
	t.Cleanup(func() { hub.Close(); web.Close(); svc.Close(); b.Close(); db.Close() })
	return &site{t: t, clock: c, auth: a, web: web, client: client}
}

type answer struct {
	status int
	text   string
	header http.Header
}

func (a answer) into(t *testing.T, v any) {
	t.Helper()
	if a.status != 200 {
		t.Fatalf("status %d: %s", a.status, a.text)
	}
	if err := json.Unmarshal([]byte(a.text), v); err != nil {
		t.Fatal(err)
	}
}

func (s *site) do(method, path string, body any, edit ...func(*http.Request)) answer {
	s.t.Helper()
	var r io.Reader
	if body != nil {
		data, _ := json.Marshal(body)
		r = bytes.NewReader(data)
	}
	req, err := http.NewRequest(method, s.web.URL+path, r)
	if err != nil {
		s.t.Fatal(err)
	}
	if method != "GET" {
		req.Header.Set("Origin", s.web.URL)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-CSRF-Token", s.csrf)
	}
	for _, e := range edit {
		e(req)
	}
	res, err := s.client.Do(req)
	if err != nil {
		s.t.Fatal(err)
	}
	defer res.Body.Close()
	data, _ := io.ReadAll(res.Body)
	return answer{res.StatusCode, string(data), res.Header}
}

func (s *site) post(path string, body any) answer { s.t.Helper(); return s.do("POST", path, body) }
func (s *site) get(path string) answer            { s.t.Helper(); return s.do("GET", path, nil) }

// code returns a fresh TOTP code: the clock moves, as each code works once.
func (s *site) code() string {
	s.clock.Advance(30 * time.Second)
	return auth.TOTPCode(s.secret, auth.TOTPCounter(s.clock.Now()))
}

func (s *site) signUp() {
	s.t.Helper()
	var totp struct {
		Secret string   `json:"secret"`
		QR     []string `json:"qr"`
	}
	s.post("/api/setup/start", map[string]string{"setupCode": s.auth.SetupCode()}).into(s.t, &totp)
	if len(totp.QR) < 21 {
		s.t.Fatal("no QR code")
	}
	s.secret, _ = base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(totp.Secret)
	s.post("/api/setup/finish", map[string]string{"setupCode": s.auth.SetupCode(), "name": "Test", "password": password, "code": s.code()}).into(s.t, &struct{}{})
	s.refresh()
}

func (s *site) refresh() {
	s.t.Helper()
	var sess struct {
		CSRF string `json:"csrf"`
	}
	s.get("/api/session").into(s.t, &sess)
	s.csrf = sess.CSRF
}

func (s *site) project(name string) int64 {
	s.t.Helper()
	var p struct {
		Env int64 `json:"env"`
	}
	s.post("/api/projects", map[string]string{"name": name}).into(s.t, &p)
	return p.Env
}

func (s *site) token(env int64, name string) (id int64, token string) {
	s.t.Helper()
	var a struct {
		ID    int64  `json:"id"`
		Token string `json:"token"`
	}
	s.post(fmt.Sprintf("/api/envs/%d/apps", env), map[string]string{"name": name, "code": s.code()}).into(s.t, &a)
	return a.ID, a.Token
}

func (s *site) set(env int64, name, value string, hot bool) answer {
	s.t.Helper()
	return s.post(fmt.Sprintf("/api/envs/%d/changes", env), map[string]any{
		"changes": []map[string]any{{"name": name, "value": value, "hot": hot}}, "when": map[string]any{"now": true}})
}

func (s *site) state(env int64, name string) string {
	s.t.Helper()
	var e core.Environment
	s.get(fmt.Sprintf("/api/envs/%d", env)).into(s.t, &e)
	for _, v := range e.Variables {
		if v.Name == name {
			return v.State
		}
	}
	return ""
}

func (s *site) dial(path string, header http.Header) (*websocket.Conn, *http.Response, error) {
	return websocket.Dial(s.t.Context(), "wss"+strings.TrimPrefix(s.web.URL, "https")+path,
		&websocket.DialOptions{HTTPClient: &http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{RootCAs: s.client.Transport.(*http.Transport).TLSClientConfig.RootCAs}}, Jar: s.client.Jar}, HTTPHeader: header})
}

func (s *site) launcher(token, etag string) (*websocket.Conn, *http.Response, error) {
	return s.dial(proto.LauncherPath, http.Header{"Authorization": {"Bearer " + token}, proto.EtagHeader: {etag}, proto.VersionHeader: {"test"}})
}

func receive(t *testing.T, c *websocket.Conn) proto.Down {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	_, data, err := c.Read(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var d proto.Down
	if err := json.Unmarshal(data, &d); err != nil {
		t.Fatal(err)
	}
	return d
}

func eventually(t *testing.T, what string, f func() bool) {
	t.Helper()
	for range 1000 {
		if f() {
			return
		}
		time.Sleep(3 * time.Millisecond)
	}
	t.Fatal("never happened: " + what)
}

func TestEverythingNeedsASession(t *testing.T) {
	s := open(t, nil)
	for _, r := range []string{"GET /api/projects", "GET /api/account", "GET /api/envs/1", "GET /api/audit", "GET /api/backups", "GET /api/variables/1/versions",
		"POST /api/projects", "POST /api/envs/1/changes", "POST /api/envs/1/export", "POST /api/variables/1/reveal", "POST /api/envs/1/apps", "POST /api/apps/1/token",
		"POST /api/apps/1/revoke", "POST /api/projects/1/delete", "POST /api/envs/1/import", "POST /api/envs/1/import/preview", "POST /api/account/password", "POST /api/backups/run"} {
		method, path, _ := strings.Cut(r, " ")
		if a := s.do(method, path, map[string]string{}); a.status != 401 {
			t.Errorf("%s answered %d", r, a.status)
		}
	}
}

func TestCookieAndHeaders(t *testing.T) {
	s := open(t, nil)
	var cookie string
	s.signUp()
	a := s.post("/api/login", map[string]string{"password": password})
	cookie = a.header.Get("Set-Cookie")
	for _, part := range []string{"__Host-braise=", "Path=/", "HttpOnly", "Secure", "SameSite=Strict"} {
		if !strings.Contains(cookie, part) {
			t.Errorf("cookie without %s: %s", part, cookie)
		}
	}
	page := s.get("/")
	csp := page.header.Get("Content-Security-Policy")
	if !strings.Contains(csp, "default-src 'none'") || strings.Contains(csp, "unsafe") || page.header.Get("X-Frame-Options") != "DENY" || page.header.Get("Cache-Control") != "no-store" {
		t.Errorf("headers: %v", page.header)
	}
	if a := s.get("/.gitkeep"); a.status != 404 {
		t.Error("hidden files must not be served")
	}
	if a := s.get("/assets/"); a.status != 404 {
		t.Error("no directory listing")
	}
	// Password alone gives nothing.
	if a := s.get("/api/projects"); a.status != 401 {
		t.Error("half a login must not open anything", a.status)
	}
}

func TestCrossSiteRequestsAreRefused(t *testing.T) {
	s := open(t, nil)
	s.signUp()
	body := map[string]string{"name": "Atlas"}
	for name, edit := range map[string]func(*http.Request){
		"other origin": func(r *http.Request) { r.Header.Set("Origin", "https://evil.example") },
		"no origin":    func(r *http.Request) { r.Header.Del("Origin") },
		"no csrf":      func(r *http.Request) { r.Header.Del("X-CSRF-Token") },
		"other host":   func(r *http.Request) { r.Host = "evil.example"; r.Header.Set("Origin", "https://evil.example") },
	} {
		if a := s.do("POST", "/api/projects", body, edit); a.status != 403 {
			t.Errorf("%s: %d", name, a.status)
		}
	}
	if a := s.do("POST", "/api/projects", body, func(r *http.Request) { r.Header.Set("Content-Type", "text/plain") }); a.status != 422 {
		t.Error("only JSON is read", a.status)
	}
	if a := s.post("/api/projects", body); a.status != 200 {
		t.Error(a)
	}
	if _, res, err := s.dial("/api/live", http.Header{"Origin": {"https://evil.example"}}); err == nil || res.StatusCode != 403 {
		t.Error("the page socket must check the origin", err)
	}
}

func TestNetworkFilter(t *testing.T) {
	s := open(t, func(c *server.Config) { c.Networks = []netip.Prefix{netip.MustParsePrefix("10.0.0.0/8")} })
	if a := s.get("/"); a.status != 403 {
		t.Fatal(a.status)
	}
	// The header is ignored unless it comes from a known proxy.
	forged := func(r *http.Request) { r.Header.Set("X-Forwarded-For", "10.1.1.1") }
	if a := s.do("GET", "/", nil, forged); a.status != 403 {
		t.Fatal(a.status)
	}
	s = open(t, func(c *server.Config) {
		c.Networks = []netip.Prefix{netip.MustParsePrefix("10.0.0.0/8")}
		c.Proxy = []netip.Prefix{netip.MustParsePrefix("127.0.0.1/32")}
	})
	if a := s.do("GET", "/", nil, forged); a.status != 200 {
		t.Fatal(a.status)
	}
	if a := s.do("GET", "/", nil, func(r *http.Request) { r.Header.Set("X-Forwarded-For", "10.1.1.1, 203.0.113.9") }); a.status != 403 {
		t.Fatal("only the nearest hop counts", a.status)
	}
}

func TestReadingAValueNeedsAFreshCode(t *testing.T) {
	s := open(t, nil)
	s.signUp()
	env := s.project("Atlas")
	s.set(env, "A", "fake-value", true)
	var e core.Environment
	s.get(fmt.Sprintf("/api/envs/%d", env)).into(t, &e)
	path := fmt.Sprintf("/api/variables/%d/reveal", e.Variables[0].ID)
	if a := s.post(path, map[string]string{"code": "000000"}); a.status != 403 {
		t.Fatal(a)
	}
	code := s.code()
	if a := s.post(path, map[string]string{"code": code}); a.status != 200 || !strings.Contains(a.text, "fake-value") {
		t.Fatal(a)
	}
	for _, p := range []string{path, fmt.Sprintf("/api/envs/%d/export", env), fmt.Sprintf("/api/projects/%d/delete", e.ProjectID)} {
		if a := s.post(p, map[string]string{"code": code}); a.status != 403 {
			t.Fatal("a code works once", p, a)
		}
	}
	if a := s.post(fmt.Sprintf("/api/envs/%d/apps", env), map[string]string{"name": "api", "code": code}); a.status != 403 {
		t.Fatal("a token gives access to every value", a)
	}
}

func TestLauncherReceivesAndReports(t *testing.T) {
	s := open(t, nil)
	s.signUp()
	env := s.project("Atlas")
	s.set(env, "LOG_LEVEL", "info", true)
	_, token := s.token(env, "api")
	conn, _, err := s.launcher(token, "")
	if err != nil {
		t.Fatal(err)
	}
	defer conn.CloseNow()
	first := receive(t, conn)
	if first.State == nil || first.State.Vars[0].Value != "info" || first.Now != s.clock.Now().UnixMilli() {
		t.Fatalf("%+v", first)
	}
	report := func(kind string, v []proto.Var) {
		data, _ := json.Marshal(proto.Up{Kind: kind, Versions: []int64{v[0].Version}})
		conn.Write(t.Context(), websocket.MessageText, data)
	}
	report(proto.Started, first.State.Vars)
	eventually(t, "applied", func() bool { return s.state(env, "LOG_LEVEL") == core.Applied })
	s.set(env, "LOG_LEVEL", "debug", true)
	next := receive(t, conn)
	if next.State.Vars[0].Value != "debug" {
		t.Fatalf("%+v", next)
	}
	report(proto.Delivered, next.State.Vars)
	eventually(t, "delivered", func() bool { return s.state(env, "LOG_LEVEL") == core.Delivered })

	// Reconnecting with the same state only brings the time.
	conn.CloseNow()
	conn, _, err = s.launcher(token, next.State.Etag())
	if err != nil {
		t.Fatal(err)
	}
	if d := receive(t, conn); d.State != nil {
		t.Fatal("nothing new was expected")
	}
}

// What travels to one application, byte by byte: nothing about the variables of another.
func TestOnlyItsOwnVariablesTravel(t *testing.T) {
	s := open(t, nil)
	s.signUp()
	env := s.project("Atlas")
	api, apiToken := s.token(env, "api")
	_, webToken := s.token(env, "web")
	s.set(env, "SHARED", "for-all", true)
	web, _, err := s.launcher(webToken, "")
	if err != nil {
		t.Fatal(err)
	}
	defer web.CloseNow()
	receive(t, web)
	body := map[string]any{"app": api, "changes": []map[string]any{{"name": "HIDDEN_KEY", "value": "hidden-value", "hot": true}}}
	if a := s.post(fmt.Sprintf("/api/envs/%d/changes", env), body); a.status != 200 {
		t.Fatal(a.text)
	}
	s.set(env, "SHARED", "next", true) // the next thing web hears about
	_, raw, err := web.Read(t.Context())
	if err != nil || !strings.Contains(string(raw), "next") || strings.Contains(strings.ToLower(string(raw)), "hidden") {
		t.Fatal(string(raw), err)
	}
	once := func(token string) string {
		conn, _, err := websocket.Dial(t.Context(), "wss"+strings.TrimPrefix(s.web.URL, "https")+proto.LauncherPath, &websocket.DialOptions{HTTPClient: s.web.Client(),
			HTTPHeader: http.Header{"Authorization": {"Bearer " + token}, proto.OnceHeader: {"1"}}})
		if err != nil {
			t.Fatal(err)
		}
		defer conn.CloseNow()
		_, raw, err := conn.Read(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		return string(raw)
	}
	if got := once(webToken); !strings.Contains(got, "SHARED") || strings.Contains(strings.ToLower(got), "hidden") {
		t.Fatal(got)
	}
	if got := once(apiToken); !strings.Contains(got, "SHARED") || !strings.Contains(got, "hidden-value") {
		t.Fatal(got)
	}
}

func TestRevokedTokenIsCutAtOnce(t *testing.T) {
	s := open(t, nil)
	s.signUp()
	env := s.project("Atlas")
	id, token := s.token(env, "api")
	conn, _, err := s.launcher(token, "")
	if err != nil {
		t.Fatal(err)
	}
	receive(t, conn)
	s.post(fmt.Sprintf("/api/apps/%d/revoke", id), nil)
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	_, _, err = conn.Read(ctx)
	if websocket.CloseStatus(err) != proto.CloseRevoked {
		t.Fatal(err)
	}
	_, res, err := s.launcher(token, "")
	if err == nil || res.StatusCode != 401 {
		t.Fatal("a revoked token must be refused")
	}
	body, _ := io.ReadAll(res.Body)
	if !strings.Contains(string(body), `"revoked"`) {
		t.Fatalf("%s", body)
	}
	if _, res, _ = s.launcher("brs_other", ""); res.StatusCode != 401 {
		t.Fatal(res.Status)
	}
}

func TestLauncherSocketRefusesBrowsers(t *testing.T) {
	s := open(t, nil)
	s.signUp()
	_, token := s.token(s.project("Atlas"), "api")
	_, res, err := s.dial(proto.LauncherPath, http.Header{"Authorization": {"Bearer " + token}, "Origin": {s.web.URL}})
	if err == nil || res.StatusCode != 401 {
		t.Fatal("refusal expected")
	}
}

func TestPageSocket(t *testing.T) {
	s := open(t, nil)
	if _, res, err := s.dial("/api/live", http.Header{"Origin": {s.web.URL}}); err == nil || res.StatusCode != 401 {
		t.Fatal("a session is needed")
	}
	s.signUp()
	env := s.project("Atlas")
	conn, _, err := s.dial("/api/live", http.Header{"Origin": {s.web.URL}})
	if err != nil {
		t.Fatal(err)
	}
	read := func() (string, error) {
		ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
		defer cancel()
		_, data, err := conn.Read(ctx)
		return string(data), err
	}
	read()
	s.set(env, "A", "fake-value", true)
	if msg, err := read(); err != nil || msg != fmt.Sprintf(`{"envs":[%d]}`, env) {
		t.Fatal(msg, err)
	}
	s.post("/api/logout", nil)
	if _, err := read(); websocket.CloseStatus(err) != proto.CloseRevoked {
		t.Fatal("logging out must close the socket", err)
	}
}

type safeBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *safeBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}
func (s *safeBuffer) String() string { s.mu.Lock(); defer s.mu.Unlock(); return s.b.String() }

// TestNoValueLeaks sends a recognisable value through every door and looks for it everywhere
// except in the two answers that exist to show it.
func TestNoValueLeaks(t *testing.T) {
	logs := &safeBuffer{}
	before := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(logs, &slog.HandlerOptions{Level: slog.LevelDebug})))
	defer slog.SetDefault(before)

	const secret = "zq7-fake-value-zq7"
	s := open(t, nil)
	s.signUp()
	env := s.project("Atlas")
	app, token := s.token(env, "api")
	conn, _, err := s.launcher(token, "")
	if err != nil {
		t.Fatal(err)
	}
	defer conn.CloseNow()
	at := map[string]any{"at": s.clock.Now().Add(time.Hour).UnixMilli()}
	e := fmt.Sprintf("/api/envs/%d", env)
	dotenv := "A=" + secret + "\nB='" + secret + "'\n" + secret + "\nBRAISE_X=" + secret
	answers := map[string]answer{
		"live change":    s.set(env, "A", secret, true),
		"same again":     s.set(env, "A", secret, true),
		"planned change": s.post(e+"/changes", map[string]any{"changes": []map[string]any{{"name": "B", "value": secret, "hot": false}}, "when": at}),
		"value as name":  s.set(env, secret, "x", true),
		"bad value":      s.set(env, "A", secret+"\x00", true),
		"bad json":       s.do("POST", e+"/changes", secret),
		"unknown field":  s.post(e+"/changes", map[string]any{secret: secret}),
		"no environment": s.post("/api/envs/999/changes", map[string]any{"changes": []map[string]any{{"name": "A", "value": secret}}}),
		"preview":        s.post(e+"/import/preview", map[string]string{"text": dotenv}),
		"import":         s.post(e+"/import", map[string]any{"text": dotenv, "hot": []string{"A"}, "when": at}),
		"own":            s.post(e+"/changes", map[string]any{"app": app, "changes": []map[string]any{{"name": "OWN", "value": secret, "hot": true}}}),
		"own preview":    s.post(e+"/import/preview", map[string]any{"app": app, "text": dotenv}),
		"environment":    s.get(e),
		"projects":       s.get("/api/projects"),
		"wrong export":   s.post(e+"/export", map[string]string{"code": "000000"}),
		"backup":         s.post("/api/backups/run", nil),
	}
	var view core.Environment
	json.Unmarshal([]byte(answers["environment"].text), &view)
	v := fmt.Sprintf("/api/variables/%d", view.Variables[0].ID)
	answers["history"] = s.get(v + "/versions")
	for _, x := range view.Variables {
		if x.Name == "OWN" {
			answers["move"] = s.post(fmt.Sprintf("/api/variables/%d/move", x.ID), map[string]any{"app": 0})
			if answers["move"].status != 200 {
				t.Error(answers["move"].text)
			}
		}
	}
	answers["wrong reveal"] = s.post(v+"/reveal", map[string]string{"code": "000000"})
	shown := s.post(v+"/reveal", map[string]string{"code": s.code()})
	exported := s.post(e+"/export", map[string]string{"code": s.code()})
	if !strings.Contains(shown.text, secret) || !strings.Contains(exported.text, secret) {
		t.Fatal("the test proves nothing if the value is never there")
	}
	data, _ := json.Marshal(proto.Up{Kind: proto.Rejected, Versions: []int64{1, 2, 3}, Reason: "exit 1"})
	conn.Write(t.Context(), websocket.MessageText, data)
	conn.Write(t.Context(), websocket.MessageText, []byte(secret))
	eventually(t, "the unreadable report closes the socket", func() bool {
		_, _, err := conn.Read(t.Context())
		var ce websocket.CloseError
		return errors.As(err, &ce)
	})
	answers["audit"] = s.get("/api/audit")
	for name, a := range answers {
		if strings.Contains(a.text, secret) || strings.Contains(fmt.Sprint(a.header), secret) {
			t.Errorf("%s shows the value: %s", name, a.text)
		}
	}
	if strings.Contains(logs.String(), secret) || strings.Contains(logs.String(), token) {
		t.Error("the server log holds the value or the token")
	}
}

func TestChangingNeedsARecentCode(t *testing.T) {
	s := open(t, nil)
	s.signUp()
	env := s.project("Atlas")
	s.set(env, "PIN", "4821", false)
	id, _ := s.token(env, "api")
	s.clock.Advance(20 * time.Minute)
	all := map[string]any{"text": "PIN=4821"}
	for path, body := range map[string]any{
		fmt.Sprintf("/api/envs/%d/changes", env):        map[string]any{"changes": []map[string]any{{"name": "NODE_OPTIONS", "value": "x"}}, "when": map[string]any{"now": true}},
		fmt.Sprintf("/api/envs/%d/import", env):         map[string]any{"text": "A=1", "hot": []string{}, "when": map[string]any{}},
		fmt.Sprintf("/api/envs/%d/import/preview", env): all,
		fmt.Sprintf("/api/envs/%d/plan", env):           map[string]any{"now": true},
		fmt.Sprintf("/api/envs/%d/plan/cancel", env):    map[string]any{},
		fmt.Sprintf("/api/apps/%d/delete", id):          map[string]any{},
		"/api/projects":                                 map[string]any{"name": "Other"},
		"/api/projects/1/name":                          map[string]any{"name": "Other"},
		"/api/account/name":                             map[string]any{"name": "Other"},
		"/api/backups/run":                              map[string]any{},
		"/api/backups/settings":                         map[string]any{"enabled": false, "time": "03:30", "timezone": "UTC"},
	} {
		if a := s.post(path, body); a.status != 403 || !strings.Contains(a.text, `"confirm"`) {
			t.Errorf("%s: %d %s", path, a.status, a.text)
		}
	}
	if a := s.post("/api/confirm", map[string]string{"code": s.code()}); a.status != 200 {
		t.Fatal(a.text)
	}
	if a := s.post(fmt.Sprintf("/api/envs/%d/import/preview", env), all); a.status != 200 {
		t.Fatal(a.text)
	}
	// Closing a door never waits.
	s.clock.Advance(20 * time.Minute)
	if a := s.post(fmt.Sprintf("/api/apps/%d/revoke", id), nil); a.status != 200 {
		t.Fatal(a.text)
	}
}

func TestAStrangerSendsLittle(t *testing.T) {
	s := open(t, nil)
	s.signUp()
	s.client.Jar = nil
	if a := s.post("/api/login", map[string]string{"password": strings.Repeat("x", 5000)}); a.status != 422 {
		t.Fatal(a.status, a.text)
	}
}

func TestAnApplicationCannotFillTheTrail(t *testing.T) {
	s := open(t, nil)
	s.signUp()
	_, token := s.token(s.project("Atlas"), "api")
	conn, _, err := s.launcher(token, "")
	if err != nil {
		t.Fatal(err)
	}
	receive(t, conn)
	go func() {
		for range 1000 {
			if conn.Write(t.Context(), websocket.MessageText, []byte(`{"kind":"started","versions":[]}`)) != nil {
				return
			}
		}
	}()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	if _, _, err = conn.Read(ctx); websocket.CloseStatus(err) != websocket.StatusPolicyViolation {
		t.Fatal(err)
	}
	if _, res, err := s.launcher(token, ""); err == nil || res.StatusCode != 429 {
		t.Fatal("coming back must not reset the quota")
	}
	s.clock.Advance(time.Minute)
	if _, _, err := s.launcher(token, ""); err != nil {
		t.Fatal(err)
	}
}

func TestLimitListener(t *testing.T) {
	inner, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer inner.Close()
	l := server.LimitListener(inner, 10, 2)
	accepted := make(chan net.Conn, 10)
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			accepted <- c
		}
	}()
	dial := func() net.Conn {
		c, err := net.Dial("tcp", inner.Addr().String())
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { c.Close() })
		return c
	}
	dial()
	dial()
	first := <-accepted
	<-accepted
	third := dial()
	third.SetReadDeadline(time.Now().Add(5 * time.Second))
	if _, err := third.Read(make([]byte, 1)); err == nil || errors.Is(err, os.ErrDeadlineExceeded) {
		t.Fatal("the third connection must be closed", err)
	}
	first.Close()
	first.Close() // counted once
	dial()
	select {
	case <-accepted:
	case <-time.After(5 * time.Second):
		t.Fatal("the place was not given back")
	}
}
