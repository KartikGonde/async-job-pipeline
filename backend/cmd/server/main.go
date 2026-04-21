package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/kartikgonde/job-pipeline/internal/api"
	"github.com/kartikgonde/job-pipeline/internal/config"
	"github.com/kartikgonde/job-pipeline/internal/pipeline"
	"github.com/kartikgonde/job-pipeline/internal/repository"
	"github.com/kartikgonde/job-pipeline/internal/processor"
)

func main() {
	// Initialize structured JSON logger
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
	slog.SetDefault(logger)

	cfg := config.Load()

	// Redis
	redisClient := repository.NewRedisClient(cfg.RedisAddr, cfg.RedisPass)
	defer redisClient.Close()

	// Repositories
	deadLetterRepository := repository.NewDeadLetterRepository(redisClient)
	metricsRepository := repository.NewMetricsRepository(redisClient)
	eventRepository := repository.NewEventRepository(redisClient)
	processorStateRepository := repository.NewProcessorStateRepository(redisClient)
	pipelinePeekRepository := repository.NewPipelinePeekRepository(redisClient)

	// Pipeline
	priorityPipeline := pipeline.NewPriorityPipeline(redisClient)
	delayedScheduler := pipeline.NewDelayedScheduler(redisClient, priorityPipeline, eventRepository)

	// Priority Aging (unique feature — prevents starvation of low-priority jobs)
	agingScheduler := pipeline.NewAgingScheduler(redisClient, eventRepository, pipeline.AgingConfig{
		Enabled:       cfg.AgingEnabled,
		IntervalSec:   cfg.AgingIntervalSec,
		StaleAfterSec: cfg.AgingStaleAfterSec,
		BoostAmount:   cfg.AgingBoostAmount,
		MaxPriority:   10,
	})

	// Processors
	executor := processor.NewExecutor(delayedScheduler, deadLetterRepository, metricsRepository, eventRepository, processorStateRepository)
	pool := processor.NewPool(priorityPipeline, executor, cfg.ProcessorCount, cfg.PollInterval, processorStateRepository)

	// API
	handler := api.NewHandler(
		priorityPipeline, delayedScheduler, deadLetterRepository, metricsRepository,
		pool, redisClient, eventRepository, processorStateRepository, pipelinePeekRepository,
	)
	router := api.NewRouter(handler)

	server := &http.Server{
		Addr:    fmt.Sprintf(":%s", cfg.ServerPort),
		Handler: router,
	}

	// Graceful shutdown context
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// Start delayed scheduler
	go delayedScheduler.Start(ctx)

	// Start priority aging scheduler
	go agingScheduler.Start(ctx)

	// Start processor pool
	pool.Start(ctx)

	// Start HTTP server
	go func() {
		slog.Info("server started",
			"port", cfg.ServerPort,
			"processors", cfg.ProcessorCount,
			"poll_interval_ms", cfg.PollInterval,
		)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("server failed", "error", err)
			os.Exit(1)
		}
	}()

	// Wait for shutdown signal
	<-ctx.Done()
	slog.Info("shutdown signal received, draining...")

	// Shutdown HTTP server with timeout
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		slog.Error("http server shutdown error", "error", err)
	}

	// Wait for processors to finish in-progress jobs
	pool.Wait()
	slog.Info("shutdown complete")
}
