package repository

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/redis/go-redis/v9"
	"github.com/kartikgonde/job-pipeline/internal/model"
)

type EventRepository struct {
	client *redis.Client
}

func NewEventRepository(client *redis.Client) *EventRepository {
	return &EventRepository{client: client}
}

// Push appends an event and trims the list to 200 entries.
func (e *EventRepository) Push(ctx context.Context, event model.JobEvent) error {
	data, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("marshal event: %w", err)
	}
	pipe := e.client.Pipeline()
	pipe.LPush(ctx, KeyEvents, string(data))
	pipe.LTrim(ctx, KeyEvents, 0, 199)
	_, err = pipe.Exec(ctx)
	return err
}

// List returns the most recent events (newest first).
func (e *EventRepository) List(ctx context.Context, limit int64) ([]model.JobEvent, error) {
	if limit <= 0 {
		limit = 50
	}
	results, err := e.client.LRange(ctx, KeyEvents, 0, limit-1).Result()
	if err != nil {
		return nil, fmt.Errorf("lrange events: %w", err)
	}
	events := make([]model.JobEvent, 0, len(results))
	for _, r := range results {
		var ev model.JobEvent
		if err := json.Unmarshal([]byte(r), &ev); err != nil {
			continue
		}
		events = append(events, ev)
	}
	return events, nil
}
