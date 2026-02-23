package api

import (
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
	{
		r.POST("/create", gah.create)
		r.GET("/", gah.get)
		r.PATCH("/", gah.update)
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
			errs.BadRequestErr("invalid request body"),
			err.Error(),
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
		tracker.FailStep("check params", errs.BadRequestErr("game_id is empty"))
		httpresponse.Err(c, errs.BadRequestErr("game_id is empty"), "you must provide a game_id")
		return
	}
	tracker.Step("check params")

	// Otherwise, use id
	id, err := strconv.Atoi(gameID)
	if err != nil {
		tracker.FailStep("parse id", err)
		httpresponse.Err(
			c,
			errs.BadRequestErr("invalid game_id"),
			"",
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
			errs.BadRequestErr("invalid request body"),
			err.Error(),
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
