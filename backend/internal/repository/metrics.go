package repository

import (
	"context"
	"fmt"
	"strconv"

	"github.com/redis/go-redis/v9"
	"github.com/kartikgonde/job-pipeline/internal/model"
)

type MetricsRepository struct {
	client *redis.Client
}

func NewMetricsRepository(client *redis.Client) *MetricsRepository {
	return &MetricsRepository{client: client}
}

func (m *MetricsRepository) IncrProcessed(ctx context.Context) error {
	return m.client.HIncrBy(ctx, KeyMetrics, "processed", 1).Err()
}

func (m *MetricsRepository) IncrFailed(ctx context.Context) error {
	return m.client.HIncrBy(ctx, KeyMetrics, "failed", 1).Err()
}

func (m *MetricsRepository) IncrRetries(ctx context.Context) error {
	return m.client.HIncrBy(ctx, KeyMetrics, "retries", 1).Err()
}

func (m *MetricsRepository) IncrSubmitted(ctx context.Context) error {
	return m.client.HIncrBy(ctx, KeyMetrics, "submitted", 1).Err()
}

func (m *MetricsRepository) Get(ctx context.Context, pipelineSize, activeProcessors int64) (*model.Metrics, error) {
	vals, err := m.client.HGetAll(ctx, KeyMetrics).Result()
	if err != nil {
		return nil, fmt.Errorf("hgetall metrics: %w", err)
	}
	return &model.Metrics{
		TotalProcessed: parseI64(vals["processed"]),
		TotalFailed:    parseI64(vals["failed"]),
		TotalRetries:   parseI64(vals["retries"]),
		PipelineSize:      pipelineSize,
		ActiveProcessors:  activeProcessors,
	}, nil
}

func (m *MetricsRepository) GetEnhanced(ctx context.Context, pipelineSize, activeProcessors, delayedSize, deadLetterSize int64) (*model.EnhancedMetrics, error) {
	vals, err := m.client.HGetAll(ctx, KeyMetrics).Result()
	if err != nil {
		return nil, fmt.Errorf("hgetall metrics: %w", err)
	}

	processed := parseI64(vals["processed"])
	failed := parseI64(vals["failed"])
	submitted := parseI64(vals["submitted"])

	var successRate float64
	total := processed + failed
	if total > 0 {
		successRate = float64(processed) / float64(total) * 100
	}

	return &model.EnhancedMetrics{
		Metrics: model.Metrics{
			TotalProcessed: processed,
			TotalFailed:    failed,
			TotalRetries:   parseI64(vals["retries"]),
			PipelineSize:      pipelineSize,
			ActiveProcessors:  activeProcessors,
		},
		SuccessRate:      successRate,
		DelayedPipelineSize: delayedSize,
		DeadLetterSize:   deadLetterSize,
		TotalSubmitted:   submitted,
	}, nil
}

func parseI64(s string) int64 {
	n, _ := strconv.ParseInt(s, 10, 64)
	return n
}
