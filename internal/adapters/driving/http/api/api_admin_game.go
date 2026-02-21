package api

import (
	"fmt"
	"strconv"

	"boilerplate/internal/adapters/driving/http/dto"
	"boilerplate/internal/core/entities"
	"boilerplate/internal/core/params"
	"boilerplate/internal/ports"
	"boilerplate/pkg/apperror"
	"boilerplate/pkg/httpresponse"
	"boilerplate/pkg/stepdebug"

	"github.com/gin-gonic/gin"
)

type GameAdminHandler struct {
	ucGame ports.GameAdminUC
}

func NewGameAdminHandler(g ports.GameAdminUC) *GameAdminHandler {
	return &GameAdminHandler{ucGame: g}
}

func (gah *GameAdminHandler) RegisterRoutes(r *gin.RouterGroup) {
	adminGroup := r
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
		httpresponse.Err(
			c,
			fmt.Errorf("%w: %w", apperror.ErrInvalidInput, err),
			"error parsing request",
		)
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
		tracker.FailStep("execute usecase", err)
		httpresponse.Err(c, err, "could not create game")
		return
	}
	tracker.Step("execute usecase")

	httpresponse.Created(c, resp, "created game")
}

func (gah *GameAdminHandler) get(c *gin.Context) {
	ctx := c.Request.Context()

	tracker := stepdebug.NewTracker(ctx, "handler get game", 2)
	defer tracker.Done()

	gameID := c.Query("id")
	gameName := c.Query("name")

	if gameName == "" && gameID == "" {
		tracker.FailStep("check params", apperror.ErrInvalidInput)
		httpresponse.Err(c, apperror.ErrInvalidInput, "you must provide a game ID or game name")
		return
	}
	tracker.Step("check params")

	// Prefer name if provided
	if gameName != "" {
		resp, err := gah.ucGame.ExecuteGetGameByName(ctx, gameName)
		if err != nil {
			tracker.FailStep("execute usecase by name", err)
			httpresponse.Err(c, err, "could not get game")
			return
		}
		tracker.Step("execute usecase by name")

		httpresponse.OK(c, resp, "game found")
		return
	}

	// Otherwise, use id
	id, err := strconv.Atoi(gameID)
	if err != nil {
		tracker.FailStep("parse id", err)
		httpresponse.Err(
			c,
			fmt.Errorf("%w: invalid id", apperror.ErrInvalidInput),
			"invalid game id",
		)
		return
	}

	resp, err := gah.ucGame.ExecuteGetGameByID(ctx, id)
	if err != nil {
		tracker.FailStep("execute usecase by id", err)
		httpresponse.Err(c, err, "could not get game")
		return
	}
	tracker.Step("execute usecase by id")

	httpresponse.OK(c, resp, "game found")
}

func (gah *GameAdminHandler) getAll(c *gin.Context) {
	ctx := c.Request.Context()

	tracker := stepdebug.NewTracker(ctx, "handler get all game", 2)
	defer tracker.Done()

	resp, err := gah.ucGame.ExecuteGetGames(ctx)
	if err != nil {
		tracker.FailStep("execute usecase", err)
		httpresponse.Err(c, err, "could not get games")
		return
	}
	tracker.Step("execute usecase")

	httpresponse.OK(c, resp, "games fetched")
}

func (gah *GameAdminHandler) update(c *gin.Context) {
	ctx := c.Request.Context()

	tracker := stepdebug.NewTracker(ctx, "handler update game", 2)
	defer tracker.Done()

	var reqData dto.UpdateGameRequest
	if err := c.ShouldBindJSON(&reqData); err != nil {
		tracker.FailStep("parsed request JSON", err)
		httpresponse.Err(
			c,
			fmt.Errorf("%w: %w", apperror.ErrInvalidInput, err),
			"error parsing request",
		)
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
		tracker.FailStep("execute usecase", err)
		httpresponse.Err(c, err, "could not update game")
		return
	}
	tracker.Step("execute usecase")

	httpresponse.OK(c, resp, "game updated")
}
