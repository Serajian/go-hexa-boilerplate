package http

import (
	"os"
	"path/filepath"

	"github.com/Serajian/go-hexa-boilerplate/config"
	_ "github.com/Serajian/go-hexa-boilerplate/docs"
	"github.com/Serajian/go-hexa-boilerplate/infrastructure"
	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driving"
	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driving/http/api"
	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driving/http/middleware"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

type GinAdapter struct {
	Engin            *gin.Engine
	services         *driving.Container
	localRateLimiter infrastructure.LocalRateLimiter
}

func NewGinAdapter(services *driving.Container, lr infrastructure.LocalRateLimiter) *GinAdapter {
	adapter := &GinAdapter{
		Engin:            ginEngin(),
		services:         services,
		localRateLimiter: lr,
	}
	adapter.handleRoutes()
	return adapter
}

func ginEngin() *gin.Engine {
	isDebug := config.App().Debug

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
	apiLayer := g.Engin.Group("/api")
	apiLayer.Use(middleware.MetricsHTTP(g.services.DiagnosticsSRV), middleware.TraceIDGenerator())
	apiLayer.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	api.NewWebAPIHandler().RegisterRoutes(apiLayer)
	api.NewDiagnosticsHandler(g.services.DiagnosticsSRV).RegisterRoutes(apiLayer)

	v1Layer := apiLayer.Group("/v1")
	v1Layer.Use(middleware.LocalRateLimiter(g.localRateLimiter))

	api.NewGameAdminHandler(g.services.GameSRV).RegisterRoutes(v1Layer.Group("admin/game"))
}

func selectMode(debug bool) string {
	if debug {
		return gin.DebugMode
	}
	return gin.ReleaseMode
}
