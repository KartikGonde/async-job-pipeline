# Async Job Pipeline 🚀

A distributed, priority-based async job pipeline processing system built to demonstrate highly concurrent backend architectures. Workloads are submitted into various pipeline phases where they are grabbed by parallel Go goroutines, crunched, and emitted back out to a real-time tracking dashboard.

Built ground-up utilizing **Go**, **Next.js**, **Redis**, and **Docker**.

## Core Features
1. **Priority Scheduling**: Jobs are inserted into a Redis sorted set pipeline ensuring high-priority items jump the line dynamically.
2. **Priority Aging (Anti-Starvation)**: A unique background scheduler periodically boosts the priority of stale, low-priority jobs to ensure they are eventually processed.
3. **Asynchronous Processors**: Highly concurrent Go processors pick up the top-priority workloads to process instantly using autonomous pools.
4. **Automated Retry Matrix**: Exponential backoffs are natively supported for processors encountering failures during execution.
5. **Dead-Letter Job Repository**: Fully integrated permanent failure holding for workloads that bypass their maximal retry thresholds to ensure no jobs are lost.
6. **Real-time Pipeline Dashboard**: Includes visualizers, processor node statistics, and live system event streams generated dynamically.

## Architecture & Data Flow

```text
┌──────────────────┐     ┌──────────────────────┐     ┌───────────┐
│   Next.js 15     │────▶│   Go 1.22 Backend    │────▶│  Redis 7  │
│   Dashboard      │     │   Job Pipeline APIs  │     │           │
│   :3000          │     │   :8080               │     │   :6379   │
└──────────────────┘     └──────────────────────┘     └───────────┘
```

The system is decoupled using clean Go **interfaces** between the processor pool, API layer, and Redis implementations. 

It avoids heavy standard relational databases. Everything from metrics tracking, delayed job timing, to event tracing is powered intelligently through various specific Redis data structures (Sorted Sets, Hashes, Lists).

Structured JSON logging (`slog`) provides production-grade observability throughout the stack.

## Getting Started

### Fast Local Execution
Ensure you have Docker and Docker Compose installed locally.

```bash
# Clone the repository and boot the full stack orchestration
docker compose up --build
```
Navigate your browser to [http://localhost:3000](http://localhost:3000) to access the real-time Job Pipeline Visualizer.

### Bare Metal Deployment
If you want to manually configure the Go and Next.js applications outside of orchestration:

1. Ensure an instance of Redis 7+ server is running on `localhost:6379`.
2. **Boot the Backend Framework:** 
    ```bash
    cd backend
    go mod tidy
    PROCESSOR_COUNT=5 AGING_ENABLED=true go run ./cmd/server
    ```
    (Services run on port `8080`)
3. **Boot the Frontend Dashboard:** 
    ```bash
    cd frontend
    npm install
    npm run dev
    ```
    (Services run on port `3000`)

---

## Exploring the Dashboard

* **Job Pipeline Visualizer**: The high-level graphical horizontal flow of jobs natively entering the system, delaying, processing, and finishing.
* **Processor Nodes**: Visual representation of active Goroutine engines currently occupied with running your computations. 
* **Pipeline Monitoring**: Peeking glass into the upcoming and heavily-delayed pipeline items complete with localized timers.
* **Dead Letter Jobs**: A debugging table highlighting the critical meta-data of workloads that suffered total exhaustion alongside their stack trace or execution failure warnings.

## API Usage
You can natively feed workloads to the Go backend entirely apart from the React Dashboard by utilizing the REST API layer:

```bash
curl -X POST http://localhost:8080/api/v1/jobs \
  -H "Content-Type: application/json" \
  -d '{"id": "external-job-uuid1", "priority": 9, "delay": 2, "max_retries": 3}'
```

* `priority`: Range from 0-10; 10 gets processed first.
* `delay`: Force a workload to wait *N* seconds before it is eligible for processor pickup.
* `max_retries`: Set thresholds to avoid recursive loop failures.

## Usage & Permissions
This product logic belongs to its owner Kartik Gonde and the provided source structure operates under the standard MIT Licensing agreements. Feel free to clone, tweak, or rip features directly for your own workflows!
