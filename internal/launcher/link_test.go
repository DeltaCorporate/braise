package launcher

import (
	"crypto/tls"
	"crypto/x509"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync/atomic"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/DeltaCorporate/braise/internal/clock"
	"github.com/DeltaCorporate/braise/internal/proto"
)

func startLink(t *testing.T, h http.HandlerFunc) (*clock.Fake, chan message) {
	t.Helper()
	web := httptest.NewTLSServer(h)
	t.Cleanup(web.Close)
	u, _ := url.Parse(web.URL)
	pool := x509.NewCertPool()
	pool.AddCert(web.Certificate())
	c := clock.NewFake(start)
	l := &link{cfg: &Config{URL: u, Token: "brs_fake", TLS: &tls.Config{RootCAs: pool}}, clock: c, etag: func() string { return "e1" }, out: make(chan message, 10)}
	go l.run(t.Context())
	return c, l.out
}

func next(t *testing.T, ch chan message) message {
	t.Helper()
	select {
	case m := <-ch:
		return m
	case <-time.After(5 * time.Second):
		t.Fatal("no message")
		return message{}
	}
}

func waitTimer(t *testing.T, c *clock.Fake) {
	t.Helper()
	for range 2000 {
		if c.Pending() == 1 {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("no reconnection planned")
}

func TestReconnectsWithGrowingDelays(t *testing.T) {
	var calls atomic.Int32
	c, _ := startLink(t, func(w http.ResponseWriter, _ *http.Request) { calls.Add(1); w.WriteHeader(503) })
	delay := time.Second
	for i := int32(1); i < 10; i++ {
		waitTimer(t, c)
		if calls.Load() != i {
			t.Fatalf("%d calls after %d delays", calls.Load(), i-1)
		}
		c.Advance(delay*4/5 - time.Millisecond)
		if c.Pending() != 1 {
			t.Fatalf("too early after %v", delay)
		}
		c.Advance(delay*2/5 + time.Millisecond)
		delay = min(delay*2, time.Minute)
	}
}

func TestReconnectsAndSendsItsVersion(t *testing.T) {
	var calls atomic.Int32
	c, out := startLink(t, func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.Header.Get(proto.EtagHeader) != "e1" || r.Header.Get("Authorization") != "Bearer brs_fake" {
			t.Error(r.Header)
		}
		conn, err := websocket.Accept(w, r, nil)
		if err != nil {
			return
		}
		conn.Write(r.Context(), websocket.MessageText, []byte(`{"now":1}`))
		conn.CloseNow()
	})
	for range 3 {
		if m := next(t, out); m.down == nil || m.send == nil {
			t.Fatalf("%+v", m)
		}
		if m := next(t, out); !m.lost {
			t.Fatalf("%+v", m)
		}
		waitTimer(t, c)
		c.Advance(1200 * time.Millisecond) // a connection that worked resets the delay
	}
}

func TestRevokedEndsTheLink(t *testing.T) {
	c, out := startLink(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(401)
		w.Write([]byte(`{"error":{"code":"revoked"}}`))
	})
	if m := next(t, out); !m.revoked {
		t.Fatalf("%+v", m)
	}
	time.Sleep(10 * time.Millisecond)
	if c.Pending() != 0 {
		t.Fatal("no reason to come back")
	}
}

func TestRevokedWhileConnected(t *testing.T) {
	_, out := startLink(t, func(w http.ResponseWriter, r *http.Request) {
		conn, _ := websocket.Accept(w, r, nil)
		conn.Write(r.Context(), websocket.MessageText, []byte(`{"now":1}`))
		conn.Close(proto.CloseRevoked, "revoked")
	})
	next(t, out)
	if m := next(t, out); !m.lost {
		t.Fatalf("%+v", m)
	}
	if m := next(t, out); !m.revoked {
		t.Fatalf("%+v", m)
	}
}

func TestSharedTokenWaitsLonger(t *testing.T) {
	c, out := startLink(t, func(w http.ResponseWriter, r *http.Request) {
		conn, _ := websocket.Accept(w, r, nil)
		conn.Write(r.Context(), websocket.MessageText, []byte(`{"now":1}`))
		conn.Close(proto.CloseReplaced, "replaced")
	})
	next(t, out)
	next(t, out)
	waitTimer(t, c)
	c.Advance(20 * time.Second)
	if c.Pending() != 1 {
		t.Fatal("two launchers would fight for the place")
	}
}

func TestUntrustedServerGetsNothing(t *testing.T) {
	var calls atomic.Int32
	web := httptest.NewTLSServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { calls.Add(1) }))
	defer web.Close()
	u, _ := url.Parse(web.URL)
	c := clock.NewFake(start)
	l := &link{cfg: &Config{URL: u, Token: "brs_fake", TLS: &tls.Config{RootCAs: x509.NewCertPool()}}, clock: c, etag: func() string { return "" }, out: make(chan message, 1)}
	go l.run(t.Context())
	waitTimer(t, c)
	if calls.Load() != 0 {
		t.Fatal("the token was sent to a server that is not ours")
	}
}
