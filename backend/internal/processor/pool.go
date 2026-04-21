package processor

import (
	"context"
	"log/slog"
	"sync"
	"sync/atomic"
	"time"

	"github.com/kartikgonde/job-pipeline/internal/pipeline"
	"github.com/kartikgonde/job-pipeline/internal/repository"
)

type Pool struct {
	pipeline       *pipeline.PriorityPipeline
	executor       *Executor
	processorCount int
	pollInterval   time.Duration
	activeCount    atomic.Int64
	wg             sync.WaitGroup
	processorState *repository.ProcessorStateRepository
}

func NewPool(
	q *pipeline.PriorityPipeline,
	executor *Executor,
	processorCount int,
	pollIntervalMs int,
	processorState *repository.ProcessorStateRepository,
) *Pool {
	return &Pool{
		pipeline:       q,
		executor:       executor,
		processorCount: processorCount,
		pollInterval:   time.Duration(pollIntervalMs) * time.Millisecond,
		processorState: processorState,
	}
}

// Start launches processor goroutines. They poll until ctx is cancelled, then finish in-progress work.
func (p *Pool) Start(ctx context.Context) {
	for i := 0; i < p.processorCount; i++ {
		p.wg.Add(1)
		// Initialize processor state as idle
		p.processorState.Set(ctx, repository.ProcessorIdleState(i))
		go p.processor(ctx, i)
	}
	slog.Info("processor pool started",
		"count", p.processorCount,
		"poll_interval", p.pollInterval.String(),
	)
}

// Wait blocks until all processors have finished.
func (p *Pool) Wait() {
	p.wg.Wait()
	slog.Info("all processors stopped")
}

// ActiveProcessors returns the current number of processors executing a job.
func (p *Pool) ActiveProcessors() int64 {
	return p.activeCount.Load()
}

func (p *Pool) processor(ctx context.Context, id int) {
	defer p.wg.Done()
	slog.Debug("processor started", "processor_id", id)

	for {
		select {
		case <-ctx.Done():
			slog.Debug("processor shutting down", "processor_id", id)
			return
		default:
		}

		job, err := p.pipeline.Depipeline(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			slog.Error("pipeline dequeue error", "processor_id", id, "error", err)
			time.Sleep(p.pollInterval)
			continue
		}

		if job == nil {
			// Pipeline empty, wait before polling again
			time.Sleep(p.pollInterval)
			continue
		}

		p.activeCount.Add(1)
		p.executor.Execute(ctx, job, id)
		p.activeCount.Add(-1)
	}
}
