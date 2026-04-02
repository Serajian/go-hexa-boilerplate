package httpresponse

import (
	"net/http"

	"github.com/Serajian/go-hexa-boilerplate/pkg/traceid"

	"github.com/gin-gonic/gin"
)

// Success sends a success response with a custom HTTP status code.
//
// Use when:
// - You want full control over the HTTP status code (e.g. 200/201/202/206/...)
// - You are writing a generic helper that will be reused by other wrappers
//
// Notes:
// - For 204 No Content you usually should NOT return a response body.
func Success(c *gin.Context, status int, data interface{}, message string) {
	traceID := traceid.Get(c.Request.Context())
	JSONSuccess(c.Writer, status, data, traceID, message)
}

// OK sends 200 OK.
//
// Use when:
// - Standard successful response for reads (GET)
// - Standard successful response for updates if you return the updated resource (PUT/PATCH)
// Examples:
// - GET /users/:id
// - PUT /users/:id (returns updated user)
func OK(c *gin.Context, data interface{}, message string) {
	Success(c, http.StatusOK, data, message)
}

// Created sends 201 Created.
//
// Use when:
// - A new resource is created successfully (typically POST)
// Examples:
// - POST /users
// - POST /orders
//
// Tip:
//   - Many APIs also include a Location header for the created resource,
//     but that's optional and depends on your style.
func Created(c *gin.Context, data interface{}, message string) {
	Success(c, http.StatusCreated, data, message)
}

// Accepted sends 202 Accepted.
//
// Use when:
// - The request is accepted but NOT completed yet (async processing)
// - You return something like job_id / tracking_id to let client poll later
// Examples:
// - POST /media/convert (returns {"job_id": "..."})
// - POST /reports/generate (async report generation)
func Accepted(c *gin.Context, data interface{}, message string) {
	Success(c, http.StatusAccepted, data, message)
}

// NoContent sends 204 No Content.
//
// Use when:
// - Operation succeeded, but you don't want to return a body
// Typical cases:
// - DELETE succeeded (DELETE /resource/:id)
// - PUT/PATCH succeeded but client doesn't need the updated body
//
// Important:
//   - 204 responses should not include a JSON body.
//     If your JSONSuccess writes a body, ensure it skips encoding for 204.
func NoContent(c *gin.Context) {
	traceID := traceid.Get(c.Request.Context())
	JSONSuccess(c.Writer, http.StatusNoContent, nil, traceID, "")
}

// PartialContent sends 206 Partial Content.
//
// Use when:
// - You're returning partial results intentionally
// Common scenarios:
// - Range requests (download/streaming with Range header)
// - Some pagination styles (less common; most pagination is still 200)
//
// Note:
// - If you use HTTP Range, you should also set Content-Range headers elsewhere.
func PartialContent(c *gin.Context, data interface{}, message string) {
	Success(c, http.StatusPartialContent, data, message)
}

// Err sends an error response with status code inferred from the error type.
//
// Use when:
// - Any request fails, and you have an error value (domain/app/db/validation/etc.)
// - You want consistent error format and status mapping (errs.HTTPStatus)
//
// Examples:
// - validation failed -> 400
// - not found -> 404
// - duplicate -> 409
// - unauthorized -> 401
func Err(c *gin.Context, err error, message string) {
	traceID := traceid.Get(c.Request.Context())
	JSONError(c.Writer, err, traceID, message)
}
