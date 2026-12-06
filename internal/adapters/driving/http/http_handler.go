package http

import (
	"fmt"
	"os"
	"path/filepath"

	_ "github.com/Serajian/go-hexa-boilerplate/docs"
	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driving"
	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driving/http/middleware"
	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driving/http/system"
	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driving/http/v1/api"
	"github.com/Serajian/go-hexa-boilerplate/internal/usecase/monitoring"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

type GinAdapter struct {
	Engine   *gin.Engine
	usecases *driving.Container
	opts     Options
}

// Options are the settings of the HTTP layer; bootstrap fills them from config.
type Options struct {
	Debug        bool   // gin debug mode and its request logger
	Docs         bool   // serve Swagger under /api/swagger
	DocsPassword string // basic-auth password of user "admin" for Swagger
}

func NewGinAdapter(usecases *driving.Container, opts Options) (*GinAdapter, error) {
	engine, err := ginEngine(opts.Debug, usecases.Monitoring)
	if err != nil {
		return nil, err
	}
	adapter := &GinAdapter{Engine: engine, usecases: usecases, opts: opts}
	adapter.handleRoutes()
	return adapter, nil
}

// ginEngine builds the engine; rep receives the panics no route-level Recover caught.
func ginEngine(isDebug bool, rep *monitoring.UseCase) (*gin.Engine, error) {
	mode := gin.ReleaseMode
	if isDebug {
		mode = gin.DebugMode
	}

	gin.SetMode(mode)

	router := gin.New()
	router.Use(middleware.RecoverAndReport(rep)) // first, so it wraps everything

	if isDebug {
		router.Use(gin.Logger())
	}
	cwd, err := os.Getwd()
	if err != nil {
		return nil, fmt.Errorf("http: get working directory: %w", err)
	}

	templatesPattern := filepath.Join(cwd, "public/templates", "*.html")

	router.LoadHTMLGlob(templatesPattern)

	return router, nil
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
		middleware.RequestTime(),
		middleware.MetricsHTTP(g.usecases.Monitoring),
		middleware.TraceID(g.usecases.Tracing),
		middleware.FailureLog(g.usecases.Monitoring),
		middleware.Recover(), // last: a panic becomes a 500 the middleware above reports and counts
	)

	return apiLayer
}

func (g *GinAdapter) registerDocRoutes(apiGroup *gin.RouterGroup) {
	if !g.opts.Docs {
		return
	}

	swaggerGroup := apiGroup.Group(
		"/swagger",
		gin.BasicAuth(gin.Accounts{"admin": g.opts.DocsPassword}),
	)

	swaggerGroup.GET("/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
}

func (g *GinAdapter) registerPublicRoutes(apiGroup *gin.RouterGroup) {
	system.NewWebHandler().RegisterRoutes(apiGroup)
	system.NewBoilerplateHandler(g.usecases.Health, g.usecases.Monitoring).RegisterRoutes(apiGroup)
}

func (g *GinAdapter) registerV1Routes(apiGroup *gin.RouterGroup) {
	v1Layer := apiGroup.Group("/v1")
	v1Layer.Use(middleware.RateLimit(g.usecases.RateLimit))

	api.NewGameAdminHandler(g.usecases.GameAdmin).RegisterRoutes(v1Layer.Group("admin/game"))
}
