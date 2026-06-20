package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestReadinessReflectsApplicationState verifies that the /readyz endpoint
// reports whether the application is ready to receive traffic.
func TestReadinessReflectsApplicationState(t *testing.T) {
	app := &application{}
	app.ready.Store(true)

	// A ready application should let Kubernetes keep routing traffic to the pod.
	request := httptest.NewRequest(http.MethodGet, "/readyz", nil)
	recorder := httptest.NewRecorder()
	app.routes().ServeHTTP(recorder, request)
	if recorder.Code != http.StatusNoContent {
		t.Fatalf("ready status = %d, want %d", recorder.Code, http.StatusNoContent)
	}

	// An unready application should be removed from service endpoints.
	app.ready.Store(false)
	recorder = httptest.NewRecorder()
	app.routes().ServeHTTP(recorder, request)
	if recorder.Code != http.StatusServiceUnavailable {
		t.Fatalf("unready status = %d, want %d", recorder.Code, http.StatusServiceUnavailable)
	}
}
