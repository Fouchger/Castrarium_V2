// Package queue wraps asynq so the rest of the app talks to Redis-backed
// background jobs through one small interface instead of asynq directly.
package queue

import (
	"github.com/hibiken/asynq"
)

// Task type names. Each domain module (indexers, downloads, library scans,
// subtitles, release automation, ...) registers its own handlers against
// these as the corresponding features are ported in.
const (
	TypeHealthCheckPing = "system:health_check_ping"
)

// RedisConfig builds the asynq Redis connection options from a host:port
// address (matching REDIS_ADDR) and the Redis password (REDIS_PASSWORD).
func RedisConfig(addr, password string) asynq.RedisClientOpt {
	return asynq.RedisClientOpt{Addr: addr, Password: password}
}

// NewClient returns an asynq client for enqueueing jobs. Callers close it
// on shutdown.
func NewClient(addr, password string) *asynq.Client {
	return asynq.NewClient(RedisConfig(addr, password))
}

// NewServer returns an asynq server configured to run with the given
// worker concurrency. Multiple processes can run a server against the same
// Redis instance to scale workers horizontally.
func NewServer(addr, password string, concurrency int) *asynq.Server {
	return asynq.NewServer(
		RedisConfig(addr, password),
		asynq.Config{Concurrency: concurrency},
	)
}
