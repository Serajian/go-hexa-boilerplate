//go:build integration

package integration

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driven/repository"
	"github.com/Serajian/go-hexa-boilerplate/internal/core/domain/game"
	"github.com/Serajian/go-hexa-boilerplate/internal/core/shared/page"
)

func newGames(t *testing.T) *repository.GameRepository {
	t.Helper()
	games, err := repository.NewGameRepository(newDB(t))
	if err != nil {
		t.Fatal(err)
	}
	return games
}

// newGame is a game that is not stored yet. Its dates are not in UTC, as a
// client may send them.
func newGame(name string) *game.Entity {
	zone := time.FixedZone("", int((3*time.Hour + 30*time.Minute).Seconds()))
	return &game.Entity{
		Name:            name,
		DefaultLeagueID: 3,
		StartDate:       time.Date(2026, 1, 2, 10, 0, 0, 0, zone),
		EndDate:         time.Date(2026, 3, 4, 10, 0, 0, 0, zone),
		Status:          game.ActiveGame,
	}
}

func create(t *testing.T, games *repository.GameRepository, names ...string) []*game.Entity {
	t.Helper()
	created := make([]*game.Entity, 0, len(names))
	for _, name := range names {
		g := newGame(name)
		if err := games.Create(t.Context(), g); err != nil {
			t.Fatalf("Create(%s) = %v", name, err)
		}
		created = append(created, g)
	}
	return created
}

// rename moves the row of g behind the others: a list that is not sorted then
// answers it last.
func rename(t *testing.T, games *repository.GameRepository, g *game.Entity) {
	t.Helper()
	g.Name += " renamed"
	if _, err := games.UpdateByID(t.Context(), g); err != nil {
		t.Fatalf("UpdateByID(%d) = %v", g.ID, err)
	}
}

func remove(t *testing.T, games *repository.GameRepository, id int) {
	t.Helper()
	if err := games.DeleteByID(t.Context(), id); err != nil {
		t.Fatalf("DeleteByID(%d) = %v", id, err)
	}
}

// wantGame checks that got is a live game with the fields of want.
func wantGame(t *testing.T, got *game.Entity, err error, want *game.Entity) {
	t.Helper()
	if err != nil {
		t.Errorf("got error %v, want game %+v", err, want)
		return
	}
	same := got.ID == want.ID && got.Name == want.Name &&
		got.DefaultLeagueID == want.DefaultLeagueID && got.Status == want.Status &&
		got.StartDate.Equal(want.StartDate) && got.EndDate.Equal(want.EndDate)
	if !same || got.IAT == nil || got.UAT == nil || got.DAT != nil {
		t.Errorf("got %+v, want a live game with the fields of %+v", got, want)
	}
}

// wantNotFound checks that no statement about one game finds this one.
func wantNotFound(t *testing.T, games *repository.GameRepository, id int) {
	t.Helper()
	missing := newGame("missing")
	missing.ID = id
	_, read := games.ReadByID(t.Context(), id)
	_, edit := games.ReadForEdit(t.Context(), id)
	_, update := games.UpdateByID(t.Context(), missing)
	for statement, err := range map[string]error{
		"ReadByID":    read,
		"ReadForEdit": edit,
		"UpdateByID":  update,
		"DeleteByID":  games.DeleteByID(t.Context(), id),
	} {
		if !errors.Is(err, game.ErrNotFound) {
			t.Errorf("%s(%d) = %v, want ErrNotFound", statement, id, err)
		}
	}
}

func ids(games []*game.Entity) []int {
	out := make([]int, 0, len(games))
	for _, g := range games {
		out = append(out, g.ID)
	}
	return out
}

func TestAGameIsReadAsItWasCreated(t *testing.T) {
	t.Parallel()
	games := newGames(t)

	for _, want := range create(t, games, "cup", "league") {
		got, err := games.ReadByID(t.Context(), want.ID)
		wantGame(t, got, err, want)
		got, err = games.ReadForEdit(t.Context(), want.ID)
		wantGame(t, got, err, want)
	}
}

func TestAGameThatWasNeverCreatedIsNotFound(t *testing.T) {
	t.Parallel()
	games := newGames(t)
	cup := create(t, games, "cup")[0]

	wantNotFound(t, games, cup.ID+1)
}

func TestUpdatingAGameStoresEveryFieldOfThatGameOnly(t *testing.T) {
	t.Parallel()
	games := newGames(t)
	created := create(t, games, "cup", "league")
	want, other := newGame("super cup"), created[1]
	want.ID = created[0].ID
	want.DefaultLeagueID = 9
	want.StartDate = want.StartDate.AddDate(0, 0, 1)
	want.EndDate = want.EndDate.AddDate(0, 0, 2)
	want.Status = game.InactiveGame

	got, err := games.UpdateByID(t.Context(), want)

	wantGame(t, got, err, want)
	got, err = games.ReadByID(t.Context(), want.ID)
	wantGame(t, got, err, want)
	if err == nil && !got.UAT.After(*got.IAT) {
		t.Errorf("updated at %v, want it after %v, when the game was created", got.UAT, got.IAT)
	}
	got, err = games.ReadByID(t.Context(), other.ID)
	wantGame(t, got, err, other)
}

func TestTwoGamesNeverHaveTheSameNameAndDates(t *testing.T) {
	t.Parallel()
	games := newGames(t)
	create(t, games, "cup")
	nextCup := newGame("cup")
	nextCup.EndDate = nextCup.EndDate.AddDate(1, 0, 0)
	if err := games.Create(t.Context(), nextCup); err != nil {
		t.Fatalf("Create of a game with the same name and other dates = %v", err)
	}

	if err := games.Create(t.Context(), newGame("cup")); !errors.Is(err, game.ErrDuplicate) {
		t.Errorf("Create of a second cup = %v, want ErrDuplicate", err)
	}
	duplicate := newGame("cup")
	duplicate.ID = nextCup.ID
	if _, err := games.UpdateByID(t.Context(), duplicate); !errors.Is(err, game.ErrDuplicate) {
		t.Errorf("UpdateByID to a second cup = %v, want ErrDuplicate", err)
	}
}

func TestADeletedGameIsGone(t *testing.T) {
	t.Parallel()
	games := newGames(t)
	created := create(t, games, "cup", "league", "friendly")
	cup, left := created[0], ids(created[1:])

	remove(t, games, cup.ID)

	wantNotFound(t, games, cup.ID)
	list, err := games.List(t.Context(), page.Request{Number: 1, Size: 10})
	if err != nil || list.Total != 2 || !slices.Equal(ids(list.Items), left) {
		t.Errorf("List = %v of %d, %v, want %v of 2", ids(list.Items), list.Total, err, left)
	}
	feed, err := games.ListAfter(t.Context(), page.CursorRequest{Size: 10})
	if err != nil || !slices.Equal(ids(feed.Items), left) {
		t.Errorf("ListAfter = %v, %v, want %v", ids(feed.Items), err, left)
	}
}

func TestADeletedGameDoesNotBlockANewOne(t *testing.T) {
	t.Parallel()
	games := newGames(t)
	old := create(t, games, "cup")[0]
	remove(t, games, old.ID)

	want := create(t, games, "cup")[0]

	got, err := games.ReadByID(t.Context(), want.ID)
	wantGame(t, got, err, want)
}

func TestListAnswersOnePageByIDAndTheTotal(t *testing.T) {
	t.Parallel()
	games := newGames(t)
	all := create(t, games, "c", "a", "b")
	rename(t, games, all[0])

	for number, want := range map[int][]int{
		1: ids(all[:2]),
		2: ids(all[2:]),
		3: {},
	} {
		got, err := games.List(t.Context(), page.Request{Number: number, Size: 2})
		if err != nil || got.Total != 3 || !slices.Equal(ids(got.Items), want) {
			t.Errorf("page %d = %v of %d, %v, want %v of 3",
				number, ids(got.Items), got.Total, err, want)
		}
	}
}

func TestListAfterReadsOnFromTheCursorUntilTheLastGame(t *testing.T) {
	t.Parallel()
	games := newGames(t)
	all := create(t, games, "c", "a", "b", "d")
	rename(t, games, all[0])

	first, err := games.ListAfter(t.Context(), page.CursorRequest{Size: 2})
	if err != nil || first.Next == "" || !slices.Equal(ids(first.Items), ids(all[:2])) {
		t.Fatalf("the first run = %v, next %q, %v, want %v and a cursor",
			ids(first.Items), first.Next, err, ids(all[:2]))
	}
	last, err := games.ListAfter(t.Context(), page.CursorRequest{After: first.Next, Size: 2})
	if err != nil || last.Next != "" || !slices.Equal(ids(last.Items), ids(all[2:])) {
		t.Errorf("the last run = %v, next %q, %v, want %v and no cursor",
			ids(last.Items), last.Next, err, ids(all[2:]))
	}
}
