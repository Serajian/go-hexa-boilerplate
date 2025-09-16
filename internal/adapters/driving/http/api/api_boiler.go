package api

import (
	"boilerplate/internal/usecase"

	"github.com/gin-gonic/gin"
)

// TODO:1: change name to yours

type HCHandler struct {
	hcUC *usecase.HealthCheckUseCase
}

// TODO:1: change name to yours

func NewHCHandler(hcUC *usecase.HealthCheckUseCase) *HCHandler {
	return &HCHandler{hcUC: hcUC}
}

func (h *HCHandler) RegisterRoutes(router *gin.RouterGroup) {
	router.GET("/hc", h.HealthCheck)
}

func (h *HCHandler) HealthCheck(c *gin.Context) {
	ctx := c.Request.Context()
	res := h.hcUC.Execute(ctx)
	c.JSON(200, gin.H{
		"status": res,
	})
}
