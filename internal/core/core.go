// Package core holds the rules: what a change does, when it applies, and what is really applied.
package core

import (
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/DeltaCorporate/braise/internal/brand"
	"github.com/DeltaCorporate/braise/internal/clock"
	"github.com/DeltaCorporate/braise/internal/fault"
	"github.com/DeltaCorporate/braise/internal/store"
)

const (
	maxValue       = 64 * 1024
	maxVariables   = 1000
	maxDescription = 180
	keptVersions   = 20
	// A refusal undoes a change for the whole environment only while the change is fresh.
	rollbackWindow = 10 * time.Minute
	// Launchers may restart a little before the server's own timer.
	planTolerance = time.Minute
)

// DefaultEnvironments are created with every project.
var DefaultEnvironments = []string{"Production", "Préproduction", "Développement"}

// Events tells the outside world what moved. Methods must not block.
type Events interface {
	// Changed is called when something visible in an environment moved. push means that
	// launchers need the new state.
	Changed(env int64, push bool)
	// Revoked is called when an application must be disconnected.
	Revoked(app int64)
	// Connected tells whether an application has an open connection.
	Connected(app int64) bool
}

// Service is the business service.
type Service struct {
	db     *store.DB
	clock  clock.Clock
	events Events

	mu    sync.Mutex
	timer clock.Timer
}

// New returns the service. Call Resume once the events are ready.
func New(db *store.DB, c clock.Clock, events Events) *Service {
	return &Service{db: db, clock: c, events: events}
}

var (
	variableName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]{0,127}$`)
	projectName  = regexp.MustCompile(`^\p{L}[\p{L}\p{N} _.-]{0,29}$`)
	appName      = regexp.MustCompile(`^[a-z][a-z0-9-]{1,39}$`)

	errNoEnv      = fault.New(fault.NotFound, "Environnement introuvable.")
	errNoVariable = fault.New(fault.NotFound, "Variable introuvable.")
	errNoApp      = fault.New(fault.NotFound, "Application introuvable.")
	errNoProject  = fault.New(fault.NotFound, "Projet introuvable.")
	errPast       = fault.New(fault.Invalid, "Choisis une date et une heure futures.")
	errNoWhen     = fault.New(fault.Invalid, "Choisis l’heure du redémarrage.")
	errNoPlan     = fault.New(fault.Conflict, "Aucun redémarrage prévu.")
)

func (s *Service) now() int64 { return s.clock.Now().UnixMilli() }

// Record adds a line to the audit trail. Never pass a value.
func (s *Service) Record(actor, action, target string) error {
	return s.audit(s.db, 0, actor, action, target, "")
}

func (s *Service) audit(q store.Querier, env int64, actor, action, target, detail string) error {
	_, err := q.Exec(`INSERT INTO audit (at, actor, action, target, project, env, detail)
		SELECT ?, ?, ?, ?, coalesce(max(p.name), ''), coalesce(max(e.name), ''), ?
		FROM environments e JOIN projects p ON p.id = e.project_id WHERE e.id = ?`,
		s.now(), actor, action, target, detail, env)
	return err
}

// auditNames writes one line per name, or a single line for a large group.
func (s *Service) auditNames(q store.Querier, env int64, actor, action string, names []string, detail string) error {
	if len(names) > 8 {
		return s.audit(q, env, actor, action, fmt.Sprintf("%d variables", len(names)), detail)
	}
	for _, n := range names {
		if err := s.audit(q, env, actor, action, n, detail); err != nil {
			return err
		}
	}
	return nil
}

func exists(q store.Querier, query string, args ...any) (bool, error) {
	var n int
	err := q.QueryRow("SELECT EXISTS ("+query+")", args...).Scan(&n)
	return n == 1, err
}

// CreateProject creates a project and its three environments.
func (s *Service) CreateProject(actor, name string) (project, env int64, err error) {
	name = strings.TrimSpace(name)
	if !projectName.MatchString(name) {
		return 0, 0, fault.New(fault.Invalid, "Commence le nom par une lettre, 30 caractères au plus.")
	}
	err = s.db.Tx(func(tx *sql.Tx) error {
		if dup, err := exists(tx, "SELECT 1 FROM projects WHERE name = ?", name); err != nil {
			return err
		} else if dup {
			return fault.New(fault.Conflict, "Ce projet existe déjà.")
		}
		res, err := tx.Exec("INSERT INTO projects (name, created_at) VALUES (?, ?)", name, s.now())
		if err != nil {
			return err
		}
		project, _ = res.LastInsertId()
		for i, e := range DefaultEnvironments {
			res, err := tx.Exec("INSERT INTO environments (project_id, name, position) VALUES (?, ?, ?)", project, e, i)
			if err != nil {
				return err
			}
			if i == 0 {
				env, _ = res.LastInsertId()
			}
		}
		return s.audit(tx, env, actor, "Création", name, "")
	})
	if err == nil {
		s.events.Changed(env, false)
	}
	return project, env, err
}

// RenameProject changes the name of a project.
func (s *Service) RenameProject(actor string, id int64, name string) error {
	name = strings.TrimSpace(name)
	if !projectName.MatchString(name) {
		return fault.New(fault.Invalid, "Commence le nom par une lettre, 30 caractères au plus.")
	}
	err := s.db.Tx(func(tx *sql.Tx) error {
		if dup, err := exists(tx, "SELECT 1 FROM projects WHERE name = ? AND id <> ?", name, id); err != nil {
			return err
		} else if dup {
			return fault.New(fault.Conflict, "Ce projet existe déjà.")
		}
		res, err := tx.Exec("UPDATE projects SET name = ? WHERE id = ?", name, id)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return errNoProject
		}
		return s.audit(tx, 0, actor, "Renommage", name, "")
	})
	if err == nil {
		s.events.Changed(0, false)
	}
	return err
}

// DeleteProject removes a project, its values and its tokens. Connected launchers are cut off
// as if their tokens had been revoked.
func (s *Service) DeleteProject(actor string, id int64) error {
	var apps []int64
	err := s.db.Tx(func(tx *sql.Tx) error {
		var name string
		if err := tx.QueryRow("SELECT name FROM projects WHERE id = ?", id).Scan(&name); errors.Is(err, sql.ErrNoRows) {
			return errNoProject
		} else if err != nil {
			return err
		}
		rows, err := tx.Query("SELECT a.id FROM apps a JOIN environments e ON e.id = a.env_id WHERE e.project_id = ?", id)
		if err != nil {
			return err
		}
		if apps, err = column[int64](rows); err != nil {
			return err
		}
		for _, q := range []string{
			`INSERT OR IGNORE INTO revoked_tokens (hash, revoked_at) SELECT a.token_hash, ? FROM apps a
			 JOIN environments e ON e.id = a.env_id WHERE e.project_id = ? AND a.token_hash IS NOT NULL`,
		} {
			if _, err := tx.Exec(q, s.now(), id); err != nil {
				return err
			}
		}
		if _, err := tx.Exec("DELETE FROM projects WHERE id = ?", id); err != nil {
			return err
		}
		return s.audit(tx, 0, actor, "Suppression", name, "")
	})
	if err != nil {
		return err
	}
	for _, a := range apps {
		s.events.Revoked(a)
	}
	s.reschedule()
	s.events.Changed(0, false)
	return nil
}

func column[T any](rows *sql.Rows) ([]T, error) {
	defer rows.Close()
	var out []T
	for rows.Next() {
		var v T
		if err := rows.Scan(&v); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

// Change is one edit asked by the user.
type Change struct {
	Name        string  `json:"name"`
	Value       *string `json:"value"` // nil keeps the current value
	Hot         bool    `json:"hot"`
	Description *string `json:"description"`
	Delete      bool    `json:"delete"`
}

// When tells when the changes that need a restart apply. Zero joins the planned restart.
type When struct {
	Now bool  `json:"now"`
	At  int64 `json:"at"` // Unix milliseconds
}

func (w When) check(now int64) error {
	if !w.Now && w.At != 0 && w.At <= now {
		return errPast
	}
	if w.At > now+366*24*time.Hour.Milliseconds() {
		return fault.New(fault.Invalid, "Choisis une date dans l’année qui vient.")
	}
	return nil
}

func checkChange(c Change) error {
	if !variableName.MatchString(c.Name) {
		return fault.New(fault.Invalid, "Nom invalide. Utilise des lettres, des chiffres et _, sans commencer par un chiffre.")
	}
	if strings.HasPrefix(strings.ToUpper(c.Name), brand.EnvPrefix) {
		return fault.New(fault.Invalid, c.Name+" : les noms en "+brand.EnvPrefix+" sont réservés au lanceur.")
	}
	if c.Value != nil && (len(*c.Value) > maxValue || strings.ContainsRune(*c.Value, 0)) {
		return fault.New(fault.Invalid, c.Name+" : valeur trop longue ou illisible.")
	}
	if c.Description != nil && utf8.RuneCountInString(*c.Description) > maxDescription {
		return fault.New(fault.Invalid, "Description trop longue, 180 caractères au plus.")
	}
	return nil
}

type variable struct {
	id              int64
	hot             bool
	active, pending sql.NullInt64
}

// Apply saves changes to the variables of one application, or to the globals when app is 0. Live
// ones start at once, the others with the planned restart of that level.
func (s *Service) Apply(actor string, env, app int64, changes []Change, when When) error {
	return s.apply(actor, env, app, changes, when, "Modification")
}

func (s *Service) apply(actor string, env, app int64, changes []Change, when When, action string) error {
	if len(changes) == 0 {
		return fault.New(fault.Invalid, "Aucun changement à enregistrer.")
	}
	seen := map[string]bool{}
	for _, c := range changes {
		if err := checkChange(c); err != nil {
			return err
		}
		if seen[c.Name] {
			return fault.New(fault.Invalid, c.Name+" apparaît deux fois.")
		}
		seen[c.Name] = true
	}
	if err := when.check(s.now()); err != nil {
		return err
	}
	err := s.db.Tx(func(tx *sql.Tx) error {
		l, err := s.level(tx, env, app)
		if err != nil {
			return err
		}
		var live, planned []string
		for _, c := range changes {
			outcome, err := s.change(tx, actor, l, c)
			if err != nil {
				return err
			}
			switch outcome {
			case changedLive:
				live = append(live, c.Name)
			case changedLater:
				planned = append(planned, c.Name)
			}
		}
		var count int
		if err := tx.QueryRow("SELECT count(*) FROM variables v JOIN versions a ON a.id = v.active_version WHERE v.env_id = ? AND a.value IS NOT NULL", env).Scan(&count); err != nil {
			return err
		}
		if count+len(planned) > maxVariables {
			return fault.New(fault.Invalid, "Trop de variables dans cet environnement.")
		}
		if err := s.auditNames(tx, env, actor, action, l.tags(live), ""); err != nil {
			return err
		}
		if len(planned) > 0 {
			if err := s.settle(tx, actor, l, action, planned, when); err != nil {
				return err
			}
		} else if err := s.dropEmptyPlan(tx, l); err != nil {
			return err
		}
		return s.bump(tx, env)
	})
	return s.finish(env, err)
}

// settle decides when the changes that just became pending apply.
func (s *Service) settle(tx *sql.Tx, actor string, l level, action string, names []string, when When) error {
	switch {
	case when.Now:
		if err := s.auditNames(tx, l.env, actor, action, l.tags(names), ""); err != nil {
			return err
		}
		return s.promote(tx, l)
	case when.At == 0 && !l.planAt.Valid:
		return errNoWhen
	case when.At != 0:
		if err := l.setPlan(tx, when.At); err != nil {
			return err
		}
	}
	return s.auditNames(tx, l.env, actor, "Planification", l.tags(names), "")
}

func (s *Service) finish(env int64, err error) error {
	if err != nil {
		return err
	}
	s.reschedule()
	s.events.Changed(env, true)
	return nil
}

func (s *Service) bump(tx *sql.Tx, env int64) error {
	_, err := tx.Exec("UPDATE environments SET revision = revision + 1 WHERE id = ?", env)
	return err
}

// dropEmptyPlan forgets a restart that has nothing left to apply.
func (s *Service) dropEmptyPlan(tx *sql.Tx, l level) error {
	left, err := exists(tx, "SELECT 1 FROM variables WHERE env_id = ? AND app_id IS ? AND pending_version IS NOT NULL", l.env, l.owner())
	if err != nil || left {
		return err
	}
	return l.setPlan(tx, nil)
}

type outcome int

const (
	unchanged outcome = iota
	changedLive
	changedLater
)

func (s *Service) load(tx *sql.Tx, l level, name string) (variable, error) {
	var v variable
	err := tx.QueryRow("SELECT id, hot, active_version, pending_version FROM variables WHERE env_id = ? AND app_id IS ? AND name = ?", l.env, l.owner(), name).
		Scan(&v.id, &v.hot, &v.active, &v.pending)
	return v, err
}

func (s *Service) change(tx *sql.Tx, actor string, l level, c Change) (outcome, error) {
	now := s.now()
	v, err := s.load(tx, l, c.Name)
	if errors.Is(err, sql.ErrNoRows) {
		if c.Delete {
			return 0, errNoVariable
		}
		res, err := tx.Exec("INSERT INTO variables (env_id, app_id, name, hot, changed_at) VALUES (?, ?, ?, ?, ?)", l.env, l.owner(), c.Name, c.Hot, now)
		if err != nil {
			return 0, err
		}
		v = variable{hot: c.Hot}
		v.id, _ = res.LastInsertId()
	} else if err != nil {
		return 0, err
	}
	if c.Description != nil {
		if _, err := tx.Exec("UPDATE variables SET description = ? WHERE id = ?", strings.TrimSpace(*c.Description), v.id); err != nil {
			return 0, err
		}
	}
	current, present, err := s.value(tx, v.id, v.active)
	if err != nil {
		return 0, err
	}
	if c.Delete && l.app != 0 {
		// The global value of the same name takes over: it applies the way it always does.
		err := tx.QueryRow("SELECT v.hot FROM variables v JOIN versions a ON a.id = v.active_version WHERE v.env_id = ? AND v.app_id IS NULL AND v.name = ? AND a.value IS NOT NULL", l.env, c.Name).Scan(&c.Hot)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return 0, err
		}
	}
	if c.Value == nil && !c.Delete {
		if !present {
			return 0, fault.New(fault.Invalid, c.Name+" : indique une valeur.")
		}
		// Only the type or the description moves.
		_, err := tx.Exec("UPDATE variables SET hot = ? WHERE id = ?", c.Hot, v.id)
		return unchanged, err
	}
	if v.pending.Valid {
		if err := s.dropPending(tx, v); err != nil {
			return 0, err
		}
	}
	if _, err := tx.Exec("UPDATE variables SET refused_version = NULL, changed_at = ? WHERE id = ?", now, v.id); err != nil {
		return 0, err
	}
	if c.Delete && !present || !c.Delete && present && *c.Value == current {
		if !c.Delete {
			_, err = tx.Exec("UPDATE variables SET hot = ? WHERE id = ?", c.Hot, v.id)
		}
		return unchanged, err
	}
	res, err := tx.Exec("INSERT INTO versions (variable_id, status, author, created_at) VALUES (?, 'pending', ?, ?)", v.id, actor, now)
	if err != nil {
		return 0, err
	}
	version, _ := res.LastInsertId()
	if !c.Delete {
		if _, err := tx.Exec("UPDATE versions SET value = ? WHERE id = ?", s.db.Vault.Seal(store.VersionContext(v.id, version), []byte(*c.Value)), version); err != nil {
			return 0, err
		}
	}
	if c.Hot {
		return changedLive, s.activate(tx, v.id, version, true)
	}
	_, err = tx.Exec("UPDATE variables SET pending_version = ? WHERE id = ?", version, v.id)
	return changedLater, err
}

func (s *Service) dropPending(tx *sql.Tx, v variable) error {
	if _, err := tx.Exec("UPDATE variables SET pending_version = NULL WHERE id = ?", v.id); err != nil {
		return err
	}
	_, err := tx.Exec("UPDATE versions SET status = 'cancelled' WHERE id = ?", v.pending.Int64)
	return err
}

// value decrypts a version. present is false when there is none or when it is a removal.
func (s *Service) value(q store.Querier, variableID int64, version sql.NullInt64) (value string, present bool, err error) {
	if !version.Valid {
		return "", false, nil
	}
	var sealed []byte
	if err := q.QueryRow("SELECT value FROM versions WHERE id = ? AND variable_id = ?", version.Int64, variableID).Scan(&sealed); err != nil {
		return "", false, err
	}
	if sealed == nil {
		return "", false, nil
	}
	plain, err := s.db.Vault.Open(store.VersionContext(variableID, version.Int64), sealed)
	return string(plain), err == nil, err
}

func (s *Service) activate(tx *sql.Tx, variableID, version int64, hot bool) error {
	now := s.now()
	for _, step := range []struct {
		query string
		args  []any
	}{
		{"UPDATE versions SET status = 'superseded' WHERE id = (SELECT active_version FROM variables WHERE id = ?)", []any{variableID}},
		{"UPDATE versions SET status = 'active', activated_at = ?, previous = (SELECT active_version FROM variables WHERE id = ?) WHERE id = ?", []any{now, variableID, version}},
		{"UPDATE variables SET active_version = ?, pending_version = NULL, refused_version = NULL, hot = ?, changed_at = ? WHERE id = ?", []any{version, hot, now, variableID}},
		// Old values are still secrets: keep a short history only.
		{`DELETE FROM versions WHERE variable_id = ?1 AND id NOT IN (SELECT id FROM versions WHERE variable_id = ?1 ORDER BY id DESC LIMIT ?2)
		  AND id NOT IN (SELECT previous FROM versions WHERE id = ?3 AND previous IS NOT NULL) AND id <> ?3`, []any{variableID, keptVersions, version}},
		// A moved value has arrived: its application now takes it from here, unless it changed there.
		{`DELETE FROM variables WHERE id = (SELECT moved_from FROM versions WHERE id = ?1) AND pending_version IS NULL
		  AND (SELECT coalesce(wire, id) FROM versions WHERE id = variables.active_version) = (SELECT wire FROM versions WHERE id = ?1)`, []any{version}},
	} {
		if _, err := tx.Exec(step.query, step.args...); err != nil {
			return err
		}
	}
	return nil
}

// promote activates everything that was waiting for the restart.
func (s *Service) promote(tx *sql.Tx, l level) error {
	rows, err := tx.Query("SELECT id, pending_version FROM variables WHERE env_id = ? AND app_id IS ? AND pending_version IS NOT NULL", l.env, l.owner())
	if err != nil {
		return err
	}
	var todo [][2]int64
	for rows.Next() {
		var p [2]int64
		if err := rows.Scan(&p[0], &p[1]); err != nil {
			rows.Close()
			return err
		}
		todo = append(todo, p)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	for _, p := range todo {
		if err := s.activate(tx, p[0], p[1], false); err != nil {
			return err
		}
	}
	return l.setPlan(tx, nil)
}

// MovePlan changes the time of the planned restart of a level, or starts it now.
func (s *Service) MovePlan(actor string, env, app int64, when When) error {
	if err := when.check(s.now()); err != nil {
		return err
	}
	if !when.Now && when.At == 0 {
		return errNoWhen
	}
	err := s.db.Tx(func(tx *sql.Tx) error {
		l, err := s.level(tx, env, app)
		if err != nil {
			return err
		}
		if !l.planAt.Valid {
			return errNoPlan
		}
		if when.Now {
			if err := s.audit(tx, env, actor, "Redémarrage", l.tag("Maintenant"), ""); err != nil {
				return err
			}
			if err := s.promote(tx, l); err != nil {
				return err
			}
			return s.bump(tx, env)
		}
		if err := l.setPlan(tx, when.At); err != nil {
			return err
		}
		if err := s.audit(tx, env, actor, "Report", l.tag("Redémarrage"), ""); err != nil {
			return err
		}
		return s.bump(tx, env)
	})
	return s.finish(env, err)
}

// CancelPlan drops the planned restart of a level and the changes that were waiting for it.
func (s *Service) CancelPlan(actor string, env, app int64) error {
	err := s.db.Tx(func(tx *sql.Tx) error {
		l, err := s.level(tx, env, app)
		if err != nil {
			return err
		}
		rows, err := tx.Query("SELECT name FROM variables WHERE env_id = ? AND app_id IS ? AND pending_version IS NOT NULL ORDER BY name", env, l.owner())
		if err != nil {
			return err
		}
		names, err := column[string](rows)
		if err != nil {
			return err
		}
		if len(names) == 0 {
			return errNoPlan
		}
		for _, q := range []string{
			"UPDATE versions SET status = 'cancelled' WHERE id IN (SELECT pending_version FROM variables WHERE env_id = ? AND app_id IS ?)",
			"UPDATE variables SET pending_version = NULL WHERE env_id = ? AND app_id IS ?",
		} {
			if _, err := tx.Exec(q, env, l.owner()); err != nil {
				return err
			}
		}
		if err := l.setPlan(tx, nil); err != nil {
			return err
		}
		if err := s.auditNames(tx, env, actor, "Annulation", l.tags(names), ""); err != nil {
			return err
		}
		return s.bump(tx, env)
	})
	return s.finish(env, err)
}

// Resume applies the restarts whose time passed while the server was down, and arms the next one.
func (s *Service) Resume() error { return s.runDue() }

// runDue runs every restart whose time has come. Those of one environment go together, so that
// an application concerned twice restarts once.
func (s *Service) runDue() error {
	rows, err := s.db.Query("SELECT id FROM environments WHERE plan_at <= ?1 UNION SELECT env_id FROM apps WHERE plan_at <= ?1", s.now())
	if err != nil {
		return err
	}
	due, err := column[int64](rows)
	if err != nil {
		return err
	}
	for _, env := range due {
		err := s.db.Tx(func(tx *sql.Tx) error {
			rows, err := tx.Query("SELECT 0 UNION ALL SELECT id FROM apps WHERE env_id = ? AND plan_at IS NOT NULL", env)
			if err != nil {
				return err
			}
			apps, err := column[int64](rows)
			if err != nil {
				return err
			}
			return s.promoteDue(tx, env, apps, 0)
		})
		if err != nil {
			return err
		}
		s.events.Changed(env, true)
	}
	s.reschedule()
	return nil
}

// promoteDue runs the plans of these levels whose time is reached, give or take the tolerance.
func (s *Service) promoteDue(tx *sql.Tx, env int64, apps []int64, tolerance time.Duration) error {
	for _, app := range apps {
		l, err := s.level(tx, env, app)
		if err != nil {
			return err
		}
		if !l.planAt.Valid || l.planAt.Int64 > s.now()+tolerance.Milliseconds() {
			continue
		}
		if err := s.audit(tx, env, brand.Name, "Redémarrage", l.tag("Heure prévue"), ""); err != nil {
			return err
		}
		if err := s.promote(tx, l); err != nil {
			return err
		}
	}
	return s.bump(tx, env)
}

// reschedule arms one timer for the next planned restart, all environments together.
func (s *Service) reschedule() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.timer != nil {
		s.timer.Stop()
		s.timer = nil
	}
	var next sql.NullInt64
	if err := s.db.QueryRow("SELECT min(plan_at) FROM (SELECT plan_at FROM environments UNION ALL SELECT plan_at FROM apps)").Scan(&next); err != nil {
		slog.Error("cannot read the next restart", "error", err)
		return
	}
	if !next.Valid {
		return
	}
	wait := time.UnixMilli(next.Int64).Sub(s.clock.Now())
	s.timer = s.clock.AfterFunc(max(wait, time.Millisecond), func() {
		if err := s.runDue(); err != nil {
			slog.Error("planned restart", "error", err)
		}
	})
}

// Close stops the timer.
func (s *Service) Close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.timer != nil {
		s.timer.Stop()
	}
}

func unique(ids []int64) []int64 {
	ids = slices.Clone(ids)
	slices.Sort(ids)
	return slices.Compact(ids)
}
