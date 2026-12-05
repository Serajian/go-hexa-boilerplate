package game_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Serajian/go-hexa-boilerplate/internal/core/domain/game"
)

// fakeRepo is an in-memory DrivenRepository.
type fakeRepo struct {
	games map[int]game.Entity
}

func (r *fakeRepo) Create(_ context.Context, g *game.Entity) error {
	r.games[g.ID] = *g
	return nil
}

func (r *fakeRepo) ReadByID(_ context.Context, id int) (*game.Entity, error) {
	g, ok := r.games[id]
	if !ok {
		return nil, game.ErrNotFound
	}
	return &g, nil
}

func (r *fakeRepo) UpdateByID(_ context.Context, g *game.Entity) (*game.Entity, error) {
	r.games[g.ID] = *g
	return g, nil
}

func (r *fakeRepo) DeleteByID(_ context.Context, id int) error {
	delete(r.games, id)
	return nil
}

func ptr[T any](v T) *T { return &v }

func TestEditByIDChangesOnlyTheGivenFields(t *testing.T) {
	t.Parallel()
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	stored := game.Entity{
		ID:              1,
		Name:            "old",
		DefaultLeagueID: 7,
		StartDate:       start,
		Status:          game.ActiveGame,
	}
	repo := &fakeRepo{games: map[int]game.Entity{1: stored}}

	got, err := game.NewService(repo).EditByID(context.Background(), 1, game.Changes{
		Name:   ptr("new"),
		Status: ptr(game.InactiveGame),
	})
	if err != nil {
		t.Fatalf("EditByID returned error %v", err)
	}

	want := stored
	want.Name = "new"
	want.Status = game.InactiveGame
	if *got != want {
		t.Errorf("EditByID = %+v, want %+v", *got, want)
	}
	if repo.games[1] != want {
		t.Errorf("stored game = %+v, want %+v", repo.games[1], want)
	}
}

func TestEditByIDRejectsBadChanges(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		id      int
		changes game.Changes
		want    error
	}{
		{
			name:    "unknown game",
			id:      99,
			changes: game.Changes{Name: ptr("x")},
			want:    game.ErrNotFound,
		},
		{
			name:    "invalid status",
			id:      1,
			changes: game.Changes{Status: ptr(game.StatusType("DONE"))},
			want:    game.ErrInvalidStatus,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			stored := game.Entity{ID: 1, Name: "old", Status: game.ActiveGame}
			repo := &fakeRepo{games: map[int]game.Entity{1: stored}}

			_, err := game.NewService(repo).EditByID(context.Background(), tc.id, tc.changes)
			if !errors.Is(err, tc.want) {
				t.Errorf("EditByID error = %v, want %v", err, tc.want)
			}
			if repo.games[1] != stored {
				t.Errorf("stored game changed to %+v", repo.games[1])
			}
		})
	}
}

func TestMakeRejectsInvalidStatus(t *testing.T) {
	t.Parallel()
	repo := &fakeRepo{games: map[int]game.Entity{}}

	err := game.NewService(repo).Make(context.Background(), &game.Entity{ID: 1, Status: "DONE"})
	if !errors.Is(err, game.ErrInvalidStatus) {
		t.Errorf("Make error = %v, want %v", err, game.ErrInvalidStatus)
	}
	if len(repo.games) != 0 {
		t.Errorf("Make stored %d games, want 0", len(repo.games))
	}
}

func TestParseStatusNormalisesCase(t *testing.T) {
	t.Parallel()
	got, err := game.ParseStatus("active")
	if err != nil {
		t.Fatalf("ParseStatus returned error %v", err)
	}
	if got != game.ActiveGame {
		t.Errorf("ParseStatus(%q) = %q, want %q", "active", got, game.ActiveGame)
	}
	if _, err := game.ParseStatus("done"); !errors.Is(err, game.ErrInvalidStatus) {
		t.Errorf("ParseStatus(\"done\") error = %v, want %v", err, game.ErrInvalidStatus)
	}
}
