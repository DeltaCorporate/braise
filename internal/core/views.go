package core

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/DeltaCorporate/braise/internal/envfile"
	"github.com/DeltaCorporate/braise/internal/fault"
)

// States of a variable.
const (
	Applied   = "applied"   // every application uses it
	Waiting   = "waiting"   // planned with the next restart
	Working   = "working"   // sent, not confirmed yet
	Refused   = "refused"   // undone, see the reason
	Delivered = "delivered" // in the hot file, the application did not say it read it
	Saved     = "saved"     // no application to use it
)

// AppStatus tells what one application does with one variable.
type AppStatus struct {
	App    string `json:"app"`
	State  string `json:"state"` // applied, delivered, working, refused
	Online bool   `json:"online"`
	Reason string `json:"reason,omitempty"`
}

// Variable is a line of the table. It never holds the value.
type Variable struct {
	ID          int64       `json:"id"`
	App         int64       `json:"app"` // the application it belongs to, 0 for a global one
	AppName     string      `json:"appName,omitempty"`
	Overrides   bool        `json:"overrides,omitempty"` // a global one has the same name
	HiddenFor   []string    `json:"hiddenFor,omitempty"` // applications that have their own
	Name        string      `json:"name"`
	Description string      `json:"description"`
	Hot         bool        `json:"hot"`
	State       string      `json:"state"`
	Reason      string      `json:"reason,omitempty"`
	Removing    bool        `json:"removing,omitempty"` // the pending change is a removal
	HasValue    bool        `json:"hasValue"`
	ChangedAt   int64       `json:"changedAt"`
	Apps        []AppStatus `json:"apps"`
}

// App is an application as shown in the interface.
type App struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	Connected bool   `json:"connected"`
	Revoked   bool   `json:"revoked"`
	SeenAt    int64  `json:"seenAt"`
	StartedAt int64  `json:"startedAt"`
	TokenAt   int64  `json:"tokenAt"`
	Launcher  string `json:"launcher"`
	Applied   int    `json:"applied"`
	Delivered int    `json:"delivered"`
	Working   int    `json:"working"`
	Refused   int    `json:"refused"`
	Waiting   int    `json:"waiting"`
	Own       int    `json:"own"`              // variables of its own
	PlanAt    int64  `json:"planAt,omitempty"` // restart planned for them
	Pending   int    `json:"pending"`          // how many wait for it
}

// Environment is everything the project page shows.
type Environment struct {
	ID        int64      `json:"id"`
	Name      string     `json:"name"`
	ProjectID int64      `json:"projectId"`
	Project   string     `json:"project"`
	PlanAt    int64      `json:"planAt,omitempty"`
	Variables []Variable `json:"variables"`
	Apps      []App      `json:"apps"`
}

// EnvSummary is an environment on the home page.
type EnvSummary struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	PlanAt    int64  `json:"planAt,omitempty"` // of the globals, each application has its own
	Pending   int    `json:"pending"`          // globals waiting for it
	Variables int    `json:"variables"`
	Apps      []App  `json:"apps"`
	Refused   []struct {
		ID     int64  `json:"id"`
		Name   string `json:"name"`
		App    string `json:"app,omitempty"`
		Reason string `json:"reason"`
	} `json:"refused"`
}

// Project is a project and its environments.
type Project struct {
	ID           int64        `json:"id"`
	Name         string       `json:"name"`
	Environments []EnvSummary `json:"environments"`
}

func plural(n int, word string) string {
	if n > 1 {
		word += "s"
	}
	return fmt.Sprintf("%d %s", n, word)
}

// Overview lists every project.
func (s *Service) Overview() ([]Project, error) {
	rows, err := s.db.Query("SELECT p.id, p.name, e.id FROM projects p JOIN environments e ON e.project_id = p.id ORDER BY p.id, e.position")
	if err != nil {
		return nil, err
	}
	type pair struct {
		project int64
		name    string
		env     int64
	}
	var pairs []pair
	for rows.Next() {
		var p pair
		if err := rows.Scan(&p.project, &p.name, &p.env); err != nil {
			rows.Close()
			return nil, err
		}
		pairs = append(pairs, p)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	out := []Project{}
	for _, p := range pairs {
		if len(out) == 0 || out[len(out)-1].ID != p.project {
			out = append(out, Project{ID: p.project, Name: p.name})
		}
		env, err := s.Environment(p.env)
		if err != nil {
			return nil, err
		}
		sum := EnvSummary{ID: env.ID, Name: env.Name, PlanAt: env.PlanAt, Apps: env.Apps, Variables: len(env.Variables)}
		for _, v := range env.Variables {
			switch v.State {
			case Waiting:
				if v.App == 0 {
					sum.Pending++
				}
			case Refused:
				sum.Refused = append(sum.Refused, struct {
					ID     int64  `json:"id"`
					Name   string `json:"name"`
					App    string `json:"app,omitempty"`
					Reason string `json:"reason"`
				}{v.ID, v.Name, v.AppName, v.Reason})
			}
		}
		last := &out[len(out)-1]
		last.Environments = append(last.Environments, sum)
	}
	return out, nil
}

type item struct {
	version   int64
	confirmed bool
}

// Environment describes one environment and works out what is really applied.
func (s *Service) Environment(id int64) (*Environment, error) {
	env := &Environment{ID: id, Variables: []Variable{}, Apps: []App{}}
	var planAt sql.NullInt64
	err := s.db.QueryRow("SELECT e.name, p.id, p.name, e.plan_at FROM environments e JOIN projects p ON p.id = e.project_id WHERE e.id = ?", id).
		Scan(&env.Name, &env.ProjectID, &env.Project, &planAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, errNoEnv
	}
	if err != nil {
		return nil, err
	}
	env.PlanAt = planAt.Int64

	rows, err := s.db.Query("SELECT id, name, token_hash IS NULL, coalesce(seen_at, 0), coalesce(started_at, 0), token_at, launcher, coalesce(plan_at, 0) FROM apps WHERE env_id = ? ORDER BY id", id)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var a App
		if err := rows.Scan(&a.ID, &a.Name, &a.Revoked, &a.SeenAt, &a.StartedAt, &a.TokenAt, &a.Launcher, &a.PlanAt); err != nil {
			rows.Close()
			return nil, err
		}
		a.Connected = s.events.Connected(a.ID)
		env.Apps = append(env.Apps, a)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}

	items := map[[2]int64]item{}
	rows, err = s.db.Query("SELECT i.app_id, i.variable_id, i.version_id, i.confirmed FROM app_items i JOIN apps a ON a.id = i.app_id WHERE a.env_id = ?", id)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var app, variableID int64
		var i item
		if err := rows.Scan(&app, &variableID, &i.version, &i.confirmed); err != nil {
			rows.Close()
			return nil, err
		}
		items[[2]int64{app, variableID}] = i
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}

	refusals := map[[2]int64]string{}
	rows, err = s.db.Query("SELECT r.app_id, r.version_id, r.reason FROM rejections r JOIN apps a ON a.id = r.app_id WHERE a.env_id = ?", id)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var app, version int64
		var reason string
		if err := rows.Scan(&app, &version, &reason); err != nil {
			rows.Close()
			return nil, err
		}
		refusals[[2]int64{app, version}] = reason
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}

	own := map[string]map[int64]bool{} // by name, the applications that have their own value
	global := map[string]bool{}
	rows, err = s.db.Query("SELECT coalesce(v.app_id, 0), v.name FROM variables v JOIN versions a ON a.id = v.active_version WHERE v.env_id = ? AND a.value IS NOT NULL", id)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var app int64
		var name string
		if err := rows.Scan(&app, &name); err != nil {
			rows.Close()
			return nil, err
		}
		switch {
		case app == 0:
			global[name] = true
		case own[name] == nil:
			own[name] = map[int64]bool{app: true}
		default:
			own[name][app] = true
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}

	rows, err = s.db.Query(`SELECT v.id, coalesce(v.app_id, 0), v.name, v.description, v.hot, v.changed_at, coalesce(v.active_version, 0), coalesce(a.wire, a.id, 0), a.value IS NOT NULL,
		v.pending_version IS NOT NULL, v.pending_version IS NOT NULL AND p.value IS NULL, v.refused_version IS NOT NULL, coalesce(r.reason, '')
		FROM variables v LEFT JOIN versions a ON a.id = v.active_version LEFT JOIN versions p ON p.id = v.pending_version LEFT JOIN versions r ON r.id = v.refused_version
		WHERE v.env_id = ? AND (a.value IS NOT NULL OR v.pending_version IS NOT NULL OR v.refused_version IS NOT NULL)
		ORDER BY v.changed_at DESC, v.name`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		v := Variable{Apps: []AppStatus{}}
		var active, wire int64
		var pending, refused bool
		var reason string
		if err := rows.Scan(&v.ID, &v.App, &v.Name, &v.Description, &v.Hot, &v.ChangedAt, &active, &wire, &v.HasValue, &pending, &v.Removing, &refused, &reason); err != nil {
			return nil, err
		}
		if pending {
			v.Hot = false // what the change will make of it
		}
		worst := Saved
		rank := map[string]int{Saved: 0, Applied: 1, Delivered: 2, Working: 3, Refused: 4}
		for i := range env.Apps {
			a := &env.Apps[i]
			if v.App == a.ID {
				v.AppName, v.Overrides = a.Name, global[v.Name]
				a.Own++
				if pending {
					a.Pending++
				}
			}
			if v.App != 0 && v.App != a.ID {
				continue
			}
			if v.App == 0 && own[v.Name][a.ID] {
				v.HiddenFor = append(v.HiddenFor, a.Name)
				continue
			}
			if a.Revoked || !v.HasValue {
				continue
			}
			status := AppStatus{App: a.Name, Online: a.Connected, State: Working}
			it := items[[2]int64{a.ID, v.ID}]
			why, no := refusals[[2]int64{a.ID, active}]
			switch {
			case no:
				status.State, status.Reason = Refused, why
				a.Refused++
			case it.version == wire && it.confirmed:
				status.State = Applied
				a.Applied++
			case it.version == wire:
				status.State = Delivered
				a.Delivered++
			default:
				a.Working++
			}
			if pending {
				a.Waiting++
			}
			if rank[status.State] > rank[worst] {
				worst = status.State
			}
			if status.State == Refused {
				v.Reason = a.Name + " · " + why
			}
			v.Apps = append(v.Apps, status)
		}
		switch {
		case pending:
			v.State = Waiting
		case refused:
			v.State, v.Reason = Refused, reason
		default:
			v.State = worst
		}
		env.Variables = append(env.Variables, v)
	}
	return env, rows.Err()
}

// Revealed is the readable content of a variable.
type Revealed struct {
	Name      string  `json:"name"`
	Active    *string `json:"active"`
	Pending   *string `json:"pending"`
	PlanAt    int64   `json:"planAt,omitempty"`
	Other     *string `json:"other,omitempty"`
	OtherGone bool    `json:"otherGone,omitempty"`
}

// Reveal reads a value for the user, with an older version when other is not zero. The caller
// has just checked the second factor.
func (s *Service) Reveal(actor string, id, other int64) (*Revealed, error) {
	out := &Revealed{}
	err := s.db.Tx(func(tx *sql.Tx) error {
		var v variable
		var env int64
		var owner level
		var planAt sql.NullInt64
		err := tx.QueryRow(`SELECT v.id, v.name, v.active_version, v.pending_version, e.id, CASE WHEN v.app_id IS NULL THEN e.plan_at ELSE a.plan_at END, coalesce(a.name, '')
			FROM variables v JOIN environments e ON e.id = v.env_id LEFT JOIN apps a ON a.id = v.app_id WHERE v.id = ?`, id).
			Scan(&v.id, &out.Name, &v.active, &v.pending, &env, &planAt, &owner.name)
		if errors.Is(err, sql.ErrNoRows) {
			return errNoVariable
		}
		if err != nil {
			return err
		}
		out.PlanAt = planAt.Int64
		read := func(version sql.NullInt64) (*string, error) {
			value, present, err := s.value(tx, v.id, version)
			if err != nil || !present {
				return nil, err
			}
			return &value, nil
		}
		if out.Active, err = read(v.active); err != nil {
			return err
		}
		if out.Pending, err = read(v.pending); err != nil {
			return err
		}
		if other != 0 {
			out.Other, err = read(sql.NullInt64{Int64: other, Valid: true})
			if errors.Is(err, sql.ErrNoRows) {
				return fault.New(fault.NotFound, "Version introuvable.")
			}
			if err != nil {
				return err
			}
			out.OtherGone = out.Other == nil
		}
		if owner.name != "" {
			owner.app = -1 // named, that is all tag needs
		}
		return s.audit(tx, env, actor, "Lecture", owner.tag(out.Name), "")
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// Version is one line of a variable's history.
type Version struct {
	ID        int64  `json:"id"`
	Status    string `json:"status"`
	Reason    string `json:"reason,omitempty"`
	Author    string `json:"author"`
	CreatedAt int64  `json:"createdAt"`
	Removal   bool   `json:"removal,omitempty"`
}

// History lists the versions of a variable, newest first.
func (s *Service) History(id int64) ([]Version, error) {
	if ok, err := exists(s.db, "SELECT 1 FROM variables WHERE id = ?", id); err != nil {
		return nil, err
	} else if !ok {
		return nil, errNoVariable
	}
	rows, err := s.db.Query("SELECT id, status, reason, author, created_at, value IS NULL FROM versions WHERE variable_id = ? ORDER BY id DESC", id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Version{}
	for rows.Next() {
		var v Version
		if err := rows.Scan(&v.ID, &v.Status, &v.Reason, &v.Author, &v.CreatedAt, &v.Removal); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

// ImportRow is one line of an import preview. It never holds a value.
type ImportRow struct {
	Line      int    `json:"line"`
	Name      string `json:"name"`
	Status    string `json:"status"` // new, changed, same, unreadable, duplicate, reserved
	Hot       bool   `json:"hot"`
	Reference bool   `json:"reference,omitempty"`
	Overrides bool   `json:"overrides,omitempty"` // new for the application, and a global one has this name
}

const maxImport = 256 * 1024

// Preview compares a .env text with one level of the environment, without writing anything.
func (s *Service) Preview(env, app int64, text string) ([]ImportRow, error) {
	rows, _, err := s.preview(env, app, text)
	return rows, err
}

func (s *Service) preview(env, app int64, text string) ([]ImportRow, map[string]string, error) {
	if len(text) > maxImport {
		return nil, nil, fault.New(fault.Invalid, "Fichier trop volumineux, 256 ko au plus.")
	}
	l, err := s.level(s.db, env, app)
	if err != nil {
		return nil, nil, err
	}
	out, values := []ImportRow{}, map[string]string{}
	for _, e := range envfile.Parse(text) {
		row := ImportRow{Line: e.Line, Name: e.Name, Reference: e.Reference}
		value := e.Value
		switch {
		case e.Problem != "":
			row.Status = string(e.Problem)
		case checkChange(Change{Name: e.Name, Value: &value}) != nil:
			row.Status = "reserved"
			if !variableName.MatchString(e.Name) || len(value) > maxValue {
				row.Status = string(envfile.Unreadable)
			}
		default:
			var v variable
			err := s.db.QueryRow("SELECT id, hot, active_version, pending_version FROM variables WHERE env_id = ? AND app_id IS ? AND name = ?", env, l.owner(), e.Name).
				Scan(&v.id, &v.hot, &v.active, &v.pending)
			if err != nil && !errors.Is(err, sql.ErrNoRows) {
				return nil, nil, err
			}
			compare := v.active
			if v.pending.Valid {
				compare, v.hot = v.pending, false
			}
			current, present, err := s.value(s.db, v.id, compare)
			if err != nil {
				return nil, nil, err
			}
			row.Hot = v.hot
			switch {
			case !present:
				row.Status = "new"
				if app != 0 {
					if row.Overrides, err = exists(s.db, "SELECT 1 FROM variables v JOIN versions a ON a.id = v.active_version WHERE v.env_id = ? AND v.app_id IS NULL AND v.name = ? AND a.value IS NOT NULL", env, e.Name); err != nil {
						return nil, nil, err
					}
				}
			case current == value:
				row.Status = "same"
			default:
				row.Status = "changed"
			}
			if row.Status != "same" {
				values[e.Name] = value
			}
		}
		out = append(out, row)
	}
	return out, values, nil
}

// Import saves the new and changed lines of a .env text. hot lists the live ones.
func (s *Service) Import(actor string, env, app int64, text string, hot []string, when When) (int, error) {
	rows, values, err := s.preview(env, app, text)
	if err != nil {
		return 0, err
	}
	live := map[string]bool{}
	for _, name := range hot {
		live[name] = true
	}
	var changes []Change
	for _, r := range rows {
		if value, ok := values[r.Name]; ok && (r.Status == "new" || r.Status == "changed") {
			changes = append(changes, Change{Name: r.Name, Value: &value, Hot: live[r.Name]})
		}
	}
	return len(changes), s.apply(actor, env, app, changes, when, "Import")
}

// Export writes the active values as a .env text: the globals, or everything an application
// receives. The caller has just checked the second factor.
func (s *Service) Export(actor string, env, app int64) (string, error) {
	var pairs []envfile.Pair
	err := s.db.Tx(func(tx *sql.Tx) error {
		l, err := s.level(tx, env, app)
		if err != nil {
			return err
		}
		add := func(name string, variable, version int64) error {
			value, present, err := s.value(tx, variable, sql.NullInt64{Int64: version, Valid: true})
			if err == nil && present {
				pairs = append(pairs, envfile.Pair{Name: name, Value: value})
			}
			return err
		}
		if app != 0 {
			now, _, err := s.received(tx, env, app, sql.NullInt64{})
			if err != nil {
				return err
			}
			for _, p := range now {
				if c := p.pick(); c.present {
					if err := add(p.name, c.variable, c.version); err != nil {
						return err
					}
				}
			}
			return s.audit(tx, env, actor, "Export", l.tag(plural(len(pairs), "variable")), "")
		}
		rows, err := tx.Query("SELECT id, name, active_version FROM variables WHERE env_id = ? AND app_id IS NULL AND active_version IS NOT NULL ORDER BY name", env)
		if err != nil {
			return err
		}
		type line struct {
			name              string
			variable, version int64
		}
		var lines []line
		for rows.Next() {
			var x line
			if err := rows.Scan(&x.variable, &x.name, &x.version); err != nil {
				rows.Close()
				return err
			}
			lines = append(lines, x)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return err
		}
		for _, x := range lines {
			if err := add(x.name, x.variable, x.version); err != nil {
				return err
			}
		}
		return s.audit(tx, env, actor, "Export", plural(len(pairs), "variable"), "")
	})
	return envfile.Format(pairs), err
}

// AuditEntry is one line of the audit trail.
type AuditEntry struct {
	ID      int64  `json:"id"`
	At      int64  `json:"at"`
	Actor   string `json:"actor"`
	Action  string `json:"action"`
	Target  string `json:"target"`
	Project string `json:"project"`
	Env     string `json:"env"`
	Detail  string `json:"detail,omitempty"`
}

// AuditPage reads the audit trail, newest first, before a given id when it is not zero.
func (s *Service) AuditPage(before int64, text, action string, limit int) (entries []AuditEntry, actions []string, err error) {
	if before == 0 {
		before = 1 << 62
	}
	rows, err := s.db.Query(`SELECT id, at, actor, action, target, project, env, detail FROM audit
		WHERE id < ?1 AND (?2 = '' OR action = ?2) AND (?3 = '' OR instr(lower(actor || ' ' || target || ' ' || project || ' ' || env), lower(?3)) > 0)
		ORDER BY id DESC LIMIT ?4`, before, action, text, limit)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	entries = []AuditEntry{}
	for rows.Next() {
		var e AuditEntry
		if err := rows.Scan(&e.ID, &e.At, &e.Actor, &e.Action, &e.Target, &e.Project, &e.Env, &e.Detail); err != nil {
			return nil, nil, err
		}
		entries = append(entries, e)
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}
	rows.Close()
	names, err := s.db.Query("SELECT DISTINCT action FROM audit ORDER BY action")
	if err != nil {
		return nil, nil, err
	}
	actions, err = column[string](names)
	return entries, actions, err
}
