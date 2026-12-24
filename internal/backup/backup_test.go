package backup

import (
	"bytes"
	"path/filepath"
	"testing"
	"time"

	"github.com/DeltaCorporate/braise/internal/clock"
	"github.com/DeltaCorporate/braise/internal/server"
	"github.com/DeltaCorporate/braise/internal/store"
	"github.com/DeltaCorporate/braise/internal/vault"
)

func TestAutomaticBackups(t *testing.T) {
	v, _ := vault.New(bytes.Repeat([]byte{4}, vault.KeySize))
	dir := t.TempDir()
	db, err := store.Open(store.DefaultPath(dir), v)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	c := clock.NewFake(time.Date(2026, 12, 24, 20, 0, 0, 0, time.UTC))
	s, err := New(db, c, filepath.Join(dir, "backups"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err := s.Configure(server.BackupSettings{Enabled: true, Time: "25:00", Timezone: "UTC"}); err == nil {
		t.Fatal("bad time accepted")
	}
	if err := s.Configure(server.BackupSettings{Enabled: true, Time: "03:30", Timezone: "Europe/Paris"}); err != nil {
		t.Fatal(err)
	}
	for day := range keep + 3 {
		c.Set(time.Date(2026, 12, 25+day, 2, 30, 0, 0, time.UTC)) // 03:30 in Paris
		want := time.Date(2026, 12, 25+day, 2, 30, 0, 0, time.UTC).UnixMilli()
		var files []server.BackupFile
		for range 1000 {
			if files, _ = s.List(); len(files) > 0 && files[0].At == want && c.Pending() == 1 {
				break
			}
			time.Sleep(2 * time.Millisecond)
		}
		if len(files) == 0 || files[0].At != want {
			t.Fatalf("day %d: no backup", day)
		}
		if err := store.Check(filepath.Join(dir, "backups", files[0].Name), v); err != nil {
			t.Fatal(err)
		}
	}
	if files, _ := s.List(); len(files) != keep {
		t.Fatalf("%d backups kept", len(files))
	}
	// Backups by hand never push an automatic one out.
	for range keep * 2 {
		c.Advance(time.Second)
		if _, err := s.Now(); err != nil {
			t.Fatal(err)
		}
	}
	if files, _ := s.List(); len(files) != keep+keepNow {
		t.Fatalf("%d backups kept", len(files))
	}
}

func TestNextFollowsSummerTime(t *testing.T) {
	paris, err := time.LoadLocation("Europe/Paris")
	if err != nil {
		t.Skip(err)
	}
	// Clocks move forward on 28 March 2027: the day has 23 hours.
	got := next(time.Date(2027, 3, 27, 3, 30, 0, 0, paris), "03:30", paris)
	if got.Sub(time.Date(2027, 3, 27, 3, 30, 0, 0, paris)) != 23*time.Hour {
		t.Fatal(got)
	}
}
