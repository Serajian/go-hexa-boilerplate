package httpres

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"testing"

	"github.com/Serajian/go-hexa-boilerplate/pkg/errs"
	"github.com/gin-gonic/gin"
)

type respErr struct {
	Error struct {
		Code    int    `json:"code"`
		Reason  string `json:"reason"`
		Message string `json:"message"`
	} `json:"error"`
}

func decodeErr(t *testing.T, body []byte) respErr {
	t.Helper()
	var r respErr
	if err := json.Unmarshal(body, &r); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	return r
}

func errBody(t *testing.T, err error) respErr {
	t.Helper()
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/x", nil)

	Err(c, err, "client message")

	return decodeErr(t, w.Body.Bytes())
}

// An AppError carrying a code surfaces that code in the response.
func TestErrorCodeIsSurfaced(t *testing.T) {
	got := errBody(t, errs.BadRequestErr("game is closed").WithCode(2002))

	if got.Error.Code != 2002 {
		t.Fatalf("error.code = %d, want 2002", got.Error.Code)
	}
}

// The code survives error wrapping — errs.As digs it out.
func TestErrorCodeSurvivesWrapping(t *testing.T) {
	wrapped := fmt.Errorf("outer: %w", errs.BadRequestErr("game is closed").WithCode(2002))

	if got := errBody(t, wrapped).Error.Code; got != 2002 {
		t.Fatalf("error.code = %d, want 2002 through wrapping", got)
	}
}

// An error without a code yields 0, and the field is present (no omitempty) so
// clients can branch unconditionally.
func TestErrorCodeDefaultsToZeroAndIsPresent(t *testing.T) {
	got := errBody(t, errs.BadRequestErr("plain"))
	if got.Error.Code != 0 {
		t.Fatalf("error.code = %d, want 0", got.Error.Code)
	}

	// assert the key is literally in the payload, not merely decoded as zero
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/x", nil)
	Err(c, errs.BadRequestErr("plain"), "msg")

	var raw map[string]json.RawMessage
	if err := json.Unmarshal(w.Body.Bytes(), &raw); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	var errObj map[string]json.RawMessage
	if err := json.Unmarshal(raw["error"], &errObj); err != nil {
		t.Fatalf("unmarshal error obj: %v", err)
	}
	if _, ok := errObj["code"]; !ok {
		t.Fatal("error.code key must always be present, even when 0")
	}
}

// A nil error also produces code 0 rather than panicking.
func TestErrorCodeNilError(t *testing.T) {
	if got := errBody(t, nil).Error.Code; got != 0 {
		t.Fatalf("error.code = %d, want 0 for nil error", got)
	}
}
