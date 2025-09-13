package api

import (
	"fmt"
	"strconv"

	"boilerplate/internal/core/params"

	"boilerplate/internal/adapters/driving/http/dto"
	"boilerplate/internal/adapters/driving/http/middleware"
	"boilerplate/internal/core/entities"
	"boilerplate/internal/usecase"
	"boilerplate/pkg/apperror"
	"boilerplate/pkg/httpresponse"
	"boilerplate/pkg/stepdebug"

	"github.com/gin-gonic/gin"
)

type GameAdminHandler struct {
	ucGame *usecase.GameAdmin
}

func NewGameAdminHandler(g *usecase.GameAdmin) *GameAdminHandler {
	return &GameAdminHandler{
		ucGame: g,
	}
}

func (gah *GameAdminHandler) RegisterRoutes(r *gin.RouterGroup) {
	adminGroup := r.Use(middleware.TraceIDGenerator())
	{
		adminGroup.POST("/create", gah.create)
		adminGroup.GET("/all", gah.getAll)
		adminGroup.GET("/", gah.get)
		adminGroup.PATCH("/", gah.update)
	}
}

func (gah *GameAdminHandler) create(c *gin.Context) {
	ctx := c.Request.Context()

	tracker := stepdebug.NewTracker(ctx, "handler create game", 2)
	defer tracker.Done()

	var reqData dto.CreateGameRequest
	if err := c.ShouldBindJSON(&reqData); err != nil {
		tracker.FailStep("parsed request JSON", err)
		httpresponse.GinJSONError(&httpresponse.GinError{
			CTX:     c,
			Error:   err,
			Message: "error parsing request",
		})
		return
	}
	tracker.Step("parsed request JSON")

	newGame := entities.GameEntity{
		Name:            reqData.Name,
		DefaultLeagueID: reqData.DefaultLeagueID,
		StartDate:       reqData.StartDate,
		EndDate:         reqData.EndDate,
		Status:          reqData.Status,
	}
	resp, err := gah.ucGame.ExecuteCreateGame(ctx, newGame)
	if err != nil {
		tracker.FailStep("executed usecase successfully ", err)
		httpresponse.GinJSONError(&httpresponse.GinError{
			CTX:     c,
			Error:   err,
			Message: "could not create game",
		})
		return
	}
	tracker.Step("executed usecase successfully ")

	httpresponse.GinJSONSuccess(&httpresponse.GinSuccess{
		CTX:  c,
		Data: resp,
	})
}

func (gah *GameAdminHandler) get(c *gin.Context) {
	ctx := c.Request.Context()

	tracker := stepdebug.NewTracker(ctx, "handler get game", 2)
	defer tracker.Done()

	gameID := c.Query("id")
	gameName := c.Query("name")
	if gameName == "" && gameID == "" {
		tracker.FailStep("get params", apperror.ErrInvalidInput)
		httpresponse.GinJSONError(&httpresponse.GinError{
			CTX:     c,
			Error:   apperror.ErrInvalidInput,
			Message: "you must provide a game ID or game name",
		})
		return
	}
	tracker.Step("check params")

	if gameName != "" {
		resp, err := gah.ucGame.ExecuteGetGameByName(ctx, gameName)
		if err != nil {
			httpresponse.GinJSONError(&httpresponse.GinError{
				CTX:     c,
				Error:   err,
				Message: "could not get game",
			})
			return
		}
		httpresponse.GinJSONSuccess(&httpresponse.GinSuccess{
			CTX:  c,
			Data: resp,
		})
	}

	if gameID != "" {
		id, _ := strconv.Atoi(gameID)
		resp, err := gah.ucGame.ExecuteGetGameByID(ctx, id)
		if err != nil {
			httpresponse.GinJSONError(&httpresponse.GinError{
				CTX:     c,
				Error:   err,
				Message: "could not get game",
			})
			return
		}
		httpresponse.GinJSONSuccess(&httpresponse.GinSuccess{
			CTX:  c,
			Data: resp,
		})
	}
	tracker.Step("usecase executed successfully")
}

func (gah *GameAdminHandler) getAll(c *gin.Context) {
	ctx := c.Request.Context()

	tracker := stepdebug.NewTracker(ctx, "handler get all game", 2)
	defer tracker.Done()

	resp, err := gah.ucGame.ExecuteGetGames(ctx)
	if err != nil {
		tracker.FailStep("executed usecase failed", err)
		httpresponse.GinJSONError(&httpresponse.GinError{
			CTX:     c,
			Error:   err,
			Message: "could not get games",
		})
		return
	}
	tracker.Step("executed usecase successfully")

	httpresponse.GinJSONSuccess(&httpresponse.GinSuccess{
		CTX:  c,
		Data: resp,
	})
}

func (gah *GameAdminHandler) update(c *gin.Context) {
	ctx := c.Request.Context()
	tracker := stepdebug.NewTracker(ctx, "handler update game", 2)
	defer tracker.Done()

	var reqData dto.UpdateGameRequest
	if err := c.ShouldBindJSON(&reqData); err != nil {
		tracker.FailStep("parsed request JSON", err)
		httpresponse.GinJSONError(&httpresponse.GinError{
			CTX:     c,
			Error:   fmt.Errorf("%w: %w", apperror.ErrInvalidInput, err),
			Message: "error parsing request",
		})
		return
	}
	tracker.Step("parsed request JSON")

	resp, err := gah.ucGame.ExecuteUpdateGamesByID(params.UpdateGameByID{
		CTX:             ctx,
		ID:              reqData.ID,
		Name:            reqData.Name,
		DefaultLeagueID: reqData.DefaultLeagueID,
		StartDate:       reqData.StartDate,
		EndDate:         reqData.EndDate,
		Status:          reqData.Status,
	})
	if err != nil {
		tracker.FailStep("failed usecase", err)
		httpresponse.GinJSONError(&httpresponse.GinError{
			CTX:     c,
			Error:   err,
			Message: "could not update game",
		})
		return
	}
	tracker.Step("executed usecase successfully")
	httpresponse.GinJSONSuccess(&httpresponse.GinSuccess{
		CTX:  c,
		Data: resp,
	})
}
