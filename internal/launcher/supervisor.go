// Package launcher runs an application with the variables of the vault and keeps them current.
package launcher

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"slices"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/DeltaCorporate/braise/internal/clock"
	"github.com/DeltaCorporate/braise/internal/proto"
)

const (
	probeEvery    = time.Second
	probeFailures = 3
	// How often the answer of the application is looked for, in memory: quickly at first.
	ackFast     = 50 * time.Millisecond
	ackSlow     = 2 * time.Second
	ackFastFor  = 5 * time.Second
	exitNoStart = 78 // EX_CONFIG
	exitNoState = 69 // EX_UNAVAILABLE
)

// item is a variable as the application knows it.
type item struct {
	proto.Var
	// Confirmed: the process was started with it, or said it read it.
	Confirmed bool `json:"ok"`
}

// trial watches the application after a change, ready to go back.
type trial struct {
	from     []item // values to go back to
	hot      bool   // the process was not restarted
	boot     bool   // first start of this launcher
	end      time.Time
	limit    time.Time // for the first healthy answer
	healthy  bool
	failures int
}

// supervisor owns the process and takes every decision, in one goroutine.
type supervisor struct {
	cfg   *Config
	clock clock.Clock
	start starter
	probe prober // nil without a health address
	cache *cache
	hot   *hotFile // nil when live changes are off

	mu   sync.Mutex // guards etag, read by the link
	etag string

	mem       memory
	current   []item
	startedAt time.Time
	send      func(proto.Up)

	proc     process
	next     []item // set while the process is stopping for a restart
	trial    *trial
	after    *trial // trial that begins with the next start
	ending   bool   // Docker asked us to stop
	ackSince time.Time

	planCh  <-chan time.Time
	planAt  int64
	stopCh  <-chan time.Time
	trialCh <-chan time.Time
	ackCh   <-chan time.Time
	probeCh chan probed
}

func (s *supervisor) currentEtag() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.etag
}

func (s *supervisor) remember() {
	if err := s.cache.save(s.mem); err != nil {
		slog.Error("the local copy cannot be written: a restart needs the server", "error", err)
	}
}

func (s *supervisor) setState(st *proto.State) {
	s.mem.State = st
	s.mu.Lock()
	s.etag = ""
	if st != nil {
		s.etag = st.Etag()
	}
	s.mu.Unlock()
	// Forget the refusals that no longer matter.
	alive := map[int64]bool{}
	if st != nil {
		for _, v := range st.Vars {
			alive[v.Version] = true
		}
		if st.Plan != nil {
			for _, v := range st.Plan.Vars {
				alive[v.Version] = true
			}
		}
	}
	maps.DeleteFunc(s.mem.Refused, func(v int64, _ string) bool { return !alive[v] })
	s.remember()
}

func (s *supervisor) serverNow() int64 { return s.clock.Now().UnixMilli() + s.mem.OffsetMS }

func find(vars []item, name string) *item {
	for i := range vars {
		if vars[i].Name == name {
			return &vars[i]
		}
	}
	return nil
}

// target is what the application should run with: the state of the server, except for the
// versions that already failed here, for which base keeps its value.
func (s *supervisor) target(base []item) []item {
	var out []item
	if s.mem.State == nil {
		return base
	}
	for _, v := range s.mem.State.Vars {
		if _, refused := s.mem.Refused[v.Version]; refused {
			if old := find(base, v.Name); old != nil {
				out = append(out, *old)
			}
			continue
		}
		out = append(out, item{Var: v})
	}
	return out
}

// probed is the answer of one process: a late one says nothing about the next process.
type probed struct {
	proc process
	err  error
}

type difference struct {
	cold    bool    // something needs a restart
	changed []int64 // versions of the new set that the old one does not have
	any     bool
	flags   bool
}

func compare(from, to []item) difference {
	var d difference
	for _, v := range to {
		old := find(from, v.Name)
		switch {
		case old == nil && v.Gone:
			// Never known, already removed.
		case old == nil || old.Version != v.Version:
			d.any = true
			d.changed = append(d.changed, v.Version)
			d.cold = d.cold || !v.Hot
		case old.Hot != v.Hot:
			d.flags = true
		}
	}
	for _, v := range from {
		if !v.Gone && find(to, v.Name) == nil {
			d.any = true
			d.cold = d.cold || !v.Hot
		}
	}
	return d
}

func versions(vars []item, keep func(item) bool) []int64 {
	out := []int64{}
	for _, v := range vars {
		if keep(v) {
			out = append(out, v.Version)
		}
	}
	return out
}

func (s *supervisor) report(up proto.Up) {
	if s.send != nil {
		s.send(up)
	}
}

// reportAll says everything again. The server may have missed any of it.
func (s *supervisor) reportAll() {
	if s.proc == nil || s.next != nil {
		return
	}
	// A restart on trial is announced once it has proved itself.
	if s.trial == nil || s.trial.hot || s.trial.healthy {
		s.report(proto.Up{Kind: proto.Started, Versions: versions(s.current, func(v item) bool { return v.Confirmed }), At: s.startedAt.UnixMilli() + s.mem.OffsetMS})
		if waiting := versions(s.current, func(v item) bool { return !v.Confirmed }); len(waiting) > 0 {
			s.report(proto.Up{Kind: proto.Delivered, Versions: waiting})
		}
	}
	byReason := map[string][]int64{}
	if s.mem.State != nil {
		for _, v := range s.mem.State.Vars {
			if reason, ok := s.mem.Refused[v.Version]; ok {
				byReason[reason] = append(byReason[reason], v.Version)
			}
		}
	}
	for reason, ids := range byReason {
		s.report(proto.Up{Kind: proto.Rejected, Versions: ids, Reason: reason})
	}
}

// launch starts the process with vars.
func (s *supervisor) launch(vars []item) error {
	vars = slices.Clone(vars)
	for i := range vars {
		vars[i].Confirmed = true
	}
	if s.hot != nil {
		if err := s.hot.write(vars); err != nil {
			return err
		}
	}
	proc, err := s.start(childEnv(vars, s.hot))
	if err != nil {
		return err
	}
	s.proc, s.current, s.startedAt, s.next, s.ackCh = proc, vars, s.clock.Now(), nil, nil
	s.trial, s.after = s.after, nil
	if t := s.trial; t != nil {
		t.end = s.startedAt.Add(s.cfg.Grace)
		t.limit = s.startedAt.Add(s.cfg.HealthTimeout)
		s.tickTrial()
		return nil
	}
	s.settled()
	s.reportAll()
	return nil
}

// settled notes that the current values are good ones.
func (s *supervisor) settled() {
	s.trial, s.trialCh = nil, nil
	s.mem.Good = slices.Clone(s.current)
	s.remember()
}

func (s *supervisor) tickTrial() { s.trialCh = s.clock.After(probeEvery) }

// restart stops the process, then starts it with vars. try is nil when going back.
func (s *supervisor) restart(vars []item, try *trial) {
	s.next, s.after, s.trial, s.trialCh, s.ackCh = vars, try, nil, nil, nil
	if s.next == nil {
		s.next = []item{}
	}
	s.proc.signal(syscall.SIGTERM)
	s.stopCh = s.clock.After(s.cfg.StopTimeout)
}

// apply brings the application to the wanted state, live when it can.
func (s *supervisor) apply() {
	if s.proc == nil || s.next != nil || s.ending {
		return
	}
	if s.trial != nil && !s.trial.hot {
		return // one restart at a time, the end of the trial calls apply again
	}
	want := s.target(s.current)
	d := compare(s.current, want)
	if !d.any {
		if d.flags {
			for i, v := range want {
				if old := find(s.current, v.Name); old != nil {
					want[i].Confirmed = old.Confirmed
				}
			}
			s.current = want
			if s.hot != nil {
				if err := s.hot.write(want); err != nil {
					slog.Error("live values", "error", err)
				}
			}
		}
		return
	}
	from := s.current
	if s.trial != nil {
		from = s.trial.from // still unsure of the previous live change: go back before both
	}
	if d.cold {
		slog.Info("restarting the application", "changes", len(d.changed))
		s.restart(want, &trial{from: from})
		return
	}
	if s.hot == nil {
		s.refuse(d.changed, errHotOff.Error())
		return
	}
	for i, v := range want {
		if old := find(s.current, v.Name); old != nil && old.Version == v.Version {
			want[i].Confirmed = old.Confirmed
		}
	}
	if err := s.hot.write(want); err != nil {
		slog.Error("live values", "error", err)
		s.refuse(d.changed, "Le fichier des valeurs à chaud ne peut pas être écrit.")
		return
	}
	slog.Info("live values updated", "changes", len(d.changed))
	s.current = want
	if s.cfg.HotSignal != 0 {
		s.proc.signal(s.cfg.HotSignal)
	}
	now := s.clock.Now()
	s.trial = &trial{from: from, hot: true, end: now.Add(s.cfg.Grace), healthy: true}
	s.tickTrial()
	s.ackSince = now
	s.ackCh = s.clock.After(ackFast)
	s.report(proto.Up{Kind: proto.Delivered, Versions: d.changed})
}

// refuse remembers versions that do not work here and tells the server.
func (s *supervisor) refuse(ids []int64, reason string) {
	slog.Warn("change refused, going back to the previous values", "changes", len(ids), "reason", reason)
	for _, v := range ids {
		s.mem.Refused[v] = reason
	}
	s.remember()
	s.report(proto.Up{Kind: proto.Rejected, Versions: ids, Reason: reason})
}

// fail ends a trial badly: back to the previous values.
func (s *supervisor) fail(reason string, dead bool) error {
	t := s.trial
	s.trial, s.trialCh, s.ackCh = nil, nil, nil
	s.refuse(compare(t.from, s.current).changed, reason)
	if dead {
		s.proc.kill() // whatever it left behind
		return s.launch(t.from)
	}
	s.restart(t.from, nil)
	return nil
}

// checkTrial runs every second while a change is on trial.
func (s *supervisor) checkTrial(healthError error, asked bool) error {
	t := s.trial
	now := s.clock.Now()
	if asked {
		if healthError == nil {
			first := !t.healthy
			t.healthy, t.failures = true, 0
			if first {
				s.reportAll()
			}
		} else if t.healthy {
			if t.failures++; t.failures >= probeFailures {
				return s.fail("L’application ne répond plus à son adresse de santé.", false)
			}
		} else if !now.Before(t.limit) {
			return s.fail(fmt.Sprintf("L’application n’a pas répondu à son adresse de santé en %d s.", int(s.cfg.HealthTimeout.Seconds())), false)
		}
	}
	if !now.Before(t.end) && (s.probe == nil || t.healthy && t.failures == 0) {
		restarted := !t.hot
		s.settled()
		if restarted {
			slog.Info("the application runs with the new values")
			s.reportAll()
		}
		s.apply() // something may have arrived in the meantime
		return nil
	}
	s.tickTrial()
	return nil
}

// checkAnswer looks at what the application says about the hot file.
func (s *supervisor) checkAnswer() {
	a, ok := s.hot.read()
	if !ok {
		wait := ackSlow
		if s.clock.Now().Sub(s.ackSince) < ackFastFor {
			wait = ackFast
		}
		s.ackCh = s.clock.After(wait)
		return
	}
	s.ackCh = nil
	var confirmed []int64
	refused := map[string][]int64{}
	for i := range s.current {
		v := &s.current[i]
		if !v.Hot || slices.Contains(a.Unused, v.Name) {
			continue
		}
		reason, no := a.Refused[v.Name]
		if no {
			if s.trial != nil {
				if old := find(s.trial.from, v.Name); old != nil && old.Version == v.Version {
					continue // it refuses a value it already had: nothing to go back to
				}
			}
			known := [][]item{s.current}
			if s.trial != nil {
				known = append(known, s.trial.from)
			}
			reason = strings.TrimSpace(scrub(reason, known...))
			if reason == "" {
				reason = "Refusée par l’application."
			}
			refused[reason] = append(refused[reason], v.Version)
			continue
		}
		v.Confirmed = true
		confirmed = append(confirmed, v.Version)
	}
	if len(confirmed) > 0 {
		s.report(proto.Up{Kind: proto.Confirmed, Versions: confirmed})
	}
	if len(refused) == 0 || s.trial == nil || !s.trial.hot {
		if s.trial == nil {
			s.settled()
		}
		return
	}
	// The application is fine, only some values are wrong: put the old ones back in the file.
	from := s.trial.from
	back := slices.Clone(s.current)
	for reason, ids := range refused {
		s.refuse(ids, reason)
		for _, id := range ids {
			for i := range back {
				if back[i].Version != id {
					continue
				}
				if old := find(from, back[i].Name); old != nil {
					back[i] = *old
					back[i].Confirmed = false
				} else {
					back[i].Gone, back[i].Value = true, ""
				}
			}
		}
	}
	s.current = back
	if err := s.hot.write(back); err != nil {
		slog.Error("live values", "error", err)
	}
	if s.cfg.HotSignal != 0 {
		s.proc.signal(s.cfg.HotSignal)
	}
	s.ackSince = s.clock.Now()
	s.ackCh = s.clock.After(ackFast)
	s.report(proto.Up{Kind: proto.Delivered, Versions: versions(back, func(v item) bool { return !v.Confirmed && !v.Gone })})
}

// schedule arms the planned restart, or runs it when its time has passed.
func (s *supervisor) schedule() {
	known := s.planAt
	s.planCh, s.planAt = nil, 0
	if s.mem.State == nil || s.mem.State.Plan == nil {
		return
	}
	at := s.mem.State.Plan.At
	wait := time.Duration(at-s.serverNow()) * time.Millisecond
	if wait > 0 {
		s.planCh, s.planAt = s.clock.After(wait), at
		if at != known {
			slog.Info("restart planned, it no longer needs the server", "at", time.UnixMilli(at).UTC().Format(time.RFC3339))
		}
		return
	}
	s.setState(&proto.State{App: s.mem.State.App, Vars: s.mem.State.Plan.Vars})
}

func (s *supervisor) receive(m message) {
	if m.send != nil {
		s.send = m.send
	}
	if m.down != nil {
		s.mem.OffsetMS = m.down.Now - s.clock.Now().UnixMilli()
		if m.down.State != nil {
			s.setState(m.down.State)
		}
		s.schedule()
	}
	if m.lost {
		slog.Warn("connection lost, the application keeps running")
		s.send = nil
	}
	if m.revoked {
		slog.Error("the token was revoked: the application keeps running, but cannot start again without a new one")
		s.send, s.planCh = nil, nil
		if s.mem.State != nil {
			s.mem.State.Plan = nil
		}
		s.cache.wipe()
		s.cache = nil
	}
}

// boot waits for the first state, or falls back on the local copy.
func (s *supervisor) boot(link <-chan message, stop <-chan syscall.Signal) (int, error) {
	mem, err := s.cache.load()
	if err != nil {
		slog.Warn("local copy", "error", err)
		mem = memory{Refused: map[int64]string{}}
	}
	s.mem = mem
	limit := s.clock.After(s.cfg.BootTimeout)
	fallback := func(why string) (int, error) {
		if s.mem.State == nil {
			return exitNoState, errors.New(why + ", and there is no local copy to start from")
		}
		slog.Warn(why + ": starting from the local copy")
		s.schedule()
		return 0, nil
	}
	s.mu.Lock()
	if s.mem.State != nil {
		s.etag = s.mem.State.Etag()
	}
	s.mu.Unlock()
	for {
		select {
		case m := <-link:
			s.receive(m)
			if m.revoked {
				return exitNoStart, errors.New("the token was revoked: create a new one in the interface")
			}
			if m.unknown {
				return fallback("the server does not know this token")
			}
			if m.down != nil {
				if s.mem.State == nil {
					return exitNoState, errors.New("the server sent no state")
				}
				return 0, nil
			}
		case <-limit:
			return fallback("the server does not answer")
		case sig := <-stop:
			return 128 + int(sig), errors.New("stopped before the application was started")
		}
	}
}

// run supervises the application until it ends, and returns its exit code.
func (s *supervisor) run(ctx context.Context, link <-chan message, sigs <-chan syscall.Signal) (int, error) {
	if code, err := s.boot(link, sigs); err != nil {
		return code, err
	}
	if s.hot != nil {
		defer s.hot.remove()
	}
	first := s.target(s.mem.Good)
	if s.mem.Good != nil && compare(s.mem.Good, first).any {
		s.after = &trial{from: s.mem.Good, boot: true}
	}
	if err := s.launch(first); err != nil {
		return 127, err
	}
	s.probeCh = make(chan probed, 1)
	probing := false
	for {
		select {
		case <-ctx.Done():
			return 0, ctx.Err()

		case m := <-link:
			s.receive(m)
			if m.send != nil {
				s.reportAll()
			}
			s.apply()

		case <-s.planCh:
			slog.Info("planned restart")
			s.schedule()
			s.apply()

		case sig := <-sigs:
			// 0: the terminal already told the application.
			if sig == 0 || sig == syscall.SIGTERM || sig == syscall.SIGINT || sig == syscall.SIGQUIT {
				s.ending = true
			}
			if sig != 0 {
				s.proc.signal(sig)
			}

		case <-s.stopCh:
			s.stopCh = nil
			if s.next != nil {
				slog.Warn("the application did not stop in time, killing it")
				s.proc.kill()
			}

		case e := <-s.proc.done():
			if s.next != nil && !s.ending {
				s.stopCh = nil
				s.proc.kill()
				if err := s.launch(s.next); err != nil {
					return 127, err
				}
				s.apply()
				continue
			}
			t := s.trial
			if t == nil || s.ending || t.boot && e.code == 0 {
				return e.code, nil
			}
			if err := s.fail(fmt.Sprintf("L’application s’est arrêtée avec le code %d.", e.code), true); err != nil {
				return 127, err
			}
			s.apply()

		case <-s.trialCh:
			s.trialCh = nil
			if s.trial == nil {
				continue
			}
			if s.probe == nil {
				if err := s.checkTrial(nil, false); err != nil {
					return 127, err
				}
				continue
			}
			if !probing {
				probing = true
				go func(p process) { s.probeCh <- probed{p, s.probe()} }(s.proc)
			} else {
				s.tickTrial()
			}

		case p := <-s.probeCh:
			probing = false
			if s.trial == nil || s.next != nil {
				continue
			}
			if p.proc != s.proc {
				s.tickTrial()
				continue
			}
			if err := s.checkTrial(p.err, true); err != nil {
				return 127, err
			}

		case <-s.ackCh:
			s.ackCh = nil
			if s.next == nil {
				s.checkAnswer()
			}
		}
	}
}
