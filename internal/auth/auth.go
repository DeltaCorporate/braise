// Package auth handles the single account: setup, login in two steps, sessions and lockouts.
package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/DeltaCorporate/braise/internal/clock"
	"github.com/DeltaCorporate/braise/internal/fault"
	"github.com/DeltaCorporate/braise/internal/store"
)

const (
	loginWindow     = 5 * time.Minute // to type the second factor
	sessionIdle     = 2 * time.Hour
	sessionLife     = 24 * time.Hour
	minPassword     = 12
	maxPassword     = 256
	recoveryCount   = 10
	freeAttempts    = 5  // per address
	freeAttemptsAll = 50 // all addresses together
	maxBlock        = time.Hour
	forgetFailures  = 24 * time.Hour
)

var (
	errWrongPassword = fault.New(fault.WrongPass, "Mot de passe incorrect.")
	errWrongCode     = fault.New(fault.WrongCode, "Code incorrect. Saisis les six chiffres.")
	errUsedCode      = fault.New(fault.WrongCode, "Ce code a déjà servi. Attends le suivant.")
	errSetupCode     = fault.New(fault.WrongCode, "Code de premier lancement incorrect. Il est écrit dans le journal du serveur.")
	errNoSession     = fault.New(fault.Unauthorized, "Connecte-toi pour continuer.")
)

// Client is where a request comes from.
type Client struct{ IP, Agent string }

// Session is an open login.
type Session struct {
	ID       int64
	CSRF     string
	Verified bool
}

// SessionInfo describes a session in the settings page.
type SessionInfo struct {
	ID        int64  `json:"id"`
	CreatedAt int64  `json:"createdAt"`
	SeenAt    int64  `json:"seenAt"`
	IP        string `json:"ip"`
	Agent     string `json:"agent"`
	Current   bool   `json:"current"`
}

// Service is the authentication service.
type Service struct {
	db    *store.DB
	clock clock.Clock

	mu         sync.Mutex
	setupCode  string // empty once the account exists
	newSecrets map[string][]byte
}

// New returns the service. When no account exists, it draws the first-launch code.
func New(db *store.DB, c clock.Clock) (*Service, error) {
	s := &Service{db: db, clock: c, newSecrets: map[string][]byte{}}
	exists, err := s.HasAccount()
	if err != nil {
		return nil, err
	}
	if !exists {
		s.setupCode = groupedCode(3)
	}
	return s, nil
}

// SetupCode is the first-launch code, empty when the account exists.
func (s *Service) SetupCode() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.setupCode
}

// HasAccount tells whether the first launch is over.
func (s *Service) HasAccount() (bool, error) {
	var n int
	err := s.db.QueryRow("SELECT count(*) FROM account").Scan(&n)
	return n > 0, err
}

// groupedCode returns n groups of four base32 characters (20 bits each).
func groupedCode(n int) string {
	raw := make([]byte, (n*20+7)/8)
	rand.Read(raw)
	text := b32.EncodeToString(raw)
	groups := make([]string, n)
	for i := range groups {
		groups[i] = text[i*4 : i*4+4]
	}
	return strings.Join(groups, "-")
}

func normalise(code string) string {
	return strings.ToUpper(strings.NewReplacer("-", "", " ", "").Replace(code))
}

func hash(s string) []byte {
	sum := sha256.Sum256([]byte(s))
	return sum[:]
}

func checkNewPassword(p string) error {
	switch n := utf8.RuneCountInString(p); {
	case n < minPassword:
		return fault.New(fault.Invalid, "Choisis un mot de passe d’au moins 12 caractères.")
	case n > maxPassword:
		return fault.New(fault.Invalid, "Mot de passe trop long.")
	}
	return nil
}

func checkName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" || utf8.RuneCountInString(name) > 45 {
		return "", fault.New(fault.Invalid, "Choisis un nom de 45 caractères au plus.")
	}
	return name, nil
}

// checkSetup must be called with the mutex held.
func (s *Service) checkSetup(code string, c Client) error {
	if s.setupCode == "" {
		return fault.New(fault.Conflict, "Le premier lancement est déjà terminé.")
	}
	if err := s.blocked(c); err != nil {
		return err
	}
	if subtle.ConstantTimeCompare([]byte(normalise(code)), []byte(normalise(s.setupCode))) != 1 {
		return s.fail(c, errSetupCode)
	}
	return nil
}

// StartSetup checks the first-launch code and draws the TOTP secret.
func (s *Service) StartSetup(code, host string, c Client) (secret, uri string, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.checkSetup(code, c); err != nil {
		return "", "", err
	}
	raw, ok := s.newSecrets["setup"]
	if !ok {
		raw = newTOTPSecret()
		s.newSecrets["setup"] = raw
	}
	return b32.EncodeToString(raw), totpURI(raw, host), nil
}

// FinishSetup creates the account and opens a first session.
func (s *Service) FinishSetup(code, name, password, totp string, c Client) (token string, recovery []string, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.checkSetup(code, c); err != nil {
		return "", nil, err
	}
	name, err = checkName(name)
	if err != nil {
		return "", nil, err
	}
	if err := checkNewPassword(password); err != nil {
		return "", nil, err
	}
	secret := s.newSecrets["setup"]
	counter, ok := matchTOTP(secret, normalise(totp), s.clock.Now())
	if secret == nil || !ok {
		return "", nil, errWrongCode
	}
	encoded := hashPassword(password)
	now := s.clock.Now()
	err = s.db.Tx(func(tx *sql.Tx) error {
		if _, err := tx.Exec("INSERT INTO account (id, name, password_hash, totp_secret, totp_counter, created_at) VALUES (1, ?, ?, ?, ?, ?)",
			name, encoded, s.db.Vault.Seal(store.TOTPContext, secret), counter, now.UnixMilli()); err != nil {
			return err
		}
		if recovery, err = drawRecoveryCodes(tx); err != nil {
			return err
		}
		token, err = s.openSession(tx, c, true)
		return err
	})
	if err != nil {
		return "", nil, err
	}
	s.setupCode = ""
	delete(s.newSecrets, "setup")
	return token, recovery, nil
}

func drawRecoveryCodes(tx *sql.Tx) ([]string, error) {
	if _, err := tx.Exec("DELETE FROM recovery_codes"); err != nil {
		return nil, err
	}
	codes := make([]string, recoveryCount)
	for i := range codes {
		codes[i] = groupedCode(4)
		if _, err := tx.Exec("INSERT INTO recovery_codes (hash) VALUES (?)", hash(normalise(codes[i]))); err != nil {
			return nil, err
		}
	}
	return codes, nil
}

func (s *Service) openSession(tx *sql.Tx, c Client, verified bool) (string, error) {
	raw := make([]byte, 32)
	rand.Read(raw)
	token := base64.RawURLEncoding.EncodeToString(raw)
	csrf := make([]byte, 24)
	rand.Read(csrf)
	life := sessionLife
	if !verified {
		life = loginWindow
	}
	now := s.clock.Now()
	if _, err := tx.Exec("DELETE FROM sessions WHERE expires_at <= ? OR seen_at <= ?", now.UnixMilli(), now.Add(-sessionIdle).UnixMilli()); err != nil {
		return "", err
	}
	agent := c.Agent
	if len(agent) > 200 {
		agent = strings.ToValidUTF8(agent[:200], "")
	}
	_, err := tx.Exec("INSERT INTO sessions (hash, csrf, verified, created_at, seen_at, expires_at, ip, agent) VALUES (?, ?, ?, ?, ?, ?, ?, ?)",
		hash(token), base64.RawURLEncoding.EncodeToString(csrf), verified, now.UnixMilli(), now.UnixMilli(), now.Add(life).UnixMilli(), c.IP, agent)
	return token, err
}

// Login checks the password and opens a session that is useless until Verify.
func (s *Service) Login(password string, c Client) (string, error) {
	if err := s.blocked(c); err != nil {
		return "", err
	}
	var encoded string
	err := s.db.QueryRow("SELECT password_hash FROM account").Scan(&encoded)
	if errors.Is(err, sql.ErrNoRows) {
		return "", fault.New(fault.Conflict, "Le premier lancement n’est pas terminé.")
	}
	if err != nil {
		return "", err
	}
	if len(password) > maxPassword*4 || !checkPassword(encoded, password) {
		return "", s.fail(c, errWrongPassword)
	}
	var token string
	err = s.db.Tx(func(tx *sql.Tx) error {
		token, err = s.openSession(tx, c, false)
		return err
	})
	return token, err
}

// Verify checks the second factor and swaps the half-open session for a full one.
// It accepts a TOTP code or a recovery code; usedRecovery tells which.
func (s *Service) Verify(token, code string, c Client) (full string, usedRecovery bool, err error) {
	half, err := s.lookup(token)
	if err != nil {
		return "", false, err
	}
	if half.Verified {
		return "", false, fault.New(fault.Conflict, "Tu es déjà connecté.")
	}
	usedRecovery, err = s.secondFactor(code, true, c)
	if err != nil {
		return "", false, err
	}
	err = s.db.Tx(func(tx *sql.Tx) error {
		if _, err := tx.Exec("DELETE FROM sessions WHERE id = ?", half.ID); err != nil {
			return err
		}
		full, err = s.openSession(tx, c, true)
		return err
	})
	return full, usedRecovery, err
}

// Confirm asks for a fresh TOTP code before a sensitive action.
func (s *Service) Confirm(code string, c Client) error {
	_, err := s.secondFactor(code, false, c)
	return err
}

func (s *Service) secondFactor(code string, allowRecovery bool, c Client) (recovery bool, err error) {
	if err := s.blocked(c); err != nil {
		return false, err
	}
	code = normalise(code)
	failure := errWrongCode
	err = s.db.Tx(func(tx *sql.Tx) error {
		if allowRecovery && len(code) == 16 {
			res, err := tx.Exec("UPDATE recovery_codes SET used_at = ? WHERE hash = ? AND used_at IS NULL", s.clock.Now().UnixMilli(), hash(code))
			if err != nil {
				return err
			}
			if n, _ := res.RowsAffected(); n == 1 {
				recovery = true
				return nil
			}
			return errWrongCode
		}
		var sealed []byte
		var last int64
		if err := tx.QueryRow("SELECT totp_secret, totp_counter FROM account").Scan(&sealed, &last); err != nil {
			return err
		}
		secret, err := s.db.Vault.Open(store.TOTPContext, sealed)
		if err != nil {
			return err
		}
		counter, ok := matchTOTP(secret, code, s.clock.Now())
		if !ok {
			return errWrongCode
		}
		if counter <= last {
			failure = errUsedCode
			return errUsedCode
		}
		_, err = tx.Exec("UPDATE account SET totp_counter = ?", counter)
		return err
	})
	if fault.Is(err, fault.WrongCode) {
		return false, s.fail(c, failure)
	}
	if err != nil {
		return false, err
	}
	return recovery, s.forgive(c)
}

func (s *Service) lookup(token string) (Session, error) {
	var out Session
	var seen, expires int64
	err := s.db.QueryRow("SELECT id, csrf, verified, seen_at, expires_at FROM sessions WHERE hash = ?", hash(token)).
		Scan(&out.ID, &out.CSRF, &out.Verified, &seen, &expires)
	if errors.Is(err, sql.ErrNoRows) {
		return Session{}, errNoSession
	}
	if err != nil {
		return Session{}, err
	}
	now := s.clock.Now()
	if now.UnixMilli() >= expires || now.UnixMilli() >= seen+sessionIdle.Milliseconds() {
		return Session{}, errNoSession
	}
	if now.UnixMilli()-seen > time.Minute.Milliseconds() {
		if _, err := s.db.Exec("UPDATE sessions SET seen_at = ? WHERE id = ?", now.UnixMilli(), out.ID); err != nil {
			return Session{}, err
		}
	}
	return out, nil
}

// Session returns the full session behind a token.
func (s *Service) Session(token string) (Session, error) {
	sess, err := s.lookup(token)
	if err == nil && !sess.Verified {
		return Session{}, errNoSession
	}
	return sess, err
}

// Valid tells whether a session is still open, without extending it.
func (s *Service) Valid(id int64) bool {
	var n int
	now := s.clock.Now()
	err := s.db.QueryRow("SELECT count(*) FROM sessions WHERE id = ? AND verified = 1 AND expires_at > ? AND seen_at > ?",
		id, now.UnixMilli(), now.Add(-sessionIdle).UnixMilli()).Scan(&n)
	return err == nil && n == 1
}

// Logout closes one session.
func (s *Service) Logout(id int64) error {
	_, err := s.db.Exec("DELETE FROM sessions WHERE id = ?", id)
	return err
}

// LogoutOthers closes every session but one.
func (s *Service) LogoutOthers(keep int64) error {
	_, err := s.db.Exec("DELETE FROM sessions WHERE id <> ?", keep)
	return err
}

// Sessions lists the open sessions.
func (s *Service) Sessions(current int64) ([]SessionInfo, error) {
	now := s.clock.Now()
	rows, err := s.db.Query("SELECT id, created_at, seen_at, ip, agent FROM sessions WHERE verified = 1 AND expires_at > ? AND seen_at > ? ORDER BY seen_at DESC",
		now.UnixMilli(), now.Add(-sessionIdle).UnixMilli())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []SessionInfo{}
	for rows.Next() {
		var i SessionInfo
		if err := rows.Scan(&i.ID, &i.CreatedAt, &i.SeenAt, &i.IP, &i.Agent); err != nil {
			return nil, err
		}
		i.Current = i.ID == current
		out = append(out, i)
	}
	return out, rows.Err()
}

// Name returns the displayed name of the account.
func (s *Service) Name() (string, error) {
	var name string
	err := s.db.QueryRow("SELECT name FROM account").Scan(&name)
	return name, err
}

// Rename changes the displayed name.
func (s *Service) Rename(name string) error {
	name, err := checkName(name)
	if err != nil {
		return err
	}
	_, err = s.db.Exec("UPDATE account SET name = ?", name)
	return err
}

// ChangePassword needs the current password and a code, and closes the other sessions.
func (s *Service) ChangePassword(sess Session, current, next, code string, c Client) error {
	if err := checkNewPassword(next); err != nil {
		return err
	}
	if err := s.blocked(c); err != nil {
		return err
	}
	var encoded string
	if err := s.db.QueryRow("SELECT password_hash FROM account").Scan(&encoded); err != nil {
		return err
	}
	if len(current) > maxPassword*4 || !checkPassword(encoded, current) {
		return s.fail(c, errWrongPassword)
	}
	if err := s.Confirm(code, c); err != nil {
		return err
	}
	if _, err := s.db.Exec("UPDATE account SET password_hash = ?", hashPassword(next)); err != nil {
		return err
	}
	return s.LogoutOthers(sess.ID)
}

// NewRecoveryCodes replaces every recovery code.
func (s *Service) NewRecoveryCodes(code string, c Client) (codes []string, err error) {
	if err := s.Confirm(code, c); err != nil {
		return nil, err
	}
	err = s.db.Tx(func(tx *sql.Tx) error {
		codes, err = drawRecoveryCodes(tx)
		return err
	})
	return codes, err
}

// RecoveryLeft counts the unused recovery codes.
func (s *Service) RecoveryLeft() (int, error) {
	var n int
	err := s.db.QueryRow("SELECT count(*) FROM recovery_codes WHERE used_at IS NULL").Scan(&n)
	return n, err
}

// StartNewTOTP draws a secret for a new authenticator. It needs the password and either
// the current authenticator or a recovery code.
func (s *Service) StartNewTOTP(sess Session, password, code, host string, c Client) (secret, uri string, err error) {
	if err := s.blocked(c); err != nil {
		return "", "", err
	}
	var encoded string
	if err := s.db.QueryRow("SELECT password_hash FROM account").Scan(&encoded); err != nil {
		return "", "", err
	}
	if len(password) > maxPassword*4 || !checkPassword(encoded, password) {
		return "", "", s.fail(c, errWrongPassword)
	}
	if _, err := s.secondFactor(code, true, c); err != nil {
		return "", "", err
	}
	raw := newTOTPSecret()
	s.mu.Lock()
	s.newSecrets[sess.CSRF] = raw
	s.mu.Unlock()
	return b32.EncodeToString(raw), totpURI(raw, host), nil
}

// FinishNewTOTP switches to the new authenticator once it has proved it works.
func (s *Service) FinishNewTOTP(sess Session, code string, c Client) error {
	if err := s.blocked(c); err != nil {
		return err
	}
	s.mu.Lock()
	secret := s.newSecrets[sess.CSRF]
	s.mu.Unlock()
	if secret == nil {
		return fault.New(fault.Conflict, "Recommence le changement d’application.")
	}
	counter, ok := matchTOTP(secret, normalise(code), s.clock.Now())
	if !ok {
		return s.fail(c, errWrongCode)
	}
	if _, err := s.db.Exec("UPDATE account SET totp_secret = ?, totp_counter = ?", s.db.Vault.Seal(store.TOTPContext, secret), counter); err != nil {
		return err
	}
	s.mu.Lock()
	delete(s.newSecrets, sess.CSRF)
	s.mu.Unlock()
	return s.LogoutOthers(sess.ID)
}

// ResetAccount forgets the login but keeps the vault: the next start asks for a new setup.
// Only someone with the data directory and the master key can call it.
func ResetAccount(db *store.DB) error {
	return db.Tx(func(tx *sql.Tx) error {
		for _, table := range []string{"account", "recovery_codes", "sessions", "attempts"} {
			if _, err := tx.Exec("DELETE FROM " + table); err != nil {
				return err
			}
		}
		return nil
	})
}

func buckets(c Client) map[string]int {
	return map[string]int{"ip:" + c.IP: freeAttempts, "all": freeAttemptsAll}
}

func (s *Service) blocked(c Client) error {
	now := s.clock.Now()
	for bucket := range buckets(c) {
		var until int64
		err := s.db.QueryRow("SELECT blocked_until FROM attempts WHERE bucket = ?", bucket).Scan(&until)
		if errors.Is(err, sql.ErrNoRows) {
			continue
		}
		if err != nil {
			return err
		}
		if wait := time.UnixMilli(until).Sub(now); wait > 0 {
			return blockedFor(wait)
		}
	}
	return nil
}

func blockedFor(wait time.Duration) error {
	minutes := int((wait + time.Minute - 1) / time.Minute)
	text := "Trop d’essais. Réessaie dans une minute."
	if minutes > 1 {
		text = fmt.Sprintf("Trop d’essais. Réessaie dans %d minutes.", minutes)
	}
	e := fault.New(fault.Blocked, text)
	e.RetryAfter = wait
	return e
}

// fail records a failed attempt, blocks when there are too many, and returns cause.
func (s *Service) fail(c Client, cause error) error {
	now := s.clock.Now()
	err := s.db.Tx(func(tx *sql.Tx) error {
		if _, err := tx.Exec("DELETE FROM attempts WHERE last_at < ? AND blocked_until < ?", now.Add(-forgetFailures).UnixMilli(), now.UnixMilli()); err != nil {
			return err
		}
		for bucket, free := range buckets(c) {
			var n int
			if err := tx.QueryRow("INSERT INTO attempts (bucket, failures, last_at) VALUES (?, 1, ?) ON CONFLICT (bucket) DO UPDATE SET failures = failures + 1, last_at = excluded.last_at RETURNING failures",
				bucket, now.UnixMilli()).Scan(&n); err != nil {
				return err
			}
			if n >= free {
				// One minute, then twice as long each time, up to an hour.
				wait := min(time.Minute<<min(n-free, 6), maxBlock)
				if _, err := tx.Exec("UPDATE attempts SET blocked_until = ? WHERE bucket = ?", now.Add(wait).UnixMilli(), bucket); err != nil {
					return err
				}
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	return cause
}

// forgive clears the counters after a complete proof of identity.
func (s *Service) forgive(c Client) error {
	_, err := s.db.Exec("DELETE FROM attempts WHERE bucket IN (?, 'all')", "ip:"+c.IP)
	return err
}
