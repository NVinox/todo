package httputil

import (
	"encoding/json"
	"net/http"
	"todo/internal/model"
)

func SendError(w http.ResponseWriter, statusCode int, status string, errors []string) {
	err := model.ResponseErrorDTO{
		Status:     status,
		StatusCode: statusCode,
		Errors:     errors,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(&err)
}
