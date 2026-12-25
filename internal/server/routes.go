package server

import (
	"net/http"
	"strconv"

	"github.com/DeltaCorporate/braise/internal/auth"
	"github.com/DeltaCorporate/braise/internal/core"
	"github.com/DeltaCorporate/braise/internal/fault"
)

// Routes registered with "user" refuse to change anything when the last code is too old. Routes
// registered with "coded" ask for a code themselves, or only close doors.
type register func(string, func(*http.Request, auth.Session, string) (any, error))

func (s *Server) accountRoutes(user, coded register) {
	user("GET /api/account", func(_ *http.Request, sess auth.Session, name string) (any, error) {
		left, err := s.auth.RecoveryLeft()
		if err != nil {
			return nil, err
		}
		sessions, err := s.auth.Sessions(sess.ID)
		return map[string]any{"name": name, "recoveryLeft": left, "sessions": sessions}, err
	})
	user("POST /api/account/name", func(r *http.Request, _ auth.Session, name string) (any, error) {
		in, err := read[struct {
			Name string `json:"name"`
		}](r)
		if err != nil {
			return nil, err
		}
		next, err := s.auth.Rename(in.Name)
		if err != nil || next == name {
			return nil, err
		}
		return nil, s.core.Record(name, "Modification", "Nom affiché : "+next)
	})
	coded("POST /api/account/password", func(r *http.Request, sess auth.Session, name string) (any, error) {
		in, err := read[struct {
			Current string `json:"current"`
			Next    string `json:"next"`
			Code    string `json:"code"`
		}](r)
		if err != nil {
			return nil, err
		}
		if err := s.auth.ChangePassword(sess, in.Current, in.Next, in.Code); err != nil {
			return nil, err
		}
		s.hub.recheckSessions()
		return nil, s.core.Record(name, "Modification", "Mot de passe")
	})
	coded("POST /api/account/recovery", func(r *http.Request, sess auth.Session, name string) (any, error) {
		code, err := readCode(r)
		if err != nil {
			return nil, err
		}
		codes, err := s.auth.NewRecoveryCodes(sess, code)
		if err != nil {
			return nil, err
		}
		return map[string]any{"recovery": codes}, s.core.Record(name, "Création", "Codes de secours")
	})
	coded("POST /api/account/totp/start", func(r *http.Request, sess auth.Session, _ string) (any, error) {
		in, err := read[struct {
			Password string `json:"password"`
			Code     string `json:"code"`
		}](r)
		if err != nil {
			return nil, err
		}
		secret, uri, err := s.auth.StartNewTOTP(sess, in.Password, in.Code, hostname(r.Host))
		if err != nil {
			return nil, err
		}
		return newTOTPView(secret, uri)
	})
	coded("POST /api/account/totp/finish", func(r *http.Request, sess auth.Session, name string) (any, error) {
		code, err := readCode(r)
		if err != nil {
			return nil, err
		}
		if err := s.auth.FinishNewTOTP(sess, code); err != nil {
			return nil, err
		}
		s.hub.recheckSessions()
		return nil, s.core.Record(name, "Modification", "Double authentification")
	})
	coded("POST /api/confirm", func(r *http.Request, sess auth.Session, _ string) (any, error) {
		code, err := readCode(r)
		if err != nil {
			return nil, err
		}
		return nil, s.auth.Confirm(sess, code)
	})
	coded("POST /api/account/logout-others", func(_ *http.Request, sess auth.Session, name string) (any, error) {
		if err := s.auth.LogoutOthers(sess.ID); err != nil {
			return nil, err
		}
		s.hub.recheckSessions()
		return nil, s.core.Record(name, "Déconnexion", "Autres sessions")
	})
	user("GET /api/backups", func(*http.Request, auth.Session, string) (any, error) {
		settings, err := s.backups.Settings()
		if err != nil {
			return nil, err
		}
		files, err := s.backups.List()
		return map[string]any{"settings": settings, "files": files}, err
	})
	user("POST /api/backups/settings", func(r *http.Request, _ auth.Session, name string) (any, error) {
		in, err := read[BackupSettings](r)
		if err != nil {
			return nil, err
		}
		if err := s.backups.Configure(in); err != nil {
			return nil, err
		}
		return nil, s.core.Record(name, "Modification", "Sauvegarde automatique")
	})
	user("POST /api/backups/run", func(_ *http.Request, _ auth.Session, name string) (any, error) {
		file, err := s.backups.Now()
		if err != nil {
			return nil, err
		}
		return map[string]any{"file": file}, s.core.Record(name, "Sauvegarde", file)
	})
}

type codeBody struct {
	Code string `json:"code"`
}

func readCode(r *http.Request) (string, error) {
	in, err := read[codeBody](r)
	return in.Code, err
}

func (s *Server) vaultRoutes(user, coded register) {
	user("GET /api/projects", func(*http.Request, auth.Session, string) (any, error) { return s.core.Overview() })
	user("POST /api/projects", func(r *http.Request, _ auth.Session, name string) (any, error) {
		in, err := read[struct {
			Name string `json:"name"`
		}](r)
		if err != nil {
			return nil, err
		}
		project, env, err := s.core.CreateProject(name, in.Name)
		return map[string]any{"project": project, "env": env}, err
	})
	user("POST /api/projects/{id}/name", func(r *http.Request, _ auth.Session, name string) (any, error) {
		id, err := pathID(r)
		if err != nil {
			return nil, err
		}
		in, err := read[struct {
			Name string `json:"name"`
		}](r)
		if err != nil {
			return nil, err
		}
		return nil, s.core.RenameProject(name, id, in.Name)
	})
	coded("POST /api/projects/{id}/delete", func(r *http.Request, sess auth.Session, name string) (any, error) {
		id, err := s.confirmed(r, sess)
		if err != nil {
			return nil, err
		}
		return nil, s.core.DeleteProject(name, id)
	})

	user("GET /api/envs/{id}", func(r *http.Request, _ auth.Session, _ string) (any, error) {
		id, err := pathID(r)
		if err != nil {
			return nil, err
		}
		return s.core.Environment(id)
	})
	user("POST /api/envs/{id}/changes", func(r *http.Request, _ auth.Session, name string) (any, error) {
		id, err := pathID(r)
		if err != nil {
			return nil, err
		}
		in, err := read[struct {
			App     int64         `json:"app"` // 0 for the globals, here and below
			Changes []core.Change `json:"changes"`
			When    core.When     `json:"when"`
		}](r)
		if err != nil {
			return nil, err
		}
		return nil, s.core.Apply(name, id, in.App, in.Changes, in.When)
	})
	user("POST /api/envs/{id}/plan", func(r *http.Request, _ auth.Session, name string) (any, error) {
		id, err := pathID(r)
		if err != nil {
			return nil, err
		}
		in, err := read[struct {
			App int64 `json:"app"`
			core.When
		}](r)
		if err != nil {
			return nil, err
		}
		return nil, s.core.MovePlan(name, id, in.App, in.When)
	})
	user("POST /api/envs/{id}/plan/cancel", func(r *http.Request, _ auth.Session, name string) (any, error) {
		id, err := pathID(r)
		if err != nil {
			return nil, err
		}
		in, err := read[struct {
			App int64 `json:"app"`
		}](r)
		if err != nil {
			return nil, err
		}
		return nil, s.core.CancelPlan(name, id, in.App)
	})
	user("POST /api/envs/{id}/import/preview", func(r *http.Request, _ auth.Session, _ string) (any, error) {
		id, err := pathID(r)
		if err != nil {
			return nil, err
		}
		in, err := read[struct {
			App  int64  `json:"app"`
			Text string `json:"text"`
		}](r)
		if err != nil {
			return nil, err
		}
		return s.core.Preview(id, in.App, in.Text)
	})
	user("POST /api/envs/{id}/import", func(r *http.Request, _ auth.Session, name string) (any, error) {
		id, err := pathID(r)
		if err != nil {
			return nil, err
		}
		in, err := read[struct {
			App  int64     `json:"app"`
			Text string    `json:"text"`
			Hot  []string  `json:"hot"`
			When core.When `json:"when"`
		}](r)
		if err != nil {
			return nil, err
		}
		n, err := s.core.Import(name, id, in.App, in.Text, in.Hot, in.When)
		return map[string]any{"count": n}, err
	})
	coded("POST /api/envs/{id}/export", func(r *http.Request, sess auth.Session, name string) (any, error) {
		id, err := pathID(r)
		if err != nil {
			return nil, err
		}
		in, err := read[struct {
			App  int64  `json:"app"`
			Code string `json:"code"`
		}](r)
		if err != nil {
			return nil, err
		}
		if err := s.auth.Confirm(sess, in.Code); err != nil {
			return nil, err
		}
		text, err := s.core.Export(name, id, in.App)
		return map[string]any{"text": text}, err
	})

	user("GET /api/variables/{id}/versions", func(r *http.Request, _ auth.Session, _ string) (any, error) {
		id, err := pathID(r)
		if err != nil {
			return nil, err
		}
		return s.core.History(id)
	})
	user("POST /api/variables/{id}/move", func(r *http.Request, _ auth.Session, name string) (any, error) {
		id, err := pathID(r)
		if err != nil {
			return nil, err
		}
		in, err := read[struct {
			App  int64     `json:"app"` // where it goes
			When core.When `json:"when"`
		}](r)
		if err != nil {
			return nil, err
		}
		return nil, s.core.Move(name, id, in.App, in.When)
	})
	coded("POST /api/variables/{id}/reveal", func(r *http.Request, sess auth.Session, name string) (any, error) {
		id, err := pathID(r)
		if err != nil {
			return nil, err
		}
		in, err := read[struct {
			Code    string `json:"code"`
			Version int64  `json:"version"`
		}](r)
		if err != nil {
			return nil, err
		}
		if err := s.auth.Confirm(sess, in.Code); err != nil {
			return nil, err
		}
		return s.core.Reveal(name, id, in.Version)
	})

	// A token reads the globals of its environment and the variables of its application: handing one out needs the second factor,
	// otherwise a stolen session would get around it.
	coded("POST /api/envs/{id}/apps", func(r *http.Request, sess auth.Session, name string) (any, error) {
		id, err := pathID(r)
		if err != nil {
			return nil, err
		}
		in, err := read[struct {
			Name string `json:"name"`
			Code string `json:"code"`
		}](r)
		if err != nil {
			return nil, err
		}
		if err := s.core.CheckApp(id, in.Name); err != nil {
			return nil, err
		}
		if err := s.auth.Confirm(sess, in.Code); err != nil {
			return nil, err
		}
		app, token, err := s.core.AddApp(name, id, in.Name)
		return map[string]any{"id": app, "token": token}, err
	})
	coded("POST /api/apps/{id}/token", func(r *http.Request, sess auth.Session, name string) (any, error) {
		id, err := s.confirmed(r, sess)
		if err != nil {
			return nil, err
		}
		token, err := s.core.RenewToken(name, id)
		return map[string]any{"token": token}, err
	})
	coded("POST /api/apps/{id}/revoke", func(r *http.Request, _ auth.Session, name string) (any, error) {
		id, err := pathID(r)
		if err != nil {
			return nil, err
		}
		return nil, s.core.RevokeToken(name, id)
	})
	user("POST /api/apps/{id}/delete", func(r *http.Request, _ auth.Session, name string) (any, error) {
		id, err := pathID(r)
		if err != nil {
			return nil, err
		}
		return nil, s.core.DeleteApp(name, id)
	})

	user("GET /api/audit", func(r *http.Request, _ auth.Session, _ string) (any, error) {
		q := r.URL.Query()
		var before int64
		if v := q.Get("before"); v != "" {
			var err error
			if before, err = strconv.ParseInt(v, 10, 64); err != nil {
				return nil, fault.New(fault.Invalid, "Page illisible.")
			}
		}
		entries, actions, err := s.core.AuditPage(before, q.Get("text"), q.Get("action"), 100)
		return map[string]any{"entries": entries, "actions": actions}, err
	})
}

// confirmed reads the id of the path and checks the code sent in the body.
func (s *Server) confirmed(r *http.Request, sess auth.Session) (int64, error) {
	id, err := pathID(r)
	if err != nil {
		return 0, err
	}
	code, err := readCode(r)
	if err != nil {
		return 0, err
	}
	return id, s.auth.Confirm(sess, code)
}
