package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"task147-cableguard/internal/model"
)

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func decode(r *http.Request, v any) error {
	return json.NewDecoder(http.MaxBytesReader(nil, r.Body, 1<<20)).Decode(v)
}
func writeError(w http.ResponseWriter, e error) {
	status := http.StatusInternalServerError
	switch {
	case errors.Is(e, model.ErrInvalid):
		status = http.StatusBadRequest
	case errors.Is(e, model.ErrNotFound):
		status = http.StatusNotFound
	case errors.Is(e, model.ErrConflict):
		status = http.StatusConflict
	case errors.Is(e, model.ErrState), errors.Is(e, model.ErrUnsafe):
		status = http.StatusUnprocessableEntity
	}
	writeJSON(w, status, map[string]string{"error": e.Error()})
}
