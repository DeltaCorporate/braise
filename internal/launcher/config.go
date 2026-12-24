package launcher

import (
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"net/url"
	"os"
	"strings"
	"syscall"
	"time"

	"github.com/DeltaCorporate/braise/internal/brand"
)

// Config is read from the BRAISE_* variables, which the application never sees.
type Config struct {
	URL           *url.URL
	Token         string
	TLS           *tls.Config
	CacheDir      string // empty: no local copy
	HotDir        string // empty: live changes are off
	HotSignal     syscall.Signal
	Health        string
	Grace         time.Duration
	HealthTimeout time.Duration
	StopTimeout   time.Duration
	BootTimeout   time.Duration
}

var signals = map[string]syscall.Signal{
	"HUP": syscall.SIGHUP, "INT": syscall.SIGINT, "TERM": syscall.SIGTERM, "QUIT": syscall.SIGQUIT,
	"USR1": syscall.SIGUSR1, "USR2": syscall.SIGUSR2, "WINCH": syscall.SIGWINCH,
}

func setting(name string) string { return strings.TrimSpace(os.Getenv(brand.EnvPrefix + name)) }

func duration(name string, fallback time.Duration, errs *[]error) time.Duration {
	v := setting(name)
	if v == "" {
		return fallback
	}
	d, err := time.ParseDuration(v)
	if err != nil || d <= 0 {
		*errs = append(*errs, fmt.Errorf("%s%s: write a duration such as 10s", brand.EnvPrefix, name))
		return fallback
	}
	return d
}

// LoadConfig reads the environment.
func LoadConfig() (*Config, error) {
	var errs []error
	fail := func(name, text string) { errs = append(errs, fmt.Errorf("%s%s: %s", brand.EnvPrefix, name, text)) }
	c := &Config{
		Token:         setting("TOKEN"),
		CacheDir:      setting("CACHE_DIR"),
		Health:        setting("HEALTH_URL"),
		Grace:         duration("GRACE", 10*time.Second, &errs),
		HealthTimeout: duration("HEALTH_TIMEOUT", time.Minute, &errs),
		StopTimeout:   duration("STOP_TIMEOUT", 8*time.Second, &errs),
		BootTimeout:   duration("BOOT_TIMEOUT", 10*time.Second, &errs),
	}
	var err error
	if c.URL, err = url.Parse(setting("URL")); err != nil || c.URL.Scheme != "https" || c.URL.Host == "" {
		fail("URL", "write the address of the server, starting with https://")
	}
	if file := setting("TOKEN_FILE"); file != "" {
		raw, err := os.ReadFile(file)
		if err != nil {
			errs = append(errs, fmt.Errorf("%sTOKEN_FILE: %w", brand.EnvPrefix, err))
		}
		c.Token = strings.TrimSpace(string(raw))
	}
	if !strings.HasPrefix(c.Token, brand.TokenPrefix) {
		// Never quote it.
		fail("TOKEN_FILE", "a token starting with "+brand.TokenPrefix+" is needed")
	}
	c.TLS = &tls.Config{MinVersion: tls.VersionTLS12, NextProtos: []string{"http/1.1"}}
	if file := setting("CA_FILE"); file != "" {
		raw, err := os.ReadFile(file)
		if err != nil {
			errs = append(errs, fmt.Errorf("%sCA_FILE: %w", brand.EnvPrefix, err))
		} else {
			c.TLS.RootCAs = x509.NewCertPool()
			if !c.TLS.RootCAs.AppendCertsFromPEM(raw) {
				fail("CA_FILE", "no certificate in this file")
			}
		}
	}
	if s := setting("HOT_SIGNAL"); s != "" {
		sig, ok := signals[strings.TrimPrefix(strings.ToUpper(s), "SIG")]
		if !ok {
			fail("HOT_SIGNAL", "unknown signal")
		}
		c.HotSignal = sig
	}
	if c.Health != "" {
		if u, err := url.Parse(c.Health); err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
			fail("HEALTH_URL", "write an address such as http://127.0.0.1:3000/health")
		}
	}
	if !strings.EqualFold(setting("HOT"), "off") {
		if c.HotDir, err = hotDir(setting("HOT_DIR")); err != nil {
			errs = append(errs, err)
		}
	}
	return c, errors.Join(errs...)
}

// childEnv is the environment of the application: ours, without our own settings, then the vault.
func childEnv(vars []item, hot *hotFile) []string {
	set := map[string]bool{}
	for _, v := range vars {
		set[v.Name] = true
	}
	var out []string
	for _, kv := range os.Environ() {
		name, _, _ := strings.Cut(kv, "=")
		if !strings.HasPrefix(name, brand.EnvPrefix) && !set[name] {
			out = append(out, kv)
		}
	}
	for _, v := range vars {
		if !v.Gone {
			out = append(out, v.Name+"="+v.Value)
		}
	}
	if hot != nil {
		out = append(out, brand.EnvPrefix+"HOT_FILE="+hot.path, brand.EnvPrefix+"HOT_ACK="+hot.ack)
	}
	return out
}
