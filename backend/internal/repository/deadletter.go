package repository

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/redis/go-redis/v9"
	"github.com/kartikgonde/job-pipeline/internal/model"
)

type DeadLetterRepository struct {
	client *redis.Client
}

func NewDeadLetterRepository(client *redis.Client) *DeadLetterRepository {
	return &DeadLetterRepository{client: client}
}

// Push adds a failed job to the dead-letter list.
func (d *DeadLetterRepository) Push(ctx context.Context, ft model.FailedJob) error {
	data, err := json.Marshal(ft)
	if err != nil {
		return fmt.Errorf("marshal failed job: %w", err)
	}
	return d.client.LPush(ctx, KeyDeadLetter, string(data)).Err()
}

// List returns a paginated slice of failed jobs (newest first).
func (d *DeadLetterRepository) List(ctx context.Context, offset, limit int64) ([]model.FailedJob, error) {
	results, err := d.client.LRange(ctx, KeyDeadLetter, offset, offset+limit-1).Result()
	if err != nil {
		return nil, fmt.Errorf("lrange deadletter: %w", err)
	}
	jobs := make([]model.FailedJob, 0, len(results))
	for _, r := range results {
		var ft model.FailedJob
		if err := json.Unmarshal([]byte(r), &ft); err != nil {
			continue
		}
		jobs = append(jobs, ft)
	}
	return jobs, nil
}
