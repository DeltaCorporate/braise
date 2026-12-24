package main

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"os"
	"slices"
	"sync"
	"time"

	"github.com/DeltaCorporate/braise/internal/config"
)

// certFiles reads a provided certificate again when its file changes, for automatic renewals.
type certFiles struct {
	cert, key string

	mu     sync.Mutex
	loaded *tls.Certificate
	stamp  time.Time
}

func (c *certFiles) get(*tls.ClientHelloInfo) (*tls.Certificate, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	info, err := os.Stat(c.cert)
	if err == nil && (c.loaded == nil || !info.ModTime().Equal(c.stamp)) {
		var pair tls.Certificate
		if pair, err = tls.LoadX509KeyPair(c.cert, c.key); err == nil {
			c.loaded, c.stamp = &pair, info.ModTime()
		}
	}
	if c.loaded == nil {
		return nil, err
	}
	return c.loaded, nil // the previous one still works during a renewal
}

// proxyOnly drops the connections that do not come from the configured proxy.
type proxyOnly struct {
	net.Listener
	allowed []netip.Prefix
}

func (p *proxyOnly) Accept() (net.Conn, error) {
	for {
		conn, err := p.Listener.Accept()
		if err != nil {
			return nil, err
		}
		addr, err := netip.ParseAddrPort(conn.RemoteAddr().String())
		ip := addr.Addr().Unmap().WithZone("")
		if err == nil && (ip.IsLoopback() || slices.ContainsFunc(p.allowed, func(n netip.Prefix) bool { return n.Contains(ip) })) {
			return conn, nil
		}
		conn.Close()
	}
}

// health is used by the container health check: it only talks to this machine.
func health() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	_, port, err := net.SplitHostPort(cfg.Listen)
	if err != nil {
		return err
	}
	scheme := "https"
	if len(cfg.Proxy) > 0 {
		scheme = "http"
	}
	client := &http.Client{Transport: &http.Transport{
		// The certificate names the public host, not 127.0.0.1, and nothing secret is sent.
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true, ServerName: cfg.Hosts[0]},
	}}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("%s://127.0.0.1:%s/healthz", scheme, port), nil)
	if err != nil {
		return err
	}
	res, err := client.Do(req)
	if err != nil {
		return err
	}
	res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return errors.New(res.Status)
	}
	return nil
}
