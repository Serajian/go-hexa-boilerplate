package event

import (
	"context"
	"errors"
	"maps"
	"slices"
	"testing"
	"time"

	"github.com/Serajian/go-hexa-boilerplate/internal/usecase/gameevents"
)

// spyGames records each created game it is told about.
type spyGames struct {
	got []gameevents.GameCreatedInput
}

func (s *spyGames) OnCreated(_ context.Context, in gameevents.GameCreatedInput) error {
	s.got = append(s.got, in)
	return nil
}

// gameRoutes returns the routes the game handler registers, by topic.
func gameRoutes(games *spyGames) map[string]handlerFunc {
	routes := make(map[string]handlerFunc)
	NewGameHandler(games, GameTopics{Created: "game.created"}).
		RegisterRoutes(func(topic string, h handlerFunc) { routes[topic] = h })
	return routes
}

func TestGameHandlerRoutesGameCreatedToTheUseCaseWithEveryField(t *testing.T) {
	t.Parallel()
	games := &spyGames{}
	routes := gameRoutes(games)
	if got := slices.Sorted(maps.Keys(routes)); !slices.Equal(got, []string{"game.created"}) {
		t.Fatalf("registered topics %q, want [game.created]", got)
	}

	err := routes["game.created"](context.Background(), []byte("7"), []byte(`{"id":7,
		"name":"cup","default_league_id":3,"start_date":"2026-01-01T00:00:00Z",
		"end_date":"2026-02-01T00:00:00Z","status":"ACTIVE","added_later":true}`), nil)
	if err != nil {
		t.Fatalf("handler returned error %v", err)
	}
	want := gameevents.GameCreatedInput{
		ID:              7,
		Name:            "cup",
		DefaultLeagueID: 3,
		StartDate:       time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		EndDate:         time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC),
		Status:          "ACTIVE",
	}
	if len(games.got) != 1 || games.got[0] != want {
		t.Errorf("use case got %+v, want only %+v", games.got, want)
	}
}

func TestGameHandlerRejectsAMalformedPayloadWithoutCallingTheUseCase(t *testing.T) {
	t.Parallel()
	games := &spyGames{}

	err := gameRoutes(games)["game.created"](context.Background(), nil, []byte("not json"), nil)
	if !errors.Is(err, errMalformed) {
		t.Errorf("handler = %v, want %v", err, errMalformed)
	}
	if len(games.got) != 0 {
		t.Errorf("use case got %+v, want no call", games.got)
	}
}
