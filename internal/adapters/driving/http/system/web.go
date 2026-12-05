package system

import (
	"net/http"
	"os"
	"path/filepath"

	"github.com/gin-gonic/gin"
)

type WebHandler struct{}

func NewWebHandler() *WebHandler {
	return &WebHandler{}
}

func (w *WebHandler) RegisterRoutes(router *gin.RouterGroup) {
	cwd, _ := os.Getwd()

	group := router.Group("/web")
	group.Static("/static", filepath.Join(cwd, "public", "static"))

	group.GET("/a", w.Welcome)
}

func (w *WebHandler) Welcome(c *gin.Context) {
	c.HTML(http.StatusOK, "index.html", gin.H{
		"title":   "Welcome",
		"message": "Welcome to the web API",
	})
}
