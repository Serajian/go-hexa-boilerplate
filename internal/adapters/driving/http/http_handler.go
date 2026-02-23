package http

import (
	"os"
	"path/filepath"

	"boilerplate/config"
	"boilerplate/internal/adapters/driving"
	"boilerplate/internal/adapters/driving/http/api"
	"boilerplate/internal/adapters/driving/http/middleware"

	"github.com/gin-gonic/gin"
)

type GinAdapter struct {
	services *driving.Container
	Engin    *gin.Engine
}

func NewGinAdapter(services *driving.Container) *GinAdapter {
	adapter := &GinAdapter{
		services: services,
		Engin:    ginEngin(),
	}
	adapter.handleRoutes()
	return adapter
}

func ginEngin() *gin.Engine {
	isDebug := config.App().Debug()

	gin.SetMode(selectMode(isDebug))

	router := gin.New()

	if isDebug {
		router.Use(gin.Logger())
	}
	cwd, _ := os.Getwd()
	router.LoadHTMLGlob(filepath.Join(
		cwd,
		"public/templates",
		"*.html"),
	)

	return router
}

func (g *GinAdapter) handleRoutes() {
	// TODO:1: change name to yours

	appLayer := g.Engin.Group("/boiler")
	appLayer.Use(middleware.TraceIDGenerator())

	apiLayer := appLayer.Group("/api")
	api.NewWebAPIHandler().RegisterRoutes(apiLayer)
	api.NewHCHandler(g.services.HealthCheckSRV).RegisterRoutes(apiLayer)

	v1Layer := apiLayer.Group("/v1")

	api.NewGameAdminHandler(g.services.GameSRV).RegisterRoutes(v1Layer.Group("admin/game"))
}

func selectMode(debug bool) string {
	if debug {
		return gin.DebugMode
	}
	return gin.ReleaseMode
}
