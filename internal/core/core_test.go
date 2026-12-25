package core

import (
	"bytes"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/DeltaCorporate/braise/internal/clock"
	"github.com/DeltaCorporate/braise/internal/fault"
	"github.com/DeltaCorporate/braise/internal/proto"
	"github.com/DeltaCorporate/braise/internal/store"
	"github.com/DeltaCorporate/braise/internal/vault"
)

type events struct {
	mu        sync.Mutex
	pushes    int
	revoked   []int64
	connected map[int64]bool
}

func (e *events) Changed(_ int64, push bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if push {
		e.pushes++
	}
}
func (e *events) Revoked(app int64)        { e.revoked = append(e.revoked, app) }
func (e *events) Connected(app int64) bool { return e.connected[app] }

type fixture struct {
	*Service
	t      *testing.T
	clock  *clock.Fake
	events *events
	env    int64
	tokens map[int64]string
}

var start = time.Date(2026, 12, 24, 14, 0, 0, 0, time.UTC)

func setup(t *testing.T) *fixture {
	t.Helper()
	v, _ := vault.New(bytes.Repeat([]byte{9}, vault.KeySize))
	db, err := store.Open(store.DefaultPath(t.TempDir()), v)
	if err != nil {
		t.Fatal(err)
	}
	f := &fixture{t: t, clock: clock.NewFake(start), events: &events{connected: map[int64]bool{}}, tokens: map[int64]string{}}
	f.Service = New(db, f.clock, f.events)
	t.Cleanup(func() { f.Close(); db.Close() })
	_, f.env, err = f.CreateProject("me", "Atlas")
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func (f *fixture) ok(err error) {
	f.t.Helper()
	if err != nil {
		f.t.Fatal(err)
	}
}

func (f *fixture) want(err error, code string) {
	f.t.Helper()
	if !fault.Is(err, code) {
		f.t.Fatalf("got %v, want %s", err, code)
	}
}

func set(name, value string, hot bool) Change { return Change{Name: name, Value: &value, Hot: hot} }

func (f *fixture) app(name string) int64 {
	f.t.Helper()
	id, token, err := f.AddApp("me", f.env, name)
	f.ok(err)
	f.events.connected[id] = true
	f.tokens[id] = token
	return id
}

func (f *fixture) state(app int64) *proto.State {
	f.t.Helper()
	s, _, err := f.StateFor(app, f.tokens[app], "")
	f.ok(err)
	return s
}

func ids(vars []proto.Var) (out []int64) {
	for _, v := range vars {
		out = append(out, v.Version)
	}
	return out
}

func values(vars []proto.Var) map[string]string {
	out := map[string]string{}
	for _, v := range vars {
		if !v.Gone {
			out[v.Name] = v.Value
		}
	}
	return out
}

func (f *fixture) boot(app int64) {
	f.t.Helper()
	f.ok(f.Report(app, proto.Up{Kind: proto.Started, Versions: ids(f.state(app).Vars)}))
}

func (f *fixture) variable(name string) Variable {
	f.t.Helper()
	env, err := f.Environment(f.env)
	f.ok(err)
	for _, v := range env.Variables {
		if v.Name == name {
			return v
		}
	}
	return Variable{}
}

func (f *fixture) expect(name, state string) Variable {
	f.t.Helper()
	v := f.variable(name)
	if v.State != state {
		f.t.Fatalf("%s is %q, want %q (%+v)", name, v.State, state, v)
	}
	return v
}

// settle waits for the timers fired by the fake clock, which run in their own goroutine.
func (f *fixture) settle(done func() bool) {
	f.t.Helper()
	for range 500 {
		if done() {
			return
		}
		time.Sleep(2 * time.Millisecond)
	}
	f.t.Fatal("nothing happened")
}

func TestStateNeverClaimsTooMuch(t *testing.T) {
	f := setup(t)
	f.ok(f.Apply("me", f.env, 0, []Change{set("LOG_LEVEL", "info", true)}, When{}))
	f.expect("LOG_LEVEL", Saved)

	app := f.app("api")
	f.expect("LOG_LEVEL", Working)
	f.boot(app)
	f.expect("LOG_LEVEL", Applied)

	f.ok(f.Apply("me", f.env, 0, []Change{set("LOG_LEVEL", "debug", true)}, When{}))
	f.expect("LOG_LEVEL", Working)
	v := f.state(app).Vars
	f.ok(f.Report(app, proto.Up{Kind: proto.Delivered, Versions: ids(v)}))
	f.expect("LOG_LEVEL", Delivered)
	f.ok(f.Report(app, proto.Up{Kind: proto.Confirmed, Versions: ids(v)}))
	f.expect("LOG_LEVEL", Applied)

	// A second application has not started yet.
	f.app("worker")
	f.expect("LOG_LEVEL", Working)
}

func TestPlannedRestartGroupsChanges(t *testing.T) {
	f := setup(t)
	app := f.app("api")
	f.ok(f.Apply("me", f.env, 0, []Change{set("A", "1", false), set("B", "1", false)}, When{Now: true}))
	f.boot(app)

	f.want(f.Apply("me", f.env, 0, []Change{set("A", "2", false)}, When{}), fault.Invalid)
	f.want(f.Apply("me", f.env, 0, []Change{set("A", "2", false)}, When{At: start.UnixMilli()}), fault.Invalid)
	at := start.Add(8 * time.Hour)
	f.ok(f.Apply("me", f.env, 0, []Change{set("A", "2", false)}, When{At: at.UnixMilli()}))
	f.ok(f.Apply("me", f.env, 0, []Change{set("B", "2", false)}, When{})) // joins
	f.expect("A", Waiting)

	s := f.state(app)
	if values(s.Vars)["A"] != "1" || s.Plan == nil || s.Plan.At != at.UnixMilli() {
		t.Fatalf("%+v", s)
	}
	if got := values(s.Plan.Vars); got["A"] != "2" || got["B"] != "2" {
		t.Fatalf("%v", got)
	}

	later := at.Add(time.Hour)
	f.ok(f.MovePlan("me", f.env, 0, When{At: later.UnixMilli()}))
	f.clock.Set(later.Add(-time.Second))
	f.expect("A", Waiting)
	f.clock.Set(later)
	f.settle(func() bool { return f.variable("A").State == Working })
	s = f.state(app)
	if s.Plan != nil || values(s.Vars)["B"] != "2" {
		t.Fatalf("%+v", s)
	}
	f.boot(app)
	f.expect("A", Applied)
	f.expect("B", Applied)
}

func TestCancelPlan(t *testing.T) {
	f := setup(t)
	app := f.app("api")
	f.ok(f.Apply("me", f.env, 0, []Change{set("A", "1", false)}, When{Now: true}))
	f.boot(app)
	f.want(f.CancelPlan("me", f.env, 0), fault.Conflict)
	f.ok(f.Apply("me", f.env, 0, []Change{set("A", "2", false), set("NEW", "x", false)}, When{At: start.Add(time.Hour).UnixMilli()}))
	f.ok(f.CancelPlan("me", f.env, 0))
	f.expect("A", Applied)
	if v := f.variable("NEW"); v.ID != 0 {
		t.Fatal("a variable that never existed must disappear", v)
	}
	if s := f.state(app); s.Plan != nil {
		t.Fatal("plan left")
	}
	f.want(f.MovePlan("me", f.env, 0, When{Now: true}), fault.Conflict)
}

func TestLiveChangeReplacesThePlannedOne(t *testing.T) {
	f := setup(t)
	app := f.app("api")
	f.ok(f.Apply("me", f.env, 0, []Change{set("A", "1", false)}, When{Now: true}))
	f.ok(f.Apply("me", f.env, 0, []Change{set("A", "2", false)}, When{At: start.Add(time.Hour).UnixMilli()}))
	f.ok(f.Apply("me", f.env, 0, []Change{set("A", "3", true)}, When{}))
	s := f.state(app)
	if s.Plan != nil || values(s.Vars)["A"] != "3" || !s.Vars[0].Hot {
		t.Fatalf("%+v", s)
	}
}

func TestPlanSurvivesADownServer(t *testing.T) {
	f := setup(t)
	f.app("api")
	f.ok(f.Apply("me", f.env, 0, []Change{set("A", "1", false)}, When{At: start.Add(time.Hour).UnixMilli()}))
	f.Close() // the timer is gone, as in a crash
	f.clock.Advance(3 * time.Hour)
	again := New(f.db, f.clock, f.events)
	f.ok(again.Resume())
	defer again.Close()
	f.expect("A", Working)
}

func TestRefusalRestoresTheOldValueEverywhere(t *testing.T) {
	f := setup(t)
	api, worker := f.app("api"), f.app("worker")
	f.ok(f.Apply("me", f.env, 0, []Change{set("TIMEOUT", "5000", true)}, When{}))
	f.boot(api)
	f.boot(worker)
	good := f.state(api).Vars[0].Version
	f.ok(f.Apply("me", f.env, 0, []Change{set("TIMEOUT", "10", true)}, When{}))
	bad := f.state(api).Vars[0].Version
	f.ok(f.Report(worker, proto.Up{Kind: proto.Confirmed, Versions: []int64{bad}}))
	f.ok(f.Report(api, proto.Up{Kind: proto.Rejected, Versions: []int64{bad}, Reason: "Entre 100 et 30 000 ms.\n\x1b[31m"}))
	v := f.expect("TIMEOUT", Refused)
	if v.Reason != "Entre 100 et 30 000 ms. [31m" {
		t.Fatalf("%q", v.Reason)
	}
	for _, app := range []int64{api, worker} {
		if s := f.state(app); s.Vars[0].Version != good || s.Vars[0].Value != "5000" {
			t.Fatalf("%+v", s)
		}
	}
	// The next change clears the refusal.
	f.ok(f.Apply("me", f.env, 0, []Change{set("TIMEOUT", "200", true)}, When{}))
	f.expect("TIMEOUT", Working)
	history, err := f.History(v.ID)
	f.ok(err)
	if len(history) != 3 || history[1].Status != "refused" || history[2].Status != "superseded" {
		t.Fatalf("%+v", history)
	}
}

func TestRefusedNewVariableIsNotSent(t *testing.T) {
	f := setup(t)
	app := f.app("api")
	f.boot(app)
	f.ok(f.Apply("me", f.env, 0, []Change{set("NEW", "x", false)}, When{Now: true}))
	f.ok(f.Report(app, proto.Up{Kind: proto.Rejected, Versions: ids(f.state(app).Vars)}))
	f.expect("NEW", Refused)
	if n := len(f.state(app).Vars); n != 0 {
		t.Fatal(n)
	}
}

func TestLateRefusalLeavesTheOthersAlone(t *testing.T) {
	f := setup(t)
	api, worker := f.app("api"), f.app("worker")
	f.ok(f.Apply("me", f.env, 0, []Change{set("A", "1", false)}, When{Now: true}))
	f.ok(f.Apply("me", f.env, 0, []Change{set("A", "2", false)}, When{Now: true}))
	f.boot(api)
	f.clock.Advance(11 * time.Minute)
	v := f.state(worker).Vars
	pushes := f.events.pushes
	f.ok(f.Report(worker, proto.Up{Kind: proto.Rejected, Versions: ids(v), Reason: "exit 1"}))
	if f.events.pushes != pushes || values(f.state(api).Vars)["A"] != "2" {
		t.Fatal("the other application must keep its value")
	}
	got := f.expect("A", Refused)
	if got.Reason != "worker · exit 1" || got.Apps[0].State != Applied {
		t.Fatalf("%+v", got)
	}
}

func TestRefusalOfAReplacedVersion(t *testing.T) {
	f := setup(t)
	app := f.app("api")
	f.ok(f.Apply("me", f.env, 0, []Change{set("A", "good", true)}, When{}))
	f.ok(f.Apply("me", f.env, 0, []Change{set("A", "bad1", true)}, When{}))
	bad1 := f.state(app).Vars[0].Version
	f.ok(f.Apply("me", f.env, 0, []Change{set("A", "bad2", true)}, When{}))
	bad2 := f.state(app).Vars[0].Version
	f.ok(f.Report(app, proto.Up{Kind: proto.Rejected, Versions: []int64{bad1}}))
	f.ok(f.Report(app, proto.Up{Kind: proto.Rejected, Versions: []int64{bad2}}))
	if got := f.state(app).Vars[0].Value; got != "good" {
		t.Fatalf("went back to %q", got)
	}
}

func TestLauncherSlightlyAhead(t *testing.T) {
	f := setup(t)
	app := f.app("api")
	f.ok(f.Apply("me", f.env, 0, []Change{set("A", "1", false)}, When{At: start.Add(time.Hour).UnixMilli()}))
	plan := f.state(app).Plan.Vars
	// Far too early: ignored, the plan stays.
	f.ok(f.Report(app, proto.Up{Kind: proto.Started, Versions: ids(plan)}))
	f.expect("A", Waiting)
	f.clock.Set(start.Add(time.Hour - 2*time.Second))
	f.ok(f.Report(app, proto.Up{Kind: proto.Started, Versions: ids(plan)}))
	f.expect("A", Applied)
}

func TestDelete(t *testing.T) {
	f := setup(t)
	app := f.app("api")
	f.ok(f.Apply("me", f.env, 0, []Change{set("A", "1", true), set("B", "1", false)}, When{Now: true}))
	f.boot(app)
	f.want(f.Apply("me", f.env, 0, []Change{{Name: "NOPE", Delete: true}}, When{}), fault.NotFound)
	f.ok(f.Apply("me", f.env, 0, []Change{{Name: "A", Delete: true, Hot: true}, {Name: "B", Delete: true}}, When{At: start.Add(time.Hour).UnixMilli()}))
	if v := f.variable("A"); v.ID != 0 {
		t.Fatal("A must be gone")
	}
	if v := f.expect("B", Waiting); !v.Removing {
		t.Fatal("B must be marked")
	}
	s := f.state(app)
	if values(s.Vars)["B"] != "1" || len(values(s.Plan.Vars)) != 0 {
		t.Fatalf("%+v", s)
	}
}

func TestRefusedRemovalComesBack(t *testing.T) {
	f := setup(t)
	app := f.app("api")
	f.ok(f.Apply("me", f.env, 0, []Change{set("A", "1", false)}, When{Now: true}))
	f.boot(app)
	f.ok(f.Apply("me", f.env, 0, []Change{{Name: "A", Delete: true}}, When{Now: true}))
	f.ok(f.Report(app, proto.Up{Kind: proto.Rejected, Versions: ids(f.state(app).Vars), Reason: "exit 1"}))
	f.expect("A", Refused)
	if values(f.state(app).Vars)["A"] != "1" {
		t.Fatal("the value must come back")
	}
}

func TestOnlyDescriptionOrType(t *testing.T) {
	f := setup(t)
	f.ok(f.Apply("me", f.env, 0, []Change{set("A", "1", false)}, When{Now: true}))
	d := "What it does"
	f.ok(f.Apply("me", f.env, 0, []Change{{Name: "A", Hot: true, Description: &d}}, When{}))
	v := f.variable("A")
	if !v.Hot || v.Description != d {
		t.Fatalf("%+v", v)
	}
	h, _ := f.History(v.ID)
	if len(h) != 1 {
		t.Fatal("no new version expected")
	}
}

func TestValidation(t *testing.T) {
	f := setup(t)
	for _, name := range []string{"", "1A", "A B", "A-B", "BRAISE_TOKEN", "braise_x", strings.Repeat("A", 200)} {
		f.want(f.Apply("me", f.env, 0, []Change{set(name, "x", true)}, When{}), fault.Invalid)
	}
	f.want(f.Apply("me", f.env, 0, []Change{set("A", strings.Repeat("x", maxValue+1), true)}, When{}), fault.Invalid)
	f.want(f.Apply("me", f.env, 0, []Change{set("A", "a\x00b", true)}, When{}), fault.Invalid)
	f.want(f.Apply("me", f.env, 0, []Change{set("A", "1", true), set("A", "2", true)}, When{}), fault.Invalid)
	f.want(f.Apply("me", 999, 0, []Change{set("A", "1", true)}, When{}), fault.NotFound)
	_, _, err := f.CreateProject("me", "atlas")
	f.want(err, fault.Conflict)
	_, _, err = f.CreateProject("me", "<b>")
	f.want(err, fault.Invalid)
	_, _, err = f.AddApp("me", f.env, "Bad Name")
	f.want(err, fault.Invalid)
}

func TestTokens(t *testing.T) {
	f := setup(t)
	id, token, err := f.AddApp("me", f.env, "api")
	f.ok(err)
	f.tokens[id] = token
	app, env, err := f.Authenticate(token)
	if err != nil || app != id || env != f.env {
		t.Fatal(app, env, err)
	}
	next, err := f.RenewToken("me", id)
	f.ok(err)
	_, _, err = f.Authenticate(token)
	f.want(err, proto.TokenRevoked)
	if _, _, err := f.Authenticate(next); err != nil {
		t.Fatal(err)
	}
	f.ok(f.RevokeToken("me", id))
	_, _, err = f.Authenticate(next)
	f.want(err, proto.TokenRevoked)
	_, _, err = f.Authenticate("brs_never-seen")
	f.want(err, proto.TokenUnknown)
	if len(f.events.revoked) != 2 {
		t.Fatal(f.events.revoked)
	}
	var stored int
	f.db.QueryRow("SELECT count(*) FROM apps WHERE CAST(token_hash AS TEXT) LIKE 'brs_%'").Scan(&stored)
	if stored != 0 {
		t.Fatal("token stored")
	}
	f.ok(f.DeleteApp("me", id))
}

func TestOneTokenOneEnvironment(t *testing.T) {
	f := setup(t)
	_, other, err := f.CreateProject("me", "Sillage")
	f.ok(err)
	f.ok(f.Apply("me", f.env, 0, []Change{set("A", "atlas", true)}, When{}))
	f.ok(f.Apply("me", other, 0, []Change{set("A", "sillage", true)}, When{}))
	app := f.app("api")
	s := f.state(app)
	if len(s.Vars) != 1 || s.Vars[0].Value != "atlas" {
		t.Fatalf("%+v", s)
	}
	// Reports about another environment change nothing there.
	spy, _, err := f.AddApp("me", other, "spy")
	f.ok(err)
	f.ok(f.Report(spy, proto.Up{Kind: proto.Rejected, Versions: ids(s.Vars)}))
	f.ok(f.Report(spy, proto.Up{Kind: proto.Started, Versions: ids(s.Vars)}))
	f.boot(app)
	f.expect("A", Applied)
}

func TestImport(t *testing.T) {
	f := setup(t)
	f.app("api")
	f.ok(f.Apply("me", f.env, 0, []Change{set("SAME", "1", true), set("OLD", "1", true)}, When{}))
	text := "SAME=1\nOLD=2\nNEW=3\nLIVE=4\nBROKEN LINE\nBRAISE_X=1\nNEW=5\n"
	rows, err := f.Preview(f.env, 0, text)
	f.ok(err)
	var got []string
	for _, r := range rows {
		got = append(got, r.Name+":"+r.Status)
	}
	want := "SAME:same OLD:changed NEW:duplicate LIVE:new :unreadable BRAISE_X:reserved NEW:new"
	if strings.Join(got, " ") != want {
		t.Fatalf("\n got %s\nwant %s", strings.Join(got, " "), want)
	}
	if v := f.variable("NEW"); v.ID != 0 {
		t.Fatal("a preview writes nothing")
	}
	n, err := f.Import("me", f.env, 0, text, []string{"OLD", "LIVE"}, When{At: start.Add(time.Hour).UnixMilli()})
	f.ok(err)
	if n != 3 {
		t.Fatal(n)
	}
	f.expect("NEW", Waiting)
	f.expect("LIVE", Working)
}

func TestRevealExportHistoryAreLogged(t *testing.T) {
	f := setup(t)
	f.ok(f.Apply("me", f.env, 0, []Change{set("A", "one two", true)}, When{}))
	f.ok(f.Apply("me", f.env, 0, []Change{set("A", "three", true)}, When{}))
	id := f.variable("A").ID
	h, _ := f.History(id)
	r, err := f.Reveal("me", id, h[1].ID)
	f.ok(err)
	if *r.Active != "three" || *r.Other != "one two" || r.Pending != nil {
		t.Fatalf("%+v", r)
	}
	_, err = f.Reveal("me", id, 9999)
	f.want(err, fault.NotFound)
	text, err := f.Export("me", f.env, 0)
	f.ok(err)
	if text != "A=three\n" {
		t.Fatalf("%q", text)
	}
	entries, actions, err := f.AuditPage(0, "", "", 50)
	f.ok(err)
	if entries[0].Action != "Export" || entries[1].Action != "Lecture" || entries[1].Env != "Production" || len(actions) < 3 {
		t.Fatalf("%+v %v", entries, actions)
	}
	if e, _, _ := f.AuditPage(0, "atlas", "Lecture", 50); len(e) != 1 {
		t.Fatalf("%+v", e)
	}
}

func TestAuditNeverHoldsAValue(t *testing.T) {
	f := setup(t)
	app := f.app("api")
	const secret = "fake-9f3b1c"
	f.ok(f.Apply("me", f.env, 0, []Change{set("A", secret, false)}, When{Now: true}))
	f.boot(app)
	f.Import("me", f.env, 0, "B='"+secret+"'\n"+secret+"\n", nil, When{Now: true})
	f.Export("me", f.env, 0)
	f.Reveal("me", f.variable("A").ID, 0)
	err := f.Apply("me", f.env, 0, []Change{set("A", secret+"\x00", false)}, When{Now: true})
	if err == nil || strings.Contains(err.Error(), secret) {
		t.Fatal(err)
	}
	var n int
	f.ok(f.db.QueryRow("SELECT count(*) FROM audit WHERE actor || action || target || detail || project || env LIKE '%' || ? || '%'", secret).Scan(&n))
	if n != 0 {
		t.Fatal("the audit trail holds a value")
	}
}

func TestHistoryIsPruned(t *testing.T) {
	f := setup(t)
	for i := range keptVersions + 15 {
		f.ok(f.Apply("me", f.env, 0, []Change{set("A", strings.Repeat("x", i+1), true)}, When{}))
	}
	h, _ := f.History(f.variable("A").ID)
	if len(h) != keptVersions {
		t.Fatal(len(h))
	}
}

func TestDeleteProject(t *testing.T) {
	f := setup(t)
	id, token, err := f.AddApp("me", f.env, "api")
	f.ok(err)
	f.tokens[id] = token
	f.ok(f.Apply("me", f.env, 0, []Change{set("A", "1", true), set("B", "1", false)}, When{At: start.Add(time.Hour).UnixMilli()}))
	f.boot(id)
	o, err := f.Overview()
	f.ok(err)
	if len(o) != 1 || o[0].Environments[0].Pending != 1 || len(o[0].Environments) != 3 {
		t.Fatalf("%+v", o)
	}
	f.ok(f.DeleteProject("me", o[0].ID))
	_, _, err = f.Authenticate(token)
	f.want(err, proto.TokenRevoked)
	var n int
	f.db.QueryRow("SELECT count(*) FROM versions").Scan(&n)
	if n != 0 || f.clock.Pending() != 0 {
		t.Fatal("leftovers", n, f.clock.Pending())
	}
}

func TestEtag(t *testing.T) {
	f := setup(t)
	app := f.app("api")
	_, etag, err := f.StateFor(app, f.tokens[app], "")
	f.ok(err)
	if s, _, _ := f.StateFor(app, f.tokens[app], etag); s != nil {
		t.Fatal("nothing new to send")
	}
	f.ok(f.Apply("me", f.env, 0, []Change{set("A", "1", true)}, When{}))
	if s, _, _ := f.StateFor(app, f.tokens[app], etag); s == nil {
		t.Fatal("a change must be sent")
	}
}

func TestARevokedTokenReadsNothing(t *testing.T) {
	f := setup(t)
	app := f.app("api")
	f.ok(f.RevokeToken("me", app))
	f.ok(f.Apply("me", f.env, 0, []Change{set("A", "new-fake-secret", true)}, When{}))
	s, _, err := f.StateFor(app, f.tokens[app], "")
	f.want(err, proto.TokenRevoked)
	if s != nil {
		t.Fatal("a value was read")
	}
}
