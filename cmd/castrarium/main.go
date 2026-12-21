// Command castrarium is the single entrypoint for both the HTTP API and the
// background worker. The role it plays is chosen at startup with -role, so
// the same image can be scaled out as several worker containers alongside
// one (or more) API containers.
package main

import (
	"context"
	"flag"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"github.com/Fouchger/Castrarium/internal/api"
	"github.com/Fouchger/Castrarium/internal/config"
	"github.com/Fouchger/Castrarium/internal/db"
	"github.com/Fouchger/Castrarium/internal/hostconfig"
	"github.com/Fouchger/Castrarium/internal/queue"
	"github.com/Fouchger/Castrarium/internal/settings"
	"github.com/Fouchger/Castrarium/internal/worker"
)

func main() {
	role := flag.String("role", "all", "which role to run: api, worker, or all")
	flag.Parse()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := config.Load()
	if err != nil {
		slog.Error("loading config", "error", err)
		os.Exit(1)
	}

	pool, err := db.New(ctx, cfg.DatabaseURL)
	if err != nil {
		slog.Error("connecting to database", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	switch *role {
	case "api", "all":
		// Only the API role owns schema changes (serialised by an advisory
		// lock inside Migrate), so several replicas starting together are safe.
		if err := db.Migrate(ctx, pool); err != nil {
			slog.Error("migrating database", "error", err)
			os.Exit(1)
		}
		if err := settings.NewRepository(pool).EnsureAPIKey(ctx); err != nil {
			slog.Error("ensuring API key", "error", err)
			os.Exit(1)
		}
	case "worker":
		// Workers never migrate; they wait for the API to finish.
		if err := db.WaitForSchema(ctx, pool, 2*time.Minute); err != nil {
			slog.Error("waiting for schema", "error", err)
			os.Exit(1)
		}
	}

	// Host, proxy and log settings saved in the app take effect here.
	host, err := hostconfig.Load(ctx, pool)
	if err != nil {
		slog.Error("using default host settings", "error", err)
	}
	hostconfig.Apply(host)
	if !hostconfig.EnvOverrides().Listen {
		cfg.HTTPAddr = listenAddr(host)
	}

	rdb := redis.NewClient(&redis.Options{Addr: cfg.RedisAddr, Password: cfg.RedisPassword})
	defer func() { _ = rdb.Close() }()

	switch *role {
	case "api":
		runAPI(ctx, cfg, pool, rdb)
	case "worker":
		runWorker(cfg, pool)
	case "all":
		errCh := make(chan error, 1)
		go func() { errCh <- runWorkerErr(cfg, pool) }()
		go runAPI(ctx, cfg, pool, rdb)
		if err := <-errCh; err != nil {
			slog.Error("worker stopped", "error", err)
			os.Exit(1)
		}
	default:
		slog.Error("unknown role", "role", *role)
		os.Exit(1)
	}
}

// listenAddr falls back to the default when the saved address cannot be
// bound, so a mistake in Settings never locks an admin out.
func listenAddr(c hostconfig.Config) string {
	addr := c.ListenAddr()
	l, err := net.Listen("tcp", addr)
	if err != nil {
		slog.Error("saved listen address unusable; using the default", "addr", addr, "error", err)
		return config.DefaultHTTPAddr
	}
	_ = l.Close()
	return addr
}

func runAPI(ctx context.Context, cfg config.Config, pool *pgxpool.Pool, rdb *redis.Client) {
	handler := api.New(pool, rdb, cfg.TMDBAPIKey, cfg.TrustedProxies)
	srv := &http.Server{
		Addr:    cfg.HTTPAddr,
		Handler: handler,
		// Slowloris and idle-connection protection; bodies are small JSON.
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
		MaxHeaderBytes:    1 << 16,
	}

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdownCtx)
	}()

	slog.Info("api listening", "addr", cfg.HTTPAddr)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		slog.Error("api server failed", "error", err)
		os.Exit(1)
	}
}

func runWorker(cfg config.Config, pool *pgxpool.Pool) {
	if err := runWorkerErr(cfg, pool); err != nil {
		slog.Error("worker failed", "error", err)
		os.Exit(1)
	}
}

func runWorkerErr(cfg config.Config, pool *pgxpool.Pool) error {
	srv := queue.NewServer(cfg.RedisAddr, cfg.RedisPassword, cfg.WorkerConcurrency)
	mux := worker.Mux(worker.Deps{DB: pool})
	slog.Info("worker started", "concurrency", cfg.WorkerConcurrency)
	return srv.Run(mux)
}
