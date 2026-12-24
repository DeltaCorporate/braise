package auth

import (
	"bytes"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/DeltaCorporate/braise/internal/clock"
	"github.com/DeltaCorporate/braise/internal/fault"
	"github.com/DeltaCorporate/braise/internal/store"
	"github.com/DeltaCorporate/braise/internal/vault"
)

const password = "a fake test password"

// tooLong is refused without the slow password check.
var tooLong = strings.Repeat("x", 2000)

var me = Client{IP: "192.0.2.1", Agent: "test"}

type fixture struct {
	*Service
	t      *testing.T
	clock  *clock.Fake
	secret []byte
	db     *store.DB
	codes  []string
	token  string
}

func (f *fixture) code() string { return TOTPCode(f.secret, TOTPCounter(f.clock.Now())) }

// next moves to an unused code.
func (f *fixture) next() string { f.clock.Advance(30 * time.Second); return f.code() }

func setup(t *testing.T) *fixture {
	t.Helper()
	v, _ := vault.New(bytes.Repeat([]byte{7}, vault.KeySize))
	db, err := store.Open(store.DefaultPath(t.TempDir()), v)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	c := clock.NewFake(time.Date(2026, 12, 24, 20, 0, 0, 0, time.UTC))
	s, err := New(db, c)
	if err != nil {
		t.Fatal(err)
	}
	f := &fixture{Service: s, t: t, clock: c, db: db}
	text, _, err := s.StartSetup(s.SetupCode(), "braise.test", me)
	if err != nil {
		t.Fatal(err)
	}
	f.secret, _ = b32.DecodeString(text)
	f.token, f.codes, err = s.FinishSetup(s.SetupCode(), "Test", password, f.code(), me)
	if err != nil {
		t.Fatal(err)
	}
	return f
}

// session returns the first session, open for as long as the test runs.
func (f *fixture) session() Session {
	sess, err := f.lookup(f.token)
	if err != nil {
		f.t.Fatal(err)
	}
	return sess
}

func want(t *testing.T, err error, code string) {
	t.Helper()
	if !fault.Is(err, code) {
		t.Fatalf("got %v, want %s", err, code)
	}
}

func TestTOTPVectors(t *testing.T) {
	// RFC 6238, appendix B, last six digits.
	for unix, code := range map[int64]string{59: "287082", 1111111109: "081804", 20000000000: "353130"} {
		if got := TOTPCode([]byte("12345678901234567890"), TOTPCounter(time.Unix(unix, 0))); got != code {
			t.Errorf("%d: %s, want %s", unix, got, code)
		}
	}
}

func TestSetupHappensOnce(t *testing.T) {
	f := setup(t)
	if f.SetupCode() != "" {
		t.Fatal("the setup code must disappear")
	}
	if _, _, err := f.StartSetup("", "h", me); !fault.Is(err, fault.Conflict) {
		t.Fatal(err)
	}
	if _, err := f.Session(f.token); err != nil {
		t.Fatal("setup opens a session", err)
	}
	if len(f.codes) != recoveryCount {
		t.Fatal(f.codes)
	}
}

func TestSetupNeedsTheServerCode(t *testing.T) {
	v, _ := vault.New(bytes.Repeat([]byte{7}, vault.KeySize))
	db, _ := store.Open(store.DefaultPath(t.TempDir()), v)
	defer db.Close()
	s, _ := New(db, clock.NewFake(time.Unix(1e9, 0)))
	_, _, err := s.StartSetup("AAAA-AAAA-AAAA", "h", me)
	want(t, err, fault.WrongCode)
	_, _, err = s.FinishSetup(s.SetupCode(), "x", password, "000000", me)
	want(t, err, fault.WrongCode)
	s.StartSetup(s.SetupCode(), "h", me)
	_, _, err = s.FinishSetup(s.SetupCode(), "x", "short", "000000", me)
	want(t, err, fault.Invalid)
}

func TestLoginNeedsBothFactors(t *testing.T) {
	f := setup(t)
	_, err := f.Login("wrong", me)
	want(t, err, fault.WrongPass)
	half, err := f.Login(password, me)
	if err != nil {
		t.Fatal(err)
	}
	_, err = f.Session(half)
	want(t, err, fault.Unauthorized)
	_, _, err = f.Verify(half, "000000", me)
	want(t, err, fault.WrongCode)
	full, _, err := f.Verify(half, f.next(), me)
	if err != nil {
		t.Fatal(err)
	}
	if full == half {
		t.Fatal("the token must change")
	}
	if _, err := f.Session(full); err != nil {
		t.Fatal(err)
	}
	_, err = f.Session(half)
	want(t, err, fault.Unauthorized)
}

func TestCodeWorksOnce(t *testing.T) {
	f := setup(t)
	code := f.next()
	if err := f.Confirm(f.session(), code); err != nil {
		t.Fatal(err)
	}
	want(t, f.Confirm(f.session(), code), fault.WrongCode)
	if err := f.Confirm(f.session(), f.next()); err != nil {
		t.Fatal(err)
	}
}

func TestRecoveryCodeWorksOnceAndOnlyForLogin(t *testing.T) {
	f := setup(t)
	want(t, f.Confirm(f.session(), f.codes[0]), fault.WrongCode)
	half, _ := f.Login(password, me)
	if _, used, err := f.Verify(half, f.codes[0], me); err != nil || !used {
		t.Fatal(used, err)
	}
	half, _ = f.Login(password, me)
	_, _, err := f.Verify(half, f.codes[0], me)
	want(t, err, fault.WrongCode)
	if n, _ := f.RecoveryLeft(); n != recoveryCount-1 {
		t.Fatal(n)
	}
}

func TestLockout(t *testing.T) {
	f := setup(t)
	for range freeAttempts {
		_, err := f.Login("wrong", me)
		want(t, err, fault.WrongPass)
	}
	_, err := f.Login(password, me)
	want(t, err, fault.Blocked)
	// The lockout survives a restart of the server.
	again, _ := New(f.db, f.clock)
	_, err = again.Login(password, me)
	want(t, err, fault.Blocked)
	// Another address is not affected.
	if _, err := f.Login(password, Client{IP: "192.0.2.2"}); err != nil {
		t.Fatal(err)
	}
	f.clock.Advance(61 * time.Second)
	_, err = f.Login("wrong", me)
	want(t, err, fault.WrongPass)
	f.clock.Advance(61 * time.Second)
	_, err = f.Login(password, me)
	want(t, err, fault.Blocked) // twice as long
	f.clock.Advance(60 * time.Second)
	half, err := f.Login(password, me)
	if err != nil {
		t.Fatal(err)
	}
	// The password alone does not clear the counter: codes cannot be tried endlessly.
	_, _, err = f.Verify(half, "000000", me)
	want(t, err, fault.WrongCode)
	_, _, err = f.Verify(half, f.next(), me)
	want(t, err, fault.Blocked)
}

func TestSessionExpires(t *testing.T) {
	f := setup(t)
	f.clock.Advance(sessionIdle - time.Minute)
	if _, err := f.Session(f.token); err != nil {
		t.Fatal(err)
	}
	f.clock.Advance(sessionIdle)
	_, err := f.Session(f.token)
	want(t, err, fault.Unauthorized)

	half, _ := f.Login(password, me)
	f.clock.Advance(loginWindow)
	_, _, err = f.Verify(half, f.code(), me)
	want(t, err, fault.Unauthorized)
}

func TestSessionHasAnAbsoluteEnd(t *testing.T) {
	f := setup(t)
	for range 23 {
		f.clock.Advance(time.Hour)
		if _, err := f.Session(f.token); err != nil {
			t.Fatal(err)
		}
	}
	f.clock.Advance(time.Hour)
	_, err := f.Session(f.token)
	want(t, err, fault.Unauthorized)
}

func TestChangePasswordClosesOtherSessions(t *testing.T) {
	f := setup(t)
	half, _ := f.Login(password, me)
	other, _, _ := f.Verify(half, f.next(), me)
	sess, _ := f.Session(f.token)
	const next = "another fake password"
	want(t, f.ChangePassword(sess, "wrong", next, f.next()), fault.WrongPass)
	if err := f.ChangePassword(sess, password, next, f.next()); err != nil {
		t.Fatal(err)
	}
	_, err := f.Session(other)
	want(t, err, fault.Unauthorized)
	if _, err := f.Session(f.token); err != nil {
		t.Fatal(err)
	}
	_, err = f.Login(password, me)
	want(t, err, fault.WrongPass)
	if _, err := f.Login(next, me); err != nil {
		t.Fatal(err)
	}
}

func TestChangeAuthenticator(t *testing.T) {
	f := setup(t)
	sess, _ := f.Session(f.token)
	want(t, f.FinishNewTOTP(sess, "000000"), fault.Conflict)
	text, _, err := f.StartNewTOTP(sess, password, f.codes[1], "h")
	if err != nil {
		t.Fatal(err)
	}
	old := f.next()
	f.secret, _ = b32.DecodeString(text)
	want(t, f.FinishNewTOTP(sess, old), fault.WrongCode)
	if err := f.FinishNewTOTP(sess, f.code()); err != nil {
		t.Fatal(err)
	}
	if err := f.Confirm(f.session(), f.next()); err != nil {
		t.Fatal(err)
	}
}

func TestResetAccountKeepsTheVault(t *testing.T) {
	f := setup(t)
	f.db.Exec("INSERT INTO projects (name, created_at) VALUES ('demo', 0)")
	if err := ResetAccount(f.db); err != nil {
		t.Fatal(err)
	}
	s, _ := New(f.db, f.clock)
	if s.SetupCode() == "" {
		t.Fatal("a new setup must be possible")
	}
	var n int
	f.db.QueryRow("SELECT count(*) FROM projects").Scan(&n)
	if n != 1 {
		t.Fatal("projects lost")
	}
}

func TestParallelTriesDoNotGetAroundTheLimit(t *testing.T) {
	f := setup(t)
	sess := f.session()
	var wrong atomic.Int32
	var wg sync.WaitGroup
	for range 100 {
		wg.Go(func() {
			if fault.Is(f.Confirm(sess, "000000"), fault.WrongCode) {
				wrong.Add(1)
			}
		})
	}
	wg.Wait()
	if n := wrong.Load(); n != freeAttempts {
		t.Fatalf("%d codes were tried", n)
	}
}

func TestAStrangerCannotLockTheOwnerOut(t *testing.T) {
	f := setup(t)
	sess := f.session()
	for i := range 11 { // more than freeAttemptsAll failures
		for range freeAttempts {
			_, err := f.Login(tooLong, Client{IP: fmt.Sprintf("192.0.2.%d", 100+i)})
			want(t, err, fault.WrongPass)
		}
	}
	if err := f.Confirm(sess, f.next()); err != nil {
		t.Fatal(err)
	}
	half, err := f.Login(password, me)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := f.Verify(half, f.next(), me); err != nil {
		t.Fatal(err)
	}
}

func TestOneIPv6NetworkIsOneAddress(t *testing.T) {
	f := setup(t)
	for i := range freeAttempts {
		_, err := f.Login(tooLong, Client{IP: fmt.Sprintf("2001:db8::%d", i+1)})
		want(t, err, fault.WrongPass)
	}
	_, err := f.Login("wrong", Client{IP: "2001:db8::ffff"})
	want(t, err, fault.Blocked)
}

func TestCodesAtLoginShareALimit(t *testing.T) {
	f := setup(t)
	half, _ := f.Login(password, me)
	n := 0
	for i := range 200 {
		_, _, err := f.Verify(half, "000000", Client{IP: fmt.Sprintf("192.0.2.%d", i)})
		if fault.Is(err, fault.WrongCode) {
			n++
		}
	}
	if n != freeAttemptsAll {
		t.Fatal(n)
	}
}

func TestSessionIsRecentAfterACode(t *testing.T) {
	f := setup(t)
	if !f.session().Recent {
		t.Fatal("just signed in")
	}
	f.clock.Advance(confirmLife)
	sess := f.session()
	if sess.Recent {
		t.Fatal("too old")
	}
	want(t, f.Confirm(sess, "000000"), fault.WrongCode)
	if f.session().Recent {
		t.Fatal("a wrong code confirms nothing")
	}
	if err := f.Confirm(sess, f.next()); err != nil {
		t.Fatal(err)
	}
	if !f.session().Recent {
		t.Fatal("confirmed")
	}
}

func TestNameOfTheServerIsReserved(t *testing.T) {
	f := setup(t)
	_, err := f.Rename(" bRaIsE ")
	want(t, err, fault.Invalid)
}
