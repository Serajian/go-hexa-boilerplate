package api

import (
	"fmt"
	"strconv"

	"boilerplate/internal/adapters/driving/http/dto"
	"boilerplate/internal/core/domain/game"
	"boilerplate/pkg/errs"
	"boilerplate/pkg/httpresponse"
	"boilerplate/pkg/stepdebug"

	"github.com/gin-gonic/gin"
)

type GameAdminHandler struct {
	srv game.Driving
}

func NewGameAdminHandler(s game.Driving) *GameAdminHandler {
	return &GameAdminHandler{srv: s}
}

func (gah *GameAdminHandler) RegisterRoutes(r *gin.RouterGroup) {
	adminGroup := r
	{
		adminGroup.POST("/create", gah.create)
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
			fmt.Errorf("%w: %w", errs.ErrInvalidInput, err),
			"error parsing request",
		)
		return
	}
	tracker.Step("parsed request JSON")

	newGame := &game.Entity{
		Name:            reqData.Name,
		DefaultLeagueID: reqData.DefaultLeagueID,
		StartDate:       reqData.StartDate,
		EndDate:         reqData.EndDate,
		Status:          reqData.Status,
	}

	err := gah.srv.Make(ctx, newGame)
	if err != nil {
		tracker.FailStep("execute srv", err)
		httpresponse.Err(c, err, "could not create game")
		return
	}
	tracker.Step("execute srv")

	resp := &dto.CreateGameResponse{Message: "success"}
	httpresponse.Created(c, resp, "created game")
}

func (gah *GameAdminHandler) get(c *gin.Context) {
	ctx := c.Request.Context()

	tracker := stepdebug.NewTracker(ctx, "handler get game", 2)
	defer tracker.Done()

	gameID := c.Query("id")

	if gameID == "" {
		tracker.FailStep("check params", errs.ErrInvalidInput)
		httpresponse.Err(c, errs.ErrInvalidInput, "you must provide a game ID or game name")
		return
	}
	tracker.Step("check params")

	// Otherwise, use id
	id, err := strconv.Atoi(gameID)
	if err != nil {
		tracker.FailStep("parse id", err)
		httpresponse.Err(
			c,
			errs.NewErrInvalidInput("invalid game_id"),
			"id must be an int",
		)
		return
	}

	g, err := gah.srv.GetByID(ctx, id)
	if err != nil {
		tracker.FailStep("execute srv", err)
		httpresponse.Err(c, err, "could not get game")
		return
	}
	tracker.Step("execute srv")

	resp := &dto.GetGameResponse{Game: g}
	httpresponse.OK(c, resp, "game found")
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
			fmt.Errorf("%w: %w", errs.ErrInvalidInput, err),
			"error parsing request",
		)
		return
	}
	tracker.Step("parsed request JSON")

	editData := &game.Entity{
		ID:              reqData.ID,
		Name:            *reqData.Name,
		DefaultLeagueID: *reqData.DefaultLeagueID,
		StartDate:       *reqData.StartDate,
		EndDate:         *reqData.EndDate,
		Status:          *reqData.Status,
	}
	g, err := gah.srv.EditByID(ctx, editData)
	if err != nil {
		tracker.FailStep("execute srv", err)
		httpresponse.Err(c, err, "could not update game")
		return
	}
	tracker.Step("execute srv")

	resp := &dto.UpdateGameResponse{
		Message: "success",
		Game:    g,
	}
	httpresponse.OK(c, resp, "game updated")
}
