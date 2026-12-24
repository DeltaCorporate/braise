// Package config reads the server settings from the environment.
package config

import (
	"errors"
	"fmt"
	"net/netip"
	"os"
	"strings"

	"github.com/DeltaCorporate/braise/internal/brand"
)

// Private networks: the only clients accepted unless told otherwise.
var privateNetworks = "127.0.0.0/8,::1/128,10.0.0.0/8,172.16.0.0/12,192.168.0.0/16,169.254.0.0/16,100.64.0.0/10,fc00::/7,fe80::/10"

// Server is the configuration of the server.
type Server struct {
	Listen    string
	Data      string
	KeyFile   string
	Hosts     []string
	CertFile  string
	CertKey   string
	Networks  []netip.Prefix
	Proxy     []netip.Prefix // set: plain HTTP behind this proxy
	BackupDir string
}

func get(name, fallback string) string {
	if v := os.Getenv(brand.EnvPrefix + name); v != "" {
		return v
	}
	return fallback
}

func prefixes(name, fallback string) ([]netip.Prefix, error) {
	var out []netip.Prefix
	for part := range strings.SplitSeq(get(name, fallback), ",") {
		if part = strings.TrimSpace(part); part == "" {
			continue
		}
		p, err := netip.ParsePrefix(part)
		if err != nil {
			addr, aerr := netip.ParseAddr(part)
			if aerr != nil {
				return nil, fmt.Errorf("%s%s: %q is neither an address nor a network", brand.EnvPrefix, name, part)
			}
			p = netip.PrefixFrom(addr, addr.BitLen())
		}
		out = append(out, p.Masked())
	}
	return out, nil
}

// Load reads the configuration.
func Load() (*Server, error) {
	c := &Server{
		Listen:   get("LISTEN", ":8443"),
		Data:     get("DATA", "/data"),
		KeyFile:  get("MASTER_KEY_FILE", "/run/secrets/master_key"),
		CertFile: get("TLS_CERT", ""),
		CertKey:  get("TLS_KEY", ""),
	}
	c.BackupDir = get("BACKUPS", c.Data+"/backups")
	for h := range strings.SplitSeq(get("HOSTS", ""), ",") {
		if h = strings.ToLower(strings.Trim(strings.TrimSpace(h), "[]")); h != "" {
			c.Hosts = append(c.Hosts, h)
		}
	}
	var errs []error
	if len(c.Hosts) == 0 {
		errs = append(errs, errors.New(brand.EnvPrefix+"HOSTS is required: the names and addresses used to reach this server, separated by commas"))
	}
	if (c.CertFile == "") != (c.CertKey == "") {
		errs = append(errs, errors.New(brand.EnvPrefix+"TLS_CERT and "+brand.EnvPrefix+"TLS_KEY go together"))
	}
	var err error
	if c.Networks, err = prefixes("NETWORKS", privateNetworks); err != nil {
		errs = append(errs, err)
	}
	if c.Proxy, err = prefixes("PROXY", ""); err != nil {
		errs = append(errs, err)
	}
	return c, errors.Join(errs...)
}
