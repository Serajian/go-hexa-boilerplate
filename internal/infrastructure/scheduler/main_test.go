package scheduler

import (
	"os"
	"testing"

	"github.com/Serajian/go-hexa-boilerplate/pkg/logger"
)

func TestMain(m *testing.M) {
	logger.Init(logger.DefaultConfig()) // Start and job failures log
	os.Exit(m.Run())
}
