package pipeline

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/redis/go-redis/v9"
	"github.com/kartikgonde/job-pipeline/internal/model"
	"github.com/kartikgonde/job-pipeline/internal/repository"
)

type PriorityPipeline struct {
	client *redis.Client
}

func NewPriorityPipeline(client *redis.Client) *PriorityPipeline {
	return &PriorityPipeline{client: client}
}

// Enpipeline adds a job to the ready pipeline. Score = -priority so higher priority depipelines first.
func (q *PriorityPipeline) Enpipeline(ctx context.Context, job model.Job) error {
	data, err := json.Marshal(job)
	if err != nil {
		return fmt.Errorf("marshal job: %w", err)
	}
	return q.client.ZAdd(ctx, repository.KeyReady, redis.Z{
		Score:  float64(-job.Priority),
		Member: string(data),
	}).Err()
}

// Depipeline pops the highest-priority job (lowest score) from the ready pipeline.
func (q *PriorityPipeline) Depipeline(ctx context.Context) (*model.Job, error) {
	results, err := q.client.ZPopMin(ctx, repository.KeyReady, 1).Result()
	if err != nil {
		return nil, fmt.Errorf("zpopmin: %w", err)
	}
	if len(results) == 0 {
		return nil, nil // pipeline empty
	}
	var job model.Job
	if err := json.Unmarshal([]byte(results[0].Member.(string)), &job); err != nil {
		return nil, fmt.Errorf("unmarshal job: %w", err)
	}
	return &job, nil
}

// Size returns the number of jobs in the ready pipeline.
func (q *PriorityPipeline) Size(ctx context.Context) (int64, error) {
	return q.client.ZCard(ctx, repository.KeyReady).Result()
}
