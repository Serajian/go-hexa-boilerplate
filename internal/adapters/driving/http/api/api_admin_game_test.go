package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"boilerplate/internal/adapters/driving/http/api"
	"boilerplate/internal/adapters/driving/http/dto"
	"boilerplate/internal/core/entities"
	"boilerplate/internal/core/params"
	"boilerplate/pkg/apperror"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// GO_ENV=test go test ./... -v
// GO_ENV=test go test ./... -bench=. -benchmem
type mockGameAdmin struct {
	mock.Mock
}

func (m *mockGameAdmin) ExecuteCreateGame(
	ctx context.Context,
	game entities.GameEntity,
) (*dto.CreateGameResponse, error) {
	args := m.Called(ctx, game)
	resp := args.Get(0)
	if resp == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*dto.CreateGameResponse), args.Error(1)
}

func (m *mockGameAdmin) ExecuteGetGameByName(
	ctx context.Context,
	name string,
) (*dto.GetGameResponse, error) {
	args := m.Called(ctx, name)
	return args.Get(0).(*dto.GetGameResponse), args.Error(1)
}

func (m *mockGameAdmin) ExecuteGetGameByID(
	ctx context.Context,
	id int,
) (*dto.GetGameResponse, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(*dto.GetGameResponse), args.Error(1)
}

func (m *mockGameAdmin) ExecuteGetGames(ctx context.Context) (*dto.GetGamesResponse, error) {
	args := m.Called(ctx)
	return args.Get(0).(*dto.GetGamesResponse), args.Error(1)
}

func (m *mockGameAdmin) ExecuteUpdateGamesByID(
	params params.UpdateGameByID,
) (*dto.UpdateGameResponse, error) {
	args := m.Called(params)
	return args.Get(0).(*dto.UpdateGameResponse), args.Error(1)
}

func TestGameAdminHandler_AllCase(t *testing.T) {
	body := map[string]interface{}{
		"name":              "test",
		"default_league_id": 1,
		"start_date":        time.Now().Unix(),
		"end_date":          time.Now().Unix(),
		"status":            "active",
	}
	invalidJSON := []byte(`{"name": "test", "default_league_id": 1, "status": "active"}`)

	runCreateGameTest(t, body, http.StatusOK, nil, "success") // success
	runCreateGameTest(
		t,
		invalidJSON,
		http.StatusBadRequest,
		nil,
		"",
	) // invalid JSON
	runCreateGameTest(
		t,
		body,
		http.StatusInternalServerError,
		assert.AnError,
		"",
	) // usecase error
	runCreateGameTest(t, body, http.StatusConflict, apperror.ErrDuplicateEntry, "")     // conflict
	runCreateGameTest(t, body, http.StatusGatewayTimeout, context.DeadlineExceeded, "") // timeout
}

func runCreateGameTest(
	t *testing.T,
	body interface{},
	expectedStatus int,
	mockErr error,
	expectedResp string,
) {
	gin.SetMode(gin.TestMode)
	r := gin.Default()
	mockUC := new(mockGameAdmin)
	handler := api.NewGameAdminHandler(mockUC)
	handler.RegisterRoutes(r.Group("/game"))

	// prepare request body
	var reqBody []byte
	switch b := body.(type) {
	case []byte:
		reqBody = b
	default:
		reqBody, _ = json.Marshal(b)
	}

	// mock the usecase only if needed
	if expectedResp != "" {
		mockUC.On("ExecuteCreateGame", mock.Anything, mock.Anything).
			Return(&dto.CreateGameResponse{Message: expectedResp}, mockErr).Once()
	} else if mockErr != nil {
		mockUC.On("ExecuteCreateGame", mock.Anything, mock.Anything).
			Return(nil, mockErr).Once()
	}

	req, _ := http.NewRequest(http.MethodPost, "/game/create", bytes.NewBuffer(reqBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, expectedStatus, w.Code)

	if expectedResp != "" {
		assert.Contains(t, w.Body.String(), expectedResp)
	} else {
		assert.Contains(t, w.Body.String(), `"error"`)
	}

	mockUC.AssertExpectations(t)
}

func BenchmarkGameAdminHandler_Create(b *testing.B) {
	gin.SetMode(gin.TestMode)

	body := map[string]interface{}{
		"name":              "test",
		"default_league_id": 1,
		"start_date":        time.Now().Unix(),
		"end_date":          time.Now().Unix(),
		"status":            "active",
	}
	invalidJSON := []byte(`{"name": "test", "default_league_id": 1, "status": "active"}`)

	cases := []struct {
		name         string
		body         interface{}
		mockResp     string
		mockErr      error
		expectedCode int
	}{
		{"Success", body, "success", nil, http.StatusOK},
		{"InvalidJSON", invalidJSON, "", nil, http.StatusBadRequest},
		{"UseCaseError", body, "", assert.AnError, http.StatusInternalServerError},
		{"Conflict", body, "", apperror.ErrDuplicateEntry, http.StatusConflict},
		{"Timeout", body, "", context.DeadlineExceeded, http.StatusGatewayTimeout},
	}

	for _, tt := range cases {
		b.Run(tt.name, func(b *testing.B) {
			b.ReportAllocs()

			r := gin.Default()
			mockUC := new(mockGameAdmin)
			handler := api.NewGameAdminHandler(mockUC)
			handler.RegisterRoutes(r.Group("/game"))

			var reqBody []byte
			switch rBody := tt.body.(type) {
			case []byte:
				reqBody = rBody
			default:
				reqBody, _ = json.Marshal(tt.body)
			}

			if tt.mockResp != "" {
				mockUC.On("ExecuteCreateGame", mock.Anything, mock.Anything).
					Return(&dto.CreateGameResponse{Message: tt.mockResp}, tt.mockErr).Times(b.N)
			} else if tt.mockErr != nil {
				mockUC.On("ExecuteCreateGame", mock.Anything, mock.Anything).
					Return(nil, tt.mockErr).Times(b.N)
			}

			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				req, _ := http.NewRequest(http.MethodPost, "/game/create", bytes.NewBuffer(reqBody))
				req.Header.Set("Content-Type", "application/json")
				w := httptest.NewRecorder()
				r.ServeHTTP(w, req)
			}
			b.Logf("Case %s finished", tt.name) // فقط برای اطلاع
		})
	}
}
