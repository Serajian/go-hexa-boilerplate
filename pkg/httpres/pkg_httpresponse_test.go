package httpres

import (
	"encoding/json"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Serajian/go-hexa-boilerplate/pkg/reqtime"
	"github.com/gin-gonic/gin"
)

type respMeta struct {
	Metadata struct {
		RequestTime  string  `json:"request_time"`
		ResponseTime string  `json:"response_time"`
		DurationMS   float64 `json:"duration_ms"`
	} `json:"metadata"`
}

func decodeMeta(t *testing.T, body []byte) respMeta {
	t.Helper()
	var r respMeta
	if err := json.Unmarshal(body, &r); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	return r
}

// With the request-start time stamped (as RequestStart middleware does), the metadata
// carries request_time, response_time, and a non-empty request→response duration.
func TestMetadataTiming_WithRequestStart(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/x", nil)
	c.Request = c.Request.WithContext(
		reqtime.Set(c.Request.Context(), time.Now().Add(-30*time.Millisecond)),
	)

	OK(c, map[string]int{"a": 1}, "ok")

	m := decodeMeta(t, w.Body.Bytes()).Metadata
	if m.RequestTime == "" || m.ResponseTime == "" || m.DurationMS <= 0 {
		t.Fatalf("want all timing fields set with a positive duration, got %+v", m)
	}
}

// Without a stamped start time, response_time is still set but request_time and
// duration are empty (graceful, not a wrong value).
func TestMetadataTiming_WithoutRequestStart(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/x", nil)

	Err(c, nil, "boom")

	m := decodeMeta(t, w.Body.Bytes()).Metadata
	if m.ResponseTime == "" {
		t.Fatal("response_time must always be set")
	}
	if m.RequestTime != "" || m.DurationMS != 0 {
		t.Fatalf(
			"request_time/duration_ms must be empty/zero without a start, got %q/%v",
			m.RequestTime,
			m.DurationMS,
		)
	}
}
