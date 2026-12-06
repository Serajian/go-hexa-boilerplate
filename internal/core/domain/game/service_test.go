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
	cached    map[int]game.Entity // what ReadByID answers instead of games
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
	if g, ok := r.cached[id]; ok {
		return &g, nil
	}
	g, ok := r.games[id]
	if !ok {
		return nil, game.ErrNotFound
	}
	return &g, nil
}

func (r *fakeRepo) UpdateByID(
	_ context.Context,
	id int,
	change func(*game.Entity) error,
) (*game.Entity, error) {
	g, ok := r.games[id]
	if !ok {
		return nil, game.ErrNotFound
	}
	if err := change(&g); err != nil {
		return nil, err
	}
	r.games[id] = g
	return &g, nil
}

func (r *fakeRepo) DeleteByID(_ context.Context, id int) error {
	delete(r.games, id)
	return nil
}

func ptr[T any](v T) *T { return &v }

// validGame returns a game that breaks no rule, with no ID yet.
func validGame() game.Entity {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	return game.Entity{
		Name:            "cup",
		DefaultLeagueID: 7,
		StartDate:       start,
		EndDate:         start.AddDate(0, 1, 0),
		Status:          game.ActiveGame,
	}
}

func TestEditByIDChangesOnlyTheGivenFields(t *testing.T) {
	t.Parallel()
	stored := validGame()
	stored.ID = 1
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

func TestEditByIDKeepsWhatAnOutOfDateReadDoesNotHave(t *testing.T) {
	t.Parallel()
	old, stored := validGame(), validGame()
	old.ID, stored.ID = 1, 1
	stored.Name = "renamed a moment ago"
	repo := &fakeRepo{
		games:  map[int]game.Entity{1: stored},
		cached: map[int]game.Entity{1: old},
	}

	_, err := game.NewService(repo, &spyEvents{}, &spyLog{}).
		EditByID(context.Background(), 1, game.Changes{Status: ptr(game.InactiveGame)})
	if err != nil {
		t.Fatalf("EditByID returned error %v", err)
	}

	if got := repo.games[1].Name; got != stored.Name {
		t.Errorf("stored name %q, want %q", got, stored.Name)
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
		{
			name:    "blank name",
			id:      1,
			changes: game.Changes{Name: ptr("  ")},
			want:    game.ErrInvalidName,
		},
		{
			name:    "end moved before the start",
			id:      1,
			changes: game.Changes{EndDate: ptr(validGame().StartDate.AddDate(0, 0, -1))},
			want:    game.ErrInvalidDates,
		},
		{
			name:    "start moved after the end",
			id:      1,
			changes: game.Changes{StartDate: ptr(validGame().EndDate.AddDate(0, 0, 1))},
			want:    game.ErrInvalidDates,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			stored := validGame()
			stored.ID = 1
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

func TestMakeRejectsAGameThatBreaksARuleWithoutStoringIt(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		change func(*game.Entity)
		want   error
	}{
		"unknown status": {func(g *game.Entity) { g.Status = "DONE" }, game.ErrInvalidStatus},
		"no name":        {func(g *game.Entity) { g.Name = "" }, game.ErrInvalidName},
		"blank name":     {func(g *game.Entity) { g.Name = " \t" }, game.ErrInvalidName},
		"no start date": {
			func(g *game.Entity) { g.StartDate = time.Time{} },
			game.ErrInvalidDates,
		},
		"no end date": {
			func(g *game.Entity) { g.EndDate = time.Time{} },
			game.ErrInvalidDates,
		},
		"end before start": {
			func(g *game.Entity) { g.EndDate = g.StartDate.Add(-time.Second) },
			game.ErrInvalidDates,
		},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			repo := &fakeRepo{games: map[int]game.Entity{}}
			g := validGame()
			tc.change(&g)

			err := game.NewService(repo, &spyEvents{}, &spyLog{}).Make(context.Background(), &g)
			if !errors.Is(err, tc.want) {
				t.Errorf("Make error = %v, want %v", err, tc.want)
			}
			if len(repo.games) != 0 {
				t.Errorf("Make stored %d games, want 0", len(repo.games))
			}
		})
	}
}

func TestMakeAcceptsAGameThatEndsWhenItStarts(t *testing.T) {
	t.Parallel()
	g := validGame()
	g.EndDate = g.StartDate

	err := game.NewService(&fakeRepo{games: map[int]game.Entity{}}, &spyEvents{}, &spyLog{}).
		Make(context.Background(), &g)
	if err != nil {
		t.Errorf("Make error = %v, want nil", err)
	}
}

func TestMakeLogsTheCreatedGame(t *testing.T) {
	t.Parallel()
	repo := &fakeRepo{games: map[int]game.Entity{}}
	log := &spyLog{}

	g := validGame()

	err := game.NewService(repo, &spyEvents{}, log).Make(context.Background(), &g)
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

	g := validGame()

	err := game.NewService(&fakeRepo{games: map[int]game.Entity{}}, events, &spyLog{}).
		Make(context.Background(), &g)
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

	g := validGame()

	err := game.NewService(repo, &spyEvents{err: errors.New("broker down")}, log).
		Make(context.Background(), &g)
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
