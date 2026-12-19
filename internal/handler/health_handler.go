package handler

import (
	"encoding/json"
	"net/http"
	"todo/internal/model"
)

type HealthHandler struct{}

func NewHealthHandler() *HealthHandler {
	return &HealthHandler{}
}

func (h *HealthHandler) Health(w http.ResponseWriter, r *http.Request) {
	data := model.ResponseDataDTO[bool]{
		StatusCode: http.StatusOK,
		Status:     http.StatusText(http.StatusOK),
		Data:       true,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(data)
}
