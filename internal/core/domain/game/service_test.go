package game_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Serajian/go-hexa-boilerplate/internal/core/domain/game"
	"github.com/Serajian/go-hexa-boilerplate/internal/core/shared/page"
)

// spyLog records the messages the service logs.
type spyLog struct {
	infos  []string
	errors []string
}

func (l *spyLog) Info(_ context.Context, msg string, _ ...any)  { l.infos = append(l.infos, msg) }
func (l *spyLog) Error(_ context.Context, msg string, _ ...any) { l.errors = append(l.errors, msg) }

// spyEvents records the games it is told were created and answers with err.
type spyEvents struct {
	created []game.Entity
	err     error
}

func (e *spyEvents) GameCreated(_ context.Context, g *game.Entity) error {
	e.created = append(e.created, *g)
	return e.err
}

// fakeRepo is an in-memory DrivenRepository; it records the list requests it gets.
type fakeRepo struct {
	games     map[int]game.Entity
	pageReq   page.Request
	cursorReq page.CursorRequest
}

func (r *fakeRepo) List(_ context.Context, req page.Request) (page.Result[*game.Entity], error) {
	r.pageReq = req
	return page.Result[*game.Entity]{Number: req.Number, Size: req.Size}, nil
}

func (r *fakeRepo) ListAfter(
	_ context.Context,
	req page.CursorRequest,
) (page.CursorResult[*game.Entity], error) {
	r.cursorReq = req
	return page.CursorResult[*game.Entity]{}, nil
}

func (r *fakeRepo) Create(_ context.Context, g *game.Entity) error {
	if g.ID == 0 {
		g.ID = len(r.games) + 1
	}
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

	got, err := game.NewService(repo, &spyEvents{}, &spyLog{}).
		EditByID(context.Background(), 1, game.Changes{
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

			_, err := game.NewService(repo, &spyEvents{}, &spyLog{}).
				EditByID(context.Background(), tc.id, tc.changes)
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

	err := game.NewService(repo, &spyEvents{}, &spyLog{}).
		Make(context.Background(), &game.Entity{ID: 1, Status: "DONE"})
	if !errors.Is(err, game.ErrInvalidStatus) {
		t.Errorf("Make error = %v, want %v", err, game.ErrInvalidStatus)
	}
	if len(repo.games) != 0 {
		t.Errorf("Make stored %d games, want 0", len(repo.games))
	}
}

func TestMakeLogsTheCreatedGame(t *testing.T) {
	t.Parallel()
	repo := &fakeRepo{games: map[int]game.Entity{}}
	log := &spyLog{}

	err := game.NewService(repo, &spyEvents{}, log).
		Make(context.Background(), &game.Entity{ID: 1, Status: game.ActiveGame})
	if err != nil {
		t.Fatalf("Make returned error %v", err)
	}
	if len(log.infos) != 1 || log.infos[0] != "game created" {
		t.Errorf("logged %q, want [\"game created\"]", log.infos)
	}
}

func TestMakeLogsNothingWhenItFails(t *testing.T) {
	t.Parallel()
	log := &spyLog{}

	_ = game.NewService(&fakeRepo{games: map[int]game.Entity{}}, &spyEvents{}, log).
		Make(context.Background(), &game.Entity{ID: 1, Status: "DONE"})
	if len(log.infos) != 0 {
		t.Errorf("logged %q for a rejected game, want nothing", log.infos)
	}
}

func TestMakePublishesTheCreatedGameWithItsID(t *testing.T) {
	t.Parallel()
	events := &spyEvents{}

	err := game.NewService(&fakeRepo{games: map[int]game.Entity{}}, events, &spyLog{}).
		Make(context.Background(), &game.Entity{Name: "cup", Status: game.ActiveGame})
	if err != nil {
		t.Fatalf("Make returned error %v", err)
	}
	if len(events.created) != 1 || events.created[0].ID != 1 || events.created[0].Name != "cup" {
		t.Errorf("published %+v, want one event for game 1 \"cup\"", events.created)
	}
}

func TestMakeKeepsTheGameWhenItsEventFails(t *testing.T) {
	t.Parallel()
	repo := &fakeRepo{games: map[int]game.Entity{}}
	log := &spyLog{}

	err := game.NewService(repo, &spyEvents{err: errors.New("broker down")}, log).
		Make(context.Background(), &game.Entity{Name: "cup", Status: game.ActiveGame})
	if err != nil {
		t.Fatalf("Make error = %v, want nil: the game is stored", err)
	}
	if len(repo.games) != 1 {
		t.Errorf("stored %d games, want 1", len(repo.games))
	}
	if len(log.errors) != 1 {
		t.Errorf("logged errors %q, want one for the lost event", log.errors)
	}
}

func TestMakePublishesNothingForARejectedGame(t *testing.T) {
	t.Parallel()
	events := &spyEvents{}

	_ = game.NewService(&fakeRepo{games: map[int]game.Entity{}}, events, &spyLog{}).
		Make(context.Background(), &game.Entity{Status: "DONE"})
	if len(events.created) != 0 {
		t.Errorf("published %+v for a rejected game, want nothing", events.created)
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

func TestListHandsTheRepositoryANormalizedRequest(t *testing.T) {
	t.Parallel()
	repo := &fakeRepo{}
	svc := game.NewService(repo, &spyEvents{}, &spyLog{})

	if _, err := svc.List(context.Background(), page.Request{Number: 0, Size: 1000}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.ListAfter(
		context.Background(),
		page.CursorRequest{After: "c", Size: -1},
	); err != nil {
		t.Fatal(err)
	}
	if want := (page.Request{Number: 1, Size: page.MaxSize}); repo.pageReq != want {
		t.Errorf("repository got page request %+v; want %+v", repo.pageReq, want)
	}
	if want := (page.CursorRequest{After: "c", Size: page.DefaultSize}); repo.cursorReq != want {
		t.Errorf("repository got cursor request %+v; want %+v", repo.cursorReq, want)
	}
}

func TestStatusUnmarshalJSONRejectsAnythingButAKnownStatus(t *testing.T) {
	t.Parallel()
	for _, body := range []string{`"done"`, `42`, `not json`} {
		var st game.StatusType
		if err := st.UnmarshalJSON([]byte(body)); !errors.Is(err, game.ErrInvalidStatus) {
			t.Errorf("UnmarshalJSON(%s) error = %v, want %v", body, err, game.ErrInvalidStatus)
		}
	}
}

func TestAnnounceLogsTheGameAsABusinessEvent(t *testing.T) {
	t.Parallel()
	log := &spyLog{}

	game.NewService(&fakeRepo{}, &spyEvents{}, log).
		Announce(context.Background(), &game.Entity{ID: 7, Name: "cup"})

	if len(log.infos) != 1 || log.infos[0] != "game announced" {
		t.Errorf("logged %q, want one \"game announced\"", log.infos)
	}
}
