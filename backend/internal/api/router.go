package api

import "net/http"

func NewRouter(h *Handler) http.Handler {
	mux := http.NewServeMux()

	// v1 API routes
	mux.HandleFunc("POST /api/v1/jobs", h.SubmitJob)
	mux.HandleFunc("GET /api/v1/metrics", h.GetMetrics)
	mux.HandleFunc("GET /api/v1/jobs/failed", h.GetFailedJobs)
	mux.HandleFunc("GET /api/v1/health", h.HealthCheck)
	mux.HandleFunc("GET /api/v1/events", h.GetEvents)
	mux.HandleFunc("GET /api/v1/processors", h.GetProcessors)
	mux.HandleFunc("GET /api/v1/pipelines", h.GetPipelines)
	mux.HandleFunc("GET /api/v1/metrics/enhanced", h.GetEnhancedMetrics)
	mux.HandleFunc("DELETE /api/v1/flush", h.FlushData)

	// Apply middleware: Recovery -> Logging -> CORS -> routes
	var handler http.Handler = mux
	handler = CORS(handler)
	handler = Logging(handler)
	handler = Recovery(handler)

	return handler
}
