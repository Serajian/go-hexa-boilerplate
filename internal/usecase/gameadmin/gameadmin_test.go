package gameadmin_test

import (
	"context"
	"testing"
	"time"

	"github.com/Serajian/go-hexa-boilerplate/internal/core/domain/game"
	"github.com/Serajian/go-hexa-boilerplate/internal/usecase/gameadmin"
)

// spyGames records what the use case asks of the game service.
type spyGames struct {
	made    *game.Entity
	editID  int
	changes game.Changes
	stored  game.Entity
}

func (s *spyGames) Make(_ context.Context, g *game.Entity) error {
	s.made = g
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

func TestCreateGameNormalisesStatusAndPassesTheGameOn(t *testing.T) {
	t.Parallel()
	spy := &spyGames{}
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	err := gameadmin.New(spy).CreateGame(context.Background(), gameadmin.CreateGameInput{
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
}

func TestCreateGameRejectsUnknownStatusWithoutCallingTheService(t *testing.T) {
	t.Parallel()
	spy := &spyGames{}

	err := gameadmin.New(spy).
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
