package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"runtime/debug"
	"syscall"
	"time"

	httpadapter "github.com/MyNameIsWhaaat/GC_mem_analysis_utility/internal/adapters/http"
	"github.com/MyNameIsWhaaat/GC_mem_analysis_utility/internal/adapters/metrics"
	"github.com/MyNameIsWhaaat/GC_mem_analysis_utility/internal/adapters/storage/postgres"
	"github.com/MyNameIsWhaaat/GC_mem_analysis_utility/internal/config"
	"github.com/MyNameIsWhaaat/GC_mem_analysis_utility/internal/usecase"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func main() {
	cfg := config.Load()
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	debug.SetGCPercent(cfg.GCPercent)
	logger.Info("gc percent configured", "gc_percent", cfg.GCPercent)

	provider := metrics.NewRuntimeStatsProvider()
	collectUC := usecase.NewCollectStatsUseCase(provider)
	var listSnapshotsUC *usecase.ListSnapshotsUseCase

	registry := prometheus.NewRegistry()
	registry.MustRegister(collectors.NewGoCollector())
	registry.MustRegister(collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}))
	registry.MustRegister(metrics.NewGCCollector(collectUC))

	metricsHandler := promhttp.HandlerFor(registry, promhttp.HandlerOpts{})
	handler := httpadapter.NewHandler(metricsHandler, listSnapshotsUC)

	server := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if cfg.EnablePersistence {
		pool, err := postgres.NewPool(ctx, cfg.PostgresDSN)
		if err != nil {
			logger.Error("failed to initialize postgres pool", "error", err)
			os.Exit(1)
		}
		defer pool.Close()

		repo := postgres.NewStatsRepository(pool)
		listSnapshotsUC = usecase.NewListSnapshotsUseCase(repo)
		persister := usecase.NewSnapshotPersister(collectUC, repo, cfg.SnapshotInterval, logger)
		go persister.Run(ctx)

		logger.Info("snapshot persistence enabled", "interval", cfg.SnapshotInterval)
	}

	handler = httpadapter.NewHandler(metricsHandler, listSnapshotsUC)
	server.Handler = handler

	go func() {
		logger.Info("server started", "addr", cfg.HTTPAddr)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("http server failed", "error", err)
			os.Exit(1)
		}
	}()

	<-ctx.Done()
	logger.Info("shutdown signal received")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), time.Duration(cfg.ShutdownTimeoutSec)*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Error("failed to shutdown server", "error", err)
		os.Exit(1)
	}

	logger.Info("server stopped")
}
