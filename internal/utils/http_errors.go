package utils

import (
	"encoding/json"
	"net/http"
)

func WriteError(w http.ResponseWriter, message string, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	err := json.NewEncoder(w).Encode(map[string]string{"error": message})
	if err != nil {
		return
	}
}

type ErrorResponse struct {
	Error string `json:"error"`
}
