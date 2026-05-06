package httpx

import (
	"errors"
	"net/http"

	"github.com/incidentiq/backend/internal/store/postgres"
)

type ErrorBody struct {
	Error   string `json:"error"`
	Message string `json:"message,omitempty"`
}

// WriteError serialises a structured error response. `code` is a stable
// machine-readable identifier (snake_case); `message` is human-readable.
func WriteError(w http.ResponseWriter, status int, code, message string) {
	WriteJSON(w, status, ErrorBody{Error: code, Message: message})
}

// MapStoreError converts known store errors into HTTP responses. Returns true
// if it handled the error, false if the caller should treat it as 500.
func MapStoreError(w http.ResponseWriter, err error) bool {
	if errors.Is(err, postgres.ErrNotFound) {
		WriteError(w, http.StatusNotFound, "not_found", "resource not found")
		return true
	}
	return false
}
