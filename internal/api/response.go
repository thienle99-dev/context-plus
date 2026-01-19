package api

import (
	"encoding/json"
	"net/http"

	"github.com/context-plus/server/internal/logger"
)

type APIResponse struct {
	Success   bool        `json:"success"`
	Data      interface{} `json:"data,omitempty"`
	Error     string      `json:"error,omitempty"`
	RequestId string      `json:"request_id"`
}

func writeJSON(w http.ResponseWriter, status int, data interface{}, reqID string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(APIResponse{
		Success:   true,
		Data:      data,
		RequestId: reqID,
	})
}

func writeError(w http.ResponseWriter, status int, errStr string, reqID string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(APIResponse{
		Success:   false,
		Error:     errStr,
		RequestId: reqID,
	})

	logger.Error("API Error", map[string]interface{}{
		"status":     status,
		"error":      errStr,
		"request_id": reqID,
	})
}
