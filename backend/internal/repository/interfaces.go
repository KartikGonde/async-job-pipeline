package repository

import (
	"context"

	"github.com/kartikgonde/job-pipeline/internal/model"
)

// DeadLetterStore persists permanently failed jobs for debugging and replay.
type DeadLetterStore interface {
	Push(ctx context.Context, ft model.FailedJob) error
	List(ctx context.Context, offset, limit int64) ([]model.FailedJob, error)
}

// MetricsStore provides atomic counter operations for pipeline telemetry.
type MetricsStore interface {
	IncrProcessed(ctx context.Context) error
	IncrFailed(ctx context.Context) error
	IncrRetries(ctx context.Context) error
	IncrSubmitted(ctx context.Context) error
	Get(ctx context.Context, pipelineSize, activeProcessors int64) (*model.Metrics, error)
	GetEnhanced(ctx context.Context, pipelineSize, activeProcessors, delayedSize, deadLetterSize int64) (*model.EnhancedMetrics, error)
}

// EventStore records job lifecycle events for the activity log.
type EventStore interface {
	Push(ctx context.Context, event model.JobEvent) error
	List(ctx context.Context, limit int64) ([]model.JobEvent, error)
}

// ProcessorStateStore tracks processor goroutine status.
type ProcessorStateStore interface {
	Set(ctx context.Context, state model.ProcessorState) error
	GetAll(ctx context.Context) ([]model.ProcessorState, error)
}

// PipelineInspector provides non-destructive read access to pipeline contents.
type PipelineInspector interface {
	PeekReady(ctx context.Context, limit int64) ([]model.Job, error)
	PeekDelayed(ctx context.Context, limit int64) ([]model.DelayedEntry, error)
	DelayedSize(ctx context.Context) (int64, error)
	DeadLetterSize(ctx context.Context) (int64, error)
}
