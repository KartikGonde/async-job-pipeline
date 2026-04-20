package repository

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/redis/go-redis/v9"
	"github.com/kartikgonde/job-pipeline/internal/model"
)

type PipelinePeekRepository struct {
	client *redis.Client
}

func NewPipelinePeekRepository(client *redis.Client) *PipelinePeekRepository {
	return &PipelinePeekRepository{client: client}
}

// PeekReady returns up to limit jobs from the ready pipeline without removing them.
func (q *PipelinePeekRepository) PeekReady(ctx context.Context, limit int64) ([]model.Job, error) {
	if limit <= 0 {
		limit = 20
	}
	results, err := q.client.ZRangeWithScores(ctx, KeyReady, 0, limit-1).Result()
	if err != nil {
		return nil, fmt.Errorf("zrange ready: %w", err)
	}
	jobs := make([]model.Job, 0, len(results))
	for _, z := range results {
		var t model.Job
		if err := json.Unmarshal([]byte(z.Member.(string)), &t); err != nil {
			continue
		}
		jobs = append(jobs, t)
	}
	return jobs, nil
}

// PeekDelayed returns up to limit jobs from the delayed pipeline with their execute_at timestamps.
func (q *PipelinePeekRepository) PeekDelayed(ctx context.Context, limit int64) ([]model.DelayedEntry, error) {
	if limit <= 0 {
		limit = 20
	}
	results, err := q.client.ZRangeWithScores(ctx, KeyDelayed, 0, limit-1).Result()
	if err != nil {
		return nil, fmt.Errorf("zrange delayed: %w", err)
	}
	entries := make([]model.DelayedEntry, 0, len(results))
	for _, z := range results {
		var t model.Job
		if err := json.Unmarshal([]byte(z.Member.(string)), &t); err != nil {
			continue
		}
		entries = append(entries, model.DelayedEntry{
			Job:      t,
			ExecuteAt: z.Score,
		})
	}
	return entries, nil
}

// DelayedSize returns the number of jobs in the delayed pipeline.
func (q *PipelinePeekRepository) DelayedSize(ctx context.Context) (int64, error) {
	return q.client.ZCard(ctx, KeyDelayed).Result()
}

// DeadLetterSize returns the number of jobs in the dead-letter pipeline.
func (q *PipelinePeekRepository) DeadLetterSize(ctx context.Context) (int64, error) {
	return q.client.LLen(ctx, KeyDeadLetter).Result()
}
