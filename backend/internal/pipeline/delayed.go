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

// DelayedScheduler manages time-delayed job scheduling.
type DelayedScheduler struct {
	client   *redis.Client
	pipeline *PriorityPipeline
	events   *repository.EventRepository
}

func NewDelayedScheduler(client *redis.Client, pipeline *PriorityPipeline, events *repository.EventRepository) *DelayedScheduler {
	return &DelayedScheduler{client: client, pipeline: pipeline, events: events}
}

// Schedule adds a job to the delayed set with score = unix timestamp when it should become ready.
func (d *DelayedScheduler) Schedule(ctx context.Context, job model.Job, delay time.Duration) error {
	data, err := json.Marshal(job)
	if err != nil {
		return fmt.Errorf("marshal job: %w", err)
	}
	executeAt := time.Now().Add(delay).Unix()
	return d.client.ZAdd(ctx, repository.KeyDelayed, redis.Z{
		Score:  float64(executeAt),
		Member: string(data),
	}).Err()
}

// Start polls the delayed set every second, moving due jobs to the ready pipeline.
func (d *DelayedScheduler) Start(ctx context.Context) {
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	slog.Info("delayed scheduler started", "poll_interval", "1s")

	for {
		select {
		case <-ctx.Done():
			slog.Info("delayed scheduler stopped")
			return
		case <-ticker.C:
			d.promoteDueJobs(ctx)
		}
	}
}

func (d *DelayedScheduler) promoteDueJobs(ctx context.Context) {
	now := float64(time.Now().Unix())
	results, err := d.client.ZRangeByScoreWithScores(ctx, repository.KeyDelayed, &redis.ZRangeBy{
		Min:   "-inf",
		Max:   fmt.Sprintf("%f", now),
		Count: 100,
	}).Result()
	if err != nil {
		slog.Error("failed to fetch delayed jobs", "error", err)
		return
	}

	for _, z := range results {
		member := z.Member.(string)
		// Remove from delayed set
		removed, err := d.client.ZRem(ctx, repository.KeyDelayed, member).Result()
		if err != nil || removed == 0 {
			continue // another instance grabbed it
		}
		var job model.Job
		if err := json.Unmarshal([]byte(member), &job); err != nil {
			slog.Error("failed to unmarshal delayed job", "error", err)
			continue
		}
		if err := d.pipeline.Enpipeline(ctx, job); err != nil {
			slog.Error("failed to promote delayed job", "job_id", job.ID, "error", err)
		} else {
			slog.Debug("promoted delayed job", "job_id", job.ID, "priority", job.Priority)
			// Emit promoted event
			if d.events != nil {
				event := model.JobEvent{
					ID:          fmt.Sprintf("evt-%d", time.Now().UnixNano()),
					JobID:       job.ID,
					Type:        "promoted",
					ProcessorID: -1,
					Detail:      "Moved from delayed to ready pipeline",
					Timestamp:   time.Now(),
				}
				if err := d.events.Push(ctx, event); err != nil {
					slog.Error("failed to push promoted event", "error", err)
				}
			}
		}
	}
}
