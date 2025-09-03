package api

import "github.com/gin-gonic/gin"

// TODO:1: change name to yours

type BoilerAPIHandler struct{}

// TODO:1: change name to yours

func NewBoilerAPIHandler() *BoilerAPIHandler {
	return &BoilerAPIHandler{}
}

func (h *BoilerAPIHandler) RegisterRoutes(router *gin.RouterGroup) {
	group := router.Group("")
	group.GET("/hc", h.HealthCheck)
}

func (h *BoilerAPIHandler) HealthCheck(c *gin.Context) {
	c.JSON(200, gin.H{
		"status": "UP",
		"data":   nil,
	})
}
