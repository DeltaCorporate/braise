package core

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"errors"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/DeltaCorporate/braise/internal/brand"
	"github.com/DeltaCorporate/braise/internal/fault"
	"github.com/DeltaCorporate/braise/internal/proto"
	"github.com/DeltaCorporate/braise/internal/store"
)

func newToken() (token string, hash []byte) {
	raw := make([]byte, 32)
	rand.Read(raw)
	token = brand.TokenPrefix + base64.RawURLEncoding.EncodeToString(raw)
	return token, tokenHash(token)
}

// A token has 256 random bits: a plain hash is enough, there is nothing to guess.
func tokenHash(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}

func checkApp(q store.Querier, env int64, name string) error {
	if !appName.MatchString(name) {
		return fault.New(fault.Invalid, "Utilise des minuscules, des chiffres et des tirets, 2 à 40 caractères.")
	}
	if ok, err := exists(q, "SELECT 1 FROM environments WHERE id = ?", env); err != nil {
		return err
	} else if !ok {
		return errNoEnv
	}
	if dup, err := exists(q, "SELECT 1 FROM apps WHERE env_id = ? AND name = ?", env, name); err != nil {
		return err
	} else if dup {
		return fault.New(fault.Conflict, "Ce nom est déjà utilisé.")
	}
	return nil
}

// CheckApp tells whether AddApp would accept this name, before a one-time code is spent on it.
func (s *Service) CheckApp(env int64, name string) error { return checkApp(s.db, env, name) }

// AddApp registers an application. The token is returned once and never stored.
func (s *Service) AddApp(actor string, env int64, name string) (id int64, token string, err error) {
	token, hash := newToken()
	err = s.db.Tx(func(tx *sql.Tx) error {
		if err := checkApp(tx, env, name); err != nil {
			return err
		}
		res, err := tx.Exec("INSERT INTO apps (env_id, name, token_hash, token_at, created_at) VALUES (?, ?, ?, ?, ?)", env, name, hash, s.now(), s.now())
		if err != nil {
			return err
		}
		id, _ = res.LastInsertId()
		return s.audit(tx, env, actor, "Création du jeton", name, "")
	})
	if err != nil {
		return 0, "", err
	}
	s.events.Changed(env, false)
	return id, token, nil
}

func (s *Service) app(q store.Querier, id int64) (env int64, name string, err error) {
	err = q.QueryRow("SELECT env_id, name FROM apps WHERE id = ?", id).Scan(&env, &name)
	if errors.Is(err, sql.ErrNoRows) {
		err = errNoApp
	}
	return env, name, err
}

func (s *Service) replaceToken(actor string, id int64, hash []byte, action string) error {
	var env int64
	err := s.db.Tx(func(tx *sql.Tx) error {
		e, name, err := s.app(tx, id)
		if err != nil {
			return err
		}
		env = e
		if _, err := tx.Exec("INSERT OR IGNORE INTO revoked_tokens (hash, revoked_at) SELECT token_hash, ? FROM apps WHERE id = ? AND token_hash IS NOT NULL", s.now(), id); err != nil {
			return err
		}
		if _, err := tx.Exec("UPDATE apps SET token_hash = ?, token_at = ? WHERE id = ?", hash, s.now(), id); err != nil {
			return err
		}
		return s.audit(tx, env, actor, action, name, "")
	})
	if err != nil {
		return err
	}
	s.events.Revoked(id)
	s.events.Changed(env, false)
	return nil
}

// RenewToken replaces the token of an application. The old one stops working at once.
func (s *Service) RenewToken(actor string, id int64) (string, error) {
	token, hash := newToken()
	if err := s.replaceToken(actor, id, hash, "Création du jeton"); err != nil {
		return "", err
	}
	return token, nil
}

// RevokeToken cuts an application off. It keeps running with the values it has.
func (s *Service) RevokeToken(actor string, id int64) error {
	return s.replaceToken(actor, id, nil, "Révocation")
}

// DeleteApp revokes the token and forgets the application, with its own variables.
func (s *Service) DeleteApp(actor string, id int64) error {
	if err := s.RevokeToken(actor, id); err != nil {
		return err
	}
	env, name, err := s.app(s.db, id)
	if err != nil {
		return err
	}
	if _, err := s.db.Exec("DELETE FROM apps WHERE id = ?", id); err != nil {
		return err
	}
	if err := s.audit(s.db, env, actor, "Suppression", name, ""); err != nil {
		return err
	}
	s.reschedule() // its own restart goes with it
	s.events.Changed(env, false)
	return nil
}

// Authenticate finds the application behind a token. Its error says "revoked" or "unknown".
func (s *Service) Authenticate(token string) (app, env int64, err error) {
	if !strings.HasPrefix(token, brand.TokenPrefix) {
		return 0, 0, fault.New(proto.TokenUnknown, "Jeton inconnu.")
	}
	hash := tokenHash(token)
	err = s.db.QueryRow("SELECT id, env_id FROM apps WHERE token_hash = ?", hash).Scan(&app, &env)
	if !errors.Is(err, sql.ErrNoRows) {
		return app, env, err
	}
	revoked, err := exists(s.db, "SELECT 1 FROM revoked_tokens WHERE hash = ?", hash)
	if err != nil {
		return 0, 0, err
	}
	if revoked {
		return 0, 0, fault.New(proto.TokenRevoked, "Jeton révoqué.")
	}
	return 0, 0, fault.New(proto.TokenUnknown, "Jeton inconnu.")
}

// Seen notes a connection or a disconnection.
func (s *Service) Seen(app int64, launcher string, connected bool) error {
	env, name, err := s.app(s.db, app)
	if err != nil {
		return err
	}
	if len(launcher) > 40 {
		launcher = launcher[:40]
	}
	if _, err := s.db.Exec("UPDATE apps SET seen_at = ?, launcher = ? WHERE id = ?", s.now(), clean(launcher, 40), app); err != nil {
		return err
	}
	action := "Déconnexion"
	if connected {
		action = "Connexion"
	}
	if err := s.audit(s.db, env, name, action, name, ""); err != nil {
		return err
	}
	s.events.Changed(env, false)
	return nil
}

// StateFor builds the complete state an application needs, and logs the reading when it is sent:
// the globals and its own variables. The token is checked with the same view of the database: a
// revoked one gets nothing.
func (s *Service) StateFor(app int64, token, etag string) (*proto.State, string, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return nil, "", err
	}
	defer tx.Rollback()
	valid, err := exists(tx, "SELECT 1 FROM apps WHERE id = ? AND token_hash = ?", app, tokenHash(token))
	if err != nil {
		return nil, "", err
	}
	if !valid {
		return nil, "", fault.New(proto.TokenRevoked, "Jeton révoqué.")
	}
	env, name, err := s.app(tx, app)
	if err != nil {
		return nil, "", err
	}
	// The next restart only: the state is sent again once it is done.
	var planAt sql.NullInt64
	if err := tx.QueryRow("SELECT min(plan_at) FROM (SELECT plan_at FROM environments WHERE id = ? UNION ALL SELECT plan_at FROM apps WHERE id = ?)", env, app).Scan(&planAt); err != nil {
		return nil, "", err
	}
	now, planned, err := s.received(tx, env, app, planAt)
	if err != nil {
		return nil, "", err
	}
	state := &proto.State{App: name}
	if state.Vars, err = s.read(tx, now); err != nil {
		return nil, "", err
	}
	if planAt.Valid {
		state.Plan = &proto.Plan{At: planAt.Int64}
		if state.Plan.Vars, err = s.read(tx, planned); err != nil {
			return nil, "", err
		}
	}
	next := state.Etag()
	if next == etag {
		return nil, next, nil
	}
	sent := 0
	for _, v := range state.Vars {
		if !v.Gone {
			sent++
		}
	}
	if err := s.audit(tx, env, name, "Lecture", plural(sent, "variable"), ""); err != nil {
		return nil, "", err
	}
	return state, next, tx.Commit()
}

// read decrypts what an application receives. A global hidden by its own variable is not opened.
func (s *Service) read(q store.Querier, pairs []pair) ([]proto.Var, error) {
	out := []proto.Var{}
	for _, p := range pairs {
		c := p.pick()
		if !c.known {
			continue
		}
		value, present, err := s.value(q, c.variable, sql.NullInt64{Int64: c.version, Valid: true})
		if err != nil {
			return nil, err
		}
		out = append(out, proto.Var{Name: p.name, Value: value, Version: c.wire, Hot: c.hot, Gone: !present})
	}
	return out, nil
}

// clean keeps the printable part of a text that comes from outside.
func clean(text string, limit int) string {
	text = strings.Map(func(r rune) rune {
		if r == utf8.RuneError || !unicode.IsPrint(r) {
			return ' '
		}
		return r
	}, text)
	text = strings.Join(strings.Fields(text), " ")
	if r := []rune(text); len(r) > limit {
		text = string(r[:limit])
	}
	return text
}

// Report records what a launcher says about its application.
func (s *Service) Report(app int64, up proto.Up) error {
	if len(up.Versions) > maxVariables+10 {
		return fault.New(fault.Invalid, "too many versions")
	}
	versions := unique(up.Versions)
	var env int64
	push := false
	err := s.db.Tx(func(tx *sql.Tx) error {
		var name string
		var err error
		if env, name, err = s.app(tx, app); err != nil {
			return err
		}
		// A launcher keeps the time by itself: it may be slightly ahead of the server.
		for _, v := range versions {
			// A value moved from this application is not new to it.
			early, err := exists(tx, `SELECT 1 FROM variables v JOIN versions p ON p.id = v.pending_version WHERE v.env_id = ?1 AND (v.app_id IS NULL OR v.app_id = ?2)
				AND coalesce(p.wire, p.id) = ?3 AND NOT EXISTS (SELECT 1 FROM variables m WHERE m.id = p.moved_from AND m.app_id = ?2)`, env, app, v)
			if err != nil {
				return err
			}
			if early {
				if err := s.promoteDue(tx, env, []int64{0, app}, planTolerance); err != nil {
					return err
				}
				push = true
				break
			}
		}
		if up.Kind == proto.Rejected {
			rolledBack, err := s.reject(tx, app, env, name, versions, up.Reason)
			push = push || rolledBack
			return err
		}
		return s.accept(tx, app, env, name, up, versions)
	})
	if err != nil {
		return err
	}
	if push {
		s.reschedule()
	}
	s.events.Changed(env, push)
	return nil
}

type holder struct {
	variable int64
	name     string
}

// holders finds the variables an application may know a version from: globals and its own. A
// value being moved is at both levels under one number.
func (s *Service) holders(tx *sql.Tx, app, env, wire int64) ([]holder, error) {
	rows, err := tx.Query(`SELECT DISTINCT v.id, v.name FROM versions r JOIN variables v ON v.id = r.variable_id
		WHERE v.env_id = ?1 AND (v.app_id IS NULL OR v.app_id = ?2) AND (r.id = ?3 AND r.wire IS NULL OR r.wire = ?3)`, env, app, wire)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []holder
	for rows.Next() {
		var h holder
		if err := rows.Scan(&h.variable, &h.name); err != nil {
			return nil, err
		}
		out = append(out, h)
	}
	return out, rows.Err()
}

func (s *Service) accept(tx *sql.Tx, app, env int64, name string, up proto.Up, versions []int64) error {
	kind := up.Kind
	switch kind {
	case proto.Started, proto.Delivered, proto.Confirmed:
	default:
		return fault.New(fault.Invalid, "unknown report")
	}
	confirmed := kind != proto.Delivered
	var changed []string
	var kept []int64
	for _, v := range versions {
		held, err := s.holders(tx, app, env, v)
		if err != nil {
			return err
		}
		// Nothing when it comes from elsewhere, or when it was pruned.
		for _, h := range held {
			kept = append(kept, h.variable)
			var before int64
			var sure bool
			err = tx.QueryRow("SELECT version_id, confirmed FROM app_items WHERE app_id = ? AND variable_id = ?", app, h.variable).Scan(&before, &sure)
			if err != nil && !errors.Is(err, sql.ErrNoRows) {
				return err
			}
			if before == v && (sure || !confirmed) {
				continue
			}
			if confirmed && !slices.Contains(changed, h.name) {
				changed = append(changed, h.name)
			}
			if _, err := tx.Exec("INSERT INTO app_items (app_id, variable_id, version_id, confirmed) VALUES (?, ?, ?, ?) ON CONFLICT (app_id, variable_id) DO UPDATE SET version_id = excluded.version_id, confirmed = excluded.confirmed",
				app, h.variable, v, confirmed); err != nil {
				return err
			}
			if confirmed {
				if _, err := tx.Exec("DELETE FROM rejections WHERE app_id = ? AND version_id IN (SELECT id FROM versions WHERE variable_id = ? AND coalesce(wire, id) = ?)", app, h.variable, v); err != nil {
					return err
				}
			}
		}
	}
	if kind == proto.Started {
		// A new process knows nothing else than what it was started with.
		rows, err := tx.Query("SELECT variable_id FROM app_items WHERE app_id = ?", app)
		if err != nil {
			return err
		}
		known, err := column[int64](rows)
		if err != nil {
			return err
		}
		for _, id := range known {
			if !slices.Contains(kept, id) {
				if _, err := tx.Exec("DELETE FROM app_items WHERE app_id = ? AND variable_id = ?", app, id); err != nil {
					return err
				}
			}
		}
		at := s.now()
		if up.At > 0 && up.At < at {
			at = up.At
		}
		if _, err := tx.Exec("UPDATE apps SET started_at = ? WHERE id = ?", at, app); err != nil {
			return err
		}
	}
	return s.auditNames(tx, env, name, "Application", changed, "")
}

// reject handles a change that broke an application. A fresh change is undone, for everyone who
// receives it. An old one is only noted: the launcher keeps its previous value by itself, and the
// other applications are not restarted out of the blue. An application can only undo what it
// receives.
func (s *Service) reject(tx *sql.Tx, app, env int64, name string, versions []int64, reason string) (rolledBack bool, err error) {
	reason = clean(reason, 200)
	if reason == "" {
		reason = "L’application s’est arrêtée."
	}
	now, _, err := s.received(tx, env, app, sql.NullInt64{})
	if err != nil {
		return false, err
	}
	var names []string
	for _, v := range versions {
		var target slot
		var received int64 // the version the interface shows as refused
		for _, p := range now {
			if c := p.pick(); c.known && c.wire == v {
				target, received = c, c.version
				names = append(names, p.name)
				// Its own value was removed and the global one took over: that is what broke it.
				if !c.own && p.own.known && !p.own.present && p.own.at >= c.at {
					target = p.own
				}
				break
			}
		}
		if received == 0 {
			// Replaced in the meantime: make sure nobody goes back to it.
			for _, q := range []string{
				`UPDATE versions SET previous = (SELECT previous FROM versions WHERE id = ?3) WHERE previous = ?3 AND EXISTS (SELECT 1 FROM versions r JOIN variables v ON v.id = r.variable_id
				 WHERE r.id = ?3 AND r.status = 'superseded' AND v.env_id = ?1 AND (v.app_id IS NULL OR v.app_id = ?2))`,
				`UPDATE versions SET status = 'refused', reason = ?4 WHERE id = ?3 AND status = 'superseded'
				 AND variable_id IN (SELECT id FROM variables WHERE env_id = ?1 AND (app_id IS NULL OR app_id = ?2))`,
			} {
				if _, err := tx.Exec(q, env, app, v, reason); err != nil {
					return false, err
				}
			}
			continue
		}
		var previous sql.NullInt64
		var moved bool
		if err := tx.QueryRow("SELECT previous, wire IS NOT NULL FROM versions WHERE id = ?", target.version).Scan(&previous, &moved); err != nil {
			return false, err
		}
		// A moved value works where it comes from: there is no older one to go back to.
		if moved || s.now()-target.at > rollbackWindow.Milliseconds() {
			if _, err := tx.Exec("INSERT INTO rejections (app_id, version_id, reason, at) VALUES (?, ?, ?, ?) ON CONFLICT DO UPDATE SET reason = excluded.reason, at = excluded.at", app, received, reason, s.now()); err != nil {
				return false, err
			}
			continue
		}
		rolledBack = true
		if _, err := tx.Exec("UPDATE versions SET status = 'refused', reason = ? WHERE id = ?", reason, target.version); err != nil {
			return false, err
		}
		if _, err := tx.Exec("UPDATE versions SET status = 'active' WHERE id = ?", previous); err != nil {
			return false, err
		}
		if _, err := tx.Exec("UPDATE variables SET active_version = ?, refused_version = ?, changed_at = ? WHERE id = ?", previous, target.version, s.now(), target.variable); err != nil {
			return false, err
		}
	}
	if err := s.auditNames(tx, env, name, "Refus", names, reason); err != nil {
		return false, err
	}
	if rolledBack {
		return true, s.bump(tx, env)
	}
	return false, nil
}
