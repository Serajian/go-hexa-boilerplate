package http

import (
	"os"
	"path/filepath"

	"boilerplate/config"
	"boilerplate/internal/adapters/driving/http/api"
	"boilerplate/internal/adapters/driving/http/middleware"
	"boilerplate/internal/usecase"

	"github.com/gin-gonic/gin"
)

type GinAdapter struct {
	uc    *usecase.Container
	Engin *gin.Engine
}

func NewGinAdapter(uc *usecase.Container) *GinAdapter {
	adapter := &GinAdapter{
		uc:    uc,
		Engin: ginEngin(),
	}
	adapter.handleRoutes()
	return adapter
}

func ginEngin() *gin.Engine {
	gin.SetMode(selectMode(config.Get().App.Debug()))

	router := gin.New()

	if config.Get().App.Debug() {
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
	api.NewHCHandler(g.uc.HC).RegisterRoutes(apiLayer)

	v1Layer := apiLayer.Group("/v1")

	api.NewGameAdminHandler(g.uc.Game).RegisterRoutes(v1Layer.Group("admin/game"))
}

func selectMode(debug bool) string {
	if debug {
		return gin.DebugMode
	}
	return gin.ReleaseMode
}
