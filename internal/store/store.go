// Package store owns the SQLite file: opening, migrating, copying and re-encrypting it.
package store

import (
	"bytes"
	"context"
	"database/sql"
	_ "embed"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite" // database/sql driver

	"github.com/DeltaCorporate/braise/internal/vault"
)

//go:embed schema.sql
var schema string

//go:embed 002_app_variables.sql
var appVariables string

// migrations run in order; the position is the schema version. Never edit a published one.
var migrations = []string{schema, appVariables}

// ErrWrongKey means the master key is not the one that sealed this database.
var ErrWrongKey = errors.New("this master key does not match the database")

// DB is an open database and the vault that reads it.
type DB struct {
	*sql.DB
	Vault *vault.Vault
	Path  string
}

func open(path string) (*sql.DB, error) {
	q := url.Values{}
	q.Set("_txlock", "immediate")
	for _, p := range []string{"busy_timeout(5000)", "journal_mode(WAL)", "synchronous(FULL)", "foreign_keys(1)", "secure_delete(1)", "cache_size(-4000)"} {
		q.Add("_pragma", p)
	}
	db, err := sql.Open("sqlite", "file:"+(&url.URL{Path: path}).EscapedPath()+"?"+q.Encode())
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(4)
	return db, nil
}

// Open opens or creates the database at path and checks that v is its key.
func Open(path string, v *vault.Vault) (*DB, error) {
	// SQLite creates its files with the umask: make the main one private beforehand, the
	// WAL and shared memory files copy its mode.
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, fmt.Errorf("database: %w", err)
	}
	f.Close()
	sqlDB, err := open(path)
	if err != nil {
		return nil, err
	}
	db := &DB{DB: sqlDB, Vault: v, Path: path}
	if err := db.prepare(); err != nil {
		sqlDB.Close()
		return nil, err
	}
	return db, nil
}

// prepare migrates with foreign keys off, as SQLite asks for when a table is rebuilt, and checks
// them before anything is written for good.
func (db *DB) prepare() (err error) {
	ctx := context.Background()
	conn, err := db.Conn(ctx)
	if err != nil {
		return fmt.Errorf("database: %w", err)
	}
	defer conn.Close()
	if _, err := conn.ExecContext(ctx, "PRAGMA foreign_keys = OFF"); err != nil {
		return fmt.Errorf("database: %w", err)
	}
	defer func() {
		if _, e := conn.ExecContext(ctx, "PRAGMA foreign_keys = ON"); err == nil {
			err = e
		}
	}()
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("database: %w", err)
	}
	defer tx.Rollback()
	if err := db.migrate(tx); err != nil {
		return err
	}
	return tx.Commit()
}

func (db *DB) migrate(tx *sql.Tx) error {
	var version int
	if err := tx.QueryRow("PRAGMA user_version").Scan(&version); err != nil {
		return fmt.Errorf("database: %w", err)
	}
	if version > len(migrations) {
		return fmt.Errorf("database: made by a newer release (schema %d, this one knows %d)", version, len(migrations))
	}
	// Before touching anything: a wrong key must leave the file as it is.
	if version > 0 {
		if id, err := Meta(tx, "key_id"); err != nil {
			return err
		} else if id != nil && !bytes.Equal(id, db.Vault.ID()) {
			return ErrWrongKey
		}
	}
	for i := version; i < len(migrations); i++ {
		if _, err := tx.Exec(migrations[i]); err != nil {
			return fmt.Errorf("database migration %d: %w", i+1, err)
		}
		if _, err := tx.Exec(fmt.Sprintf("PRAGMA user_version = %d", i+1)); err != nil {
			return err
		}
	}
	if version < len(migrations) {
		rows, err := tx.Query("PRAGMA foreign_key_check")
		if err != nil {
			return err
		}
		broken := rows.Next()
		if err := errors.Join(rows.Err(), rows.Close()); err != nil {
			return err
		}
		if broken {
			return errors.New("database migration: broken links between tables, nothing was changed")
		}
	}
	if id, err := Meta(tx, "key_id"); err != nil || id != nil {
		return err
	}
	return SetMeta(tx, "key_id", db.Vault.ID())
}

// Tx runs f in one write transaction.
func (db *DB) Tx(f func(*sql.Tx) error) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := f(tx); err != nil {
		return err
	}
	return tx.Commit()
}

// Querier is a database or a transaction.
type Querier interface {
	QueryRow(string, ...any) *sql.Row
	Query(string, ...any) (*sql.Rows, error)
	Exec(string, ...any) (sql.Result, error)
}

// Meta reads one setting, nil when absent.
func Meta(q Querier, key string) ([]byte, error) {
	var v []byte
	err := q.QueryRow("SELECT value FROM meta WHERE key = ?", key).Scan(&v)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return v, err
}

// SetMeta writes one setting.
func SetMeta(q Querier, key string, value []byte) error {
	_, err := q.Exec("INSERT INTO meta (key, value) VALUES (?, ?) ON CONFLICT (key) DO UPDATE SET value = excluded.value", key, value)
	return err
}

// sealedMeta lists the settings stored sealed, under the context "meta:<key>".
var sealedMeta = []string{"ca_key"}

// SealedMeta reads a sealed setting, nil when absent.
func (db *DB) SealedMeta(q Querier, key string) ([]byte, error) {
	v, err := Meta(q, key)
	if err != nil || v == nil {
		return nil, err
	}
	return db.Vault.Open("meta:"+key, v)
}

// SetSealedMeta seals and writes a setting listed in sealedMeta.
func (db *DB) SetSealedMeta(q Querier, key string, value []byte) error {
	return SetMeta(q, key, db.Vault.Seal("meta:"+key, value))
}

// VersionContext ties a sealed value to its variable and version.
func VersionContext(variableID, versionID int64) string {
	return fmt.Sprintf("version:%d:%d", variableID, versionID)
}

// TOTPContext ties the sealed TOTP secret to the account.
const TOTPContext = "account:totp"

// Backup writes a consistent copy to path. Values stay sealed and the master key is not in it.
func (db *DB) Backup(ctx context.Context, path string) error {
	tmp := path + ".partial"
	os.Remove(tmp)
	defer os.Remove(tmp)
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	f.Close()
	if _, err := db.ExecContext(ctx, "VACUUM INTO ?", tmp); err != nil {
		return fmt.Errorf("backup: %w", err)
	}
	if err := Check(tmp, db.Vault); err != nil {
		return fmt.Errorf("backup: %w", err)
	}
	return os.Rename(tmp, path)
}

// Check verifies that a database file is intact and that every sealed value opens with v.
func Check(path string, v *vault.Vault) error {
	if _, err := os.Stat(path); err != nil {
		return err
	}
	sqlDB, err := sql.Open("sqlite", "file:"+(&url.URL{Path: path}).EscapedPath()+"?mode=ro&immutable=1")
	if err != nil {
		return err
	}
	defer sqlDB.Close()
	var result string
	if err := sqlDB.QueryRow("PRAGMA integrity_check").Scan(&result); err != nil {
		return fmt.Errorf("not a readable database: %w", err)
	}
	if result != "ok" {
		return errors.New("the file is damaged")
	}
	id, err := Meta(sqlDB, "key_id")
	if err != nil {
		return err
	}
	if !bytes.Equal(id, v.ID()) {
		return ErrWrongKey
	}
	return eachSealed(sqlDB, func(s sealed) error {
		if _, err := v.Open(s.context, s.value); err != nil {
			return fmt.Errorf("%s: %w", s.context, err)
		}
		return nil
	})
}

// Restore replaces the database at path with a backup. The server must be stopped.
// Sessions are dropped: a restored file must not bring an old login back.
func Restore(backup, path string, v *vault.Vault) error {
	if err := Check(backup, v); err != nil {
		return fmt.Errorf("backup: %w", err)
	}
	data, err := os.ReadFile(backup)
	if err != nil {
		return err
	}
	tmp := path + ".restore"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	defer os.Remove(tmp)
	db, err := Open(tmp, v)
	if err != nil {
		return err
	}
	_, err = db.Exec("DELETE FROM sessions")
	if err == nil {
		_, err = db.Exec("PRAGMA wal_checkpoint(TRUNCATE)")
	}
	if cerr := db.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return err
	}
	// The journal goes with its database: after a crash it holds the last changes. Nothing is
	// opened here, the old database may be the damaged one.
	old := path + ".before-restore"
	for _, suffix := range []string{"-wal", "-shm", ""} {
		if err := os.Remove(old + suffix); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	for _, suffix := range []string{"-wal", "-shm", ""} {
		if err := os.Rename(path+suffix, old+suffix); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	return os.Rename(tmp, path)
}

type sealed struct {
	context string
	value   []byte
	update  string
	args    []any
}

func eachSealed(q Querier, f func(sealed) error) error {
	var all []sealed
	rows, err := q.Query("SELECT id, variable_id, value FROM versions WHERE value IS NOT NULL")
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var id, variable int64
		var value []byte
		if err := rows.Scan(&id, &variable, &value); err != nil {
			return err
		}
		all = append(all, sealed{VersionContext(variable, id), value, "UPDATE versions SET value = ? WHERE id = ?", []any{id}})
	}
	if err := rows.Err(); err != nil {
		return err
	}
	rows.Close()
	var totp []byte
	switch err := q.QueryRow("SELECT totp_secret FROM account").Scan(&totp); {
	case err == nil:
		all = append(all, sealed{TOTPContext, totp, "UPDATE account SET totp_secret = ?", nil})
	case !errors.Is(err, sql.ErrNoRows):
		return err
	}
	for _, key := range sealedMeta {
		value, err := Meta(q, key)
		if err != nil {
			return err
		}
		if value != nil {
			all = append(all, sealed{"meta:" + key, value, "UPDATE meta SET value = ? WHERE key = ?", []any{key}})
		}
	}
	for _, s := range all {
		if err := f(s); err != nil {
			return err
		}
	}
	return nil
}

// Rekey seals everything again with another master key, all or nothing.
func (db *DB) Rekey(next *vault.Vault) error {
	err := db.Tx(func(tx *sql.Tx) error {
		err := eachSealed(tx, func(s sealed) error {
			plain, err := db.Vault.Open(s.context, s.value)
			if err != nil {
				return fmt.Errorf("%s: %w", s.context, err)
			}
			_, err = tx.Exec(s.update, append([]any{next.Seal(s.context, plain)}, s.args...)...)
			return err
		})
		if err != nil {
			return err
		}
		return SetMeta(tx, "key_id", next.ID())
	})
	if err != nil {
		return err
	}
	db.Vault = next
	// Rewrites the file, so that no page sealed with the old key lingers.
	_, err = db.Exec("VACUUM")
	return err
}

// DefaultPath is the database file inside a data directory.
func DefaultPath(dir string) string { return filepath.Join(dir, "braise.db") }
