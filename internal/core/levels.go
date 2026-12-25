package core

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/DeltaCorporate/braise/internal/fault"
	"github.com/DeltaCorporate/braise/internal/store"
)

// level is where a variable lives: global to an environment, or owned by one application. Each
// level has its own planned restart.
type level struct {
	env, app int64  // app is 0 for the globals
	name     string // of the application
	planAt   sql.NullInt64
}

// owner is the value of variables.app_id.
func (l level) owner() any {
	if l.app == 0 {
		return nil
	}
	return l.app
}

// tag names something of this level in the audit trail.
func (l level) tag(target string) string {
	if l.app == 0 {
		return target
	}
	return l.name + " · " + target
}

func (l level) tags(names []string) []string {
	out := make([]string, len(names))
	for i, n := range names {
		out[i] = l.tag(n)
	}
	return out
}

func (l level) setPlan(tx *sql.Tx, at any) error {
	if l.app != 0 {
		_, err := tx.Exec("UPDATE apps SET plan_at = ? WHERE id = ?", at, l.app)
		return err
	}
	_, err := tx.Exec("UPDATE environments SET plan_at = ? WHERE id = ?", at, l.env)
	return err
}

// level finds one level of an environment. An application of another environment is not found.
func (s *Service) level(q store.Querier, env, app int64) (level, error) {
	l := level{env: env, app: app}
	err := q.QueryRow("SELECT plan_at FROM environments WHERE id = ?", env).Scan(&l.planAt)
	if errors.Is(err, sql.ErrNoRows) {
		return l, errNoEnv
	}
	if err != nil || app == 0 {
		return l, err
	}
	err = q.QueryRow("SELECT name, plan_at FROM apps WHERE id = ? AND env_id = ?", app, env).Scan(&l.name, &l.planAt)
	if errors.Is(err, sql.ErrNoRows) {
		return l, errNoApp
	}
	return l, err
}

// slot is a version of a variable, as a candidate for what an application receives.
type slot struct {
	variable, version int64
	wire              int64 // the number launchers know it by
	own               bool
	known             bool // there is something to say about it
	present           bool // false for a removal
	hot               bool
	at                int64 // when it became active
}

// pair is one name at both levels.
type pair struct {
	name        string
	own, global slot
}

// pick is the rule between the levels: the variable of the application wins over the global one.
// A removal is sent only when nothing else holds the name.
func (p pair) pick() slot {
	switch {
	case p.own.present:
		return p.own
	case p.global.present:
		return p.global
	case p.own.known && (!p.global.known || p.own.at >= p.global.at):
		return p.own
	}
	return p.global
}

// received lists, by name, what an application receives now, and once the restarts planned for
// planAt are done. It is the only place that decides what a token may read: it looks at the
// globals and at the variables of this application, nothing else.
func (s *Service) received(q store.Querier, env, app int64, planAt sql.NullInt64) (now, planned []pair, err error) {
	rows, err := q.Query(`SELECT v.id, v.app_id IS NOT NULL, v.name, v.hot,
			a.id IS NOT NULL, coalesce(a.id, 0), coalesce(a.wire, a.id, 0), a.value IS NOT NULL, coalesce(a.activated_at, 0),
			p.id IS NOT NULL AND CASE WHEN v.app_id IS NULL THEN e.plan_at ELSE me.plan_at END IS ?3, coalesce(p.id, 0), coalesce(p.wire, p.id, 0), p.value IS NOT NULL,
			me.created_at
		FROM variables v JOIN environments e ON e.id = v.env_id JOIN apps me ON me.id = ?2 AND me.env_id = e.id
		LEFT JOIN versions a ON a.id = v.active_version LEFT JOIN versions p ON p.id = v.pending_version
		WHERE v.env_id = ?1 AND (v.app_id IS NULL OR v.app_id = ?2) ORDER BY v.name, v.app_id IS NOT NULL`, env, app, planAt)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	put := func(list []pair, name string, c slot) []pair {
		if len(list) == 0 || list[len(list)-1].name != name {
			list = append(list, pair{name: name})
		}
		if c.own {
			list[len(list)-1].own = c
		} else {
			list[len(list)-1].global = c
		}
		return list
	}
	for rows.Next() {
		var a, p slot
		var name string
		var due bool
		var created int64
		if err := rows.Scan(&a.variable, &a.own, &name, &a.hot, &a.known, &a.version, &a.wire, &a.present, &a.at,
			&due, &p.version, &p.wire, &p.present, &created); err != nil {
			return nil, nil, err
		}
		// The name of a global removed before the application came is none of its business: it may
		// belong to another application by now.
		if !a.own && !a.present && a.at < created {
			a.known = false
		}
		now = put(now, name, a)
		if planAt.Valid && due {
			p.variable, p.own, p.known, p.at = a.variable, a.own, true, 1<<62
			a = p
		}
		planned = put(planned, name, a)
	}
	return now, planned, rows.Err()
}

// ownsPresent tells, in SQL, that application a has its own value for the global variable v.
const ownsPresent = `EXISTS (SELECT 1 FROM variables o JOIN versions r ON r.id = o.active_version
	WHERE o.app_id = a.id AND o.name = v.name AND r.value IS NOT NULL)`

// Move takes a variable from one level to the other: to an application, or to the globals when to
// is 0. The application that had the value sees no change. The others lose it or receive it, live
// or with the planned restart of the globals, as for any other change.
func (s *Service) Move(actor string, id, to int64, when When) error {
	if err := when.check(s.now()); err != nil {
		return err
	}
	var env int64
	err := s.db.Tx(func(tx *sql.Tx) error {
		var v variable
		var owner sql.NullInt64
		var name, description string
		err := tx.QueryRow("SELECT id, env_id, app_id, name, description, hot, active_version, pending_version FROM variables WHERE id = ?", id).
			Scan(&v.id, &env, &owner, &name, &description, &v.hot, &v.active, &v.pending)
		if errors.Is(err, sql.ErrNoRows) {
			return errNoVariable
		}
		if err != nil {
			return err
		}
		if owner.Valid == (to != 0) {
			return fault.New(fault.Invalid, "Choisis entre les variables globales et une application.")
		}
		app := owner.Int64 + to // the application on either side of the move
		mine, err := s.level(tx, env, app)
		if err != nil {
			return err
		}
		globals, err := s.level(tx, env, 0)
		if err != nil {
			return err
		}
		value, present, err := s.value(tx, v.id, v.active)
		if err != nil {
			return err
		}
		if !present {
			return errNoVariable
		}
		if v.pending.Valid {
			return fault.New(fault.Conflict, name+" a déjà un changement en attente. Applique-le ou annule-le d’abord.")
		}
		target, detail := mine, "Globale → "+mine.name
		if to == 0 {
			target, detail = globals, mine.name+" → globale"
		}
		copied, err := s.copyTo(tx, actor, target, v, name, description, value, to == 0)
		if err != nil {
			return err
		}
		// The application already runs with this value, and may have refused it.
		for _, q := range []string{
			`INSERT INTO app_items (app_id, variable_id, version_id, confirmed) SELECT app_id, ?1, version_id, confirmed FROM app_items WHERE variable_id = ?2 AND app_id = ?3
			 ON CONFLICT DO UPDATE SET version_id = excluded.version_id, confirmed = excluded.confirmed`,
			`INSERT INTO rejections (app_id, version_id, reason, at) SELECT app_id, ?4, reason, at FROM rejections WHERE version_id = ?5 AND app_id = ?3`,
		} {
			if _, err := tx.Exec(q, copied.id, v.id, app, copied.pending.Int64, v.active.Int64); err != nil {
				return err
			}
		}
		// Who else is concerned? With nobody, there is nothing to restart.
		others, err := exists(tx, "SELECT 1 FROM apps a, (SELECT ? AS name) v WHERE a.env_id = ? AND a.id <> ? AND a.token_hash IS NOT NULL AND NOT "+ownsPresent, name, env, app)
		if err != nil {
			return err
		}
		live := v.hot || !others
		if err := s.audit(tx, env, actor, "Déplacement", name, detail); err != nil {
			return err
		}
		if to != 0 {
			// The copy is active before the global goes: the application is never without it.
			if err := s.activate(tx, copied.id, copied.pending.Int64, v.hot); err != nil {
				return err
			}
			if _, err := s.change(tx, actor, globals, Change{Name: name, Delete: true, Hot: live}); err != nil {
				return err
			}
		} else if live {
			if err := s.activate(tx, copied.id, copied.pending.Int64, v.hot); err != nil {
				return err
			}
		}
		if !live {
			if err := s.settle(tx, actor, globals, "Déplacement", nil, when); err != nil {
				return err
			}
		}
		return s.bump(tx, env)
	})
	return s.finish(env, err)
}

// copyTo writes the active value of v at another level, as a pending version known to launchers
// under the same number: same number, same value.
func (s *Service) copyTo(tx *sql.Tx, actor string, to level, v variable, name, description, value string, source bool) (variable, error) {
	copied, err := s.load(tx, to, name)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		res, err := tx.Exec("INSERT INTO variables (env_id, app_id, name, changed_at) VALUES (?, ?, ?, ?)", to.env, to.owner(), name, s.now())
		if err != nil {
			return copied, err
		}
		copied.id, _ = res.LastInsertId()
	case err != nil:
		return copied, err
	default:
		_, present, err := s.value(tx, copied.id, copied.active)
		if err != nil {
			return copied, err
		}
		if present || copied.pending.Valid {
			if to.app == 0 {
				return copied, fault.New(fault.Conflict, "Une variable globale s’appelle déjà "+name+".")
			}
			return copied, fault.New(fault.Conflict, fmt.Sprintf("%s a déjà sa propre variable %s.", to.name, name))
		}
	}
	var from any
	if source {
		from = v.id
	}
	res, err := tx.Exec("INSERT INTO versions (variable_id, status, author, created_at, wire, moved_from) SELECT ?, 'pending', ?, ?, coalesce(wire, id), ? FROM versions WHERE id = ?",
		copied.id, actor, s.now(), from, v.active.Int64)
	if err != nil {
		return copied, err
	}
	copied.pending.Valid = true
	copied.pending.Int64, _ = res.LastInsertId()
	if _, err := tx.Exec("UPDATE versions SET value = ? WHERE id = ?", s.db.Vault.Seal(store.VersionContext(copied.id, copied.pending.Int64), []byte(value)), copied.pending.Int64); err != nil {
		return copied, err
	}
	_, err = tx.Exec("UPDATE variables SET pending_version = ?, refused_version = NULL, hot = ?, description = ?, changed_at = ? WHERE id = ?", copied.pending.Int64, v.hot, description, s.now(), copied.id)
	return copied, err
}
