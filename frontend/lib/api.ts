import {
  Metrics,
  FailedJob,
  SubmitJobRequest,
  Job,
  JobEvent,
  ProcessorState,
  PipelineSnapshot,
  EnhancedMetrics,
} from "./types";

const API_BASE = process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080";

export async function submitJob(req: SubmitJobRequest): Promise<Job> {
  const res = await fetch(`${API_BASE}/api/v1/jobs`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(req),
  });
  if (!res.ok) {
    const err = await res.json();
    throw new Error(err.error || "Failed to submit job");
  }
  return res.json();
}

export async function getMetrics(): Promise<Metrics> {
  const res = await fetch(`${API_BASE}/api/v1/metrics`);
  if (!res.ok) throw new Error("Failed to fetch metrics");
  return res.json();
}

export async function getFailedJobs(
  offset = 0,
  limit = 20
): Promise<FailedJob[]> {
  const res = await fetch(
    `${API_BASE}/api/v1/jobs/failed?offset=${offset}&limit=${limit}`
  );
  if (!res.ok) throw new Error("Failed to fetch failed jobs");
  return res.json();
}

export async function getEvents(limit = 50): Promise<JobEvent[]> {
  const res = await fetch(`${API_BASE}/api/v1/events?limit=${limit}`);
  if (!res.ok) throw new Error("Failed to fetch events");
  return res.json();
}

export async function getProcessors(): Promise<ProcessorState[]> {
  const res = await fetch(`${API_BASE}/api/v1/processors`);
  if (!res.ok) throw new Error("Failed to fetch processors");
  return res.json();
}

export async function getPipelines(): Promise<PipelineSnapshot> {
  const res = await fetch(`${API_BASE}/api/v1/pipelines`);
  if (!res.ok) throw new Error("Failed to fetch pipelines");
  return res.json();
}

export async function getEnhancedMetrics(): Promise<EnhancedMetrics> {
  const res = await fetch(`${API_BASE}/api/v1/metrics/enhanced`);
  if (!res.ok) throw new Error("Failed to fetch enhanced metrics");
  return res.json();
}

export async function flushData(): Promise<void> {
  const res = await fetch(`${API_BASE}/api/v1/flush`, { method: "DELETE" });
  if (!res.ok) throw new Error("Failed to flush data");
}
