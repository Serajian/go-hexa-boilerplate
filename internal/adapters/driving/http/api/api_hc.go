package api

import (
	"boilerplate/internal/core/domain/hc"

	"github.com/gin-gonic/gin"
)

type HCHandler struct {
	srv hc.Driving
}

func NewHCHandler(srv hc.Driving) *HCHandler {
	return &HCHandler{srv: srv}
}

func (h *HCHandler) RegisterRoutes(router *gin.RouterGroup) {
	router.GET("/hc", h.HealthCheck)
}

func (h *HCHandler) HealthCheck(c *gin.Context) {
	ctx := c.Request.Context()
	res := h.srv.HC(ctx)
	c.JSON(200, gin.H{
		"status": res,
	})
}
