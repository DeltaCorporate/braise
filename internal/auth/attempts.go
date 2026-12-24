package auth

import (
	"database/sql"
	"errors"
	"fmt"
	"net/netip"
	"time"

	"github.com/DeltaCorporate/braise/internal/fault"
)

// bucket counts the failures of one origin.
type bucket struct {
	name string
	free int // failures before the first block
}

// byAddress is for what a stranger can try. An IPv6 network counts as one address: a single
// machine owns billions of them.
func byAddress(c Client) []bucket {
	name := c.IP
	if ip, err := netip.ParseAddr(c.IP); err == nil && ip.Is6() && !ip.Is4In6() {
		if p, err := ip.Prefix(64); err == nil {
			name = p.String()
		}
	}
	return []bucket{{"ip:" + name, freeAttempts}}
}

// atLogin is for the second factor of a login. The shared limit only counts people who already
// know the password: a stranger cannot use it to lock the owner out.
func atLogin(c Client) []bucket {
	return append(byAddress(c), bucket{"codes", freeAttemptsAll})
}

// bySession is for an open session: failures elsewhere never block it.
func bySession(sess Session) []bucket {
	return []bucket{{fmt.Sprintf("session:%d", sess.ID), freeAttempts}}
}

// attempt is one try, counted before the answer is known: parallel tries cannot all slip
// through the same open door.
type attempt struct {
	s     *Service
	who   []bucket
	until []int64 // block set by this very try, 0 when none
}

func (s *Service) attempt(who []bucket) (*attempt, error) {
	now := s.clock.Now()
	try := &attempt{s: s, who: who, until: make([]int64, len(who))}
	err := s.db.Tx(func(tx *sql.Tx) error {
		if _, err := tx.Exec("DELETE FROM attempts WHERE last_at < ? AND blocked_until < ?", now.Add(-forgetFailures).UnixMilli(), now.UnixMilli()); err != nil {
			return err
		}
		for _, b := range who {
			var until int64
			err := tx.QueryRow("SELECT blocked_until FROM attempts WHERE bucket = ?", b.name).Scan(&until)
			if err != nil && !errors.Is(err, sql.ErrNoRows) {
				return err
			}
			if wait := time.UnixMilli(until).Sub(now); wait > 0 {
				return blockedFor(wait)
			}
		}
		for i, b := range who {
			var n int
			if err := tx.QueryRow("INSERT INTO attempts (bucket, failures, last_at) VALUES (?, 1, ?) ON CONFLICT (bucket) DO UPDATE SET failures = failures + 1, last_at = excluded.last_at RETURNING failures",
				b.name, now.UnixMilli()).Scan(&n); err != nil {
				return err
			}
			if n < b.free {
				continue
			}
			// One minute, then twice as long each time, up to an hour.
			try.until[i] = now.Add(min(time.Minute<<min(n-b.free, 6), maxBlock)).UnixMilli()
			if _, err := tx.Exec("UPDATE attempts SET blocked_until = ? WHERE bucket = ?", try.until[i], b.name); err != nil {
				return err
			}
		}
		return nil
	})
	return try, err
}

// refund takes back this try, and keeps the earlier failures.
func (a *attempt) refund() error {
	return a.s.db.Tx(func(tx *sql.Tx) error {
		for i, b := range a.who {
			if _, err := tx.Exec("UPDATE attempts SET failures = failures - 1, blocked_until = CASE WHEN blocked_until = ? THEN 0 ELSE blocked_until END WHERE bucket = ?", a.until[i], b.name); err != nil {
				return err
			}
		}
		return nil
	})
}

// forgive clears the counters after a complete proof of identity.
func (a *attempt) forgive() error {
	return a.s.db.Tx(func(tx *sql.Tx) error {
		for _, b := range a.who {
			if _, err := tx.Exec("DELETE FROM attempts WHERE bucket = ?", b.name); err != nil {
				return err
			}
		}
		return nil
	})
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
