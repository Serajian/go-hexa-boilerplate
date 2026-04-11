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
	"github.com/Serajian/go-hexa-boilerplate/pkg/logger"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

type GinAdapter struct {
	Engine           *gin.Engine
	services         *driving.Container
	localRateLimiter infrastructure.LocalRateLimiter
}

func NewGinAdapter(services *driving.Container, lr infrastructure.LocalRateLimiter) *GinAdapter {
	adapter := &GinAdapter{
		Engine:           ginEngine(),
		services:         services,
		localRateLimiter: lr,
	}
	adapter.handleRoutes()
	return adapter
}

func ginEngine() *gin.Engine {
	isDebug := config.App().Debug

	mode := gin.ReleaseMode
	if isDebug {
		mode = gin.DebugMode
	}

	gin.SetMode(mode)

	router := gin.New()
	router.Use(gin.Recovery())

	if isDebug {
		router.Use(gin.Logger())
	}
	cwd, err := os.Getwd()
	if err != nil {
		logger.Panic("get cwd", "err", err.Error())
	}

	templatesPattern := filepath.Join(cwd, "public/templates", "*.html")

	router.LoadHTMLGlob(templatesPattern)

	return router
}

func (g *GinAdapter) handleRoutes() {
	apiGroup := g.newApiGroup()

	g.registerDocRoutes(apiGroup)
	g.registerPublicRoutes(apiGroup)
	g.registerV1Routes(apiGroup)
}

func (g *GinAdapter) newApiGroup() *gin.RouterGroup {
	apiLayer := g.Engine.Group("/api")
	apiLayer.Use(
		middleware.MetricsHTTP(g.services.DiagnosticsSRV),
		middleware.TraceIDGenerator(),
	)

	return apiLayer
}

func (g *GinAdapter) registerDocRoutes(apiGroup *gin.RouterGroup) {
	if config.Stage().IsProd() {
		return
	}

	swaggerGroup := apiGroup.Group(
		"/swagger",
		gin.BasicAuth(gin.Accounts{"admin": config.App().AdminToken}),
	)

	swaggerGroup.GET("/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
}

func (g *GinAdapter) registerPublicRoutes(apiGroup *gin.RouterGroup) {
	api.NewWebAPIHandler().RegisterRoutes(apiGroup)
	api.NewDiagnosticsHandler(g.services.DiagnosticsSRV).RegisterRoutes(apiGroup)
}

func (g *GinAdapter) registerV1Routes(apiGroup *gin.RouterGroup) {
	v1Layer := apiGroup.Group("/v1")
	v1Layer.Use(middleware.LocalRateLimiter(g.localRateLimiter))

	api.NewGameAdminHandler(g.services.GameSRV).RegisterRoutes(v1Layer.Group("admin/game"))
}
