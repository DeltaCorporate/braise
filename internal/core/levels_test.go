package core

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/DeltaCorporate/braise/internal/fault"
	"github.com/DeltaCorporate/braise/internal/proto"
)

func (f *fixture) at(app int64, name string) Variable {
	f.t.Helper()
	env, err := f.Environment(f.env)
	f.ok(err)
	for _, v := range env.Variables {
		if v.Name == name && v.App == app {
			return v
		}
	}
	return Variable{}
}

func (f *fixture) own(app int64, when When, changes ...Change) {
	f.t.Helper()
	f.ok(f.Apply("me", f.env, app, changes, when))
}

// sent is everything a token can get, as it travels.
func (f *fixture) sent(app int64) string {
	f.t.Helper()
	data, err := json.Marshal(f.state(app))
	f.ok(err)
	return string(data)
}

func (f *fixture) etag(app int64) string {
	f.t.Helper()
	return f.state(app).Etag()
}

func in(d time.Duration) When { return When{At: start.Add(d).UnixMilli()} }

// A token reads the globals and the variables of its application. Nothing of another one gets
// out, not even a name, whatever happens to it.
func TestAnApplicationNeverSeesTheOthers(t *testing.T) {
	f := setup(t)
	api, web := f.app("api"), f.app("web")
	f.own(0, When{Now: true}, set("SHARED", "for-all", false))
	const name, value = "HIDDEN_NAME", "hidden-value"
	check := func(step string) {
		t.Helper()
		if s := f.sent(web); strings.Contains(s, "HIDDEN") || strings.Contains(s, "hidden") {
			t.Fatalf("%s: %s", step, s)
		}
		if text, err := f.Export("me", f.env, web); err != nil || strings.Contains(text, "HIDDEN") {
			t.Fatal(step, text, err)
		}
	}

	f.own(api, When{}, set(name, value+"-1", true))
	check("live")
	f.own(api, in(time.Hour), set(name, value+"-2", false), set("HIDDEN_TOO", value, false))
	check("planned")
	if f.state(web).Plan != nil {
		t.Fatal("the restart of another application is none of its business")
	}
	if got := values(f.state(api).Plan.Vars); got[name] != value+"-2" || got["SHARED"] != "for-all" {
		t.Fatal(got)
	}
	f.own(0, in(time.Hour), set("SHARED", "next", false)) // both restarts at once
	check("both planned")
	f.clock.Set(start.Add(time.Hour))
	f.settle(func() bool { return f.at(0, "SHARED").State == Working })
	check("done")
	bad := f.state(api).Vars
	f.ok(f.Report(api, proto.Up{Kind: proto.Rejected, Versions: ids(bad), Reason: "hidden-value refused"}))
	check("refused")
	f.own(0, When{Now: true}, set("SHARED", "for-all", false))
	f.own(api, When{Now: true}, set(name, value, false), Change{Name: "HIDDEN_TOO", Delete: true})
	f.own(api, When{Now: true}, Change{Name: name, Delete: true})
	check("removed")

	// What it reports about versions it does not have changes nothing.
	f.own(api, When{Now: true}, set(name, value, false))
	var theirs []int64
	for _, v := range f.state(api).Vars {
		if strings.HasPrefix(v.Name, "HIDDEN") {
			theirs = append(theirs, v.Version)
		}
	}
	f.ok(f.Report(web, proto.Up{Kind: proto.Rejected, Versions: theirs, Reason: "spy"}))
	f.ok(f.Report(web, proto.Up{Kind: proto.Confirmed, Versions: theirs}))
	if values(f.state(api).Vars)[name] != value || f.at(api, name).State != Working {
		t.Fatal("an application acted on the variable of another")
	}
	if e, _, _ := f.AuditPage(0, name, "", 100); len(e) == 0 {
		t.Fatal("nothing in the trail")
	} else {
		for _, x := range e {
			if x.Actor == "web" {
				t.Fatalf("the name was told to web: %+v", x)
			}
		}
	}
}

func TestOwnVariablesTouchOneApplication(t *testing.T) {
	f := setup(t)
	api, web := f.app("api"), f.app("web")
	f.own(0, When{Now: true}, set("SHARED", "1", false))
	before := f.etag(web)
	f.own(api, When{Now: true}, set("A", "1", false))
	f.own(api, in(time.Hour), set("A", "2", false))
	f.ok(f.MovePlan("me", f.env, api, in(2*time.Hour)))
	if s := f.state(api); s.Plan == nil || s.Plan.At != start.Add(2*time.Hour).UnixMilli() {
		t.Fatalf("%+v", s)
	}
	f.want(f.MovePlan("me", f.env, web, When{Now: true}), fault.Conflict)
	f.want(f.MovePlan("me", f.env, 0, When{Now: true}), fault.Conflict)
	f.clock.Set(start.Add(2 * time.Hour))
	f.settle(func() bool { return f.at(api, "A").State == Working })
	if f.etag(web) != before {
		t.Fatal("web was disturbed")
	}
	f.want(f.Apply("me", f.env, 999, []Change{set("A", "1", true)}, When{}), fault.NotFound)
	_, other, err := f.CreateProject("me", "Sillage")
	f.ok(err)
	f.want(f.Apply("me", other, api, []Change{set("A", "1", true)}, When{}), fault.NotFound)
}

func TestTwoRestartsOneAfterTheOther(t *testing.T) {
	f := setup(t)
	api := f.app("api")
	f.own(0, in(2*time.Hour), set("G", "1", false))
	f.own(api, in(time.Hour), set("O", "1", false))
	p := f.state(api).Plan
	if got := values(p.Vars); p.At != start.Add(time.Hour).UnixMilli() || got["O"] != "1" || got["G"] != "" {
		t.Fatalf("%+v", p)
	}
	f.clock.Set(start.Add(time.Hour))
	f.settle(func() bool { return f.at(api, "O").State == Working })
	p = f.state(api).Plan
	if got := values(p.Vars); p.At != start.Add(2*time.Hour).UnixMilli() || got["O"] != "1" || got["G"] != "1" {
		t.Fatalf("%+v", p)
	}
	f.ok(f.CancelPlan("me", f.env, 0))
	if f.state(api).Plan != nil {
		t.Fatal("plan left")
	}
	f.own(api, in(3*time.Hour), set("O", "2", false))
	f.ok(f.DeleteApp("me", api))
	if f.clock.Pending() != 0 {
		t.Fatal("the restart of a removed application is still armed")
	}
	if f.at(api, "O").ID != 0 {
		t.Fatal("its variables must go with it")
	}
}

func TestTheOwnValueWins(t *testing.T) {
	f := setup(t)
	api, web := f.app("api"), f.app("web")
	f.own(0, When{Now: true}, set("A", "global", false))
	f.boot(api)
	f.boot(web)
	f.own(api, in(time.Hour), set("A", "own", false))
	if s := f.state(api); values(s.Vars)["A"] != "global" || values(s.Plan.Vars)["A"] != "own" {
		t.Fatalf("%+v", s)
	}
	f.ok(f.MovePlan("me", f.env, api, When{Now: true}))
	if strings.Contains(f.sent(api), "global") || values(f.state(web).Vars)["A"] != "global" {
		t.Fatal(f.sent(api))
	}
	f.boot(api)
	if v := f.at(api, "A"); !v.Overrides || v.AppName != "api" || v.State != Applied || len(v.Apps) != 1 {
		t.Fatalf("%+v", v)
	}
	if v := f.at(0, "A"); len(v.HiddenFor) != 1 || v.HiddenFor[0] != "api" || len(v.Apps) != 1 || v.Apps[0].App != "web" || v.State != Applied {
		t.Fatalf("%+v", v)
	}
	// A change of the hidden global does not reach it, and it cannot undo it.
	before := f.etag(api)
	f.own(0, When{Now: true}, set("A", "global-2", false))
	if f.etag(api) != before {
		t.Fatal("api was disturbed")
	}
	f.ok(f.Report(api, proto.Up{Kind: proto.Rejected, Versions: ids(f.state(web).Vars)}))
	if values(f.state(web).Vars)["A"] != "global-2" {
		t.Fatal("an application undid a value it does not receive")
	}
	if text, _ := f.Export("me", f.env, api); text != "A=own\n" {
		t.Fatal(text)
	}
	if text, _ := f.Export("me", f.env, 0); text != "A=global-2\n" {
		t.Fatal(text)
	}

	// Removing it brings the global back, which needs a restart: Hot is not believed.
	f.want(f.Apply("me", f.env, api, []Change{{Name: "A", Delete: true, Hot: true}}, When{}), fault.Invalid)
	f.own(api, When{Now: true}, Change{Name: "A", Delete: true})
	s := f.state(api)
	if values(s.Vars)["A"] != "global-2" || len(s.Vars) != 1 {
		t.Fatalf("%+v", s)
	}
	// It does not work there: its own value comes back, the global stays for the others.
	f.clock.Advance(time.Minute)
	f.ok(f.Report(api, proto.Up{Kind: proto.Rejected, Versions: ids(s.Vars), Reason: "exit 1"}))
	if values(f.state(api).Vars)["A"] != "own" || values(f.state(web).Vars)["A"] != "global-2" {
		t.Fatal(f.sent(api), f.sent(web))
	}
	if v := f.at(api, "A"); v.State != Refused || v.Reason != "exit 1" {
		t.Fatalf("%+v", v)
	}
}

func TestMoveToAnApplication(t *testing.T) {
	f := setup(t)
	api, web := f.app("api"), f.app("web")
	d := "kept"
	f.own(0, When{Now: true}, Change{Name: "KEY", Value: ptr("secret"), Description: &d}, set("OTHER", "1", false))
	f.boot(api)
	f.boot(web)
	id := f.at(0, "KEY").ID
	before := f.etag(api)
	f.want(f.Move("me", id, api, When{}), fault.Invalid) // web needs a restart to lose it
	f.want(f.Move("me", id, 0, When{}), fault.Invalid)
	f.want(f.Move("me", 999, api, When{}), fault.NotFound)
	f.ok(f.Move("me", id, api, in(time.Hour)))
	if v := f.at(0, "KEY"); v.State != Waiting || !v.Removing {
		t.Fatalf("%+v", v)
	}
	if v := f.at(api, "KEY"); v.State != Applied || v.Description != d || v.Hot {
		t.Fatalf("%+v", v)
	}
	if values(f.state(api).Vars)["KEY"] != "secret" || values(f.state(web).Vars)["KEY"] != "secret" || values(f.state(web).Plan.Vars)["KEY"] != "" {
		t.Fatal("too early")
	}
	f.clock.Set(start.Add(time.Hour))
	f.settle(func() bool { return f.state(web).Plan == nil })
	if f.etag(api) != before {
		t.Fatal("api already had the value: nothing changes for it", f.sent(api))
	}
	if s := f.sent(web); strings.Contains(s, "secret") {
		t.Fatal(s)
	}
	f.boot(web)
	f.boot(api)
	if v := f.at(api, "KEY"); v.State != Applied {
		t.Fatalf("%+v", v)
	}
	// An application that comes later does not even learn the name.
	f.clock.Advance(time.Second)
	if s := f.sent(f.app("late")); strings.Contains(s, "KEY") {
		t.Fatal(s)
	}
	// It lives its own life from here.
	f.own(api, When{Now: true}, set("KEY", "secret-2", false))
	if values(f.state(api).Vars)["KEY"] != "secret-2" {
		t.Fatal(f.sent(api))
	}
	f.ok(f.Report(api, proto.Up{Kind: proto.Rejected, Versions: ids(f.state(api).Vars)[:1]}))
	if f.etag(api) != before {
		t.Fatal("the refused change must bring the moved value back", f.sent(api))
	}
}

func ptr(s string) *string { return &s }

func TestAnotherApplicationCannotDoWithout(t *testing.T) {
	f := setup(t)
	api, web := f.app("api"), f.app("web")
	f.own(0, When{Now: true}, set("KEY", "secret", false))
	f.boot(api)
	f.boot(web)
	f.ok(f.Move("me", f.at(0, "KEY").ID, api, When{Now: true}))
	s := f.state(web)
	if len(s.Vars) != 1 || !s.Vars[0].Gone {
		t.Fatalf("the removal must be there to be refused: %+v", s)
	}
	f.ok(f.Report(web, proto.Up{Kind: proto.Rejected, Versions: ids(s.Vars), Reason: "exit 1"}))
	if values(f.state(web).Vars)["KEY"] != "secret" || values(f.state(api).Vars)["KEY"] != "secret" {
		t.Fatal(f.sent(web), f.sent(api))
	}
	if f.at(0, "KEY").State != Refused {
		t.Fatalf("%+v", f.at(0, "KEY"))
	}
}

func TestMoveToTheGlobals(t *testing.T) {
	f := setup(t)
	api, web := f.app("api"), f.app("web")
	f.own(api, When{Now: true}, set("KEY", "secret", false))
	f.boot(api)
	f.boot(web)
	before := f.etag(api)
	id := f.at(api, "KEY").ID
	f.ok(f.Move("me", id, 0, in(time.Hour)))
	if s := f.state(web); len(s.Vars) != 0 || values(s.Plan.Vars)["KEY"] != "secret" {
		t.Fatalf("%+v", s)
	}
	f.boot(api) // says it has this value: that is no reason to start early
	f.ok(f.CancelPlan("me", f.env, 0))
	if f.at(0, "KEY").ID != 0 || f.at(api, "KEY").State != Applied || f.etag(api) != before {
		t.Fatal("cancelling must leave everything as it was")
	}
	f.clock.Set(start.Add(59*time.Minute + 30*time.Second))
	f.ok(f.Move("me", id, 0, in(time.Hour)))
	f.boot(api)
	f.expect("KEY", Waiting)
	f.clock.Set(start.Add(time.Hour))
	f.settle(func() bool { return f.state(web).Plan == nil })
	if f.etag(api) != before || f.at(api, "KEY").ID != 0 {
		t.Fatal("api keeps the value, from the globals now", f.sent(api))
	}
	if v := f.at(0, "KEY"); v.State != Working || v.Apps[0].State != Applied || v.Apps[1].State != Working {
		t.Fatalf("%+v", v)
	}
	// It breaks web: noted for web alone, there is no older value to go back to.
	f.ok(f.Report(web, proto.Up{Kind: proto.Rejected, Versions: ids(f.state(web).Vars), Reason: "exit 1"}))
	if v := f.at(0, "KEY"); v.State != Refused || v.Reason != "web · exit 1" || v.Apps[0].State != Applied || f.etag(api) != before {
		t.Fatalf("%+v", v)
	}
	// And back.
	f.ok(f.Move("me", f.at(0, "KEY").ID, api, When{Now: true}))
	if f.etag(api) != before || f.at(api, "KEY").State != Applied {
		t.Fatal(f.sent(api))
	}
}

func TestMoveConflicts(t *testing.T) {
	f := setup(t)
	api := f.app("api")
	f.own(0, When{}, set("A", "1", true), set("B", "1", true))
	f.own(api, When{}, set("A", "2", true))
	f.want(f.Move("me", f.at(0, "A").ID, api, When{}), fault.Conflict)
	f.want(f.Move("me", f.at(api, "A").ID, 0, When{}), fault.Conflict)
	f.own(0, in(time.Hour), set("B", "2", false))
	f.want(f.Move("me", f.at(0, "B").ID, api, When{}), fault.Conflict)
	if values(f.state(api).Vars)["A"] != "2" {
		t.Fatal("a refused move must change nothing")
	}
	// Nobody else: no restart, no question about the time.
	f.own(0, When{Now: true}, set("C", "1", false))
	f.boot(api)
	before := f.etag(api)
	f.ok(f.Move("me", f.at(0, "C").ID, api, When{}))
	f.ok(f.Move("me", f.at(api, "C").ID, 0, When{}))
	if f.etag(api) != before || f.at(0, "C").State != Applied || f.at(0, "C").Hot {
		t.Fatalf("%+v", f.at(0, "C"))
	}
	// Moved while planned, then changed in the application: the change stays.
	web := f.app("web")
	f.own(api, When{Now: true}, set("D", "1", false))
	f.ok(f.Move("me", f.at(api, "D").ID, 0, in(time.Hour)))
	f.own(api, When{Now: true}, set("D", "2", false))
	f.ok(f.MovePlan("me", f.env, 0, When{Now: true}))
	if values(f.state(api).Vars)["D"] != "2" || values(f.state(web).Vars)["D"] != "1" {
		t.Fatal(f.sent(api), f.sent(web))
	}
}

func TestImportToAnApplication(t *testing.T) {
	f := setup(t)
	api, web := f.app("api"), f.app("web")
	f.own(0, When{}, set("A", "1", true))
	rows, err := f.Preview(f.env, api, "A=1\nB=2")
	f.ok(err)
	if rows[0].Status != "new" || !rows[0].Overrides || rows[1].Overrides {
		t.Fatalf("%+v", rows)
	}
	n, err := f.Import("me", f.env, api, "A=9\nB=2", []string{"A", "B"}, When{})
	f.ok(err)
	if got := values(f.state(api).Vars); n != 2 || got["A"] != "9" || got["B"] != "2" {
		t.Fatal(got)
	}
	if got := values(f.state(web).Vars); got["A"] != "1" || len(got) != 1 {
		t.Fatal(got)
	}
	if e, _, _ := f.AuditPage(0, "api · B", "Import", 5); len(e) != 1 {
		t.Fatal("the trail must say where")
	}
}
