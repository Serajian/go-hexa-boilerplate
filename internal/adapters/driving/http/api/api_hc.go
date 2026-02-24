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
	router.GET("/hc", h.healthCheck)
}

// @Summary HC
// @Description Health check
// @Tags Devops
// @Produce json
// @Success 200 {object} httpresponse.SuccessResponse{data=dto.GetGameResponse}
// @Failure 400 {object} httpresponse.ErrorResponse
// @Failure 500 {object} httpresponse.ErrorResponse
// @Router /hc [get]
func (h *HCHandler) healthCheck(c *gin.Context) {
	ctx := c.Request.Context()
	res := h.srv.HC(ctx)
	c.JSON(200, gin.H{
		"status": res,
	})
}
