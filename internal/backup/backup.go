// Package backup copies the database every day and keeps the last copies.
package backup

import (
	"context"
	"encoding/json"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/DeltaCorporate/braise/internal/brand"
	"github.com/DeltaCorporate/braise/internal/clock"
	"github.com/DeltaCorporate/braise/internal/fault"
	"github.com/DeltaCorporate/braise/internal/server"
	"github.com/DeltaCorporate/braise/internal/store"
)

const (
	metaKey = "backup"
	keep    = 14 // automatic ones
	keepNow = 5  // made by hand: they never push an automatic one out
	byHand  = "-manual"
)

// Service runs the backups.
type Service struct {
	db    *store.DB
	clock clock.Clock
	dir   string

	mu    sync.Mutex
	timer clock.Timer
}

// New returns the service and arms the next automatic backup.
func New(db *store.DB, c clock.Clock, dir string) (*Service, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	s := &Service{db: db, clock: c, dir: dir}
	return s, s.arm()
}

// Settings returns the settings: on by default, at night.
func (s *Service) Settings() (server.BackupSettings, error) {
	out := server.BackupSettings{Enabled: true, Time: "03:30", Timezone: "UTC"}
	raw, err := store.Meta(s.db, metaKey)
	if err != nil || raw == nil {
		return out, err
	}
	return out, json.Unmarshal(raw, &out)
}

// Configure saves the settings.
func (s *Service) Configure(in server.BackupSettings) error {
	if _, err := time.Parse("15:04", in.Time); err != nil {
		return fault.New(fault.Invalid, "Heure invalide.")
	}
	if _, err := time.LoadLocation(in.Timezone); err != nil || in.Timezone == "Local" {
		return fault.New(fault.Invalid, "Fuseau horaire inconnu.")
	}
	raw, err := json.Marshal(in)
	if err != nil {
		return err
	}
	if err := store.SetMeta(s.db, metaKey, raw); err != nil {
		return err
	}
	return s.arm()
}

// next returns the first occurrence of the chosen time after now.
func next(now time.Time, at string, zone *time.Location) time.Time {
	clockTime, _ := time.Parse("15:04", at)
	local := now.In(zone)
	for day := 0; ; day++ {
		t := time.Date(local.Year(), local.Month(), local.Day()+day, clockTime.Hour(), clockTime.Minute(), 0, 0, zone)
		if t.After(now) {
			return t
		}
	}
}

func (s *Service) arm() error {
	settings, err := s.Settings()
	if err != nil {
		return err
	}
	zone, err := time.LoadLocation(settings.Timezone)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.timer != nil {
		s.timer.Stop()
		s.timer = nil
	}
	if !settings.Enabled {
		return nil
	}
	now := s.clock.Now()
	s.timer = s.clock.AfterFunc(next(now, settings.Time, zone).Sub(now), func() {
		if name, err := s.run(""); err != nil {
			slog.Error("automatic backup failed", "error", err)
		} else {
			slog.Info("automatic backup done", "file", name)
		}
		if err := s.arm(); err != nil {
			slog.Error("automatic backup", "error", err)
		}
	})
	return nil
}

// Close stops the automatic backups.
func (s *Service) Close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.timer != nil {
		s.timer.Stop()
	}
}

// Now makes a backup by hand.
func (s *Service) Now() (string, error) { return s.run(byHand) }

// run makes a backup, checks it, and removes the oldest ones of its kind.
func (s *Service) run(kind string) (string, error) {
	name := brand.Slug + "-" + s.clock.Now().UTC().Format("20060102-150405") + kind + ".db"
	if err := s.db.Backup(context.Background(), filepath.Join(s.dir, name)); err != nil {
		return "", err
	}
	files, err := s.List()
	if err != nil {
		return "", err
	}
	manual := func(name string) bool { return strings.HasSuffix(name, byHand+".db") }
	files = slices.DeleteFunc(files, func(f server.BackupFile) bool { return manual(f.Name) != (kind == byHand) })
	limit := keep
	if kind == byHand {
		limit = keepNow
	}
	for _, f := range files[min(limit, len(files)):] {
		if err := os.Remove(filepath.Join(s.dir, f.Name)); err != nil {
			return "", err
		}
	}
	return name, nil
}

// List returns the backups, newest first.
func (s *Service) List() ([]server.BackupFile, error) {
	entries, err := os.ReadDir(s.dir)
	if err != nil {
		return nil, err
	}
	out := []server.BackupFile{}
	for _, e := range entries {
		stamp, ok := strings.CutPrefix(strings.TrimSuffix(strings.TrimSuffix(e.Name(), ".db"), byHand), brand.Slug+"-")
		at, err := time.Parse("20060102-150405", stamp)
		if !ok || err != nil || !strings.HasSuffix(e.Name(), ".db") {
			continue
		}
		info, err := e.Info()
		if err != nil {
			return nil, err
		}
		out = append(out, server.BackupFile{Name: e.Name(), Size: info.Size(), At: at.UnixMilli()})
	}
	slices.SortFunc(out, func(a, b server.BackupFile) int { return strings.Compare(b.Name, a.Name) })
	return out, nil
}
