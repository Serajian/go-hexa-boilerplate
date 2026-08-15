package httpres

import (
	"encoding/json"
	"math"
	"net/http"
	"time"

	"github.com/Serajian/go-hexa-boilerplate/pkg/errs"
)

// successResponse represents the standard success response format
type successResponse struct {
	Metadata metadata    `json:"metadata"`
	Data     interface{} `json:"data"` // The actual response payload
}

// errorResponse represents the standard error response format
type errorResponse struct {
	Metadata metadata    `json:"metadata"`
	Error    errorCustom `json:"error"` // Structured error object
}

// errorCustom provides detailed error information
type errorCustom struct {
	Code    int    `json:"code"`              // Business error code the client branches on; 0 = no specific meaning
	Reason  string `json:"reason"`            // Technical reason (usually the error message)
	Message string `json:"message,omitempty"` // Human-readable error message
}

type metadata struct {
	TraceID      string  `json:"trace_id"`      // Correlation/Trace ID for debugging and logging
	RequestTime  string  `json:"request_time"`  // when the request was received (empty if not tracked)
	ResponseTime string  `json:"response_time"` // when this response was built
	DurationMS   float64 `json:"duration_ms"`   // request→response elapsed, in milliseconds (0 if request time unknown)
	Message      string  `json:"message,omitempty"`
	StatusCode   int     `json:"status_code"`
}

// jsonSuccess sends a standardized JSON success response
func jsonSuccess(
	w http.ResponseWriter,
	status int,
	data interface{},
	traceID, msg string,
	start time.Time,
) {
	status, resp := buildSuccess(traceID, status, data, msg, start)

	writeJSON(w, status, resp)
}

// jsonError sends a standardized JSON error response
func jsonError(w http.ResponseWriter, err error, traceID, msg string, start time.Time) {
	status, resp := buildError(err, traceID, msg, start)

	writeJSON(w, status, resp)
}

// --- helpers ---

// timingMeta returns request_time, response_time, and the duration in milliseconds.
// response_time is now; request_time is empty and durationMS is 0 when the start time
// was not stamped on the request.
func timingMeta(start time.Time) (requestTime, responseTime string, durationMS float64) {
	now := time.Now()
	responseTime = now.Format(time.RFC3339)
	if start.IsZero() {
		return "", responseTime, 0
	}
	ms := float64(now.Sub(start)) / float64(time.Millisecond)
	return start.Format(time.RFC3339), responseTime, math.Round(ms*1000) / 1000 // 3 decimals (µs)
}

// buildSuccess constructs a success response with trace ID and optional message
func buildSuccess(
	traceID string,
	status int,
	data interface{},
	msg string,
	start time.Time,
) (int, successResponse) {
	reqTime, respTime, durationMS := timingMeta(start)
	resp := successResponse{
		Metadata: metadata{
			TraceID:      traceID,
			RequestTime:  reqTime,
			ResponseTime: respTime,
			DurationMS:   durationMS,
			Message:      msg,
			StatusCode:   status,
		},
		Data: data,
	}

	return status, resp
}

// buildError constructs an error response mapped to an HTTP status code
func buildError(err error, traceID, message string, start time.Time) (int, errorResponse) {
	status := httpStatus(err)

	// defaults
	reason := "something went wrong"
	msg := "something went wrong"
	code := 0

	if err != nil {
		reason = err.Error()
	}

	// pull the business code off the AppError, even if it was wrapped
	if ae, ok := errs.As(err); ok {
		code = int(ae.Code())
	}

	if message != "" {
		msg = message
	}

	reqTime, respTime, durationMS := timingMeta(start)
	resp := errorResponse{
		Metadata: metadata{
			TraceID:      traceID,
			RequestTime:  reqTime,
			ResponseTime: respTime,
			DurationMS:   durationMS,
			StatusCode:   status,
		},
		Error: errorCustom{
			Code:    code,   // Business code the client branches on (0 = none)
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
			errs.InternalErr("failed to encode response").WithErr(err).Error(),
			http.StatusInternalServerError,
		)
	}
}
