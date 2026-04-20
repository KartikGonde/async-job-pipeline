package model

import "time"

type JobStatus string

const (
	StatusPending    JobStatus = "pending"
	StatusProcessing JobStatus = "processing"
	StatusCompleted  JobStatus = "completed"
	StatusFailed     JobStatus = "failed"
)

type Job struct {
	ID         string     `json:"id"`
	Priority   int        `json:"priority"`
	Delay      int        `json:"delay"`       // seconds before execution
	MaxRetries int        `json:"max_retries"` // 0 = no retries
	Retries    int        `json:"retries"`
	Status     JobStatus `json:"status"`
	CreatedAt  time.Time  `json:"created_at"`
	Error      string     `json:"error,omitempty"`
}

type Metrics struct {
	TotalProcessed int64 `json:"total_processed"`
	TotalFailed    int64 `json:"total_failed"`
	TotalRetries   int64 `json:"total_retries"`
	PipelineSize      int64 `json:"pipeline_size"`
	ActiveProcessors  int64 `json:"active_processors"`
}

type FailedJob struct {
	Job     Job      `json:"job"`
	FailedAt time.Time `json:"failed_at"`
	Reason   string    `json:"reason"`
}

type JobEvent struct {
	ID        string    `json:"id"`
	JobID    string    `json:"job_id"`
	Type      string    `json:"type"` // submitted, started, completed, failed, retrying, dead_lettered, promoted
	ProcessorID  int       `json:"processor_id"`
	Detail    string    `json:"detail"`
	Timestamp time.Time `json:"timestamp"`
}

type ProcessorState struct {
	ID        int       `json:"id"`
	Status    string    `json:"status"` // idle, processing
	JobID    string    `json:"job_id,omitempty"`
	StartedAt time.Time `json:"started_at,omitempty"`
}

type DelayedEntry struct {
	Job      Job    `json:"job"`
	ExecuteAt float64 `json:"execute_at"`
}

type EnhancedMetrics struct {
	Metrics
	SuccessRate      float64 `json:"success_rate"`
	DelayedPipelineSize int64   `json:"delayed_pipeline_size"`
	DeadLetterSize   int64   `json:"dead_letter_size"`
	TotalSubmitted   int64   `json:"total_submitted"`
}
