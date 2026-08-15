package httpres

import (
	"net/http"

	"github.com/Serajian/go-hexa-boilerplate/pkg/reqtime"
	"github.com/Serajian/go-hexa-boilerplate/pkg/traceid"
	"github.com/gin-gonic/gin"
)

// Success writes a success response with a caller-controlled HTTP status.
func Success(c *gin.Context, status int, data interface{}, message string) {
	ctx := c.Request.Context()
	start, _ := reqtime.Get(ctx)
	jsonSuccess(c.Writer, status, data, traceid.Get(ctx), message, start)
}

// OK sends 200 OK — the default for reads and update-returning-resource responses.
func OK(c *gin.Context, data interface{}, message string) {
	Success(c, http.StatusOK, data, message)
}

// Created sends 201 Created — use after a new resource is persisted (typically POST).
func Created(c *gin.Context, data interface{}, message string) {
	Success(c, http.StatusCreated, data, message)
}

// Accepted sends 202 Accepted — request acknowledged but completes asynchronously.
func Accepted(c *gin.Context, data interface{}, message string) {
	Success(c, http.StatusAccepted, data, message)
}

// NoContent sends 204 No Content — succeeded without a response body (DELETE, silent PUT).
func NoContent(c *gin.Context) {
	ctx := c.Request.Context()
	start, _ := reqtime.Get(ctx)
	jsonSuccess(c.Writer, http.StatusNoContent, nil, traceid.Get(ctx), "", start)
}

// PartialContent sends 206 Partial Content — intentional partial result (Range requests).
func PartialContent(c *gin.Context, data interface{}, message string) {
	Success(c, http.StatusPartialContent, data, message)
}

// Err sends an error response whose status code is inferred from the error type via errs.HTTPStatus.
func Err(c *gin.Context, err error, message string) {
	ctx := c.Request.Context()
	start, _ := reqtime.Get(ctx)
	jsonError(c.Writer, err, traceid.Get(ctx), message, start)
}
