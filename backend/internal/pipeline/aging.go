package pipeline

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/kartikgonde/job-pipeline/internal/model"
	"github.com/kartikgonde/job-pipeline/internal/repository"
)

// AgingScheduler prevents job starvation by periodically boosting the priority
// of jobs that have been waiting in the ready pipeline too long.
//
// This implements "priority aging" — a classic OS scheduling concept where
// low-priority processes that have waited long enough get their priority
// increased to prevent indefinite starvation.
//
// How it works:
//  1. Every AgingInterval, scan all jobs in the ready pipeline
//  2. For jobs created more than StaleThreshold ago, boost their priority by BoostAmount
//  3. Re-insert with the new score so they move up in the queue
//  4. Cap priority at MaxPriority (10) to prevent runaway boosting
type AgingScheduler struct {
	client         *redis.Client
	events         *repository.EventRepository
	agingInterval  time.Duration // How often to check for stale jobs
	staleThreshold time.Duration // How long before a job is considered stale
	boostAmount    int           // How much to boost priority by
	maxPriority    int           // Maximum priority cap
	enabled        bool
}

// AgingConfig holds configuration for the priority aging scheduler.
type AgingConfig struct {
	Enabled        bool
	IntervalSec    int // How often to run aging check (seconds)
	StaleAfterSec  int // Seconds before a job is considered stale
	BoostAmount    int // Priority boost per aging cycle
	MaxPriority    int // Priority ceiling
}

// DefaultAgingConfig returns sensible defaults for priority aging.
func DefaultAgingConfig() AgingConfig {
	return AgingConfig{
		Enabled:       true,
		IntervalSec:   10,
		StaleAfterSec: 30,
		BoostAmount:   2,
		MaxPriority:   10,
	}
}

func NewAgingScheduler(client *redis.Client, events *repository.EventRepository, cfg AgingConfig) *AgingScheduler {
	return &AgingScheduler{
		client:         client,
		events:         events,
		agingInterval:  time.Duration(cfg.IntervalSec) * time.Second,
		staleThreshold: time.Duration(cfg.StaleAfterSec) * time.Second,
		boostAmount:    cfg.BoostAmount,
		maxPriority:    cfg.MaxPriority,
		enabled:        cfg.Enabled,
	}
}

// Start begins the aging loop. It runs until ctx is cancelled.
func (a *AgingScheduler) Start(ctx context.Context) {
	if !a.enabled {
		slog.Info("priority aging disabled")
		return
	}

	ticker := time.NewTicker(a.agingInterval)
	defer ticker.Stop()

	slog.Info("priority aging scheduler started",
		"interval", a.agingInterval.String(),
		"stale_threshold", a.staleThreshold.String(),
		"boost_amount", a.boostAmount,
		"max_priority", a.maxPriority,
	)

	for {
		select {
		case <-ctx.Done():
			slog.Info("priority aging scheduler stopped")
			return
		case <-ticker.C:
			a.ageStaleJobs(ctx)
		}
	}
}

func (a *AgingScheduler) ageStaleJobs(ctx context.Context) {
	// Get all jobs in the ready pipeline with their scores
	results, err := a.client.ZRangeWithScores(ctx, repository.KeyReady, 0, -1).Result()
	if err != nil {
		slog.Error("aging: failed to scan ready pipeline", "error", err)
		return
	}

	now := time.Now()
	aged := 0

	for _, z := range results {
		member := z.Member.(string)
		var job model.Job
		if err := json.Unmarshal([]byte(member), &job); err != nil {
			continue
		}

		// Check if job has been waiting longer than the stale threshold
		waitTime := now.Sub(job.CreatedAt)
		if waitTime < a.staleThreshold {
			continue
		}

		// Calculate new priority (capped at maxPriority)
		newPriority := job.Priority + a.boostAmount
		if newPriority > a.maxPriority {
			newPriority = a.maxPriority
		}

		// Skip if already at max priority
		if newPriority == job.Priority {
			continue
		}

		oldPriority := job.Priority
		job.Priority = newPriority

		// Re-serialize with updated priority
		newData, err := json.Marshal(job)
		if err != nil {
			continue
		}

		// Atomic: remove old entry, add with new score
		pipe := a.client.Pipeline()
		pipe.ZRem(ctx, repository.KeyReady, member)
		pipe.ZAdd(ctx, repository.KeyReady, redis.Z{
			Score:  float64(-newPriority),
			Member: string(newData),
		})
		if _, err := pipe.Exec(ctx); err != nil {
			slog.Error("aging: failed to boost job priority",
				"job_id", job.ID,
				"error", err,
			)
			continue
		}

		aged++
		slog.Info("priority aged",
			"job_id", job.ID,
			"old_priority", oldPriority,
			"new_priority", newPriority,
			"wait_time", waitTime.String(),
		)

		// Emit aging event
		if a.events != nil {
			event := model.JobEvent{
				ID:          fmt.Sprintf("evt-%d", time.Now().UnixNano()),
				JobID:       job.ID,
				Type:        "aged",
				ProcessorID: -1,
				Detail:      fmt.Sprintf("Priority boosted %d → %d (waited %s)", oldPriority, newPriority, waitTime.Truncate(time.Second)),
				Timestamp:   time.Now(),
			}
			a.events.Push(ctx, event)
		}
	}

	if aged > 0 {
		slog.Info("aging cycle complete", "jobs_boosted", aged)
	}
}
