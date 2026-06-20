package requestlog

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestMiddlewareLogsStableRoutePattern verifies that request logs contain the
// route template, not high-cardinality path values such as user IDs.
func TestMiddlewareLogsStableRoutePattern(t *testing.T) {
	var output bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&output, nil))

	mux := http.NewServeMux()
	// The handler registers a pattern with a variable segment.
	mux.HandleFunc("GET /users/{id}", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})

	handler := Middleware(logger, mux)
	// The actual request includes a concrete ID that should not leak into logs.
	request := httptest.NewRequest(http.MethodGet, "/users/12345", nil)
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)

	logged := output.String()
	// Stable route labels keep metrics and logs groupable.
	if !strings.Contains(logged, `"route":"GET /users/{id}"`) {
		t.Fatalf("log = %s, want stable route pattern", logged)
	}
	// Raw identifiers create high-cardinality logs and may expose sensitive data.
	if strings.Contains(logged, "12345") {
		t.Fatalf("log = %s, should not contain raw path identifier", logged)
	}
}
