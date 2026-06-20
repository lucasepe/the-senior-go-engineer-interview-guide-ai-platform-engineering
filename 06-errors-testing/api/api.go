// Package api demonstrates stable domain errors and transport-level translation.
package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
)

// ErrNotFound is returned when a requested resource does not exist.
var ErrNotFound = errors.New("not found")

// ValidationError describes invalid client input.
type ValidationError struct {
	Field   string
	Message string
}

// Error implements error.
func (e *ValidationError) Error() string {
	return fmt.Sprintf("%s: %s", e.Field, e.Message)
}

type problem struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// WriteError translates internal error categories into stable HTTP responses.
func WriteError(w http.ResponseWriter, err error) {
	var validationErr *ValidationError

	status := http.StatusInternalServerError
	body := problem{
		Code:    "internal_error",
		Message: "The request could not be completed.",
	}

	switch {
	case errors.As(err, &validationErr):
		status = http.StatusBadRequest
		body.Code = "invalid_request"
		body.Message = validationErr.Error()
	case errors.Is(err, ErrNotFound):
		status = http.StatusNotFound
		body.Code = "not_found"
		body.Message = "The requested resource does not exist."
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
