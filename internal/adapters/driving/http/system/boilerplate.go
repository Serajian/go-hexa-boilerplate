package system

import (
	"context"
	"net/http"
	"sync/atomic"

	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driving/http/httpres"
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

// RegisterRoutes hands each route to handle, which mounts it under its group.
func (h *BoilerplateHandler) RegisterRoutes(handle func(method, path string, h http.HandlerFunc)) {
	handle(http.MethodGet, "/metrics", h.metrics)
	// Probes
	handle(http.MethodGet, "/hc", h.readinessCheck) // optional (human/debug)
	handle(http.MethodGet, "/healthz", h.livenessCheck)
	handle(http.MethodGet, "/readyz", h.readinessCheck)
	handle(http.MethodGet, "/startupz", h.startupCheck)
}

// @Summary Readiness
// @Description Readiness check (reports whether the app is ready to receive traffic)
// @Tags Devops
// @Produce json
// @Success 200 {object} httpres.SuccessResponse{data=HcResponse}
// @Failure 500 {object} httpres.ErrorResponse
// @Failure 503 {object} httpres.ErrorResponse
// @Router /hc [get]
func (h *BoilerplateHandler) readinessCheck(w http.ResponseWriter, r *http.Request) {
	isHealthy, st := h.health.Check(r.Context())

	resp := &HcResponse{
		IsHealthy: isHealthy,
		Status:    st,
	}

	if !isHealthy {
		httpres.Err(w, r, errUnhealthy)
		return
	}

	h.startupDone.Store(true)

	httpres.OK(w, r, resp, "")
}

// @Summary Liveness
// @Description Liveness check (process is alive)
// @Tags Devops
// @Produce plain
// @Success 200 {string} string "ALIVE"
// @Router /healthz [get]
func (h *BoilerplateHandler) livenessCheck(w http.ResponseWriter, _ *http.Request) {
	plain(w, "ALIVE")
}

// @Summary Startup
// @Description Startup check (reports whether the app has completed startup sequence)
// @Tags Devops
// @Produce plain
// @Success 200 {string} string "OK"
// @Failure 503 {string} string "starting up"
// @Router /startupz [get]
func (h *BoilerplateHandler) startupCheck(w http.ResponseWriter, _ *http.Request) {
	plain(w, "OK")
}

func (h *BoilerplateHandler) metrics(w http.ResponseWriter, r *http.Request) {
	h.metricsSrc.MetricsHandler().ServeHTTP(w, r)
}

// plain answers 200 with a text body, for the probes.
func plain(w http.ResponseWriter, body string) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = w.Write([]byte(body)) // a write error is a client that hung up
}
