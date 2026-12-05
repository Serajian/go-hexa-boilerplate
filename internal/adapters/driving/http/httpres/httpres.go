// Package httpres writes every HTTP response of the service in one envelope:
//
//	{"metadata": {...}, "data": ...}                                  success
//	{"metadata": {...}, "error": {"code", "reason", "message"}}       failure
//
// Handlers answer only through this package.
package httpres

import (
	"encoding/json"
	"math"
	"net/http"
	"time"

	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driving/http/reqctx"
	"github.com/Serajian/go-hexa-boilerplate/internal/errs"
	"github.com/Serajian/go-hexa-boilerplate/internal/observability/logger"
	"github.com/Serajian/go-hexa-boilerplate/internal/observability/traceid"
	"github.com/gin-gonic/gin"
)

// genericMessage answers any error that is not an *errs.Error: its text is not
// written for clients and may hold internal details.
const genericMessage = "something went wrong"

type Metadata struct {
	TraceID      string  `json:"trace_id"`
	RequestTime  string  `json:"request_time"` // empty when the start was not stamped
	ResponseTime string  `json:"response_time"`
	DurationMS   float64 `json:"duration_ms"` // 0 when the start was not stamped
	Message      string  `json:"message,omitempty"`
	StatusCode   int     `json:"status_code"`
}

type SuccessResponse struct {
	Metadata Metadata `json:"metadata"`
	Data     any      `json:"data"`
}

// ErrorBody is the client contract of a failure.
type ErrorBody struct {
	Code    string `json:"code"`    // stable code clients branch on, e.g. "game.not_found"
	Reason  string `json:"reason"`  // the error's category, e.g. "not_found"
	Message string `json:"message"` // safe to show to a user
}

type ErrorResponse struct {
	Metadata Metadata  `json:"metadata"`
	Error    ErrorBody `json:"error"`
}

// Success writes a success response with a caller-chosen status.
func Success(c *gin.Context, status int, data any, message string) {
	writeJSON(c.Writer, status, SuccessResponse{Metadata: meta(c, status, message), Data: data})
}

// OK sends 200 — reads and updates that return the resource.
func OK(c *gin.Context, data any, message string) { Success(c, http.StatusOK, data, message) }

// Created sends 201 — a new resource was persisted.
func Created(c *gin.Context, data any, message string) {
	Success(c, http.StatusCreated, data, message)
}

// Accepted sends 202 — acknowledged, completes asynchronously.
func Accepted(c *gin.Context, data any, message string) {
	Success(c, http.StatusAccepted, data, message)
}

// PartialContent sends 206 — an intentional partial result.
func PartialContent(c *gin.Context, data any, message string) {
	Success(c, http.StatusPartialContent, data, message)
}

// NoContent sends 204 without a body.
func NoContent(c *gin.Context) { c.Writer.WriteHeader(http.StatusNoContent) }

// Err answers with the status, code, reason and message of the first
// *errs.Error in err's chain. The cause is logged, never sent. Any other error,
// nil included, is answered as internal with a generic message.
func Err(c *gin.Context, err error) {
	body := ErrorBody{Code: "internal", Reason: "internal", Message: genericMessage}
	kind := errs.KindInternal
	if e, ok := errs.As(err); ok {
		kind = e.Kind()
		body = ErrorBody{Code: string(e.Code()), Reason: kind.String(), Message: e.Message()}
	}
	status := kind.HTTPStatus()

	logError(c, status, err)
	writeJSON(c.Writer, status, ErrorResponse{Metadata: meta(c, status, ""), Error: body})
}

func logError(c *gin.Context, status int, err error) {
	keyVals := []any{"status", status, "path", c.FullPath(), "error", errText(err)}
	if e, ok := errs.As(err); ok && e.StackTrace() != "" {
		keyVals = append(keyVals, "stack", e.StackTrace())
	}
	l := logger.From(c.Request.Context())
	if status >= http.StatusInternalServerError {
		l.Error("http request failed", keyVals...)
		return
	}
	l.Warn("http request rejected", keyVals...)
}

func errText(err error) string {
	if err == nil {
		return "<nil>"
	}
	return err.Error()
}

func meta(c *gin.Context, status int, message string) Metadata {
	ctx := c.Request.Context()
	start, _ := reqctx.ReceivedAt(ctx)
	now := time.Now()
	m := Metadata{
		TraceID:      traceid.Get(ctx),
		ResponseTime: now.Format(time.RFC3339),
		Message:      message,
		StatusCode:   status,
	}
	if !start.IsZero() {
		m.RequestTime = start.Format(time.RFC3339)
		ms := float64(now.Sub(start)) / float64(time.Millisecond)
		m.DurationMS = math.Round(ms*1000) / 1000 // 3 decimals (µs)
	}
	return m
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	// The status is already sent; an encode error can only be a broken connection.
	_ = json.NewEncoder(w).Encode(payload)
}
