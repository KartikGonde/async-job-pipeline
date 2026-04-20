// Package pipeline defines interfaces for job pipeline operations.
// These contracts decouple the processor pool and API layer from
// the specific Redis-backed implementations.
package pipeline

import (
	"context"
	"time"

	"github.com/kartikgonde/job-pipeline/internal/model"
)

// ReadyPipeline represents a priority-ordered job queue.
// Jobs are dequeued in priority order (highest first).
type ReadyPipeline interface {
	// Enpipeline inserts a job into the ready pipeline.
	Enpipeline(ctx context.Context, job model.Job) error

	// Depipeline atomically removes and returns the highest-priority job.
	// Returns (nil, nil) if the pipeline is empty.
	Depipeline(ctx context.Context) (*model.Job, error)

	// Size returns the number of jobs currently in the ready pipeline.
	Size(ctx context.Context) (int64, error)
}

// DelayScheduler manages time-delayed job scheduling.
type DelayScheduler interface {
	// Schedule adds a job to the delayed pipeline with a future execution time.
	Schedule(ctx context.Context, job model.Job, delay time.Duration) error

	// Start begins the background promotion loop.
	Start(ctx context.Context)
}
