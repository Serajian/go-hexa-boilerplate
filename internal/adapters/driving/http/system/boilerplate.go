package system

import (
	"context"
	"net/http"
	"sync/atomic"

	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driving/http/httpres"
	"github.com/Serajian/go-hexa-boilerplate/internal/observability/logger"
	"github.com/gin-gonic/gin"
)

// healthChecker is what this handler needs from the health use case.
type healthChecker interface {
	Check(ctx context.Context) (bool, map[string]string)
}

// metricsExposer is what this handler needs from the monitoring use case.
type metricsExposer interface {
	MetricsHandler() http.Handler
}

type BoilerplateHandler struct {
	health      healthChecker
	metricsSrc  metricsExposer
	startupDone atomic.Bool // startupDone indicates the app has completed its startup sequence.
}

type HcResponse struct {
	IsHealthy bool
	Status    map[string]string
}

func NewBoilerplateHandler(health healthChecker, metrics metricsExposer) *BoilerplateHandler {
	return &BoilerplateHandler{health: health, metricsSrc: metrics}
}

func (h *BoilerplateHandler) RegisterRoutes(router *gin.RouterGroup) {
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
// @Success 200 {object} httpres.SuccessResponse{data=HcResponse}
// @Failure 500 {object} httpres.ErrorResponse
// @Failure 503 {object} httpres.ErrorResponse
// @Router /hc [get]
func (h *BoilerplateHandler) readinessCheck(c *gin.Context) {
	ctx := c.Request.Context()
	isHealthy, st := h.health.Check(ctx)

	resp := &HcResponse{
		IsHealthy: isHealthy,
		Status:    st,
	}

	if !isHealthy {
		httpres.Err(c, errUnhealthy)
		return
	}

	h.startupDone.Store(true)

	logger.From(ctx).Info("hc", "is_healthy", isHealthy)

	httpres.OK(c, resp, "")
}

// @Summary Liveness
// @Description Liveness check (process is alive)
// @Tags Devops
// @Produce plain
// @Success 200 {string} string "ALIVE"
// @Router /healthz [get]
func (h *BoilerplateHandler) livenessCheck(c *gin.Context) {
	c.String(http.StatusOK, "ALIVE")
}

// @Summary Startup
// @Description Startup check (reports whether the app has completed startup sequence)
// @Tags Devops
// @Produce plain
// @Success 200 {string} string "OK"
// @Failure 503 {string} string "starting up"
// @Router /startupz [get]
func (h *BoilerplateHandler) startupCheck(c *gin.Context) {
	c.String(http.StatusOK, "OK")
}

func (h *BoilerplateHandler) metrics(c *gin.Context) {
	h.metricsSrc.MetricsHandler().ServeHTTP(c.Writer, c.Request)
}
