package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/alexey/rubank/internal/models"
)

func respondJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func respondFail(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, models.ErrInvalidInput):
		respondJSON(w, http.StatusBadRequest, map[string]string{"message": err.Error()})
	case errors.Is(err, models.ErrNotFound):
		respondJSON(w, http.StatusNotFound, map[string]string{"message": err.Error()})
	case errors.Is(err, models.ErrForbidden):
		respondJSON(w, http.StatusForbidden, map[string]string{"message": err.Error()})
	case errors.Is(err, models.ErrConflict):
		respondJSON(w, http.StatusConflict, map[string]string{"message": err.Error()})
	case errors.Is(err, models.ErrLowBalance):
		respondJSON(w, http.StatusBadRequest, map[string]string{"message": err.Error()})
	default:
		respondJSON(w, http.StatusInternalServerError, map[string]string{"message": "internal server error"})
	}
}
