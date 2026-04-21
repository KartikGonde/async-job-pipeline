package api

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/kartikgonde/job-pipeline/internal/model"
	"github.com/kartikgonde/job-pipeline/internal/pipeline"
	"github.com/kartikgonde/job-pipeline/internal/repository"
	"github.com/kartikgonde/job-pipeline/internal/processor"
)

type Handler struct {
	pipeline      *pipeline.PriorityPipeline
	delayed    *pipeline.DelayedScheduler
	deadLetter *repository.DeadLetterRepository
	metrics    *repository.MetricsRepository
	pool       *processor.Pool
	redis      *redis.Client
	events     *repository.EventRepository
	processorState *repository.ProcessorStateRepository
	pipelinePeek  *repository.PipelinePeekRepository
}

func NewHandler(
	q *pipeline.PriorityPipeline,
	d *pipeline.DelayedScheduler,
	dl *repository.DeadLetterRepository,
	m *repository.MetricsRepository,
	p *processor.Pool,
	r *redis.Client,
	events *repository.EventRepository,
	processorState *repository.ProcessorStateRepository,
	pipelinePeek *repository.PipelinePeekRepository,
) *Handler {
	return &Handler{
		pipeline:       q,
		delayed:     d,
		deadLetter:  dl,
		metrics:     m,
		pool:        p,
		redis:       r,
		events:      events,
		processorState: processorState,
		pipelinePeek:   pipelinePeek,
	}
}

type submitRequest struct {
	ID         string `json:"id"`
	Priority   int    `json:"priority"`
	Delay      int    `json:"delay"`
	MaxRetries int    `json:"max_retries"`
}

// validate checks the submit request for invalid or out-of-range values.
func (r *submitRequest) validate() error {
	if r.ID == "" {
		return fmt.Errorf("id is required")
	}
	if r.Priority < 0 || r.Priority > 10 {
		return fmt.Errorf("priority must be between 0 and 10, got %d", r.Priority)
	}
	if r.Delay < 0 || r.Delay > 3600 {
		return fmt.Errorf("delay must be between 0 and 3600 seconds, got %d", r.Delay)
	}
	if r.MaxRetries < 0 || r.MaxRetries > 10 {
		return fmt.Errorf("max_retries must be between 0 and 10, got %d", r.MaxRetries)
	}
	return nil
}

func (h *Handler) SubmitJob(w http.ResponseWriter, r *http.Request) {
	var req submitRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON"})
		return
	}

	if err := req.validate(); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	job := model.Job{
		ID:         req.ID,
		Priority:   req.Priority,
		Delay:      req.Delay,
		MaxRetries: req.MaxRetries,
		Status:     model.StatusPending,
		CreatedAt:  time.Now(),
	}

	ctx := r.Context()

	// Emit submitted event
	event := model.JobEvent{
		ID:        fmt.Sprintf("evt-%d", time.Now().UnixNano()),
		JobID:    job.ID,
		Type:      "submitted",
		ProcessorID:  -1,
		Detail:    fmt.Sprintf("Priority=%d, Delay=%ds, MaxRetries=%d", job.Priority, job.Delay, job.MaxRetries),
		Timestamp: time.Now(),
	}
	h.events.Push(ctx, event)
	h.metrics.IncrSubmitted(ctx)

	if req.Delay > 0 {
		delay := time.Duration(req.Delay) * time.Second
		if err := h.delayed.Schedule(ctx, job, delay); err != nil {
			slog.Error("failed to schedule delayed job", "job_id", job.ID, "error", err)
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		slog.Info("job scheduled with delay", "job_id", job.ID, "delay_s", req.Delay, "priority", job.Priority)
	} else {
		if err := h.pipeline.Enpipeline(ctx, job); err != nil {
			slog.Error("failed to enqueue job", "job_id", job.ID, "error", err)
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		slog.Info("job submitted to ready pipeline", "job_id", job.ID, "priority", job.Priority)
	}

	writeJSON(w, http.StatusCreated, job)
}

func (h *Handler) GetMetrics(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	pipelineSize, _ := h.pipeline.Size(ctx)
	activeProcessors := h.pool.ActiveProcessors()

	m, err := h.metrics.Get(ctx, pipelineSize, activeProcessors)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, m)
}

func (h *Handler) GetFailedJobs(w http.ResponseWriter, r *http.Request) {
	offset, _ := strconv.ParseInt(r.URL.Query().Get("offset"), 10, 64)
	limit, _ := strconv.ParseInt(r.URL.Query().Get("limit"), 10, 64)
	if limit <= 0 {
		limit = 20
	}

	jobs, err := h.deadLetter.List(r.Context(), offset, limit)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, jobs)
}

func (h *Handler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	if err := h.redis.Ping(r.Context()).Err(); err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "unhealthy", "error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "healthy"})
}

// --- New Endpoints ---

func (h *Handler) GetEvents(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.ParseInt(r.URL.Query().Get("limit"), 10, 64)
	if limit <= 0 {
		limit = 50
	}
	events, err := h.events.List(r.Context(), limit)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, events)
}

func (h *Handler) GetProcessors(w http.ResponseWriter, r *http.Request) {
	states, err := h.processorState.GetAll(r.Context())
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, states)
}

func (h *Handler) GetPipelines(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	ready, err := h.pipelinePeek.PeekReady(ctx, 20)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	delayed, err := h.pipelinePeek.PeekDelayed(ctx, 20)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ready":   ready,
		"delayed": delayed,
	})
}

func (h *Handler) GetEnhancedMetrics(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	pipelineSize, _ := h.pipeline.Size(ctx)
	activeProcessors := h.pool.ActiveProcessors()
	delayedSize, _ := h.pipelinePeek.DelayedSize(ctx)
	deadLetterSize, _ := h.pipelinePeek.DeadLetterSize(ctx)

	m, err := h.metrics.GetEnhanced(ctx, pipelineSize, activeProcessors, delayedSize, deadLetterSize)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, m)
}

func (h *Handler) FlushData(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	keys := []string{
		repository.KeyReady, repository.KeyDelayed, repository.KeyDeadLetter,
		repository.KeyMetrics, repository.KeyEvents, repository.KeyProcessors,
	}
	for _, k := range keys {
		h.redis.Del(ctx, k)
	}
	slog.Info("all pipeline data flushed")
	writeJSON(w, http.StatusOK, map[string]string{"status": "flushed"})
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}
