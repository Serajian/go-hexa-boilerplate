package httpresponse

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// SuccessResponse represents the standard success response format
type SuccessResponse struct {
	Metadata Metadata    `json:"metadata"`
	Data     interface{} `json:"data"` // The actual response payload
}

// ErrorResponse represents the standard error response format
type ErrorResponse struct {
	Metadata Metadata `json:"metadata"`
	Error    Error    `json:"error"` // Structured error object
}

// Error provides detailed error information
type Error struct {
	Reason  string `json:"reason"`            // Technical reason (usually the error message)
	Message string `json:"message,omitempty"` // Human-readable error message
}

type Metadata struct {
	TraceID    string `json:"trace_id"` // Correlation/Trace ID for debugging and logging
	Timestamp  string `json:"timestamp"`
	Message    string `json:"message,omitempty"`
	StatusCode int    `json:"status_code"`
}

// JSONSuccess sends a standardized JSON success response
func JSONSuccess(w http.ResponseWriter, status int, data interface{}, traceID, msg string) {
	status, resp := buildSuccess(traceID, status, data, msg)

	writeJSON(w, status, resp)
}

// JSONError sends a standardized JSON error response
func JSONError(w http.ResponseWriter, err error, traceID, msg string) {
	status, resp := buildError(err, traceID, msg)

	writeJSON(w, status, resp)
}

// --- helpers ---

// buildSuccess constructs a success response with trace ID and optional message
func buildSuccess(traceID string, status int, data interface{}, msg string) (int, SuccessResponse) {
	resp := SuccessResponse{
		Metadata: Metadata{
			TraceID:    traceID,
			Timestamp:  time.Now().Format(time.RFC3339),
			Message:    msg,
			StatusCode: status,
		},
		Data: data,
	}

	return status, resp
}

// buildError constructs an error response mapped to an HTTP status code
func buildError(err error, traceID, message string) (int, ErrorResponse) {
	status := HTTPStatus(err)

	// defaults
	reason := "something went wrong"
	msg := "something went wrong"

	if err != nil {
		reason = err.Error()
	}

	if message != "" {
		msg = message
	}

	resp := ErrorResponse{
		Metadata: Metadata{
			TraceID:    traceID,
			Timestamp:  time.Now().Format(time.RFC3339),
			StatusCode: status,
		},
		Error: Error{
			Reason:  reason, // The raw error (technical reason)
			Message: msg,    // Custom error message for the client
		},
	}

	return status, resp
}

// writeJSON writes the final JSON response with the given status code
func writeJSON(w http.ResponseWriter, status int, payload interface{}) {
	if status == http.StatusNoContent {
		w.WriteHeader(status)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(payload); err != nil {
		http.Error(
			w,
			fmt.Errorf("failed to encode response: %w", err).Error(),
			http.StatusInternalServerError,
		)
	}
}
