// Package server exposes the interface, its API and the launcher WebSocket.
package server

import (
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"net/netip"
	"runtime/debug"
	"slices"
	"strconv"
	"strings"
	"time"

	"rsc.io/qr"

	"github.com/DeltaCorporate/braise/internal/auth"
	"github.com/DeltaCorporate/braise/internal/brand"
	"github.com/DeltaCorporate/braise/internal/clock"
	"github.com/DeltaCorporate/braise/internal/core"
	"github.com/DeltaCorporate/braise/internal/fault"
	"github.com/DeltaCorporate/braise/internal/proto"
)

const (
	cookieName = "__Host-" + brand.Slug
	csrfHeader = "X-CSRF-Token"
	maxBody    = 1 << 20 // in an open session
	maxPublic  = 4 << 10 // for everybody else
)

// Config is what the HTTP layer needs to know.
type Config struct {
	Hosts    []string       // accepted names, the first one is shown to the user
	Networks []netip.Prefix // clients allowed to connect
	Proxy    []netip.Prefix // reverse proxies whose X-Forwarded-For is trusted
	CA       []byte         // public certificate of the local authority, if any
	Files    fs.FS          // built interface
}

// Server is the HTTP handler.
type Server struct {
	cfg     Config
	auth    *auth.Service
	core    *core.Service
	backups Backups
	hub     *Hub
	clock   clock.Clock
	mux     *http.ServeMux
}

// Backups is the part of the backup service shown in the settings.
type Backups interface {
	Settings() (BackupSettings, error)
	Configure(BackupSettings) error
	Now() (string, error)
	List() ([]BackupFile, error)
}

// BackupSettings are the automatic backup settings.
type BackupSettings struct {
	Enabled  bool   `json:"enabled"`
	Time     string `json:"time"`     // HH:MM
	Timezone string `json:"timezone"` // IANA name
}

// BackupFile is a backup on disk.
type BackupFile struct {
	Name string `json:"name"`
	Size int64  `json:"size"`
	At   int64  `json:"at"`
}

// New builds the handler.
func New(cfg Config, a *auth.Service, c *core.Service, b Backups, hub *Hub, clk clock.Clock) *Server {
	s := &Server{cfg: cfg, auth: a, core: c, backups: b, hub: hub, clock: clk, mux: http.NewServeMux()}
	s.routes()
	return s
}

func (s *Server) routes() {
	open := func(pattern string, h func(*http.Request) (any, error)) {
		s.mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) { s.reply(w, r, h) })
	}
	signedIn := func(pattern string, recent bool, h func(*http.Request, auth.Session, string) (any, error)) {
		s.mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
			s.reply(w, r, func(r *http.Request) (any, error) {
				sess, err := s.session(r)
				if err != nil {
					return nil, err
				}
				if r.Method != http.MethodGet && subtle.ConstantTimeCompare([]byte(r.Header.Get(csrfHeader)), []byte(sess.CSRF)) != 1 {
					return nil, fault.New(fault.Forbidden, "Page périmée. Recharge-la.")
				}
				if r.Method != http.MethodGet {
					if recent && !sess.Recent {
						return nil, fault.New(fault.Confirm, "Confirme avec un code pour continuer.")
					}
					r.Body = http.MaxBytesReader(w, r.Body, maxBody)
				}
				name, err := s.auth.Name()
				if err != nil {
					return nil, err
				}
				return h(r, sess, name)
			})
		})
	}

	s.mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { io.WriteString(w, "ok\n") })
	s.mux.HandleFunc("GET /ca.pem", s.caFile)
	s.mux.HandleFunc("GET "+proto.LauncherPath, s.launcherSocket)
	s.mux.HandleFunc("GET /api/live", s.liveSocket)
	s.mux.HandleFunc("/api/", func(w http.ResponseWriter, _ *http.Request) {
		writeError(w, fault.New(fault.NotFound, "Adresse inconnue."))
	})
	s.mux.HandleFunc("/", s.files)

	open("GET /api/session", s.getSession)
	s.mux.HandleFunc("POST /api/setup/start", s.withCookie(s.setupStart))
	s.mux.HandleFunc("POST /api/setup/finish", s.withCookie(s.setupFinish))
	s.mux.HandleFunc("POST /api/login", s.withCookie(s.login))
	s.mux.HandleFunc("POST /api/login/verify", s.withCookie(s.verify))
	s.mux.HandleFunc("POST /api/logout", s.withCookie(s.logout))

	user := func(pattern string, h func(*http.Request, auth.Session, string) (any, error)) {
		signedIn(pattern, true, h)
	}
	coded := func(pattern string, h func(*http.Request, auth.Session, string) (any, error)) {
		signedIn(pattern, false, h)
	}
	s.accountRoutes(user, coded)
	s.vaultRoutes(user, coded)
}

// ServeHTTP applies the checks shared by every request.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	defer func() {
		if e := recover(); e != nil {
			if e == http.ErrAbortHandler {
				panic(e)
			}
			// The panic value could hold data: log only where it happened.
			slog.Error("panic", "path", r.URL.Path, "type", fmt.Sprintf("%T", e), "stack", string(debug.Stack()))
			writeError(w, errors.New("panic"))
		}
	}()
	h := w.Header()
	h.Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self'; font-src 'self'; connect-src 'self'; form-action 'self'; base-uri 'none'; frame-ancestors 'none'; require-trusted-types-for 'script'; trusted-types 'none'")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("X-Frame-Options", "DENY")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("Cross-Origin-Opener-Policy", "same-origin")
	h.Set("Cross-Origin-Resource-Policy", "same-origin")
	h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=(), payment=(), usb=()")
	h.Set("Cache-Control", "no-store")

	if r.URL.Path != "/healthz" {
		ip := s.clientIP(r)
		if !ip.IsValid() || !contains(s.cfg.Networks, ip) {
			writeError(w, fault.New(fault.Forbidden, "Accès refusé depuis ce réseau."))
			return
		}
		// A wrong host means DNS rebinding or a bad setup.
		if !slices.Contains(s.cfg.Hosts, hostname(r.Host)) {
			writeError(w, fault.New(fault.Forbidden, "Nom d’hôte non autorisé."))
			return
		}
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		if r.Header.Get("Origin") != "https://"+r.Host {
			writeError(w, fault.New(fault.Forbidden, "Origine non autorisée."))
			return
		}
	}
	s.mux.ServeHTTP(w, r)
}

func hostname(host string) string {
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	return strings.ToLower(strings.Trim(host, "[]"))
}

func contains(networks []netip.Prefix, ip netip.Addr) bool {
	return slices.ContainsFunc(networks, func(p netip.Prefix) bool { return p.Contains(ip) })
}

// clientIP returns the address of the client, read from the proxy only when it is trusted.
func (s *Server) clientIP(r *http.Request) netip.Addr {
	ap, err := netip.ParseAddrPort(r.RemoteAddr)
	if err != nil {
		return netip.Addr{}
	}
	ip := ap.Addr().Unmap().WithZone("")
	if contains(s.cfg.Proxy, ip) {
		hops := strings.Split(strings.Join(r.Header.Values("X-Forwarded-For"), ","), ",")
		// The nearest address that is not one of our proxies.
		for i := len(hops) - 1; i >= 0; i-- {
			hop, err := netip.ParseAddr(strings.TrimSpace(hops[i]))
			if err != nil {
				return netip.Addr{}
			}
			if ip = hop.Unmap().WithZone(""); !contains(s.cfg.Proxy, ip) {
				break
			}
		}
	}
	return ip
}

func (s *Server) client(r *http.Request) auth.Client {
	return auth.Client{IP: s.clientIP(r).String(), Agent: r.UserAgent()}
}

func (s *Server) session(r *http.Request) (auth.Session, error) {
	c, err := r.Cookie(cookieName)
	if err != nil {
		return auth.Session{}, fault.New(fault.Unauthorized, "Connecte-toi pour continuer.")
	}
	return s.auth.Session(c.Value)
}

func (s *Server) reply(w http.ResponseWriter, r *http.Request, h func(*http.Request) (any, error)) {
	out, err := h(r)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if v == nil {
		v = struct{}{}
	}
	json.NewEncoder(w).Encode(v)
}

var statuses = map[string]int{
	fault.Invalid:      http.StatusUnprocessableEntity,
	fault.NotFound:     http.StatusNotFound,
	fault.Conflict:     http.StatusConflict,
	fault.Unauthorized: http.StatusUnauthorized,
	fault.WrongCode:    http.StatusForbidden,
	fault.WrongPass:    http.StatusForbidden,
	fault.Forbidden:    http.StatusForbidden,
	fault.Confirm:      http.StatusForbidden,
	fault.Blocked:      http.StatusTooManyRequests,
	proto.TokenRevoked: http.StatusUnauthorized,
	proto.TokenUnknown: http.StatusUnauthorized,
}

func writeError(w http.ResponseWriter, err error) {
	var e *fault.Error
	if !errors.As(err, &e) {
		slog.Error("request failed", "error", err)
		e = fault.New("internal", "Erreur du serveur. Regarde son journal.")
	}
	status, ok := statuses[e.Code]
	if !ok {
		status = http.StatusInternalServerError
	}
	if e.RetryAfter > 0 {
		w.Header().Set("Retry-After", strconv.Itoa(int(e.RetryAfter/time.Second)+1))
	}
	writeJSON(w, status, map[string]any{"error": e})
}

// read decodes a JSON body. Its error never quotes the body.
func read[T any](r *http.Request) (T, error) {
	var v T
	if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
		return v, fault.New(fault.Invalid, "Requête illisible.")
	}
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&v); err != nil {
		return v, fault.New(fault.Invalid, "Requête illisible ou trop volumineuse.")
	}
	return v, nil
}

func pathID(r *http.Request) (int64, error) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return 0, fault.New(fault.NotFound, "Adresse inconnue.")
	}
	return id, nil
}

func (s *Server) caFile(w http.ResponseWriter, _ *http.Request) {
	if s.cfg.CA == nil {
		writeError(w, fault.New(fault.NotFound, "Ce serveur utilise un certificat fourni."))
		return
	}
	w.Header().Set("Content-Type", "application/x-pem-file")
	w.Header().Set("Content-Disposition", `attachment; filename="`+brand.Slug+`-ca.pem"`)
	w.Write(s.cfg.CA)
}

func (s *Server) files(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(r.URL.Path, "/")
	if name == "" {
		name = "index.html"
	}
	info, err := fs.Stat(s.cfg.Files, name)
	if err != nil || info.IsDir() || strings.HasPrefix(name, ".") {
		http.Error(w, "Page introuvable.", http.StatusNotFound)
		return
	}
	if strings.HasPrefix(name, "assets/") {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	}
	http.ServeFileFS(w, r, s.cfg.Files, name)
}

// setCookie is given to the handlers that open or close a session.
type setCookie func(token string)

func (s *Server) withCookie(h func(*http.Request, setCookie) (any, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, maxPublic)
		s.reply(w, r, func(r *http.Request) (any, error) {
			return h(r, func(token string) {
				c := &http.Cookie{Name: cookieName, Value: token, Path: "/", Secure: true, HttpOnly: true, SameSite: http.SameSiteStrictMode}
				if token == "" {
					c.MaxAge = -1
				}
				http.SetCookie(w, c)
			})
		})
	}
}

type sessionView struct {
	Setup   bool   `json:"setup"` // the first launch is still to do
	Name    string `json:"name,omitempty"`
	CSRF    string `json:"csrf,omitempty"`
	Version string `json:"version,omitempty"`
	LocalCA bool   `json:"localCa"`
	Host    string `json:"host,omitempty"`
}

func (s *Server) getSession(r *http.Request) (any, error) {
	exists, err := s.auth.HasAccount()
	if err != nil {
		return nil, err
	}
	v := sessionView{Setup: !exists, LocalCA: s.cfg.CA != nil}
	sess, err := s.session(r)
	if fault.Is(err, fault.Unauthorized) {
		return v, nil
	}
	if err != nil {
		return nil, err
	}
	v.CSRF, v.Version, v.Host = sess.CSRF, brand.Version, r.Host
	v.Name, err = s.auth.Name()
	return v, err
}

type totpView struct {
	Secret string `json:"secret"`
	// QR is the code as rows of 0 and 1, drawn by the page as SVG.
	QR []string `json:"qr"`
}

func newTOTPView(secret, uri string) (*totpView, error) {
	code, err := qr.Encode(uri, qr.M)
	if err != nil {
		return nil, err
	}
	v := &totpView{Secret: secret}
	for y := range code.Size {
		row := make([]byte, code.Size)
		for x := range code.Size {
			row[x] = '0'
			if code.Black(x, y) {
				row[x] = '1'
			}
		}
		v.QR = append(v.QR, string(row))
	}
	return v, nil
}

func (s *Server) setupStart(r *http.Request, _ setCookie) (any, error) {
	in, err := read[struct {
		SetupCode string `json:"setupCode"`
	}](r)
	if err != nil {
		return nil, err
	}
	secret, uri, err := s.auth.StartSetup(in.SetupCode, hostname(r.Host), s.client(r))
	if err != nil {
		return nil, err
	}
	return newTOTPView(secret, uri)
}

func (s *Server) setupFinish(r *http.Request, set setCookie) (any, error) {
	in, err := read[struct {
		SetupCode string `json:"setupCode"`
		Name      string `json:"name"`
		Password  string `json:"password"`
		Code      string `json:"code"`
	}](r)
	if err != nil {
		return nil, err
	}
	token, recovery, err := s.auth.FinishSetup(in.SetupCode, in.Name, in.Password, in.Code, s.client(r))
	if err != nil {
		return nil, err
	}
	set(token)
	return map[string]any{"recovery": recovery}, s.core.Record(strings.TrimSpace(in.Name), "Création", "Compte")
}

func (s *Server) login(r *http.Request, set setCookie) (any, error) {
	in, err := read[struct {
		Password string `json:"password"`
	}](r)
	if err != nil {
		return nil, err
	}
	token, err := s.auth.Login(in.Password, s.client(r))
	if err != nil {
		if fault.Is(err, fault.WrongPass) {
			s.core.Record(s.client(r).IP, "Connexion refusée", "Mot de passe")
		}
		return nil, err
	}
	set(token)
	return nil, nil
}

func (s *Server) verify(r *http.Request, set setCookie) (any, error) {
	in, err := read[struct {
		Code string `json:"code"`
	}](r)
	if err != nil {
		return nil, err
	}
	c, err := r.Cookie(cookieName)
	if err != nil {
		return nil, fault.New(fault.Unauthorized, "Recommence la connexion.")
	}
	token, recovery, err := s.auth.Verify(c.Value, in.Code, s.client(r))
	if err != nil {
		if fault.Is(err, fault.WrongCode) {
			s.core.Record(s.client(r).IP, "Connexion refusée", "Second facteur")
		}
		return nil, err
	}
	set(token)
	name, err := s.auth.Name()
	if err != nil {
		return nil, err
	}
	target := "Compte"
	if recovery {
		target = "Compte, code de secours"
	}
	return map[string]any{"recovery": recovery}, s.core.Record(name, "Connexion", target)
}

func (s *Server) logout(r *http.Request, set setCookie) (any, error) {
	sess, err := s.session(r)
	if err == nil {
		if subtle.ConstantTimeCompare([]byte(r.Header.Get(csrfHeader)), []byte(sess.CSRF)) != 1 {
			return nil, fault.New(fault.Forbidden, "Page périmée. Recharge-la.")
		}
		if err := s.auth.Logout(sess.ID); err != nil {
			return nil, err
		}
		s.hub.recheckSessions()
	}
	set("")
	return nil, nil
}
