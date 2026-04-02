package api

import (
	"strconv"

	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driving/http/dto"
	"github.com/Serajian/go-hexa-boilerplate/internal/core/domain/game"
	"github.com/Serajian/go-hexa-boilerplate/pkg/errs"
	"github.com/Serajian/go-hexa-boilerplate/pkg/httpresponse"
	"github.com/Serajian/go-hexa-boilerplate/pkg/stepdebug"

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
		r.POST("/", gah.create)
		r.GET("/", gah.get)
		r.PATCH("/", gah.update)
	}
}

// @Summary Create game
// @Description Creates a new game
// @Tags Admin_Game
// @Accept json
// @Produce json
// @Param body body dto.CreateGameRequest true "Create game payload"
// @Success 201 {object} httpresponse.SuccessResponse{data=dto.CreateGameResponse}
// @Failure 400 {object} httpresponse.ErrorResponse
// @Failure 500 {object} httpresponse.ErrorResponse
// @Router /v1/admin/game/ [post]
func (gah *GameAdminHandler) create(c *gin.Context) {
	ctx := c.Request.Context()

	tracker := stepdebug.NewTracker(ctx, "handler create game", 2)
	defer tracker.Done()

	var reqData dto.CreateGameRequest
	if err := c.ShouldBindJSON(&reqData); err != nil {
		tracker.FailStep("parsed request json", err)
		httpresponse.Err(
			c,
			errs.BadRequestErr("invalid request body"),
			err.Error(),
		)
		return
	}
	tracker.Step("parsed request json")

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

// @Summary Get game by id
// @Description Returns a game by id
// @Tags Admin_Game
// @Produce json
// @Param id query int true "Game ID"
// @Success 200 {object} httpresponse.SuccessResponse{data=dto.GetGameResponse}
// @Failure 400 {object} httpresponse.ErrorResponse
// @Failure 500 {object} httpresponse.ErrorResponse
// @Router /v1/admin/game/ [get]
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

	resp := &dto.GetGameResponse{Game: g.Public()}
	httpresponse.OK(c, resp, "game found")
}

// @Summary Update game
// @Description Updates an existing game
// @Tags Admin_Game
// @Accept json
// @Produce json
// @Param body body dto.UpdateGameRequest true "Update game payload"
// @Success 200 {object} httpresponse.SuccessResponse{data=dto.UpdateGameResponse}
// @Failure 400 {object} httpresponse.ErrorResponse
// @Failure 500 {object} httpresponse.ErrorResponse
// @Router /v1/admin/game/ [patch]
func (gah *GameAdminHandler) update(c *gin.Context) {
	ctx := c.Request.Context()

	tracker := stepdebug.NewTracker(ctx, "handler update game", 2)
	defer tracker.Done()

	var reqData dto.UpdateGameRequest
	if err := c.ShouldBindJSON(&reqData); err != nil {
		tracker.FailStep("parsed request json", err)
		httpresponse.Err(
			c,
			errs.BadRequestErr("invalid request body"),
			err.Error(),
		)
		return
	}
	tracker.Step("parsed request json")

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
