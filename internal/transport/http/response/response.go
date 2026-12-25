package response

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/addyatra/backend/pkg/errorsx"
)

// JSON writes a JSON body with the given status.
func JSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if body == nil {
		return
	}
	_ = json.NewEncoder(w).Encode(body)
}

// Error maps domain errors to HTTP responses.
func Error(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	msg := "internal error"

	switch {
	case errors.Is(err, errorsx.ErrNotFound):
		status = http.StatusNotFound
		msg = err.Error()
	case errors.Is(err, errorsx.ErrInvalidArgument):
		status = http.StatusBadRequest
		msg = err.Error()
	case errors.Is(err, errorsx.ErrUnauthenticated):
		status = http.StatusUnauthorized
		msg = err.Error()
	case errors.Is(err, errorsx.ErrPermissionDenied):
		status = http.StatusForbidden
		msg = err.Error()
	case errors.Is(err, errorsx.ErrConflict):
		status = http.StatusConflict
		msg = err.Error()
	}

	JSON(w, status, map[string]string{"error": msg})
}
