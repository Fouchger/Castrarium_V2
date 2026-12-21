package hostconfig

import "testing"

func TestValidate(t *testing.T) {
	if err := Default().Validate(); err != nil {
		t.Fatalf("default invalid: %v", err)
	}
	for name, mutate := range map[string]func(*Config){
		"bind":       func(c *Config) { c.BindAddress = "example.com" },
		"port":       func(c *Config) { c.Port = 70000 },
		"level":      func(c *Config) { c.LogLevel = "trace" },
		"proxy host": func(c *Config) { c.ProxyEnabled, c.ProxyHostname = true, "http://x" },
	} {
		c := Default()
		mutate(&c)
		if c.Validate() == nil {
			t.Errorf("%s: accepted %+v", name, c)
		}
	}
}

func TestListenAddrAndBypass(t *testing.T) {
	c := Default()
	if got := c.ListenAddr(); got != ":6970" {
		t.Fatalf("ListenAddr=%q", got)
	}
	c.BindAddress = "::1"
	if got := c.ListenAddr(); got != "[::1]:6970" {
		t.Fatalf("ListenAddr=%q", got)
	}
	c.ProxyBypassFilter = "*.lan.example, plex.tv"
	for host, want := range map[string]bool{
		"192.168.1.5": true, "jellyfin": true, "a.lan.example": true, "plex.tv": true,
		"api.themoviedb.org": false, "8.8.8.8": false,
	} {
		if got := c.bypass(host); got != want {
			t.Errorf("bypass(%q)=%v want %v", host, got, want)
		}
	}
}
