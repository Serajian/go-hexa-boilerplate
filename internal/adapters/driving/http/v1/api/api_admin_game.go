package api

import (
	"context"
	"strconv"

	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driving/http/httpres"
	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driving/http/v1/dto"
	"github.com/Serajian/go-hexa-boilerplate/internal/usecase/gameadmin"

	"github.com/gin-gonic/gin"
)

// gameAdmin is what this handler needs from the game administration use cases.
type gameAdmin interface {
	CreateGame(ctx context.Context, in gameadmin.CreateGameInput) error
	GetGame(ctx context.Context, id int) (*gameadmin.Game, error)
	UpdateGame(ctx context.Context, in gameadmin.UpdateGameInput) (*gameadmin.Game, error)
}

type GameAdminHandler struct {
	uc gameAdmin
}

func NewGameAdminHandler(uc gameAdmin) *GameAdminHandler {
	return &GameAdminHandler{uc: uc}
}

func toGameDTO(g *gameadmin.Game) *dto.Game {
	return &dto.Game{
		ID:              g.ID,
		Name:            g.Name,
		DefaultLeagueID: g.DefaultLeagueID,
		StartDate:       g.StartDate,
		EndDate:         g.EndDate,
		Status:          g.Status,
	}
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
// @Success 201 {object} httpres.SuccessResponse{data=dto.CreateGameResponse}
// @Failure 400 {object} httpres.ErrorResponse
// @Failure 500 {object} httpres.ErrorResponse
// @Router /v1/admin/game/ [post]
func (gah *GameAdminHandler) create(c *gin.Context) {
	ctx := c.Request.Context()

	var reqData dto.CreateGameRequest
	if err := c.ShouldBindJSON(&reqData); err != nil {
		httpres.Err(c, errInvalidBody.Wrap(err))
		return
	}

	err := gah.uc.CreateGame(ctx, gameadmin.CreateGameInput{
		Name:            reqData.Name,
		DefaultLeagueID: reqData.DefaultLeagueID,
		StartDate:       reqData.StartDate,
		EndDate:         reqData.EndDate,
		Status:          reqData.Status,
	})
	if err != nil {
		httpres.Err(c, err)
		return
	}

	resp := &dto.CreateGameResponse{Message: "success"}
	httpres.Created(c, resp, "created game")
}

// @Summary Get game by id
// @Description Returns a game by id
// @Tags Admin_Game
// @Produce json
// @Param id query int true "Game ID"
// @Success 200 {object} httpres.SuccessResponse{data=dto.GetGameResponse}
// @Failure 400 {object} httpres.ErrorResponse
// @Failure 500 {object} httpres.ErrorResponse
// @Router /v1/admin/game/ [get]
func (gah *GameAdminHandler) get(c *gin.Context) {
	ctx := c.Request.Context()

	gameID := c.Query("id")

	if gameID == "" {
		httpres.Err(c, errMissingID)
		return
	}

	// Otherwise, use id
	id, err := strconv.Atoi(gameID)
	if err != nil {
		httpres.Err(c, errInvalidID.Wrap(err))
		return
	}

	g, err := gah.uc.GetGame(ctx, id)
	if err != nil {
		httpres.Err(c, err)
		return
	}

	resp := &dto.GetGameResponse{Game: toGameDTO(g)}
	httpres.OK(c, resp, "game found")
}

// @Summary Update game
// @Description Updates an existing game
// @Tags Admin_Game
// @Accept json
// @Produce json
// @Param body body dto.UpdateGameRequest true "Update game payload"
// @Success 200 {object} httpres.SuccessResponse{data=dto.UpdateGameResponse}
// @Failure 400 {object} httpres.ErrorResponse
// @Failure 500 {object} httpres.ErrorResponse
// @Router /v1/admin/game/ [patch]
func (gah *GameAdminHandler) update(c *gin.Context) {
	ctx := c.Request.Context()

	var reqData dto.UpdateGameRequest
	if err := c.ShouldBindJSON(&reqData); err != nil {
		httpres.Err(c, errInvalidBody.Wrap(err))
		return
	}

	g, err := gah.uc.UpdateGame(ctx, gameadmin.UpdateGameInput{
		ID:              reqData.ID,
		Name:            reqData.Name,
		DefaultLeagueID: reqData.DefaultLeagueID,
		StartDate:       reqData.StartDate,
		EndDate:         reqData.EndDate,
		Status:          reqData.Status,
	})
	if err != nil {
		httpres.Err(c, err)
		return
	}

	resp := &dto.UpdateGameResponse{
		Message: "success",
		Game:    toGameDTO(g),
	}
	httpres.OK(c, resp, "game updated")
}
