package launcher

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"math/rand/v2"
	"net/http"
	"strings"
	"time"

	"github.com/coder/websocket"

	"github.com/DeltaCorporate/braise/internal/brand"
	"github.com/DeltaCorporate/braise/internal/clock"
	"github.com/DeltaCorporate/braise/internal/proto"
)

const (
	firstDelay   = time.Second
	maxDelay     = time.Minute
	sharedDelay  = 30 * time.Second // another launcher uses the same token
	dialTimeout  = 10 * time.Second
	pingEvery    = 25 * time.Second
	writeTimeout = 10 * time.Second
	maxState     = 64 << 20
)

// message is what the link tells the supervisor.
type message struct {
	down    *proto.Down
	send    func(proto.Up) // set with the first message of a connection
	lost    bool
	revoked bool
	unknown bool // the server does not know this token
}

// link keeps one WebSocket open, forever.
type link struct {
	cfg   *Config
	clock clock.Clock
	etag  func() string
	out   chan message
	once  bool
}

func (l *link) emit(ctx context.Context, m message) {
	select {
	case l.out <- m:
	case <-ctx.Done():
	}
}

// jitter spreads the reconnections of several applications.
func jitter(d time.Duration) time.Duration {
	return d*4/5 + time.Duration(rand.Int64N(int64(d)*2/5+1))
}

func (l *link) run(ctx context.Context) {
	delay := firstDelay
	for ctx.Err() == nil {
		outcome := l.connect(ctx)
		if outcome == linkRevoked {
			l.emit(ctx, message{revoked: true})
			return
		}
		switch outcome {
		case linkWorked:
			delay = firstDelay
		case linkShared:
			slog.Warn("another launcher uses the same token: create one token per application")
			delay = max(delay, sharedDelay)
		}
		select {
		case <-ctx.Done():
			return
		case <-l.clock.After(jitter(delay)):
		}
		delay = min(delay*2, maxDelay)
	}
}

type linkOutcome int

const (
	linkFailed linkOutcome = iota
	linkWorked
	linkShared
	linkRevoked
)

func (l *link) connect(ctx context.Context) linkOutcome {
	header := http.Header{}
	header.Set("Authorization", "Bearer "+l.cfg.Token)
	header.Set(proto.EtagHeader, l.etag())
	header.Set(proto.VersionHeader, brand.Version)
	if l.once {
		header.Set(proto.OnceHeader, "1")
	}
	dctx, cancel := context.WithTimeout(ctx, dialTimeout)
	defer cancel()
	address := *l.cfg.URL
	address.Scheme = "wss"
	address.Path = strings.TrimSuffix(address.Path, "/") + proto.LauncherPath
	transport := &http.Transport{TLSClientConfig: l.cfg.TLS, Proxy: nil}
	defer transport.CloseIdleConnections()
	conn, res, err := websocket.Dial(dctx, address.String(), &websocket.DialOptions{
		HTTPClient: &http.Client{Transport: transport, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }},
		HTTPHeader: header, CompressionMode: websocket.CompressionDisabled,
	})
	if err != nil {
		if res != nil && res.StatusCode == http.StatusUnauthorized {
			body, _ := io.ReadAll(io.LimitReader(res.Body, 4096))
			var e struct {
				Error struct {
					Code string `json:"code"`
				} `json:"error"`
			}
			json.Unmarshal(body, &e)
			switch e.Error.Code {
			case proto.TokenRevoked:
				return linkRevoked
			case proto.TokenUnknown:
				slog.Warn("the server does not know this token")
				l.emit(ctx, message{unknown: true})
				return linkFailed
			}
		}
		slog.Warn("server unreachable", "error", err)
		return linkFailed
	}
	defer conn.CloseNow()
	conn.SetReadLimit(maxState)

	lctx, stop := context.WithCancel(ctx)
	defer stop()
	go func() {
		tick := time.NewTicker(pingEvery)
		defer tick.Stop()
		for {
			select {
			case <-lctx.Done():
				return
			case <-tick.C:
				pctx, done := context.WithTimeout(lctx, writeTimeout)
				err := conn.Ping(pctx)
				done()
				if err != nil {
					conn.CloseNow()
					return
				}
			}
		}
	}()
	// The supervisor never waits for the network. A full queue means a dead connection, and
	// everything is reported again after a reconnection.
	queue := make(chan proto.Up, 64)
	go func() {
		for {
			select {
			case <-lctx.Done():
				return
			case up := <-queue:
				data, err := json.Marshal(up)
				if err != nil {
					continue
				}
				wctx, done := context.WithTimeout(lctx, writeTimeout)
				err = conn.Write(wctx, websocket.MessageText, data)
				done()
				if err != nil {
					conn.CloseNow()
					return
				}
			}
		}
	}()
	send := func(up proto.Up) {
		select {
		case queue <- up:
		default:
		}
	}
	outcome := linkFailed
	for {
		_, data, err := conn.Read(lctx)
		if err != nil {
			if outcome == linkWorked {
				l.emit(ctx, message{lost: true})
			}
			switch websocket.CloseStatus(err) {
			case proto.CloseRevoked:
				return linkRevoked
			case proto.CloseReplaced:
				return linkShared
			}
			return outcome
		}
		var down proto.Down
		if err := json.Unmarshal(data, &down); err != nil {
			slog.Error("unreadable message from the server")
			return outcome
		}
		m := message{down: &down}
		if outcome != linkWorked {
			m.send, outcome = send, linkWorked
		}
		l.emit(ctx, m)
	}
}
