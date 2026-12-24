// Package pki gives the server a certificate from its own local authority.
package pki

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"database/sql"
	"encoding/pem"
	"errors"
	"math/big"
	"net"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/DeltaCorporate/braise/internal/brand"
	"github.com/DeltaCorporate/braise/internal/clock"
	"github.com/DeltaCorporate/braise/internal/store"
)

const (
	caLife    = 10 * 365 * 24 * time.Hour
	leafLife  = 90 * 24 * time.Hour
	leafRenew = 30 * 24 * time.Hour
)

// Authority signs short-lived certificates for the configured hosts. Its key is sealed in
// the database, and the certificate can only vouch for those hosts.
type Authority struct {
	clock clock.Clock
	hosts []string
	cert  *x509.Certificate
	key   *ecdsa.PrivateKey

	mu   sync.Mutex
	leaf *tls.Certificate
}

// Load reads the authority, or creates it when it is missing or made for other hosts.
// created tells the caller that launchers and browsers need the new certificate.
func Load(db *store.DB, c clock.Clock, hosts []string) (a *Authority, created bool, err error) {
	if len(hosts) == 0 {
		return nil, false, errors.New("no host configured")
	}
	sorted := slices.Sorted(slices.Values(hosts))
	want := strings.Join(slices.Compact(sorted), ",")
	err = db.Tx(func(tx *sql.Tx) error {
		have, err := store.Meta(tx, "ca_hosts")
		if err != nil {
			return err
		}
		if string(have) == want {
			a, err = read(db, tx)
			if err != nil {
				return err
			}
			if a != nil && c.Now().Before(a.cert.NotAfter.Add(-leafLife)) {
				return nil
			}
		}
		created = true
		a, err = create(db, tx, c, hosts, want)
		return err
	})
	if err != nil {
		return nil, false, err
	}
	a.clock, a.hosts = c, hosts
	return a, created, nil
}

func read(db *store.DB, tx *sql.Tx) (*Authority, error) {
	der, err := store.Meta(tx, "ca_cert")
	if err != nil || der == nil {
		return nil, err
	}
	rawKey, err := db.SealedMeta(tx, "ca_key")
	if err != nil || rawKey == nil {
		return nil, err
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		return nil, err
	}
	key, err := x509.ParseECPrivateKey(rawKey)
	if err != nil {
		return nil, err
	}
	return &Authority{cert: cert, key: key}, nil
}

func serial() *big.Int {
	n, _ := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 126))
	return n
}

func split(hosts []string) (names []string, ips []net.IP) {
	for _, h := range hosts {
		if ip := net.ParseIP(h); ip != nil {
			ips = append(ips, ip)
		} else {
			names = append(names, h)
		}
	}
	return names, ips
}

func create(db *store.DB, tx *sql.Tx, c clock.Clock, hosts []string, label string) (*Authority, error) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, err
	}
	names, ips := split(hosts)
	now := c.Now()
	template := &x509.Certificate{
		SerialNumber:                serial(),
		Subject:                     pkix.Name{CommonName: brand.Name + " · " + hosts[0]},
		NotBefore:                   now.Add(-time.Hour),
		NotAfter:                    now.Add(caLife),
		IsCA:                        true,
		BasicConstraintsValid:       true,
		MaxPathLenZero:              true,
		KeyUsage:                    x509.KeyUsageCertSign,
		ExtKeyUsage:                 []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		PermittedDNSDomainsCritical: true,
		PermittedDNSDomains:         names,
	}
	if len(names) == 0 {
		// An empty list would mean "any name": allow one that cannot exist.
		template.PermittedDNSDomains = []string{"none.invalid"}
	}
	for _, ip := range ips {
		if v4 := ip.To4(); v4 != nil {
			template.PermittedIPRanges = append(template.PermittedIPRanges, &net.IPNet{IP: v4, Mask: net.CIDRMask(32, 32)})
		} else {
			template.PermittedIPRanges = append(template.PermittedIPRanges, &net.IPNet{IP: ip, Mask: net.CIDRMask(128, 128)})
		}
	}
	if len(ips) == 0 {
		template.ExcludedIPRanges = []*net.IPNet{
			{IP: net.IPv4zero.To4(), Mask: net.CIDRMask(0, 32)},
			{IP: net.IPv6zero, Mask: net.CIDRMask(0, 128)},
		}
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		return nil, err
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		return nil, err
	}
	rawKey, err := x509.MarshalECPrivateKey(key)
	if err != nil {
		return nil, err
	}
	if err := db.SetSealedMeta(tx, "ca_key", rawKey); err != nil {
		return nil, err
	}
	if err := store.SetMeta(tx, "ca_cert", der); err != nil {
		return nil, err
	}
	return &Authority{cert: cert, key: key}, store.SetMeta(tx, "ca_hosts", []byte(label))
}

// PEM is the public certificate to give to launchers and browsers.
func (a *Authority) PEM() []byte {
	return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: a.cert.Raw})
}

// GetCertificate returns the current leaf, signing a new one a month before it expires.
// The leaf key stays in memory.
func (a *Authority) GetCertificate(*tls.ClientHelloInfo) (*tls.Certificate, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	now := a.clock.Now()
	if a.leaf != nil && now.Before(a.leaf.Leaf.NotAfter.Add(-leafRenew)) {
		return a.leaf, nil
	}
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, err
	}
	names, ips := split(a.hosts)
	template := &x509.Certificate{
		SerialNumber: serial(),
		Subject:      pkix.Name{CommonName: a.hosts[0]},
		NotBefore:    now.Add(-time.Hour),
		NotAfter:     now.Add(leafLife),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		DNSNames:     names,
		IPAddresses:  ips,
	}
	der, err := x509.CreateCertificate(rand.Reader, template, a.cert, &key.PublicKey, a.key)
	if err != nil {
		return nil, err
	}
	leaf, err := x509.ParseCertificate(der)
	if err != nil {
		return nil, err
	}
	a.leaf = &tls.Certificate{Certificate: [][]byte{der, a.cert.Raw}, PrivateKey: key, Leaf: leaf}
	return a.leaf, nil
}
