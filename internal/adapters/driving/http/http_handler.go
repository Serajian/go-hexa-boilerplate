package http

import (
	"os"
	"path/filepath"

	"boilerplate/config"
	"boilerplate/internal/adapters/driving/http/api"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

type GinAdapter struct {
	Engin *gin.Engine
}

func NewGinAdapter() *GinAdapter {
	engin := ginEngin()
	return &GinAdapter{
		Engin: engin,
	}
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
	// TODO:1: change name to yours

	layer := router.Group("/boiler")
	// swagger
	layer.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	api.NewBoilerAPIHandler().RegisterRoutes(layer)
	api.NewWebAPIHandler().RegisterRoutes(layer)

	return router
}

func selectMode(debug bool) string {
	if debug {
		return gin.DebugMode
	}
	return gin.ReleaseMode
}
