package gameadmin_test

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/Serajian/go-hexa-boilerplate/internal/core/domain/game"
	"github.com/Serajian/go-hexa-boilerplate/internal/core/shared/page"
	"github.com/Serajian/go-hexa-boilerplate/internal/usecase/gameadmin"
)

// spyGames records what the use case asks of the game service.
type spyGames struct {
	made    *game.Entity
	editID  int
	changes game.Changes
	removed []int
	stored  game.Entity
	listed  page.Request
	list    page.Result[*game.Entity]
	after   page.CursorRequest
	run     page.CursorResult[*game.Entity]
	err     error // what Make, RemoveByID, List and ListAfter return
}

func (s *spyGames) Make(_ context.Context, g *game.Entity) error {
	if s.err != nil {
		return s.err
	}
	made := *g
	s.made = &made
	g.ID = 42
	return nil
}

func (s *spyGames) GetByID(_ context.Context, _ int) (*game.Entity, error) {
	g := s.stored
	return &g, nil
}

func (s *spyGames) EditByID(_ context.Context, id int, c game.Changes) (*game.Entity, error) {
	s.editID, s.changes = id, c
	g := s.stored
	return &g, nil
}

func (s *spyGames) RemoveByID(_ context.Context, id int) error {
	s.removed = append(s.removed, id)
	return s.err
}

func (s *spyGames) List(
	_ context.Context,
	req page.Request,
) (page.Result[*game.Entity], error) {
	s.listed = req
	return s.list, s.err
}

func (s *spyGames) ListAfter(
	_ context.Context,
	req page.CursorRequest,
) (page.CursorResult[*game.Entity], error) {
	s.after = req
	return s.run, s.err
}

func TestCreateGameNormalisesStatusAndReturnsTheGameMade(t *testing.T) {
	t.Parallel()
	spy := &spyGames{}
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	got, err := gameadmin.New(spy).CreateGame(context.Background(), gameadmin.CreateGameInput{
		Name: "cup", DefaultLeagueID: 3, StartDate: start, EndDate: start, Status: "active",
	})
	if err != nil {
		t.Fatalf("CreateGame returned error %v", err)
	}
	want := game.Entity{
		Name:            "cup",
		DefaultLeagueID: 3,
		StartDate:       start,
		EndDate:         start,
		Status:          game.ActiveGame,
	}
	if spy.made == nil || *spy.made != want {
		t.Errorf("game service got %+v, want %+v", spy.made, want)
	}
	wantGame := gameadmin.Game{
		ID: 42, Name: "cup", DefaultLeagueID: 3, StartDate: start, EndDate: start, Status: "ACTIVE",
	}
	if got == nil || *got != wantGame {
		t.Errorf("CreateGame = %+v, want %+v", got, wantGame)
	}
}

func TestCreateGameReportsAGameThatCannotBeMade(t *testing.T) {
	t.Parallel()
	spy := &spyGames{err: game.ErrDuplicate}

	got, err := gameadmin.New(spy).
		CreateGame(context.Background(), gameadmin.CreateGameInput{Status: "active"})

	if got != nil || !errors.Is(err, game.ErrDuplicate) {
		t.Errorf("CreateGame = %+v, %v, want only %v", got, err, game.ErrDuplicate)
	}
}

func TestCreateGameRejectsUnknownStatusWithoutCallingTheService(t *testing.T) {
	t.Parallel()
	spy := &spyGames{}

	_, err := gameadmin.New(spy).
		CreateGame(context.Background(), gameadmin.CreateGameInput{Status: "done"})
	if err == nil {
		t.Fatal("CreateGame returned no error")
	}
	if spy.made != nil {
		t.Errorf("game service was called with %+v", spy.made)
	}
}

func TestUpdateGameSendsOnlyTheGivenFieldsAndReturnsTheResult(t *testing.T) {
	t.Parallel()
	spy := &spyGames{stored: game.Entity{ID: 5, Name: "new", Status: game.InactiveGame}}
	name, status := "new", "inactive"

	got, err := gameadmin.New(spy).UpdateGame(context.Background(), gameadmin.UpdateGameInput{
		ID: 5, Name: &name, Status: &status,
	})
	if err != nil {
		t.Fatalf("UpdateGame returned error %v", err)
	}
	if spy.editID != 5 {
		t.Errorf("edited id %d, want 5", spy.editID)
	}
	c := spy.changes
	if c.Name == nil || *c.Name != "new" || c.Status == nil || *c.Status != game.InactiveGame {
		t.Errorf("changes name=%v status=%v, want new and INACTIVE", c.Name, c.Status)
	}
	if c.DefaultLeagueID != nil || c.StartDate != nil || c.EndDate != nil {
		t.Errorf("changes carry fields that were not given: %+v", c)
	}
	want := gameadmin.Game{ID: 5, Name: "new", Status: "INACTIVE"}
	if *got != want {
		t.Errorf("UpdateGame = %+v, want %+v", *got, want)
	}
}

func TestDeleteGameRemovesThatGameOnly(t *testing.T) {
	t.Parallel()
	spy := &spyGames{}

	if err := gameadmin.New(spy).DeleteGame(context.Background(), 5); err != nil {
		t.Fatalf("DeleteGame returned error %v", err)
	}
	if !slices.Equal(spy.removed, []int{5}) {
		t.Errorf("removed games %v, want [5]", spy.removed)
	}
}

func TestDeleteGameReportsAGameThatIsNotThere(t *testing.T) {
	t.Parallel()
	spy := &spyGames{err: game.ErrNotFound}

	err := gameadmin.New(spy).DeleteGame(context.Background(), 5)

	if !errors.Is(err, game.ErrNotFound) {
		t.Errorf("DeleteGame = %v, want %v", err, game.ErrNotFound)
	}
}

// twoGames are two stored games, and wantTwoGames how the use case hands them
// out.
var (
	twoGames = []*game.Entity{
		{ID: 4, Name: "cup", Status: game.ActiveGame},
		{ID: 7, Name: "league", Status: game.InactiveGame},
	}
	wantTwoGames = []gameadmin.Game{
		{ID: 4, Name: "cup", Status: "ACTIVE"},
		{ID: 7, Name: "league", Status: "INACTIVE"},
	}
)

// sameGames reports whether got points to the games of want, in order.
func sameGames(got []*gameadmin.Game, want []gameadmin.Game) bool {
	return slices.EqualFunc(got, want, func(g *gameadmin.Game, w gameadmin.Game) bool {
		return *g == w
	})
}

func TestListGamesReturnsThePageAskedForAndTheTotal(t *testing.T) {
	t.Parallel()
	spy := &spyGames{list: page.Result[*game.Entity]{Items: twoGames, Total: 57}}

	got, total, err := gameadmin.New(spy).ListGames(context.Background(), 2, 10)

	if want := (page.Request{Number: 2, Size: 10}); spy.listed != want {
		t.Errorf("asked the game service for %+v, want %+v", spy.listed, want)
	}
	if !sameGames(got, wantTwoGames) || total != 57 || err != nil {
		t.Errorf("ListGames = %v, %d, %v, want games 4 and 7 of 57", got, total, err)
	}
}

func TestListGamesReportsAFailedList(t *testing.T) {
	t.Parallel()
	spy := &spyGames{err: game.ErrInternal}

	if _, _, err := gameadmin.New(spy).
		ListGames(context.Background(), 1, 10); !errors.Is(err, game.ErrInternal) {
		t.Errorf("ListGames = %v, want %v", err, game.ErrInternal)
	}
}

func TestListGamesAfterReturnsTheGamesAfterTheCursorAndTheNextOne(t *testing.T) {
	t.Parallel()
	spy := &spyGames{run: page.CursorResult[*game.Entity]{Items: twoGames, Next: "seven"}}

	got, next, err := gameadmin.New(spy).ListGamesAfter(context.Background(), "three", 2)

	if want := (page.CursorRequest{After: "three", Size: 2}); spy.after != want {
		t.Errorf("asked the game service for %+v, want %+v", spy.after, want)
	}
	if !sameGames(got, wantTwoGames) || next != "seven" || err != nil {
		t.Errorf("ListGamesAfter = %v, %q, %v, want games 4 and 7, then seven", got, next, err)
	}
}

func TestListGamesAfterReportsACursorThatIsNotValid(t *testing.T) {
	t.Parallel()
	spy := &spyGames{err: game.ErrInvalidCursor}

	if _, _, err := gameadmin.New(spy).
		ListGamesAfter(context.Background(), "junk", 2); !errors.Is(err, game.ErrInvalidCursor) {
		t.Errorf("ListGamesAfter = %v, want %v", err, game.ErrInvalidCursor)
	}
}
