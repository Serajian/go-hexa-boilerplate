package api

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driving/http/httpres"
	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driving/http/v1/dto"
	"github.com/Serajian/go-hexa-boilerplate/internal/usecase/gameadmin"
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

// RegisterRoutes hands each route to handle, which mounts it under its group.
func (gah *GameAdminHandler) RegisterRoutes(handle func(method, path string, h http.HandlerFunc)) {
	handle(http.MethodPost, "/{$}", gah.create)
	handle(http.MethodGet, "/{$}", gah.get)
	handle(http.MethodPatch, "/{$}", gah.update)
}

// decode reads the JSON body into dst and checks the fields it requires.
func decode(r *http.Request, dst interface{ Validate() error }) error {
	if err := json.NewDecoder(r.Body).Decode(dst); err != nil {
		return errInvalidBody.Wrap(err)
	}
	if err := dst.Validate(); err != nil {
		return errInvalidBody.Wrap(err)
	}
	return nil
}

// @Summary Create game
// @Description Creates a new game
// @Tags Admin_Game
// @Accept json
// @Produce json
// @Param body body dto.CreateGameRequest true "Create game payload"
// @Success 201 {object} httpres.SuccessResponse{data=dto.CreateGameResponse}
// @Failure 400 {object} httpres.ErrorResponse
// @Failure 409 {object} httpres.ErrorResponse "a live game has the same name and dates"
// @Failure 500 {object} httpres.ErrorResponse
// @Router /v1/admin/game/ [post]
func (gah *GameAdminHandler) create(w http.ResponseWriter, r *http.Request) {
	var reqData dto.CreateGameRequest
	if err := decode(r, &reqData); err != nil {
		httpres.Err(w, r, err)
		return
	}

	err := gah.uc.CreateGame(r.Context(), gameadmin.CreateGameInput{
		Name:            reqData.Name,
		DefaultLeagueID: reqData.DefaultLeagueID,
		StartDate:       reqData.StartDate,
		EndDate:         reqData.EndDate,
		Status:          reqData.Status,
	})
	if err != nil {
		httpres.Err(w, r, err)
		return
	}

	resp := &dto.CreateGameResponse{Message: "success"}
	httpres.Created(w, r, resp, "created game")
}

// @Summary Get game by id
// @Description Returns a game by id
// @Tags Admin_Game
// @Produce json
// @Param id query int true "Game ID"
// @Success 200 {object} httpres.SuccessResponse{data=dto.GetGameResponse}
// @Failure 400 {object} httpres.ErrorResponse
// @Failure 404 {object} httpres.ErrorResponse
// @Failure 500 {object} httpres.ErrorResponse
// @Router /v1/admin/game/ [get]
func (gah *GameAdminHandler) get(w http.ResponseWriter, r *http.Request) {
	gameID := r.URL.Query().Get("id")

	if gameID == "" {
		httpres.Err(w, r, errMissingID)
		return
	}

	// Otherwise, use id
	id, err := strconv.Atoi(gameID)
	if err != nil {
		httpres.Err(w, r, errInvalidID.Wrap(err))
		return
	}

	g, err := gah.uc.GetGame(r.Context(), id)
	if err != nil {
		httpres.Err(w, r, err)
		return
	}

	resp := &dto.GetGameResponse{Game: toGameDTO(g)}
	httpres.OK(w, r, resp, "game found")
}

// @Summary Update game
// @Description Updates an existing game
// @Tags Admin_Game
// @Accept json
// @Produce json
// @Param body body dto.UpdateGameRequest true "Update game payload"
// @Success 200 {object} httpres.SuccessResponse{data=dto.UpdateGameResponse}
// @Failure 400 {object} httpres.ErrorResponse
// @Failure 404 {object} httpres.ErrorResponse
// @Failure 409 {object} httpres.ErrorResponse "a live game has the same name and dates"
// @Failure 500 {object} httpres.ErrorResponse
// @Router /v1/admin/game/ [patch]
func (gah *GameAdminHandler) update(w http.ResponseWriter, r *http.Request) {
	var reqData dto.UpdateGameRequest
	if err := decode(r, &reqData); err != nil {
		httpres.Err(w, r, err)
		return
	}

	g, err := gah.uc.UpdateGame(r.Context(), gameadmin.UpdateGameInput{
		ID:              reqData.ID,
		Name:            reqData.Name,
		DefaultLeagueID: reqData.DefaultLeagueID,
		StartDate:       reqData.StartDate,
		EndDate:         reqData.EndDate,
		Status:          reqData.Status,
	})
	if err != nil {
		httpres.Err(w, r, err)
		return
	}

	resp := &dto.UpdateGameResponse{
		Message: "success",
		Game:    toGameDTO(g),
	}
	httpres.OK(w, r, resp, "game updated")
}
