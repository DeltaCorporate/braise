package server

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/coder/websocket"

	"github.com/DeltaCorporate/braise/internal/clock"
	"github.com/DeltaCorporate/braise/internal/fault"
	"github.com/DeltaCorporate/braise/internal/proto"
)

const (
	pingEvery    = 25 * time.Second
	writeTimeout = 10 * time.Second
	maxReport    = 64 * 1024

	// Messages of one application: a burst, then one every few seconds. Each may add a line
	// to the audit trail, which nothing can shorten.
	reportBurst = 200
	reportEvery = 5 * time.Second
)

// Hub keeps the open WebSockets. It implements core.Events.
type Hub struct {
	clock clock.Clock

	mu        sync.Mutex
	launchers map[int64]*launcherConn // by application
	pages     map[*pageConn]bool
	quotas    map[int64]*quota // by application, across its connections
}

type quota struct {
	left float64
	at   time.Time
}

type launcherConn struct {
	env    int64
	wake   chan struct{} // the state changed
	cancel context.CancelCauseFunc
}

type pageConn struct {
	session int64
	wake    chan struct{}
	mu      sync.Mutex
	envs    map[int64]bool
}

type closeWith struct {
	code   websocket.StatusCode
	reason string
}

func (c closeWith) Error() string { return c.reason }

// NewHub returns an empty hub.
func NewHub(c clock.Clock) *Hub {
	return &Hub{clock: c, launchers: map[int64]*launcherConn{}, pages: map[*pageConn]bool{}, quotas: map[int64]*quota{}}
}

// allow counts one message of an application.
func (h *Hub) allow(app int64) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	now := h.clock.Now()
	q := h.quotas[app]
	if q == nil {
		q = &quota{left: reportBurst, at: now}
		h.quotas[app] = q
	}
	q.left = min(reportBurst, q.left+now.Sub(q.at).Seconds()/reportEvery.Seconds())
	q.at = now
	if q.left < 1 {
		return false
	}
	q.left--
	return true
}

func poke(ch chan struct{}) {
	select {
	case ch <- struct{}{}:
	default: // already awake
	}
}

// Changed wakes the launchers of an environment and every open page.
func (h *Hub) Changed(env int64, push bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if push {
		for _, l := range h.launchers {
			if l.env == env {
				poke(l.wake)
			}
		}
	}
	for p := range h.pages {
		p.mu.Lock()
		p.envs[env] = true
		p.mu.Unlock()
		poke(p.wake)
	}
}

// Revoked closes the connection of an application.
func (h *Hub) Revoked(app int64) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if l := h.launchers[app]; l != nil {
		l.cancel(closeWith{proto.CloseRevoked, "revoked"})
	}
}

// Connected tells whether an application is connected.
func (h *Hub) Connected(app int64) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.launchers[app] != nil
}

// recheckSessions makes every page prove its session is still open.
func (h *Hub) recheckSessions() {
	h.mu.Lock()
	defer h.mu.Unlock()
	for p := range h.pages {
		poke(p.wake)
	}
}

// Close disconnects everyone, for a clean stop.
func (h *Hub) Close() {
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, l := range h.launchers {
		l.cancel(closeWith{websocket.StatusGoingAway, "server stopping"})
	}
}

func finish(conn *websocket.Conn, ctx context.Context) {
	if c, ok := context.Cause(ctx).(closeWith); ok {
		conn.Close(c.code, c.reason)
		return
	}
	conn.CloseNow()
}

// send does not take the connection's context: cancelling a write drops the connection before
// the close code is sent.
func send(conn *websocket.Conn, v any) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), writeTimeout)
	defer cancel()
	return conn.Write(ctx, websocket.MessageText, data)
}

// keepAlive pings until the connection dies, so that a cut cable is noticed.
func keepAlive(ctx context.Context, conn *websocket.Conn, cancel context.CancelCauseFunc) {
	tick := time.NewTicker(pingEvery)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			pctx, stop := context.WithTimeout(context.Background(), writeTimeout)
			err := conn.Ping(pctx)
			stop()
			if err != nil {
				cancel(err)
				return
			}
		}
	}
}

func (s *Server) launcherSocket(w http.ResponseWriter, r *http.Request) {
	token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	// Browsers always send an Origin: a launcher never does.
	if !ok || r.Header.Get("Origin") != "" {
		writeError(w, fault.New(proto.TokenUnknown, "Jeton manquant."))
		return
	}
	app, env, err := s.core.Authenticate(token)
	if err != nil {
		writeError(w, err)
		return
	}
	if !s.hub.allow(app) {
		writeError(w, fault.New(fault.Blocked, "Trop de messages de cette application. Réessaie dans un instant."))
		return
	}
	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{CompressionMode: websocket.CompressionDisabled})
	if err != nil {
		return
	}
	if r.Header.Get(proto.OnceHeader) != "" {
		// A one-off task shares the token of its application: it must not take its place.
		defer conn.CloseNow()
		state, _, err := s.core.StateFor(app, token, r.Header.Get(proto.EtagHeader))
		if err != nil {
			slog.Error("launcher state", "app", app, "error", err)
			return
		}
		if send(conn, proto.Down{Now: s.clock.Now().UnixMilli(), State: state}) == nil {
			conn.Close(websocket.StatusNormalClosure, "")
		}
		return
	}
	conn.SetReadLimit(maxReport)
	ctx, cancel := context.WithCancelCause(context.WithoutCancel(r.Context()))
	defer cancel(nil)
	me := &launcherConn{env: env, wake: make(chan struct{}, 1), cancel: cancel}

	s.hub.mu.Lock()
	if old := s.hub.launchers[app]; old != nil {
		old.cancel(closeWith{proto.CloseReplaced, "replaced"})
	}
	s.hub.launchers[app] = me
	s.hub.mu.Unlock()
	defer func() {
		s.hub.mu.Lock()
		mine := s.hub.launchers[app] == me
		if mine {
			delete(s.hub.launchers, app)
		}
		s.hub.mu.Unlock()
		if mine {
			s.core.Seen(app, r.Header.Get(proto.VersionHeader), false)
		}
		finish(conn, ctx)
	}()

	// The token may have been revoked between the check and the registration above.
	if _, _, err := s.core.Authenticate(token); err != nil {
		cancel(closeWith{proto.CloseRevoked, "revoked"})
		return
	}
	if err := s.core.Seen(app, r.Header.Get(proto.VersionHeader), true); err != nil {
		slog.Error("launcher", "error", err)
		return
	}
	go keepAlive(ctx, conn, cancel)
	go func() {
		for {
			// Not ctx: cancelling a read drops the connection before the close code is sent.
			_, data, err := conn.Read(context.Background())
			if err != nil {
				cancel(err)
				return
			}
			var up proto.Up
			if err := json.Unmarshal(data, &up); err != nil {
				cancel(closeWith{websocket.StatusPolicyViolation, "unreadable report"})
				return
			}
			if !s.hub.allow(app) {
				cancel(closeWith{websocket.StatusPolicyViolation, "too many reports"})
				return
			}
			if err := s.core.Report(app, up); err != nil {
				slog.Error("launcher report", "app", app, "error", err)
			}
		}
	}()

	etag, first := r.Header.Get(proto.EtagHeader), true
	for {
		state, next, err := s.core.StateFor(app, token, etag)
		if fault.Is(err, proto.TokenRevoked) {
			cancel(closeWith{proto.CloseRevoked, "revoked"})
			return
		}
		if err != nil {
			slog.Error("launcher state", "app", app, "error", err)
			return
		}
		if state != nil || first {
			if err := send(conn, proto.Down{Now: s.clock.Now().UnixMilli(), State: state}); err != nil {
				return
			}
			etag, first = next, false
		}
		select {
		case <-ctx.Done():
			return
		case <-me.wake:
		}
	}
}

// liveSocket tells the pages which environments to read again. It never carries a value.
func (s *Server) liveSocket(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("Origin") != "https://"+r.Host {
		writeError(w, fault.New(fault.Forbidden, "Origine non autorisée."))
		return
	}
	sess, err := s.session(r)
	if err != nil {
		writeError(w, err)
		return
	}
	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{CompressionMode: websocket.CompressionDisabled})
	if err != nil {
		return
	}
	ctx, cancel := context.WithCancelCause(conn.CloseRead(context.WithoutCancel(r.Context())))
	defer cancel(nil)
	defer finish(conn, ctx)
	me := &pageConn{session: sess.ID, wake: make(chan struct{}, 1), envs: map[int64]bool{}}
	s.hub.mu.Lock()
	s.hub.pages[me] = true
	s.hub.mu.Unlock()
	defer func() {
		s.hub.mu.Lock()
		delete(s.hub.pages, me)
		s.hub.mu.Unlock()
	}()
	go keepAlive(ctx, conn, cancel)
	if err := send(conn, map[string]any{"envs": []int64{}}); err != nil {
		return
	}
	for {
		select {
		case <-ctx.Done():
			return
		case <-s.clock.After(time.Minute):
			if !s.auth.Valid(me.session) {
				cancel(closeWith{proto.CloseRevoked, "session closed"})
				return
			}
			continue
		case <-me.wake:
		}
		if !s.auth.Valid(me.session) {
			cancel(closeWith{proto.CloseRevoked, "session closed"})
			return
		}
		me.mu.Lock()
		envs := make([]int64, 0, len(me.envs))
		for e := range me.envs {
			envs = append(envs, e)
		}
		clear(me.envs)
		me.mu.Unlock()
		if len(envs) == 0 {
			continue
		}
		if err := send(conn, map[string]any{"envs": envs}); err != nil {
			return
		}
	}
}
