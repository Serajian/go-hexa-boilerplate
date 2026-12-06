package gameevents_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Serajian/go-hexa-boilerplate/internal/core/domain/game"
	"github.com/Serajian/go-hexa-boilerplate/internal/usecase/gameevents"
)

// spyGames records the games the use case announces.
type spyGames struct {
	announced []game.Entity
}

func (s *spyGames) Announce(_ context.Context, g *game.Entity) {
	s.announced = append(s.announced, *g)
}

func TestOnCreatedAnnouncesTheGameItWasTold(t *testing.T) {
	t.Parallel()
	spy := &spyGames{}
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	err := gameevents.New(spy).OnCreated(context.Background(), gameevents.GameCreatedInput{
		ID: 7, Name: "cup", DefaultLeagueID: 3, StartDate: start, EndDate: start, Status: "ACTIVE",
	})
	if err != nil {
		t.Fatalf("OnCreated returned error %v", err)
	}
	want := game.Entity{
		ID:              7,
		Name:            "cup",
		DefaultLeagueID: 3,
		StartDate:       start,
		EndDate:         start,
		Status:          game.ActiveGame,
	}
	if len(spy.announced) != 1 || spy.announced[0] != want {
		t.Errorf("announced %+v, want only %+v", spy.announced, want)
	}
}

func TestOnCreatedRejectsAnUnknownStatusWithoutAnnouncing(t *testing.T) {
	t.Parallel()
	spy := &spyGames{}

	err := gameevents.New(spy).
		OnCreated(context.Background(), gameevents.GameCreatedInput{ID: 7, Status: "DONE"})
	if !errors.Is(err, game.ErrInvalidStatus) {
		t.Errorf("OnCreated = %v, want %v", err, game.ErrInvalidStatus)
	}
	if len(spy.announced) != 0 {
		t.Errorf("announced %+v, want nothing", spy.announced)
	}
}
