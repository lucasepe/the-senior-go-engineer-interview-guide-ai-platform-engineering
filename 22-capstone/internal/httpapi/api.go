// Package httpapi exposes the capstone application over HTTP and SSE.
package httpapi

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"sync/atomic"
	"time"

	"github.com/lucasepe/the-senior-go-engineer-interview-guide-ai-platform-engineering/22-capstone/internal/app"
	"github.com/lucasepe/the-senior-go-engineer-interview-guide-ai-platform-engineering/22-capstone/internal/quota"
)

// API owns HTTP routing for the capstone service.
type API struct {
	service *app.Service
	logger  *slog.Logger
	ready   atomic.Bool
}

// New constructs an API.
func New(service *app.Service, logger *slog.Logger) *API {
	api := &API{service: service, logger: logger}
	api.ready.Store(true)
	return api
}

// SetReady changes whether the API accepts Service traffic.
func (a *API) SetReady(ready bool) {
	a.ready.Store(ready)
}

// Handler returns the complete HTTP handler.
func (a *API) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /livez", a.live)
	mux.HandleFunc("GET /readyz", a.readyStatus)
	mux.HandleFunc("GET /metrics", a.metrics)
	mux.HandleFunc("POST /v1/documents", a.ingest)
	mux.HandleFunc("POST /v1/query", a.query)
	return a.logRequests(mux)
}

func (a *API) live(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusNoContent)
}

func (a *API) readyStatus(w http.ResponseWriter, _ *http.Request) {
	if !a.ready.Load() {
		writeProblem(w, http.StatusServiceUnavailable, "not_ready")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *API) metrics(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, a.service.Metrics())
}

func (a *API) ingest(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := tenantFromRequest(r)
	if !ok {
		writeProblem(w, http.StatusUnauthorized, "missing_tenant")
		return
	}

	var request struct {
		ID   string `json:"id"`
		Text string `json:"text"`
	}
	if err := decodeJSON(w, r, &request); err != nil {
		writeProblem(w, http.StatusBadRequest, "invalid_json")
		return
	}

	count, err := a.service.Ingest(r.Context(), tenantID, app.Document{
		ID: request.ID, Text: request.Text,
	})
	if err != nil {
		writeProblem(w, http.StatusBadRequest, "invalid_document")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{
		"document_id": request.ID,
		"chunks":      count,
	})
}

func (a *API) query(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := tenantFromRequest(r)
	if !ok {
		writeProblem(w, http.StatusUnauthorized, "missing_tenant")
		return
	}

	var request struct {
		Question string `json:"question"`
		Limit    int    `json:"limit"`
	}
	if err := decodeJSON(w, r, &request); err != nil {
		writeProblem(w, http.StatusBadRequest, "invalid_json")
		return
	}
	if request.Limit == 0 {
		request.Limit = 3
	}

	result, err := a.service.Query(r.Context(), tenantID, request.Question, request.Limit)
	if errors.Is(err, quota.ErrExceeded) {
		writeProblem(w, http.StatusTooManyRequests, "tenant_quota_exceeded")
		return
	}
	if err != nil {
		writeProblem(w, http.StatusBadRequest, "invalid_query")
		return
	}

	flusher, ok := w.(http.Flusher)
	if !ok {
		writeProblem(w, http.StatusInternalServerError, "streaming_unsupported")
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.WriteHeader(http.StatusOK)

	for chunk := range result.Stream {
		if chunk.Err != nil {
			writeEvent(w, "error", map[string]string{"message": chunk.Err.Error()})
			flusher.Flush()
			return
		}
		writeEvent(w, "token", map[string]string{"text": chunk.Text})
		flusher.Flush()
	}
	writeEvent(w, "citations", result.Citations)
	writeEvent(w, "done", map[string]bool{"complete": true})
	flusher.Flush()
}

func (a *API) logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		next.ServeHTTP(w, r)
		a.logger.InfoContext(
			r.Context(),
			"http request",
			"method", r.Method,
			"route", r.Pattern,
			"duration_ms", time.Since(started).Milliseconds(),
		)
	})
}

func tenantFromRequest(r *http.Request) (string, bool) {
	tenantID := r.Header.Get("X-Tenant-ID")
	return tenantID, tenantID != ""
}

func decodeJSON(w http.ResponseWriter, r *http.Request, destination any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	return decoder.Decode(destination)
}

func writeProblem(w http.ResponseWriter, status int, code string) {
	writeJSON(w, status, map[string]string{"code": code})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeEvent(w http.ResponseWriter, event string, value any) {
	data, _ := json.Marshal(value)
	_, _ = w.Write([]byte("event: " + event + "\n"))
	_, _ = w.Write([]byte("data: " + string(data) + "\n\n"))
}

// Port returns a validated listen address from a decimal port.
func Port(value string) (string, error) {
	port, err := strconv.Atoi(value)
	if err != nil || port < 1 || port > 65535 {
		return "", errors.New("port must be between 1 and 65535")
	}
	return ":" + strconv.Itoa(port), nil
}
