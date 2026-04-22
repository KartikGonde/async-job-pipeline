export interface Job {
  id: string;
  priority: number;
  delay: number;
  max_retries: number;
  retries: number;
  status: "pending" | "processing" | "completed" | "failed";
  created_at: string;
  error?: string;
}

export interface Metrics {
  total_processed: number;
  total_failed: number;
  total_retries: number;
  pipeline_size: number;
  active_processors: number;
}

export interface FailedJob {
  job: Job;
  failed_at: string;
  reason: string;
}

export interface SubmitJobRequest {
  id: string;
  priority: number;
  delay: number;
  max_retries: number;
}

export interface JobEvent {
  id: string;
  job_id: string;
  type: "submitted" | "started" | "completed" | "failed" | "retrying" | "dead_lettered" | "promoted";
  processor_id: number;
  detail: string;
  timestamp: string;
}

export interface ProcessorState {
  id: number;
  status: "idle" | "processing";
  job_id?: string;
  started_at?: string;
}

export interface DelayedEntry {
  job: Job;
  execute_at: number;
}

export interface PipelineSnapshot {
  ready: Job[];
  delayed: DelayedEntry[];
}

export interface EnhancedMetrics extends Metrics {
  success_rate: number;
  delayed_pipeline_size: number;
  dead_letter_size: number;
  total_submitted: number;
}
