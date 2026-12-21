// Package hostconfig holds the Sonarr-style General settings that take
// effect when the process starts: where the API listens, the outbound proxy
// and the log level. Ported in behaviour from Sonarr's
// src/NzbDrone.Core/Configuration/ConfigFileProvider.cs and
// frontend/src/Settings/General/ (GPL-3.0); the code is written fresh.
//
// As in Sonarr, an environment variable overrides the stored value and the
// UI shows that field as locked: HTTP_ADDR (every bundled compose file sets
// it), HTTP_PROXY/HTTPS_PROXY, and LOG_LEVEL.
package hostconfig

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Config is what an admin can edit. The zero value is not valid; start from
// Default().
type Config struct {
	BindAddress string `json:"bindAddress"` // "*" or an IP address
	Port        int    `json:"port"`

	ProxyEnabled      bool   `json:"proxyEnabled"`
	ProxyType         string `json:"proxyType"` // "http" or "socks5"
	ProxyHostname     string `json:"proxyHostname"`
	ProxyPort         int    `json:"proxyPort"`
	ProxyUsername     string `json:"proxyUsername"`
	ProxyPassword     string `json:"proxyPassword,omitempty"`
	ProxyBypassFilter string `json:"proxyBypassFilter"` // comma-separated hosts, *.suffix allowed
	ProxyBypassLocal  bool   `json:"proxyBypassLocal"`

	LogLevel string `json:"logLevel"` // "warn", "info" or "debug"
}

// Overrides says which parts are fixed by the environment.
type Overrides struct {
	Listen   bool `json:"listen"`
	Proxy    bool `json:"proxy"`
	LogLevel bool `json:"logLevel"`
}

// Default matches the fixed internal API port of the compose stacks.
func Default() Config {
	return Config{
		BindAddress: "*", Port: 6970,
		ProxyType: "http", ProxyPort: 8080, ProxyBypassLocal: true,
		LogLevel: "info",
	}
}

// EnvOverrides reads which settings the environment pins.
func EnvOverrides() Overrides {
	has := func(keys ...string) bool {
		for _, k := range keys {
			if os.Getenv(k) != "" {
				return true
			}
		}
		return false
	}
	return Overrides{
		Listen:   has("HTTP_ADDR"),
		Proxy:    has("HTTP_PROXY", "http_proxy", "HTTPS_PROXY", "https_proxy"),
		LogLevel: has("LOG_LEVEL"),
	}
}

// Validate checks values before they are stored.
func (c Config) Validate() error {
	if c.BindAddress != "*" && net.ParseIP(c.BindAddress) == nil {
		return errors.New("invalid bind address: use * or an IP address")
	}
	if c.Port < 1 || c.Port > 65535 {
		return errors.New("invalid port: use 1 to 65535")
	}
	switch c.LogLevel {
	case "warn", "info", "debug":
	default:
		return errors.New("invalid log level: use warn, info or debug")
	}
	if c.ProxyType != "http" && c.ProxyType != "socks5" {
		return errors.New("invalid proxy type: use http or socks5")
	}
	if c.ProxyEnabled {
		if c.ProxyHostname == "" || strings.ContainsAny(c.ProxyHostname, "/@ ") {
			return errors.New("invalid proxy hostname: use a host name or IP address")
		}
		if c.ProxyPort < 1 || c.ProxyPort > 65535 {
			return errors.New("invalid proxy port: use 1 to 65535")
		}
	}
	return nil
}

// ListenAddr is the address the API should bind.
func (c Config) ListenAddr() string {
	host := c.BindAddress
	if host == "*" {
		host = ""
	}
	return net.JoinHostPort(host, strconv.Itoa(c.Port))
}

// Load returns the stored config on top of the defaults.
func Load(ctx context.Context, db *pgxpool.Pool) (Config, error) {
	c := Default()
	var raw []byte
	if err := db.QueryRow(ctx, `SELECT host_config FROM app_settings WHERE id = TRUE`).Scan(&raw); err != nil {
		return c, fmt.Errorf("loading host config: %w", err)
	}
	if err := json.Unmarshal(raw, &c); err != nil {
		return Default(), fmt.Errorf("decoding host config: %w", err)
	}
	return c, nil
}

// Save stores a validated config.
func Save(ctx context.Context, db *pgxpool.Pool, c Config) error {
	raw, err := json.Marshal(c)
	if err != nil {
		return err
	}
	_, err = db.Exec(ctx, `UPDATE app_settings SET host_config = $1 WHERE id = TRUE`, raw)
	return err
}

var (
	mu      sync.RWMutex
	running *Config
)

// RestartRequired reports whether stored differs from what this process
// applied at startup, ignoring parts the environment pins anyway.
func RestartRequired(stored Config) bool {
	mu.RLock()
	defer mu.RUnlock()
	if running == nil {
		return false
	}
	a, b, o := *running, stored, EnvOverrides()
	for _, c := range []*Config{&a, &b} {
		if o.Listen {
			c.BindAddress, c.Port = "", 0
		}
		if o.LogLevel {
			c.LogLevel = ""
		}
		if o.Proxy || !c.ProxyEnabled {
			c.ProxyEnabled, c.ProxyType, c.ProxyHostname, c.ProxyPort = false, "", "", 0
			c.ProxyUsername, c.ProxyPassword, c.ProxyBypassFilter, c.ProxyBypassLocal = "", "", "", false
		}
	}
	return a != b
}

var level = new(slog.LevelVar)

// LogAllRequests is false at the "warn" level, where only failed requests
// are logged.
func LogAllRequests() bool { return level.Level() <= slog.LevelInfo }

var baseTransport = http.DefaultTransport.(*http.Transport).Clone()

// Apply makes c the running configuration: log level, then the transport
// every outbound client shares. Call once at startup.
func Apply(c Config) {
	o := EnvOverrides()

	name := c.LogLevel
	if o.LogLevel {
		name = strings.ToLower(os.Getenv("LOG_LEVEL"))
	}
	switch name {
	case "debug":
		level.Set(slog.LevelDebug)
	case "warn":
		level.Set(slog.LevelWarn)
	default:
		level.Set(slog.LevelInfo)
	}
	slog.SetLogLoggerLevel(level.Level())

	t := baseTransport.Clone()
	if c.ProxyEnabled && !o.Proxy {
		t.Proxy = c.proxyFunc()
	}
	http.DefaultTransport = &debugTransport{next: t}

	mu.Lock()
	defer mu.Unlock()
	applied := c
	running = &applied
}

func (c Config) proxyFunc() func(*http.Request) (*url.URL, error) {
	u := &url.URL{Scheme: c.ProxyType, Host: net.JoinHostPort(c.ProxyHostname, strconv.Itoa(c.ProxyPort))}
	if c.ProxyUsername != "" {
		u.User = url.UserPassword(c.ProxyUsername, c.ProxyPassword)
	}
	return func(r *http.Request) (*url.URL, error) {
		if c.bypass(r.URL.Hostname()) {
			return nil, nil
		}
		return u, nil
	}
}

func (c Config) bypass(host string) bool {
	host = strings.ToLower(host)
	if c.ProxyBypassLocal {
		ip := net.ParseIP(host)
		if ip != nil && (ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast()) {
			return true
		}
		// Bare names are LAN or Docker-network hosts.
		if ip == nil && !strings.Contains(host, ".") {
			return true
		}
	}
	for _, p := range strings.Split(strings.ToLower(c.ProxyBypassFilter), ",") {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		if suffix, ok := strings.CutPrefix(p, "*"); ok {
			if strings.HasSuffix(host, suffix) {
				return true
			}
		} else if host == p {
			return true
		}
	}
	return false
}

// debugTransport logs outbound calls at debug level. Only the host is
// logged: paths and queries carry API keys and webhook tokens.
type debugTransport struct{ next http.RoundTripper }

func (d *debugTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	resp, err := d.next.RoundTrip(r)
	if level.Level() <= slog.LevelDebug {
		status := 0
		if resp != nil {
			status = resp.StatusCode
		}
		slog.Debug("outbound request", "method", r.Method, "host", r.URL.Host, "status", status, "failed", err != nil)
	}
	return resp, err
}
