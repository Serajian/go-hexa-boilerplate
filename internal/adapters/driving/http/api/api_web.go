package api

import (
	"net/http"
	"os"
	"path/filepath"

	"github.com/gin-gonic/gin"
)

type WebAPIHandler struct{}

func NewWebAPIHandler() *WebAPIHandler {
	return &WebAPIHandler{}
}

func (w *WebAPIHandler) RegisterRoutes(router *gin.RouterGroup) {
	cwd, _ := os.Getwd()

	group := router.Group("/web")
	group.Static("/static", filepath.Join(cwd, "public", "static"))

	group.GET("/a", w.Welcome)
}

func (w *WebAPIHandler) Welcome(c *gin.Context) {
	c.HTML(http.StatusOK, "index.html", gin.H{
		"title":   "Welcome",
		"message": "Welcome to the web API",
	})
}
