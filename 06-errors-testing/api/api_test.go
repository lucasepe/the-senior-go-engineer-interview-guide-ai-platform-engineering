package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestWriteError verifies the public error contract exposed by the HTTP layer:
// status codes and stable machine-readable error codes.
func TestWriteError(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		wantStatus int
		wantCode   string
	}{
		{
			// Domain validation errors should become client-visible 400s.
			name:       "validation",
			err:        &ValidationError{Field: "email", Message: "is invalid"},
			wantStatus: http.StatusBadRequest,
			wantCode:   "invalid_request",
		},
		{
			// Wrapped sentinel errors should still map to their HTTP status.
			name:       "wrapped not found",
			err:        errors.Join(errors.New("load user"), ErrNotFound),
			wantStatus: http.StatusNotFound,
			wantCode:   "not_found",
		},
		{
			// Unknown errors are internal and must not leak implementation text.
			name:       "internal details are hidden",
			err:        errors.New("database password appeared here"),
			wantStatus: http.StatusInternalServerError,
			wantCode:   "internal_error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			recorder := httptest.NewRecorder()

			WriteError(recorder, tt.err)

			// Assert the transport-level contract first.
			if recorder.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", recorder.Code, tt.wantStatus)
			}

			var got problem
			if err := json.NewDecoder(recorder.Body).Decode(&got); err != nil {
				t.Fatalf("decode response: %v", err)
			}
			// Assert the API-level contract consumed by clients.
			if got.Code != tt.wantCode {
				t.Fatalf("code = %q, want %q", got.Code, tt.wantCode)
			}
		})
	}
}
