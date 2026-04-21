package processor

import (
	"context"
	"fmt"
	"log/slog"
	"math"
	"math/rand"
	"time"

	"github.com/kartikgonde/job-pipeline/internal/model"
	"github.com/kartikgonde/job-pipeline/internal/pipeline"
	"github.com/kartikgonde/job-pipeline/internal/repository"
)

type Executor struct {
	delayed        *pipeline.DelayedScheduler
	deadLetter     *repository.DeadLetterRepository
	metrics        *repository.MetricsRepository
	events         *repository.EventRepository
	processorState *repository.ProcessorStateRepository
}

func NewExecutor(
	delayed *pipeline.DelayedScheduler,
	deadLetter *repository.DeadLetterRepository,
	metrics *repository.MetricsRepository,
	events *repository.EventRepository,
	processorState *repository.ProcessorStateRepository,
) *Executor {
	return &Executor{
		delayed:        delayed,
		deadLetter:     deadLetter,
		metrics:        metrics,
		events:         events,
		processorState: processorState,
	}
}

// Execute runs the job. ~30% chance of simulated failure.
// On failure: retry with exponential backoff or dead-letter if retries exhausted.
func (e *Executor) Execute(ctx context.Context, job *model.Job, processorID int) {
	slog.Info("executing job",
		"job_id", job.ID,
		"priority", job.Priority,
		"attempt", job.Retries+1,
		"max_attempts", job.MaxRetries+1,
		"processor_id", processorID,
	)

	// Set processor state to processing
	e.processorState.Set(ctx, model.ProcessorState{
		ID:        processorID,
		Status:    "processing",
		JobID:     job.ID,
		StartedAt: time.Now(),
	})

	// Emit started event
	e.emitEvent(ctx, job.ID, "started", processorID, fmt.Sprintf("Processor %d picked up job", processorID))

	// Simulate work (200-800ms)
	workDuration := time.Duration(200+rand.Intn(600)) * time.Millisecond
	time.Sleep(workDuration)

	// ~30% simulated failure rate
	if rand.Float64() < 0.3 {
		errMsg := fmt.Sprintf("simulated failure for job %s", job.ID)
		slog.Warn("job execution failed",
			"job_id", job.ID,
			"processor_id", processorID,
			"error", errMsg,
		)
		job.Error = errMsg
		e.emitEvent(ctx, job.ID, "failed", processorID, errMsg)
		e.handleFailure(ctx, job, processorID)
	} else {
		// Success
		job.Status = model.StatusCompleted
		slog.Info("job completed",
			"job_id", job.ID,
			"processor_id", processorID,
			"duration_ms", workDuration.Milliseconds(),
		)
		e.emitEvent(ctx, job.ID, "completed", processorID, fmt.Sprintf("Completed in %v", workDuration))
		if err := e.metrics.IncrProcessed(ctx); err != nil {
			slog.Error("failed to increment processed metric", "error", err)
		}
	}

	// Set processor state back to idle
	e.processorState.Set(ctx, model.ProcessorState{
		ID:     processorID,
		Status: "idle",
	})
}

func (e *Executor) handleFailure(ctx context.Context, job *model.Job, processorID int) {
	if job.Retries < job.MaxRetries {
		// Retry with exponential backoff: min(2^retries * 1s, 60s)
		job.Retries++
		job.Status = model.StatusPending
		backoff := math.Min(math.Pow(2, float64(job.Retries)), 60)
		delay := time.Duration(backoff) * time.Second

		slog.Info("scheduling job retry",
			"job_id", job.ID,
			"retry", job.Retries,
			"max_retries", job.MaxRetries,
			"backoff_s", backoff,
			"processor_id", processorID,
		)

		e.emitEvent(ctx, job.ID, "retrying", processorID,
			fmt.Sprintf("Retry %d/%d in %v", job.Retries, job.MaxRetries, delay))

		if err := e.metrics.IncrRetries(ctx); err != nil {
			slog.Error("failed to increment retries metric", "error", err)
		}
		if err := e.delayed.Schedule(ctx, *job, delay); err != nil {
			slog.Error("failed to schedule retry", "job_id", job.ID, "error", err)
		}
	} else {
		// Exhausted retries — dead-letter
		job.Status = model.StatusFailed
		slog.Warn("job exhausted retries, moving to dead-letter",
			"job_id", job.ID,
			"retries", job.MaxRetries,
			"processor_id", processorID,
		)

		e.emitEvent(ctx, job.ID, "dead_lettered", processorID,
			fmt.Sprintf("Exhausted %d retries", job.MaxRetries))

		ft := model.FailedJob{
			Job:      *job,
			FailedAt: time.Now(),
			Reason:   job.Error,
		}
		if err := e.deadLetter.Push(ctx, ft); err != nil {
			slog.Error("failed to push to dead-letter", "error", err)
		}
		if err := e.metrics.IncrFailed(ctx); err != nil {
			slog.Error("failed to increment failed metric", "error", err)
		}
	}
}

func (e *Executor) emitEvent(ctx context.Context, jobID, eventType string, processorID int, detail string) {
	event := model.JobEvent{
		ID:          fmt.Sprintf("evt-%d", time.Now().UnixNano()),
		JobID:       jobID,
		Type:        eventType,
		ProcessorID: processorID,
		Detail:      detail,
		Timestamp:   time.Now(),
	}
	if err := e.events.Push(ctx, event); err != nil {
		slog.Error("failed to push event", "event_type", eventType, "error", err)
	}
}
