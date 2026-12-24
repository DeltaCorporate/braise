package pki

import (
	"bytes"
	"crypto/x509"
	"testing"
	"time"

	"github.com/DeltaCorporate/braise/internal/clock"
	"github.com/DeltaCorporate/braise/internal/store"
	"github.com/DeltaCorporate/braise/internal/vault"
)

func TestAuthority(t *testing.T) {
	v, _ := vault.New(bytes.Repeat([]byte{3}, vault.KeySize))
	db, err := store.Open(store.DefaultPath(t.TempDir()), v)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	c := clock.NewFake(time.Date(2026, 12, 24, 0, 0, 0, 0, time.UTC))
	hosts := []string{"braise.test", "192.0.2.7"}
	a, created, err := Load(db, c, hosts)
	if err != nil || !created {
		t.Fatal(created, err)
	}
	pool := x509.NewCertPool()
	pool.AppendCertsFromPEM(a.PEM())
	verify := func(name string) error {
		leaf, err := a.GetCertificate(nil)
		if err != nil {
			t.Fatal(err)
		}
		_, err = leaf.Leaf.Verify(x509.VerifyOptions{DNSName: name, Roots: pool, CurrentTime: c.Now()})
		return err
	}
	for _, h := range hosts {
		if err := verify(h); err != nil {
			t.Errorf("%s: %v", h, err)
		}
	}
	first, _ := a.GetCertificate(nil)
	c.Advance(61 * 24 * time.Hour)
	if second, _ := a.GetCertificate(nil); second == first {
		t.Error("the certificate must be renewed before it expires")
	}
	if err := verify("braise.test"); err != nil {
		t.Error(err)
	}

	again, created, err := Load(db, c, hosts)
	if err != nil || created || !bytes.Equal(again.PEM(), a.PEM()) {
		t.Fatal("the authority must survive a restart", created, err)
	}
	// The authority cannot vouch for another site.
	again.hosts = []string{"bank.example"}
	leaf, err := again.GetCertificate(nil)
	if err == nil {
		_, err = leaf.Leaf.Verify(x509.VerifyOptions{DNSName: "bank.example", Roots: pool, CurrentTime: c.Now()})
	}
	if err == nil {
		t.Fatal("name constraints are missing")
	}
	if _, created, _ := Load(db, c, []string{"other.test"}); !created {
		t.Fatal("new hosts need a new authority")
	}
}
