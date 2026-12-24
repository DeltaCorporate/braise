package config

import "testing"

func TestProxy(t *testing.T) {
	for _, c := range []struct {
		proxy, tls string
		ok, plain  bool
	}{
		{"", "", true, false},
		{"", "off", true, false},
		{"192.0.2.10", "", true, true},
		{"192.0.2.10", "on", true, false},
		{"", "on", false, false},
		{"192.0.2.10", "yes", false, false}, // never plain HTTP by mistake
	} {
		t.Setenv("BRAISE_HOSTS", "vault.test")
		t.Setenv("BRAISE_PROXY", c.proxy)
		t.Setenv("BRAISE_PROXY_TLS", c.tls)
		cfg, err := Load()
		if (err == nil) != c.ok || c.ok && cfg.PlainHTTP() != c.plain {
			t.Errorf("%+v: %v", c, err)
		}
	}
}
