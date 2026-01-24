package utils

import (
	"encoding/json"
	"net/http"
)

type Response struct {
	Status  string `json:"status"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

// JSON sends a JSON response with the given status code, status message, message, and data.
func JSON(w http.ResponseWriter, statusCode int, statusMessage string, message string, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	response := Response{
		Status:  statusMessage,
		Message: message,
		Data:    data,
	}

	json.NewEncoder(w).Encode(response)
}

// SuccessResponse sends a success JSON response with the given status code, message, and data.
func SuccessResponse(w http.ResponseWriter, statusCode int, message string, data any) {
	JSON(w, statusCode, "success", message, data)
}

// ErrorResponse sends an error JSON response with the given status code and message.
func ErrorResponse(w http.ResponseWriter, statusCode int, message string) {
	JSON(w, statusCode, "error", message, nil)
}
