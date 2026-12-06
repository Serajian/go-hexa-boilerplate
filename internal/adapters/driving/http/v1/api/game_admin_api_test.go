package api

import (
	"context"
	"net/http"
	"reflect"
	"testing"
	"time"

	"github.com/Serajian/go-hexa-boilerplate/internal/errs"
	"github.com/Serajian/go-hexa-boilerplate/internal/usecase/gameadmin"
)

// spyGames answers the cup wherever a use case answers a game.
type spyGames struct{ spy }

var cup = &gameadmin.Game{
	ID:              7,
	Name:            "cup",
	DefaultLeagueID: 3,
	StartDate:       time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC),
	EndDate:         time.Date(2026, 3, 4, 0, 0, 0, 0, time.UTC),
	Status:          "ACTIVE",
}

func (s *spyGames) CreateGame(
	ctx context.Context, in gameadmin.CreateGameInput,
) (*gameadmin.Game, error) {
	return cup, s.record(ctx, "CreateGame", in)
}

func (s *spyGames) GetGame(ctx context.Context, id int) (*gameadmin.Game, error) {
	return cup, s.record(ctx, "GetGame", id)
}

func (s *spyGames) UpdateGame(
	ctx context.Context, in gameadmin.UpdateGameInput,
) (*gameadmin.Game, error) {
	return cup, s.record(ctx, "UpdateGame", in)
}

func (s *spyGames) DeleteGame(ctx context.Context, id int) error {
	return s.record(ctx, "DeleteGame", id)
}

func (s *spyGames) ListGames(
	ctx context.Context, number, size int,
) (games []*gameadmin.Game, total int, err error) {
	return []*gameadmin.Game{cup}, 41, s.record(ctx, "ListGames", number, size)
}

func (s *spyGames) ListGamesAfter(
	ctx context.Context, after string, size int,
) (games []*gameadmin.Game, next string, err error) {
	return []*gameadmin.Game{cup}, "def", s.record(ctx, "ListGamesAfter", after, size)
}

// cupFields are the fields of the cup, as a client sends them and gets them.
const cupFields = `"name": "cup", "default_league_id": 3, "status": "ACTIVE",
	"start_date": "2026-01-02T00:00:00Z", "end_date": "2026-03-04T00:00:00Z"`

// gameRoutes is a good request to each route, the call it makes to the use
// cases and the answer it gets.
var gameRoutes = []struct {
	method, path, body string

	call   string
	args   []any
	status int
	data   string // in JSON
}{
	{
		http.MethodPost, "", `{` + cupFields + `}`,
		"CreateGame",
		[]any{gameadmin.CreateGameInput{
			Name:            cup.Name,
			DefaultLeagueID: cup.DefaultLeagueID,
			StartDate:       cup.StartDate,
			EndDate:         cup.EndDate,
			Status:          cup.Status,
		}},
		http.StatusCreated, `{"message": "success", "game": {"id": 7, ` + cupFields + `}}`,
	},
	{
		http.MethodGet, "?page=2&size=5", "",
		"ListGames",
		[]any{2, 5},
		http.StatusOK, `{"items": [{"id": 7, ` + cupFields + `}], "total": 41}`,
	},
	{
		http.MethodGet, "/feed?after=abc&size=5", "",
		"ListGamesAfter",
		[]any{"abc", 5},
		http.StatusOK, `{"items": [{"id": 7, ` + cupFields + `}], "next": "def"}`,
	},
	{
		http.MethodGet, "/7", "",
		"GetGame",
		[]any{7},
		http.StatusOK, `{"game": {"id": 7, ` + cupFields + `}}`,
	},
	{
		http.MethodPatch, "/7", `{` + cupFields + `}`,
		"UpdateGame",
		[]any{gameadmin.UpdateGameInput{
			ID:              7,
			Name:            &cup.Name,
			DefaultLeagueID: &cup.DefaultLeagueID,
			StartDate:       &cup.StartDate,
			EndDate:         &cup.EndDate,
			Status:          &cup.Status,
		}},
		http.StatusOK, `{"message": "success", "game": {"id": 7, ` + cupFields + `}}`,
	},
	{
		http.MethodPatch, "/7", `{}`, // nothing given is nothing changed
		"UpdateGame",
		[]any{gameadmin.UpdateGameInput{ID: 7}},
		http.StatusOK, `{"message": "success", "game": {"id": 7, ` + cupFields + `}}`,
	},
	{
		http.MethodDelete, "/7", "",
		"DeleteGame",
		[]any{7},
		http.StatusNoContent, `null`,
	},
}

func TestAGameRouteAsksItsUseCaseAndAnswersTheResult(t *testing.T) {
	t.Parallel()
	for _, c := range gameRoutes {
		uc := &spyGames{}

		got := send(t, NewGameAdminHandler(uc), c.method, c.path, c.body)

		want := []call{{testTraceID, c.call, c.args}}
		if !reflect.DeepEqual(uc.calls, want) {
			t.Errorf("%s %s: the use case got %+v, want %+v", c.method, c.path, uc.calls, want)
		}
		data := fromJSON(t, c.data)
		if got.status != c.status || !reflect.DeepEqual(got.Data, data) {
			t.Errorf("%s %s answered %+v, want status %d and data %v",
				c.method, c.path, got, c.status, data)
		}
	}
}

func TestAGameRouteRefusesABadRequestWithoutAskingItsUseCase(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ method, path, body, code string }{
		{http.MethodPost, "", "", "request.invalid_body"},
		{http.MethodPost, "", "{", "request.invalid_body"},
		{http.MethodPost, "", `{"name":"cup"}`, "request.invalid_body"},
		{http.MethodGet, "?page=x", "", "request.invalid_query"},
		{http.MethodGet, "?size=x", "", "request.invalid_query"},
		{http.MethodGet, "/feed?size=x", "", "request.invalid_query"},
		{http.MethodGet, "/x", "", "request.invalid_id"},
		{http.MethodPatch, "/x", "{}", "request.invalid_id"},
		{http.MethodPatch, "/7", "{", "request.invalid_body"},
		{http.MethodPatch, "/7", `{"name":7}`, "request.invalid_body"},
		{http.MethodDelete, "/x", "", "request.invalid_id"},
	} {
		uc := &spyGames{}

		got := send(t, NewGameAdminHandler(uc), c.method, c.path, c.body)

		if got.status != http.StatusBadRequest || got.Error.Code != c.code {
			t.Errorf("%s %s %s answered %+v, want 400 %s", c.method, c.path, c.body, got, c.code)
		}
		if len(uc.calls) > 0 {
			t.Errorf("%s %s %s reached the use case: %+v", c.method, c.path, c.body, uc.calls)
		}
	}
}

func TestAGameRouteAnswersTheErrorOfItsUseCase(t *testing.T) {
	t.Parallel()
	for _, c := range gameRoutes {
		uc := &spyGames{spy{err: errs.NotFound("test.missing", "")}}

		got := send(t, NewGameAdminHandler(uc), c.method, c.path, c.body)

		if got.status != http.StatusNotFound || got.Error.Code != "test.missing" ||
			got.Data != nil {
			t.Errorf("%s %s answered %+v, want only 404 test.missing", c.method, c.path, got)
		}
	}
}
