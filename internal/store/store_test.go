package store

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/DeltaCorporate/braise/internal/vault"
)

const secret = "fake-secret-that-must-stay-hidden"

func key(t *testing.T, fill byte) *vault.Vault {
	t.Helper()
	v, err := vault.New(bytes.Repeat([]byte{fill}, vault.KeySize))
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func fill(t *testing.T, db *DB) {
	t.Helper()
	err := db.Tx(func(tx *sql.Tx) error {
		for _, q := range []string{
			"INSERT INTO projects (id, name, created_at) VALUES (1, 'demo', 0)",
			"INSERT INTO environments (id, project_id, name, position) VALUES (1, 1, 'Production', 0)",
			"INSERT INTO variables (id, env_id, name, changed_at) VALUES (1, 1, 'A', 0)",
		} {
			if _, err := tx.Exec(q); err != nil {
				return err
			}
		}
		if _, err := tx.Exec("INSERT INTO versions (id, variable_id, value, status, author, created_at) VALUES (1, 1, ?, 'active', 'me', 0)",
			db.Vault.Seal(VersionContext(1, 1), []byte(secret))); err != nil {
			return err
		}
		if _, err := tx.Exec("INSERT INTO sessions (hash, csrf, verified, created_at, seen_at, confirmed_at, expires_at, ip, agent) VALUES (x'00', '', 1, 0, 0, 0, 0, '', '')"); err != nil {
			return err
		}
		return db.SetSealedMeta(tx, "ca_key", []byte(secret))
	})
	if err != nil {
		t.Fatal(err)
	}
}

func readBack(t *testing.T, db *DB) string {
	t.Helper()
	var sealed []byte
	if err := db.QueryRow("SELECT value FROM versions WHERE id = 1").Scan(&sealed); err != nil {
		t.Fatal(err)
	}
	plain, err := db.Vault.Open(VersionContext(1, 1), sealed)
	if err != nil {
		t.Fatal(err)
	}
	return string(plain)
}

func TestNothingReadableOnDisk(t *testing.T) {
	dir := t.TempDir()
	db, err := Open(DefaultPath(dir), key(t, 1))
	if err != nil {
		t.Fatal(err)
	}
	fill(t, db)
	if err := db.Backup(context.Background(), filepath.Join(dir, "copy.db")); err != nil {
		t.Fatal(err)
	}
	files, _ := filepath.Glob(filepath.Join(dir, "*"))
	if len(files) < 3 {
		t.Fatalf("expected the database, its WAL and the backup: %v", files)
	}
	for _, f := range files {
		data, _ := os.ReadFile(f)
		if bytes.Contains(data, []byte(secret)) {
			t.Errorf("%s holds a readable value", f)
		}
		if info, _ := os.Stat(f); info.Mode().Perm()&0o077 != 0 {
			t.Errorf("%s is readable by others: %v", f, info.Mode())
		}
	}
	db.Close()
}

func TestWrongKeyIsRefused(t *testing.T) {
	path := DefaultPath(t.TempDir())
	db, err := Open(path, key(t, 1))
	if err != nil {
		t.Fatal(err)
	}
	db.Close()
	if _, err := Open(path, key(t, 2)); !errors.Is(err, ErrWrongKey) {
		t.Fatal(err)
	}
}

func TestBackupRestore(t *testing.T) {
	dir := t.TempDir()
	path, copyPath := DefaultPath(dir), filepath.Join(dir, "copy.db")
	db, err := Open(path, key(t, 1))
	if err != nil {
		t.Fatal(err)
	}
	fill(t, db)
	if err := db.Backup(context.Background(), copyPath); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("DELETE FROM projects"); err != nil {
		t.Fatal(err)
	}
	db.Close()

	if err := Restore(copyPath, path, key(t, 2)); !errors.Is(err, ErrWrongKey) {
		t.Fatalf("a backup sealed with another key must be refused: %v", err)
	}
	if err := Restore(copyPath, path, key(t, 1)); err != nil {
		t.Fatal(err)
	}
	db, err = Open(path, key(t, 1))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if got := readBack(t, db); got != secret {
		t.Fatal("the value did not come back")
	}
	var sessions int
	db.QueryRow("SELECT count(*) FROM sessions").Scan(&sessions)
	if sessions != 0 {
		t.Fatal("a restore must not bring sessions back")
	}
}

func TestDamagedBackupIsRefused(t *testing.T) {
	dir := t.TempDir()
	bad := filepath.Join(dir, "bad.db")
	os.WriteFile(bad, []byte(strings.Repeat("not a database ", 500)), 0o600)
	if err := Restore(bad, DefaultPath(dir), key(t, 1)); err == nil {
		t.Fatal("expected an error")
	}
}

func TestRekey(t *testing.T) {
	path := DefaultPath(t.TempDir())
	db, err := Open(path, key(t, 1))
	if err != nil {
		t.Fatal(err)
	}
	fill(t, db)
	if err := db.Rekey(key(t, 2)); err != nil {
		t.Fatal(err)
	}
	if readBack(t, db) != secret {
		t.Fatal("value lost")
	}
	if v, err := db.SealedMeta(db, "ca_key"); err != nil || string(v) != secret {
		t.Fatal("setting lost", err)
	}
	db.Close()
	if _, err := Open(path, key(t, 1)); !errors.Is(err, ErrWrongKey) {
		t.Fatal("the old key must be refused", err)
	}
}

func TestAuditIsAppendOnly(t *testing.T) {
	db, err := Open(DefaultPath(t.TempDir()), key(t, 1))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec("INSERT INTO audit (at, actor, action, target) VALUES (0, 'a', 'b', 'c')"); err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{"DELETE FROM audit", "UPDATE audit SET actor = 'x'"} {
		if _, err := db.Exec(q); err == nil {
			t.Errorf("%s must fail", q)
		}
	}
}

// After a crash the last changes are only in the journal: they must follow the old database.
func TestRestoreKeepsTheOldJournal(t *testing.T) {
	live, dir := t.TempDir(), t.TempDir()
	db, err := Open(DefaultPath(live), key(t, 1))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	copyPath := filepath.Join(dir, "copy.db")
	if err := db.Backup(context.Background(), copyPath); err != nil {
		t.Fatal(err)
	}
	fill(t, db)
	path := DefaultPath(dir)
	for _, suffix := range []string{"", "-wal"} { // as a crash leaves them
		data, err := os.ReadFile(DefaultPath(live) + suffix)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path+suffix, data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := Restore(copyPath, path, key(t, 1)); err != nil {
		t.Fatal(err)
	}
	old, err := Open(path+".before-restore", key(t, 1))
	if err != nil {
		t.Fatal(err)
	}
	defer old.Close()
	if readBack(t, old) != secret {
		t.Fatal("the last change is lost")
	}
}

// openOld creates a database as release 1.1.0 left it.
func openOld(t *testing.T, path string) *DB {
	t.Helper()
	all := migrations
	migrations = all[:1]
	defer func() { migrations = all }()
	db, err := Open(path, key(t, 1))
	if err != nil {
		t.Fatal(err)
	}
	return db
}

func TestOldDatabaseKeepsEverything(t *testing.T) {
	path := DefaultPath(t.TempDir())
	db := openOld(t, path)
	fill(t, db)
	for _, q := range []string{
		"UPDATE variables SET active_version = 1, description = 'kept', hot = 1",
		"INSERT INTO variables (id, env_id, name, changed_at) VALUES (40, 1, 'DELETED', 0)",
		"DELETE FROM variables WHERE id = 40",
		"INSERT INTO apps (id, env_id, name, token_hash, token_at, created_at) VALUES (1, 1, 'api', x'01', 0, 0)",
		"INSERT INTO app_items (app_id, variable_id, version_id, confirmed) VALUES (1, 1, 1, 1)",
		"INSERT INTO rejections (app_id, version_id, reason, at) VALUES (1, 1, 'why', 0)",
	} {
		if _, err := db.Exec(q); err != nil {
			t.Fatal(q, err)
		}
	}
	db.Close()
	if _, err := Open(path, key(t, 2)); !errors.Is(err, ErrWrongKey) {
		t.Fatal(err)
	}

	db, err := Open(path, key(t, 1))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if readBack(t, db) != secret {
		t.Fatal("value lost")
	}
	var n int
	if err := db.QueryRow(`SELECT count(*) FROM variables v JOIN versions r ON r.id = v.active_version
		JOIN app_items i ON i.variable_id = v.id JOIN rejections j ON j.version_id = r.id
		WHERE v.app_id IS NULL AND v.name = 'A' AND v.description = 'kept' AND v.hot = 1`).Scan(&n); err != nil || n != 1 {
		t.Fatal(n, err)
	}
	res, err := db.Exec("INSERT INTO variables (env_id, app_id, name, changed_at) VALUES (1, 1, 'A', 0)")
	if err != nil {
		t.Fatal("the same name must be free at the other level", err)
	}
	if id, _ := res.LastInsertId(); id != 41 {
		t.Fatal("a number was given out twice", id)
	}
	if _, err := db.Exec("INSERT INTO variables (env_id, name, changed_at) VALUES (1, 'A', 0)"); err == nil {
		t.Fatal("two globals with one name")
	}
	// The links still work after the rebuild.
	if _, err := db.Exec("DELETE FROM projects"); err != nil {
		t.Fatal(err)
	}
	for _, table := range []string{"variables", "versions", "apps", "app_items", "rejections"} {
		if err := db.QueryRow("SELECT count(*) FROM " + table).Scan(&n); err != nil || n != 0 {
			t.Fatal(table, n, err)
		}
	}
}
