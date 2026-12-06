package system

import (
	"context"
	"net/http"

	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driving/http/httpres"
)

// prober is what this handler needs from the health use case.
type prober interface {
	Started(ctx context.Context) bool
	Ready(ctx context.Context) (bool, map[string]string)
}

type BoilerplateHandler struct {
	health prober
}

type HcResponse struct {
	IsHealthy bool
	Status    map[string]string
}

func NewBoilerplateHandler(health prober) *BoilerplateHandler {
	return &BoilerplateHandler{health: health}
}

// RegisterRoutes hands each route to handle, which mounts it under its group.
// They are the three Kubernetes probes: startup, liveness, readiness.
func (h *BoilerplateHandler) RegisterRoutes(handle func(method, path string, h http.HandlerFunc)) {
	handle(http.MethodGet, "/startupz", h.startupCheck)
	handle(http.MethodGet, "/healthz", h.livenessCheck)
	handle(http.MethodGet, "/readyz", h.readinessCheck)
}

// @Summary Readiness
// @Description Readiness probe: 200, with each dependency's status, while the app
// @Description should get requests; 503 while a dependency is down or the app is
// @Description shutting down.
// @Tags Devops
// @Produce json
// @Success 200 {object} httpres.SuccessResponse{data=HcResponse}
// @Failure 500 {object} httpres.ErrorResponse
// @Failure 503 {object} httpres.ErrorResponse
// @Router /readyz [get]
func (h *BoilerplateHandler) readinessCheck(w http.ResponseWriter, r *http.Request) {
	isHealthy, st := h.health.Ready(r.Context())

	resp := &HcResponse{
		IsHealthy: isHealthy,
		Status:    st,
	}

	if !isHealthy {
		httpres.Err(w, r, errUnhealthy)
		return
	}

	httpres.OK(w, r, resp, "")
}

// @Summary Liveness
// @Description Liveness probe: the process answers. It checks no dependency, so
// @Description an outage of one never gets the app restarted.
// @Tags Devops
// @Produce plain
// @Success 200 {string} string "ALIVE"
// @Router /healthz [get]
func (h *BoilerplateHandler) livenessCheck(w http.ResponseWriter, _ *http.Request) {
	plain(w, http.StatusOK, "ALIVE")
}

// @Summary Startup
// @Description Startup probe: 503 until every dependency has answered once, then
// @Description 200 for good; until it passes, Kubernetes runs no other probe.
// @Tags Devops
// @Produce plain
// @Success 200 {string} string "OK"
// @Failure 503 {string} string "starting up"
// @Router /startupz [get]
func (h *BoilerplateHandler) startupCheck(w http.ResponseWriter, r *http.Request) {
	if !h.health.Started(r.Context()) {
		plain(w, http.StatusServiceUnavailable, "starting up")
		return
	}
	plain(w, http.StatusOK, "OK")
}

// plain answers status with a text body, for the probes.
func plain(w http.ResponseWriter, status int, body string) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(status)
	_, _ = w.Write([]byte(body)) // a write error is a client that hung up
}
