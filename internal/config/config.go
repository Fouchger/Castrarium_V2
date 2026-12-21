// Package config loads Castrarium's runtime configuration from environment variables.
package config

import (
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
)

// DevDatabaseURL and DevRedisAddr are the local-development defaults. They
// embed a well-known password, so Load refuses to use them when
// CASTRARIUM_ENV=production.
const (
	DevDatabaseURL = "postgres://castrarium:castrarium@localhost:5432/castrarium?sslmode=disable"
	DevRedisAddr   = "localhost:6379"
	// DefaultHTTPAddr matches the fixed internal API port used by every
	// compose stack and the Dockerfile's EXPOSE.
	DefaultHTTPAddr = ":6970"
)

// DefaultTrustedProxies are loopback and RFC1918/ULA ranges: the bundled
// nginx (and typical Docker/LAN reverse proxies) live here, a public client
// never does, so spoofed forwarding headers from the internet are ignored.
const DefaultTrustedProxies = "127.0.0.0/8,::1/128,10.0.0.0/8,172.16.0.0/12,192.168.0.0/16,fc00::/7"

// weakPasswords are credentials that shipped in earlier compose files and
// .env.example; production refuses to run with any of them.
var weakPasswords = map[string]bool{
	"castrarium": true,
	"password":   true,
	"postgres":   true,
	"changeme":   true,
}

// Config holds everything the API and worker processes need to connect to
// their dependencies. All fields are sourced from environment variables so
// the same binary runs identically in Docker, Compose, or bare metal.
type Config struct {
	Env         string
	HTTPAddr    string
	DatabaseURL string
	RedisAddr   string
	// RedisPassword authenticates against Redis (requirepass). Required in
	// production.
	RedisPassword     string
	WorkerConcurrency int
	// TMDBAPIKey enables TMDB-backed features (currently just the Login
	// page's backdrop images) when set. Get a free one at
	// https://www.themoviedb.org/settings/api. Left empty, those features
	// degrade gracefully rather than erroring.
	TMDBAPIKey string
	// TrustedProxies are the networks whose X-Real-IP / X-Forwarded-For
	// headers are believed (TRUSTED_PROXIES, comma-separated CIDRs or IPs).
	// Defaults to loopback and private ranges, which covers the bundled nginx.
	TrustedProxies []*net.IPNet
}

// IsProduction reports whether the process runs with CASTRARIUM_ENV=production.
func (c Config) IsProduction() bool { return strings.EqualFold(c.Env, "production") }

// Load reads Config from the environment, applying sane local-dev defaults
// for anything not set. Every secret-bearing variable (DATABASE_URL,
// REDIS_PASSWORD, TMDB_API_KEY) also accepts a <NAME>_FILE variant that
// names a file (e.g. a Docker secret) whose trimmed contents are the value.
func Load() (Config, error) {
	dbURL, err := getSecret("DATABASE_URL", DevDatabaseURL)
	if err != nil {
		return Config{}, err
	}
	redisPassword, err := getSecret("REDIS_PASSWORD", "")
	if err != nil {
		return Config{}, err
	}
	tmdbKey, err := getSecret("TMDB_API_KEY", "")
	if err != nil {
		return Config{}, err
	}

	cfg := Config{
		Env:           getEnv("CASTRARIUM_ENV", "development"),
		HTTPAddr:      getEnv("HTTP_ADDR", DefaultHTTPAddr),
		DatabaseURL:   dbURL,
		RedisAddr:     getEnv("REDIS_ADDR", DevRedisAddr),
		RedisPassword: redisPassword,
		TMDBAPIKey:    tmdbKey,
	}

	concurrency, err := strconv.Atoi(getEnv("WORKER_CONCURRENCY", "10"))
	if err != nil {
		return Config{}, fmt.Errorf("parsing WORKER_CONCURRENCY: %w", err)
	}
	cfg.WorkerConcurrency = concurrency

	proxies, err := parseTrustedProxies(getEnv("TRUSTED_PROXIES", DefaultTrustedProxies))
	if err != nil {
		return Config{}, err
	}
	cfg.TrustedProxies = proxies

	if err := cfg.validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

// validate refuses to start in production with default or missing
// credentials.
func (c Config) validate() error {
	if !c.IsProduction() {
		return nil
	}
	if c.DatabaseURL == DevDatabaseURL || hasWeakDBPassword(c.DatabaseURL) {
		return fmt.Errorf("CASTRARIUM_ENV=production: DATABASE_URL is unset or uses a default/weak password; set a generated one (see .env.example)")
	}
	if c.RedisPassword == "" || weakPasswords[strings.ToLower(c.RedisPassword)] {
		return fmt.Errorf("CASTRARIUM_ENV=production: REDIS_PASSWORD is unset or weak; set a generated one (see .env.example)")
	}
	return nil
}

// hasWeakDBPassword extracts the password from a postgres:// URL without
// pulling in a URL parser dependency on the error path.
func hasWeakDBPassword(dsn string) bool {
	rest, ok := strings.CutPrefix(dsn, "postgres://")
	if !ok {
		rest, ok = strings.CutPrefix(dsn, "postgresql://")
	}
	if !ok {
		return false
	}
	at := strings.LastIndex(rest, "@")
	if at < 0 {
		return true // no credentials at all
	}
	_, pass, found := strings.Cut(rest[:at], ":")
	if !found || pass == "" {
		return true
	}
	return weakPasswords[strings.ToLower(pass)]
}

func getEnv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}

// getSecret returns $KEY, or the trimmed contents of the file named by
// $KEY_FILE, or fallback. Setting both is an error so a stale value never
// silently wins.
func getSecret(key, fallback string) (string, error) {
	val, hasVal := os.LookupEnv(key)
	hasVal = hasVal && val != ""
	path, hasFile := os.LookupEnv(key + "_FILE")
	hasFile = hasFile && path != ""

	switch {
	case hasVal && hasFile:
		return "", fmt.Errorf("both %s and %s_FILE are set; use only one", key, key)
	case hasFile:
		b, err := os.ReadFile(path)
		if err != nil {
			return "", fmt.Errorf("reading %s_FILE: %w", key, err)
		}
		return strings.TrimSpace(string(b)), nil
	case hasVal:
		return val, nil
	}
	return fallback, nil
}

// parseTrustedProxies parses a comma-separated list of CIDRs or bare IPs.
func parseTrustedProxies(s string) ([]*net.IPNet, error) {
	var nets []*net.IPNet
	for _, part := range strings.Split(s, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if !strings.Contains(part, "/") {
			ip := net.ParseIP(part)
			if ip == nil {
				return nil, fmt.Errorf("TRUSTED_PROXIES: invalid IP %q", part)
			}
			bits := 32
			if ip.To4() == nil {
				bits = 128
			}
			part = fmt.Sprintf("%s/%d", part, bits)
		}
		_, n, err := net.ParseCIDR(part)
		if err != nil {
			return nil, fmt.Errorf("TRUSTED_PROXIES: %w", err)
		}
		nets = append(nets, n)
	}
	return nets, nil
}
