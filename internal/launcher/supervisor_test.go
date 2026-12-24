package launcher

import (
	"context"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/DeltaCorporate/braise/internal/clock"
	"github.com/DeltaCorporate/braise/internal/proto"
)

var start = time.Date(2026, 12, 24, 14, 0, 0, 0, time.UTC)

// fakeProcess stops when told to, unless it is stubborn.
type fakeProcess struct {
	env      map[string]string
	mu       sync.Mutex
	signals  []syscall.Signal
	killed   bool
	stubborn bool
	ended    chan exit
	once     sync.Once
}

func (p *fakeProcess) end(code int) { p.once.Do(func() { p.ended <- exit{code} }) }
func (p *fakeProcess) signal(s syscall.Signal) {
	p.mu.Lock()
	p.signals = append(p.signals, s)
	stubborn := p.stubborn
	p.mu.Unlock()
	if s == syscall.SIGTERM && !stubborn {
		p.end(143)
	}
}
func (p *fakeProcess) kill()             { p.mu.Lock(); p.killed = true; p.mu.Unlock(); p.end(137) }
func (p *fakeProcess) done() <-chan exit { return p.ended }

type bench struct {
	t      *testing.T
	clock  *clock.Fake
	link   chan message
	sigs   chan syscall.Signal
	s      *supervisor
	mu     sync.Mutex
	procs  []*fakeProcess
	ups    []proto.Up
	result chan [2]any
	health error
	die    func(env map[string]string) bool // dies as soon as it starts
	dir    string
}

type option func(*bench)

func withHealth(b *bench) {
	b.s.probe = func() error { b.mu.Lock(); defer b.mu.Unlock(); return b.health }
}

func newBench(t *testing.T, dir string, now time.Time, opts ...option) *bench {
	t.Helper()
	b := &bench{t: t, clock: clock.NewFake(now), link: make(chan message), sigs: make(chan syscall.Signal), result: make(chan [2]any, 1), dir: dir}
	c, err := newCache(dir, "brs_fake")
	if err != nil {
		t.Fatal(err)
	}
	hot, err := newHotFile(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	b.s = &supervisor{
		cfg:   &Config{Grace: 10 * time.Second, HealthTimeout: time.Minute, StopTimeout: 8 * time.Second, BootTimeout: 10 * time.Second},
		clock: b.clock, cache: c, hot: hot,
		start: func(env []string) (process, error) {
			p := &fakeProcess{env: map[string]string{}, ended: make(chan exit, 1)}
			for _, kv := range env {
				k, v, _ := strings.Cut(kv, "=")
				p.env[k] = v
			}
			b.mu.Lock()
			b.procs = append(b.procs, p)
			die := b.die != nil && b.die(p.env)
			b.mu.Unlock()
			if die {
				p.end(1)
			}
			return p, nil
		},
	}
	for _, o := range opts {
		o(b)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		code, err := b.s.run(ctx, b.link, b.sigs)
		b.result <- [2]any{code, err}
		close(done)
	}()
	t.Cleanup(func() { cancel(); <-done })
	return b
}

func (b *bench) until(what string, f func() bool) {
	b.t.Helper()
	for range 2000 {
		b.mu.Lock()
		ok := f()
		b.mu.Unlock()
		if ok {
			return
		}
		time.Sleep(time.Millisecond)
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	b.t.Fatalf("never happened: %s (reports: %+v, %d processes)", what, b.ups, len(b.procs))
}

func (b *bench) up(u proto.Up) { b.mu.Lock(); b.ups = append(b.ups, u); b.mu.Unlock() }

func v(name, value string, id int64, hot bool) proto.Var {
	return proto.Var{Name: name, Value: value, Version: id, Hot: hot}
}

func (b *bench) state(plan *proto.Plan, vars ...proto.Var) {
	b.link <- message{send: b.up, down: &proto.Down{Now: b.clock.Now().UnixMilli(), State: &proto.State{App: "api", Vars: vars, Plan: plan}}}
}

func (b *bench) process(n int) *fakeProcess {
	b.t.Helper()
	b.until(fmt.Sprintf("process %d", n), func() bool { return len(b.procs) >= n })
	b.mu.Lock()
	defer b.mu.Unlock()
	if len(b.procs) > n {
		b.t.Fatalf("%d processes were started, expected %d", len(b.procs), n)
	}
	return b.procs[n-1]
}

func (b *bench) reported(kind string, ids ...int64) {
	b.t.Helper()
	b.until(fmt.Sprintf("%s %v", kind, ids), func() bool {
		return slices.ContainsFunc(b.ups, func(u proto.Up) bool { return u.Kind == kind && slices.Equal(u.Versions, ids) })
	})
}

// pass lets the seconds go by one at a time, so that every timer sees its own second.
func (b *bench) pass(d time.Duration) {
	for range int(d / time.Second) {
		b.clock.Advance(time.Second)
		time.Sleep(3 * time.Millisecond)
	}
}

func (b *bench) file() string {
	data, _ := os.ReadFile(b.s.hot.path)
	return string(data)
}

func (b *bench) exit(code int) {
	b.t.Helper()
	select {
	case r := <-b.result:
		if r[0] != code {
			b.t.Fatalf("exit %v (%v), want %d", r[0], r[1], code)
		}
	case <-time.After(5 * time.Second):
		b.t.Fatal("still running")
	}
}

func TestStartsWithTheVault(t *testing.T) {
	t.Setenv("BRAISE_TOKEN", "brs_fake")
	t.Setenv("LOG_LEVEL", "from the container")
	b := newBench(t, t.TempDir(), start)
	b.state(nil, v("LOG_LEVEL", "info", 1, true), v("A", "1", 2, false), proto.Var{Name: "OLD", Version: 3, Gone: true})
	p := b.process(1)
	if p.env["LOG_LEVEL"] != "info" || p.env["A"] != "1" {
		t.Fatal(p.env)
	}
	if _, ok := p.env["BRAISE_TOKEN"]; ok {
		t.Fatal("the application must not see the token")
	}
	if _, ok := p.env["OLD"]; ok {
		t.Fatal("removed variable")
	}
	b.reported(proto.Started, 1, 2, 3)
	if !strings.Contains(b.file(), `"LOG_LEVEL":"info"`) || strings.Contains(b.file(), `"A"`) {
		t.Fatal("only live values go in the file", b.file())
	}
	p.end(7)
	b.exit(7)
}

func TestSignalsAndExitCode(t *testing.T) {
	b := newBench(t, "", start)
	b.state(nil)
	p := b.process(1)
	b.sigs <- syscall.SIGHUP
	b.sigs <- syscall.SIGTERM
	b.exit(143)
	if !slices.Equal(p.signals, []syscall.Signal{syscall.SIGHUP, syscall.SIGTERM}) {
		t.Fatal(p.signals)
	}
}

func TestPlannedRestart(t *testing.T) {
	b := newBench(t, t.TempDir(), start)
	at := start.Add(time.Hour)
	b.state(&proto.Plan{At: at.UnixMilli(), Vars: []proto.Var{v("A", "2", 2, false)}}, v("A", "1", 1, false))
	b.process(1)
	b.link <- message{lost: true} // the server may well be down at that time
	b.clock.Set(at.Add(-time.Second))
	time.Sleep(20 * time.Millisecond)
	b.process(1)
	b.clock.Set(at)
	p := b.process(2)
	if p.env["A"] != "2" {
		t.Fatal(p.env)
	}
	b.pass(10 * time.Second)
	b.link <- message{send: b.up, down: &proto.Down{Now: b.clock.Now().UnixMilli()}}
	b.reported(proto.Started, 2)
}

func TestClockOfTheServerDecides(t *testing.T) {
	b := newBench(t, "", start) // our clock is ten minutes late
	at := start.Add(time.Hour)
	b.link <- message{send: b.up, down: &proto.Down{Now: start.Add(10 * time.Minute).UnixMilli(),
		State: &proto.State{Vars: []proto.Var{v("A", "1", 1, false)}, Plan: &proto.Plan{At: at.UnixMilli(), Vars: []proto.Var{v("A", "2", 2, false)}}}}}
	b.process(1)
	b.clock.Set(at.Add(-10 * time.Minute))
	b.process(2)
}

func TestMovedAndCancelledPlan(t *testing.T) {
	b := newBench(t, "", start)
	old := v("A", "1", 1, false)
	plan := func(d time.Duration) *proto.Plan {
		return &proto.Plan{At: start.Add(d).UnixMilli(), Vars: []proto.Var{v("A", "2", 2, false)}}
	}
	b.state(plan(time.Hour), old)
	b.process(1)
	b.state(plan(2*time.Hour), old)
	b.clock.Set(start.Add(time.Hour + time.Minute))
	time.Sleep(20 * time.Millisecond)
	b.process(1)
	b.state(nil, old)
	b.clock.Set(start.Add(3 * time.Hour))
	time.Sleep(20 * time.Millisecond)
	b.process(1)
}

func TestUnplannedRestart(t *testing.T) {
	dir := t.TempDir()
	at := start.Add(time.Hour)
	b := newBench(t, dir, start)
	b.state(&proto.Plan{At: at.UnixMilli(), Vars: []proto.Var{v("A", "2", 2, false)}}, v("A", "1", 1, false))
	b.process(1).end(1)
	b.exit(1)

	// Server down, before the time: old values, and the time still holds.
	b = newBench(t, dir, start.Add(10*time.Minute))
	time.Sleep(10 * time.Millisecond)
	b.pass(10 * time.Second)
	if p := b.process(1); p.env["A"] != "1" {
		t.Fatal(p.env)
	}
	b.clock.Set(at)
	if p := b.process(2); p.env["A"] != "2" {
		t.Fatal(p.env)
	}
	b.sigs <- syscall.SIGTERM
	b.exit(143)

	// Server down, after the time: new values at once.
	b = newBench(t, dir, at.Add(time.Hour))
	time.Sleep(10 * time.Millisecond)
	b.pass(10 * time.Second)
	if p := b.process(1); p.env["A"] != "2" {
		t.Fatal(p.env)
	}
}

func TestNoServerAndNoCopy(t *testing.T) {
	b := newBench(t, t.TempDir(), start)
	time.Sleep(10 * time.Millisecond)
	b.pass(10 * time.Second)
	b.exit(exitNoState)
}

func TestCopyIsSealed(t *testing.T) {
	dir := t.TempDir()
	b := newBench(t, dir, start)
	b.state(nil, v("A", "fake-secret-value", 1, false))
	b.process(1)
	b.reported(proto.Started, 1)
	raw, err := os.ReadFile(b.s.cache.path)
	if err != nil || strings.Contains(string(raw), "fake-secret") || strings.Contains(string(raw), "brs_") {
		t.Fatal("readable copy", err)
	}
	other, _ := newCache(dir, "brs_other")
	if _, err := other.load(); err == nil {
		t.Fatal("another token must not open it")
	}
}

func TestCrashAfterARestartGoesBack(t *testing.T) {
	dir := t.TempDir()
	b := newBench(t, dir, start)
	b.die = func(env map[string]string) bool { return env["A"] == "bad" }
	b.state(nil, v("A", "good", 1, false))
	b.process(1)
	b.state(nil, v("A", "bad", 2, false))
	p := b.process(3)
	if p.env["A"] != "good" {
		t.Fatal(p.env)
	}
	b.reported(proto.Rejected, 2)
	b.mu.Lock()
	for _, u := range b.ups {
		if u.Kind == proto.Rejected && u.Reason != "L’application s’est arrêtée avec le code 1." {
			t.Error(u.Reason)
		}
	}
	b.mu.Unlock()
	// The same state again, as after a reconnection: no new attempt.
	b.state(nil, v("A", "bad", 2, false))
	time.Sleep(20 * time.Millisecond)
	b.process(3)
	// Nor after the container restarts.
	p.end(1)
	b.exit(1)
	b = newBench(t, dir, start.Add(time.Hour))
	b.state(nil, v("A", "bad", 2, false))
	if p := b.process(1); p.env["A"] != "good" {
		t.Fatal(p.env)
	}
}

func TestContainerRecreatedWithABadValue(t *testing.T) {
	dir := t.TempDir()
	b := newBench(t, dir, start)
	b.state(nil, v("A", "good", 1, false))
	b.process(1)
	b.sigs <- syscall.SIGTERM
	b.exit(143)
	b = newBench(t, dir, start.Add(time.Hour), func(b *bench) { b.die = func(env map[string]string) bool { return env["A"] == "bad" } })
	b.state(nil, v("A", "bad", 2, false))
	if p := b.process(2); p.env["A"] != "good" {
		t.Fatal(p.env)
	}
	b.reported(proto.Rejected, 2)
}

func TestHealthDecides(t *testing.T) {
	b := newBench(t, "", start, withHealth)
	b.state(nil, v("A", "1", 1, false))
	b.process(1)
	b.state(nil, v("A", "2", 2, false))
	b.process(2)
	b.pass(2 * time.Second)
	b.reported(proto.Started, 2) // healthy: said at once, still watched
	b.pass(12 * time.Second)

	b.mu.Lock()
	b.health = errors.New("refused")
	b.mu.Unlock()
	b.state(nil, v("A", "3", 3, false))
	b.process(3)
	b.pass(30 * time.Second)
	b.process(3) // slow to start is not a failure yet
	b.pass(32 * time.Second)
	if p := b.process(4); p.env["A"] != "2" {
		t.Fatal(p.env)
	}
	b.reported(proto.Rejected, 3)
}

func TestLiveChange(t *testing.T) {
	b := newBench(t, "", start)
	b.s.cfg.HotSignal = syscall.SIGHUP
	b.state(nil, v("L", "info", 1, true))
	p := b.process(1)
	b.state(nil, v("L", "debug", 2, true))
	b.reported(proto.Delivered, 2)
	if !strings.Contains(b.file(), `"debug"`) || len(p.signals) != 1 {
		t.Fatal(b.file(), p.signals)
	}
	b.mu.Lock()
	for _, u := range b.ups {
		if u.Kind == proto.Confirmed {
			t.Error("nobody confirmed anything")
		}
	}
	b.mu.Unlock()
	os.WriteFile(b.s.hot.ack, []byte("2\n"), 0o600)
	b.until("ack", func() bool {
		b.clock.Advance(50 * time.Millisecond)
		return slices.ContainsFunc(b.ups, func(u proto.Up) bool { return u.Kind == proto.Confirmed })
	})
	b.process(1) // never restarted
}

func TestApplicationRefusesALiveValue(t *testing.T) {
	b := newBench(t, "", start)
	b.state(nil, v("LIMIT", "5000", 1, true), v("L", "info", 2, true))
	b.process(1)
	b.state(nil, v("LIMIT", "10", 3, true), v("L", "debug", 4, true))
	b.reported(proto.Delivered, 3, 4)
	os.WriteFile(b.s.hot.ack, []byte(`{"release":"2","refused":{"LIMIT":"10 est hors limites, on garde 5000"}}`), 0o600)
	b.until("refusal", func() bool {
		b.clock.Advance(50 * time.Millisecond)
		return slices.ContainsFunc(b.ups, func(u proto.Up) bool {
			return u.Kind == proto.Rejected && slices.Equal(u.Versions, []int64{3}) && u.Reason == "••• est hors limites, on garde •••"
		})
	})
	b.reported(proto.Confirmed, 4)
	b.until("old value back", func() bool {
		return strings.Contains(b.file(), `"LIMIT":"5000"`) && strings.Contains(b.file(), `"L":"debug"`)
	})
	b.process(1)
}

func TestCrashAfterALiveChangeGoesBack(t *testing.T) {
	b := newBench(t, "", start)
	b.state(nil, v("L", "info", 1, true))
	b.process(1)
	b.state(nil, v("L", "boom", 2, true))
	b.reported(proto.Delivered, 2)
	b.process(1).end(1)
	if p := b.process(2); p.env["L"] != "info" {
		t.Fatal(p.env)
	}
	b.reported(proto.Rejected, 2)
}

func TestCrashLongAfterAChangeIsNotItsFault(t *testing.T) {
	b := newBench(t, "", start)
	b.state(nil, v("L", "info", 1, true))
	b.process(1)
	b.state(nil, v("L", "debug", 2, true))
	b.reported(proto.Delivered, 2)
	b.pass(15 * time.Second)
	b.process(1).end(3)
	b.exit(3)
}

func TestStubbornProcessIsKilled(t *testing.T) {
	b := newBench(t, "", start)
	b.state(nil, v("A", "1", 1, false))
	p := b.process(1)
	p.stubborn = true
	b.state(nil, v("A", "2", 2, false))
	b.until("SIGTERM", func() bool { p.mu.Lock(); defer p.mu.Unlock(); return len(p.signals) == 1 })
	time.Sleep(10 * time.Millisecond)
	b.pass(8 * time.Second)
	b.process(2)
	if !p.killed {
		t.Fatal("not killed")
	}
}

func TestStopDuringARestart(t *testing.T) {
	b := newBench(t, "", start)
	b.state(nil, v("A", "1", 1, false))
	p := b.process(1)
	p.stubborn = true
	b.state(nil, v("A", "2", 2, false))
	b.sigs <- syscall.SIGTERM
	p.end(0)
	b.exit(0)
	b.process(1)
}

func TestRevokedToken(t *testing.T) {
	dir := t.TempDir()
	b := newBench(t, dir, start)
	at := start.Add(time.Hour)
	b.state(&proto.Plan{At: at.UnixMilli(), Vars: []proto.Var{v("A", "2", 2, false)}}, v("A", "1", 1, false))
	b.process(1)
	b.reported(proto.Started, 1)
	path := b.s.cache.path
	b.link <- message{revoked: true}
	b.until("copy wiped", func() bool { _, err := os.Stat(path); return errors.Is(err, os.ErrNotExist) })
	b.clock.Set(at.Add(time.Minute))
	time.Sleep(20 * time.Millisecond)
	b.process(1) // still running, and the plan is dropped
	b.sigs <- syscall.SIGTERM
	b.exit(143)
	if _, err := os.Stat(path); err == nil {
		t.Fatal("the copy came back")
	}
	b = newBench(t, dir, at)
	b.link <- message{revoked: true}
	b.exit(exitNoStart)
}

func TestUnknownTokenKeepsTheCopy(t *testing.T) {
	dir := t.TempDir()
	b := newBench(t, dir, start)
	b.state(nil, v("A", "1", 1, false))
	b.process(1).end(1)
	b.exit(1)
	b = newBench(t, dir, start) // the server was restored from an old backup
	b.link <- message{unknown: true}
	if p := b.process(1); p.env["A"] != "1" {
		t.Fatal(p.env)
	}
}

func TestUnusedLiveValueStaysUnconfirmed(t *testing.T) {
	b := newBench(t, "", start)
	b.state(nil, v("USED", "a", 1, true), v("COPIED", "a", 2, true))
	b.process(1)
	b.state(nil, v("USED", "b", 3, true), v("COPIED", "b", 4, true))
	b.reported(proto.Delivered, 3, 4)
	os.WriteFile(b.s.hot.ack, []byte(`{"release":"2","unused":["COPIED"]}`), 0o600)
	b.until("ack", func() bool {
		b.clock.Advance(50 * time.Millisecond)
		return slices.ContainsFunc(b.ups, func(u proto.Up) bool { return u.Kind == proto.Confirmed && slices.Equal(u.Versions, []int64{3}) })
	})
}

func TestLiveChangesOff(t *testing.T) {
	b := newBench(t, "", start, func(b *bench) { b.s.hot = nil })
	b.state(nil, v("L", "info", 1, true))
	b.process(1)
	b.state(nil, v("L", "debug", 2, true))
	b.reported(proto.Rejected, 2)
}

func TestRemovedLiveVariable(t *testing.T) {
	b := newBench(t, "", start)
	b.state(nil, v("L", "info", 1, true))
	b.process(1)
	b.state(nil, proto.Var{Name: "L", Version: 2, Hot: true, Gone: true})
	b.reported(proto.Delivered, 2)
	if strings.Contains(b.file(), "info") {
		t.Fatal(b.file())
	}
	b.process(1)
}
