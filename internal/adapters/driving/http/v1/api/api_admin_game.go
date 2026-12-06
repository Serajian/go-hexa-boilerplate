package api

import (
	"context"
	"net/http"

	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driving/http/httpreq"
	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driving/http/httpres"
	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driving/http/v1/dto"
	"github.com/Serajian/go-hexa-boilerplate/internal/usecase/gameadmin"
)

// gameAdmin is what this handler needs from the game administration use cases.
type gameAdmin interface {
	CreateGame(ctx context.Context, in gameadmin.CreateGameInput) error
	GetGame(ctx context.Context, id int) (*gameadmin.Game, error)
	UpdateGame(ctx context.Context, in gameadmin.UpdateGameInput) (*gameadmin.Game, error)
	DeleteGame(ctx context.Context, id int) error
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
	handle(http.MethodPost, "", gah.create)
	handle(http.MethodGet, "/{id}", gah.get)
	handle(http.MethodPatch, "/{id}", gah.update)
	handle(http.MethodDelete, "/{id}", gah.remove)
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
// @Router /v1/admin/game [post]
func (gah *GameAdminHandler) create(w http.ResponseWriter, r *http.Request) {
	var reqData dto.CreateGameRequest
	if err := httpreq.Decode(w, r, &reqData); err != nil {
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
// @Param id path int true "Game ID"
// @Success 200 {object} httpres.SuccessResponse{data=dto.GetGameResponse}
// @Failure 400 {object} httpres.ErrorResponse
// @Failure 404 {object} httpres.ErrorResponse
// @Failure 500 {object} httpres.ErrorResponse
// @Router /v1/admin/game/{id} [get]
func (gah *GameAdminHandler) get(w http.ResponseWriter, r *http.Request) {
	id, err := httpreq.ID(r)
	if err != nil {
		httpres.Err(w, r, err)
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
// @Param id path int true "Game ID"
// @Param body body dto.UpdateGameRequest true "Update game payload"
// @Success 200 {object} httpres.SuccessResponse{data=dto.UpdateGameResponse}
// @Failure 400 {object} httpres.ErrorResponse
// @Failure 404 {object} httpres.ErrorResponse
// @Failure 409 {object} httpres.ErrorResponse "a live game has the same name and dates"
// @Failure 500 {object} httpres.ErrorResponse
// @Router /v1/admin/game/{id} [patch]
func (gah *GameAdminHandler) update(w http.ResponseWriter, r *http.Request) {
	id, err := httpreq.ID(r)
	if err != nil {
		httpres.Err(w, r, err)
		return
	}

	var reqData dto.UpdateGameRequest
	if err = httpreq.Decode(w, r, &reqData); err != nil {
		httpres.Err(w, r, err)
		return
	}

	g, err := gah.uc.UpdateGame(r.Context(), gameadmin.UpdateGameInput{
		ID:              id,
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

// @Summary Delete game
// @Description Deletes a game
// @Tags Admin_Game
// @Produce json
// @Param id path int true "Game ID"
// @Success 204
// @Failure 400 {object} httpres.ErrorResponse
// @Failure 404 {object} httpres.ErrorResponse
// @Failure 500 {object} httpres.ErrorResponse
// @Router /v1/admin/game/{id} [delete]
func (gah *GameAdminHandler) remove(w http.ResponseWriter, r *http.Request) {
	id, err := httpreq.ID(r)
	if err != nil {
		httpres.Err(w, r, err)
		return
	}

	if err = gah.uc.DeleteGame(r.Context(), id); err != nil {
		httpres.Err(w, r, err)
		return
	}
	httpres.NoContent(w)
}
