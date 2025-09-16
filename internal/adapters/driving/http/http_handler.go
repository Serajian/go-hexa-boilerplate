package http

import (
	"os"
	"path/filepath"

	"boilerplate/internal/adapters/driving/http/middleware"

	"boilerplate/internal/usecase"

	"boilerplate/config"
	"boilerplate/internal/adapters/driving/http/api"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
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
	gin.SetMode(selectMode(config.Get().AppConfig.Debug))

	router := gin.New()

	if config.Get().AppConfig.Debug {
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

	layer := g.Engin.Group("/boiler")
	layer.Use(middleware.TraceIDGenerator())
	// swagger
	layer.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	api.NewWebAPIHandler().RegisterRoutes(layer)
	api.NewHCHandler(g.uc.HC).RegisterRoutes(layer)
	api.NewGameAdminHandler(g.uc.Game).RegisterRoutes(layer.Group("admin/game"))
}

func selectMode(debug bool) string {
	if debug {
		return gin.DebugMode
	}
	return gin.ReleaseMode
}
