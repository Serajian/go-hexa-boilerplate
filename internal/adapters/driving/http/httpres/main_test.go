package httpres

import (
	"os"
	"testing"

	"github.com/Serajian/go-hexa-boilerplate/pkg/logger"
	"github.com/gin-gonic/gin"
)

func TestMain(m *testing.M) {
	gin.SetMode(gin.TestMode)           // a global: set once, before parallel tests
	logger.Init(logger.DefaultConfig()) // Err logs every failure
	os.Exit(m.Run())
}
