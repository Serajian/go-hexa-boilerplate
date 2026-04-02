package api

import (
	"net/http"
	"sync/atomic"

	"github.com/Serajian/go-hexa-boilerplate/internal/core/domain/diagnostics"
	"github.com/Serajian/go-hexa-boilerplate/pkg/errs"
	"github.com/Serajian/go-hexa-boilerplate/pkg/httpresponse"
	"github.com/Serajian/go-hexa-boilerplate/pkg/logger"
	"github.com/gin-gonic/gin"
)

type DiagnosticsHandler struct {
	srv         diagnostics.Driving
	startupDone atomic.Bool // startupDone indicates the app has completed its startup sequence.
}

type HcResponse struct {
	IsHealthy bool
	Status    map[string]string
}

func NewDiagnosticsHandler(srv diagnostics.Driving) *DiagnosticsHandler {
	return &DiagnosticsHandler{srv: srv}
}

func (h *DiagnosticsHandler) RegisterRoutes(router *gin.RouterGroup) {
	router.GET("/metrics", h.metrics)
	// Probes
	router.GET("/hc", h.readinessCheck) // optional (human/debug)
	router.GET("/healthz", h.livenessCheck)
	router.GET("/readyz", h.readinessCheck)
	router.GET("/startupz", h.startupCheck)
}

// @Summary Readiness
// @Description Readiness check (reports whether the app is ready to receive traffic)
// @Tags Devops
// @Produce json
// @Success 200 {object} httpresponse.SuccessResponse{data=HcResponse}
// @Failure 500 {object} httpresponse.ErrorResponse
// @Failure 503 {object} httpresponse.ErrorResponse
// @Router /hc [get]
func (h *DiagnosticsHandler) readinessCheck(c *gin.Context) {
	ctx := c.Request.Context()
	isHealthy, st := h.srv.HC(ctx)

	resp := &HcResponse{
		IsHealthy: isHealthy,
		Status:    st,
	}

	if !isHealthy {
		httpresponse.Err(c, errs.UnavailableErr("UNHEALTHY"), "check dependencies")
		return
	}

	h.startupDone.Store(true)

	logger.From(ctx).Info("hc", "is_healthy", isHealthy)

	httpresponse.OK(c, resp, "")
}

// @Summary Liveness
// @Description Liveness check (process is alive)
// @Tags Devops
// @Produce plain
// @Success 200 {string} string "ALIVE"
// @Router /healthz [get]
func (h *DiagnosticsHandler) livenessCheck(c *gin.Context) {
	c.String(http.StatusOK, "ALIVE")
}

// @Summary Startup
// @Description Startup check (reports whether the app has completed startup sequence)
// @Tags Devops
// @Produce plain
// @Success 200 {string} string "OK"
// @Failure 503 {string} string "starting up"
// @Router /startupz [get]
func (h *DiagnosticsHandler) startupCheck(c *gin.Context) {
	c.String(http.StatusOK, "OK")
}

func (h *DiagnosticsHandler) metrics(c *gin.Context) {
	h.srv.HttpHandler().ServeHTTP(c.Writer, c.Request)
}
