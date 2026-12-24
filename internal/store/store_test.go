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
