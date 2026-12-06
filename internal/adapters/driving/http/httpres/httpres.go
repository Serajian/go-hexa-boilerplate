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
func Success(w http.ResponseWriter, r *http.Request, status int, data any, message string) {
	writeJSON(w, status, SuccessResponse{Metadata: meta(r, status, message), Data: data})
}

// OK sends 200 — reads and updates that return the resource.
func OK(w http.ResponseWriter, r *http.Request, data any, message string) {
	Success(w, r, http.StatusOK, data, message)
}

// Created sends 201 — a new resource was persisted.
func Created(w http.ResponseWriter, r *http.Request, data any, message string) {
	Success(w, r, http.StatusCreated, data, message)
}

// Accepted sends 202 — acknowledged, completes asynchronously.
func Accepted(w http.ResponseWriter, r *http.Request, data any, message string) {
	Success(w, r, http.StatusAccepted, data, message)
}

// PartialContent sends 206 — an intentional partial result.
func PartialContent(w http.ResponseWriter, r *http.Request, data any, message string) {
	Success(w, r, http.StatusPartialContent, data, message)
}

// NoContent sends 204 without a body.
func NoContent(w http.ResponseWriter) { w.WriteHeader(http.StatusNoContent) }

// errorKeeper is a response writer that keeps the error a response answered
// (the middleware package's recorder), so FailureLog can report it.
type errorKeeper interface {
	KeepError(err error)
}

// Err answers with the status, code, reason and message of the first
// *errs.Error in err's chain. The cause is never sent; err is handed to w when
// w keeps errors, so middleware.FailureLog can report it. Any other error,
// nil included, is answered as internal with a generic message.
func Err(w http.ResponseWriter, r *http.Request, err error) {
	body := ErrorBody{Code: "internal", Reason: "internal", Message: genericMessage}
	kind := errs.KindInternal
	if e, ok := errs.As(err); ok {
		kind = e.Kind()
		body = ErrorBody{Code: string(e.Code()), Reason: kind.String(), Message: e.Message()}
	}
	status := statusOf(kind)
	if k, ok := w.(errorKeeper); ok && err != nil {
		k.KeepError(err)
	}

	writeJSON(w, status, ErrorResponse{Metadata: meta(r, status, ""), Error: body})
}

func meta(r *http.Request, status int, message string) Metadata {
	ctx := r.Context()
	start, _ := reqctx.ReceivedAt(ctx)
	now := time.Now()
	m := Metadata{
		TraceID:      reqctx.TraceID(ctx),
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

// statusOf is the one place that maps an error kind to an HTTP status.
func statusOf(k errs.Kind) int {
	switch k {
	case errs.KindInvalid:
		return http.StatusBadRequest
	case errs.KindUnauthorized:
		return http.StatusUnauthorized
	case errs.KindForbidden:
		return http.StatusForbidden
	case errs.KindNotFound:
		return http.StatusNotFound
	case errs.KindConflict:
		return http.StatusConflict
	case errs.KindTooManyRequests:
		return http.StatusTooManyRequests
	case errs.KindUnavailable:
		return http.StatusServiceUnavailable
	case errs.KindTimeout:
		return http.StatusGatewayTimeout
	case errs.KindMethodNotAllowed:
		return http.StatusMethodNotAllowed
	default:
		return http.StatusInternalServerError
	}
}
