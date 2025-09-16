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

//func TestGameAdminHandler_Create_Success(t *testing.T) {
//	gin.SetMode(gin.TestMode)
//
//	mockUC := new(mockGameAdmin)
//	handler := api.NewGameAdminHandler(mockUC)
//
//	r := gin.Default()
//	handler.RegisterRoutes(r.Group("/game"))
//
//	body := map[string]interface{}{
//		"name":              "test",
//		"default_league_id": 1,
//		"start_date":        time.Now().Unix(),
//		"end_date":          time.Now().Unix(),
//		"status":            "active",
//	}
//	jsonBody, _ := json.Marshal(body)
//
//	expectedResp := &dto.CreateGameResponse{Message: "success"}
//
//	mockUC.On("ExecuteCreateGame", mock.Anything, mock.Anything).
//		Return(expectedResp, nil)
//
//	req, _ := http.NewRequest(http.MethodPost, "/game/create", bytes.NewBuffer(jsonBody))
//	req.Header.Set("Content-Type", "application/json")
//	w := httptest.NewRecorder()
//
//	r.ServeHTTP(w, req)
//
//	assert.Equal(t, http.StatusOK, w.Code)
//	assert.Contains(t, w.Body.String(), expectedResp.Message)
//
//	mockUC.AssertExpectations(t)
//}

//func TestGameAdminHandler_Create_InvalidJSON(t *testing.T) {
//	gin.SetMode(gin.TestMode)
//
//	mockUC := new(mockGameAdmin)
//	handler := api.NewGameAdminHandler(mockUC)
//
//	r := gin.Default()
//	handler.RegisterRoutes(r.Group("/game"))
//
//	invalidJSON := []byte(`{"name": "test", "default_league_id": 1, "status": "active"}`)
//
//	req, _ := http.NewRequest(http.MethodPost, "/game/create", bytes.NewBuffer(invalidJSON))
//	req.Header.Set("Content-Type", "application/json")
//	w := httptest.NewRecorder()
//
//	r.ServeHTTP(w, req)
//
//	assert.Equal(t, http.StatusBadRequest, w.Code)
//
//	mockUC.AssertNotCalled(t, "ExecuteCreateGame", mock.Anything, mock.Anything)
//}

//func TestGameAdminHandler_Create_UseCaseError(t *testing.T) {
//	gin.SetMode(gin.TestMode)
//
//	mockUC := new(mockGameAdmin)
//	handler := api.NewGameAdminHandler(mockUC)
//
//	r := gin.Default()
//	handler.RegisterRoutes(r.Group("/game"))
//
//	body := map[string]interface{}{
//		"name":              "test",
//		"default_league_id": 1,
//		"start_date":        time.Now().Unix(),
//		"end_date":          time.Now().Unix(),
//		"status":            "active",
//	}
//	jsonBody, _ := json.Marshal(body)
//
//	mockUC.On("ExecuteCreateGame", mock.Anything, mock.Anything).
//		Return(nil, assert.AnError)
//
//	req, _ := http.NewRequest(http.MethodPost, "/game/create", bytes.NewBuffer(jsonBody))
//	req.Header.Set("Content-Type", "application/json")
//	w := httptest.NewRecorder()
//
//	r.ServeHTTP(w, req)
//
//	assert.Equal(t, http.StatusInternalServerError, w.Code)
//
//	mockUC.AssertExpectations(t)
//}

//func TestGameAdminHandler_Create_ConflictDuplicate(t *testing.T) {
//	gin.SetMode(gin.TestMode)
//	mockUC := new(mockGameAdmin)
//	handler := api.NewGameAdminHandler(mockUC)
//	r := gin.Default()
//	handler.RegisterRoutes(r.Group("/game"))
//
//	body := map[string]interface{}{
//		"name":              "test",
//		"default_league_id": 1,
//		"start_date":        time.Now().Unix(),
//		"end_date":          time.Now().Unix(),
//		"status":            "active",
//	}
//	jsonBody, _ := json.Marshal(body)
//	mockUC.On("ExecuteCreateGame", mock.Anything, mock.Anything).Return(nil, apperror.ErrDuplicateEntry)
//
//	req, _ := http.NewRequest(http.MethodPost, "/game/create", bytes.NewBuffer(jsonBody))
//	req.Header.Set("Content-Type", "application/json")
//	w := httptest.NewRecorder()
//	r.ServeHTTP(w, req)
//	assert.Equal(t, http.StatusConflict, w.Code)
//	assert.Contains(t, w.Body.String(), apperror.ErrDuplicateEntry.Error())
//	mockUC.AssertExpectations(t)
//}

//func TestGameAdminHandler_Create_Timeout(t *testing.T) {
//	gin.SetMode(gin.TestMode)
//	mockUC := new(mockGameAdmin)
//	handler := api.NewGameAdminHandler(mockUC)
//	r := gin.Default()
//	handler.RegisterRoutes(r.Group("/game"))
//	body := map[string]interface{}{
//		"name":              "test",
//		"default_league_id": 1,
//		"start_date":        time.Now().Unix(),
//		"end_date":          time.Now().Unix(),
//		"status":            "active",
//	}
//	jsonBody, _ := json.Marshal(body)
//
//	mockUC.On("ExecuteCreateGame", mock.Anything, mock.Anything).Return(nil, context.DeadlineExceeded)
//
//	req, _ := http.NewRequest(http.MethodPost, "/game/create", bytes.NewBuffer(jsonBody))
//	req.Header.Set("Content-Type", "application/json")
//	w := httptest.NewRecorder()
//	r.ServeHTTP(w, req)
//	fmt.Println("#######", w.Code)
//	assert.Equal(t, http.StatusGatewayTimeout, w.Code)
//
//	mockUC.AssertExpectations(t)
//}

func runCreateGameTest(
	t *testing.T,
	body interface{},
	expectedStatus int,
	mockErr error,
	expectedResp string,
) {
	r := gin.Default()
	mockUC := new(mockGameAdmin)
	handler := api.NewGameAdminHandler(mockUC)
	handler.RegisterRoutes(r.Group("/game"))

	jsonBody, _ := json.Marshal(body)
	if expectedResp == "" {
		mockUC.On("ExecuteCreateGame", mock.Anything, mock.Anything).Return(nil, mockErr).Once()
	} else {
		mockUC.On("ExecuteCreateGame", mock.Anything, mock.Anything).Return(&dto.CreateGameResponse{Message: expectedResp}, nil).Once()
	}

	req, _ := http.NewRequest(http.MethodPost, "/game/create", bytes.NewBuffer(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, expectedStatus, w.Code)
	if expectedResp != "" {
		assert.Contains(t, w.Body.String(), expectedResp)
	}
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
