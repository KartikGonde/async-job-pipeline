package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/redis/go-redis/v9"
	"github.com/kartikgonde/job-pipeline/internal/model"
)

type ProcessorStateRepository struct {
	client *redis.Client
}

func NewProcessorStateRepository(client *redis.Client) *ProcessorStateRepository {
	return &ProcessorStateRepository{client: client}
}

// Set updates a single processor's state in the hash.
func (w *ProcessorStateRepository) Set(ctx context.Context, state model.ProcessorState) error {
	data, err := json.Marshal(state)
	if err != nil {
		return fmt.Errorf("marshal processor state: %w", err)
	}
	return w.client.HSet(ctx, KeyProcessors, strconv.Itoa(state.ID), string(data)).Err()
}

// ProcessorIdleState creates an idle ProcessorState for initialization.
func ProcessorIdleState(id int) model.ProcessorState {
	return model.ProcessorState{ID: id, Status: "idle"}
}

// GetAll returns all processor states.
func (w *ProcessorStateRepository) GetAll(ctx context.Context) ([]model.ProcessorState, error) {
	vals, err := w.client.HGetAll(ctx, KeyProcessors).Result()
	if err != nil {
		return nil, fmt.Errorf("hgetall processors: %w", err)
	}
	states := make([]model.ProcessorState, 0, len(vals))
	for _, v := range vals {
		var ws model.ProcessorState
		if err := json.Unmarshal([]byte(v), &ws); err != nil {
			continue
		}
		states = append(states, ws)
	}
	return states, nil
}
