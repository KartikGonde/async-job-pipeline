package repository

import (
	"context"
	"log/slog"
	"os"

	"github.com/redis/go-redis/v9"
)

const (
	KeyReady      = "jobpipeline:ready"
	KeyDelayed    = "jobpipeline:delayed"
	KeyDeadLetter = "jobpipeline:deadletter"
	KeyMetrics    = "jobpipeline:metrics"
	KeyEvents     = "jobpipeline:events"
	KeyProcessors = "jobpipeline:processors"
)

func NewRedisClient(addr, password string) *redis.Client {
	client := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       0,
	})

	ctx := context.Background()
	if err := client.Ping(ctx).Err(); err != nil {
		slog.Error("failed to connect to redis", "addr", addr, "error", err)
		os.Exit(1)
	}
	slog.Info("connected to redis", "addr", addr)
	return client
}
