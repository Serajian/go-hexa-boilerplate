package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driving/http/reqctx"

	"github.com/gin-gonic/gin"
)

func TestRequestTimeStampsWhenTheRequestArrived(t *testing.T) {
	t.Parallel()
	var (
		seen time.Time
		ok   bool
	)
	r := gin.New()
	r.Use(RequestTime())
	r.GET("/x", func(c *gin.Context) { seen, ok = reqctx.ReceivedAt(c.Request.Context()) })

	before := time.Now()
	r.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/x", nil))
	after := time.Now()

	if !ok || seen.Before(before) || seen.After(after) {
		t.Errorf("ReceivedAt = %v, %v; want a time between %v and %v", seen, ok, before, after)
	}
}
