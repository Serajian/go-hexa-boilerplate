package cache

import (
	"context"
	"errors"
	"net"
	"testing"
	"time"

	"github.com/Serajian/go-hexa-boilerplate/internal/core/domain/game"
	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/logger"
	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/registry"

	"github.com/redis/go-redis/v9"
)

// fakeRepo is the repository behind the cache; it holds one game.
type fakeRepo struct {
	game.DrivenRepository // the methods no test calls
	stored                *game.Entity
	reads                 int
	err                   error // what a write returns
}

func (r *fakeRepo) ReadByID(_ context.Context, _ int) (*game.Entity, error) {
	r.reads++
	if r.stored == nil {
		return nil, game.ErrNotFound
	}
	g := *r.stored
	return &g, nil
}

func (r *fakeRepo) UpdateByID(
	_ context.Context,
	_ int,
	change func(*game.Entity) error,
) (*game.Entity, error) {
	if r.err != nil {
		return nil, r.err
	}
	g := *r.stored
	if err := change(&g); err != nil {
		return nil, err
	}
	r.stored = &g
	return &g, nil
}

func (r *fakeRepo) DeleteByID(_ context.Context, _ int) error {
	if r.err != nil {
		return r.err
	}
	r.stored = nil
	return nil
}

// rename is the change that gives a game that name.
func rename(name string) func(*game.Entity) error {
	return func(g *game.Entity) error {
		g.Name = name
		return nil
	}
}

// cachedGame returns a cache that holds game 1, named cup, and the repository
// behind it.
func cachedGame(t *testing.T) (*GameCache, *fakeRepo) {
	t.Helper()
	ctx := context.Background()
	noRedis := redis.NewClient(&redis.Options{
		MaxRetries: -1,
		Dialer: func(context.Context, string, string) (net.Conn, error) {
			return nil, errors.New("no Redis in this test")
		},
	})
	reg, err := registry.NewCacheRegistry(ctx, noRedis, logger.Nop())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		reg.Close()
		_ = noRedis.Close()
	})
	repo := &fakeRepo{stored: &game.Entity{ID: 1, Name: "cup"}}
	c := NewGameCache(repo, reg)

	for range 1000 {
		before := repo.reads
		if _, err := c.ReadByID(ctx, 1); err != nil {
			t.Fatal(err)
		}
		if repo.reads == before {
			return c, repo
		}
		time.Sleep(time.Millisecond) // the cache keeps what it is given a moment later
	}
	t.Fatal("every read reached the repository")
	return nil, nil
}

func TestAnUpdateBeginsFromWhatIsStored(t *testing.T) {
	t.Parallel()
	c, repo := cachedGame(t)
	repo.stored.DefaultLeagueID = 9 // the cache does not know it yet

	got, err := c.UpdateByID(context.Background(), 1, rename("renamed"))

	if err != nil || got.Name != "renamed" || got.DefaultLeagueID != 9 {
		t.Errorf("UpdateByID = %+v, %v, want the game renamed, still of league 9", got, err)
	}
}

func TestAGameUpdatedIsReadAnew(t *testing.T) {
	t.Parallel()
	c, _ := cachedGame(t)

	if _, err := c.UpdateByID(context.Background(), 1, rename("renamed")); err != nil {
		t.Fatalf("UpdateByID returned error %v", err)
	}

	if got, err := c.ReadByID(context.Background(), 1); err != nil || got.Name != "renamed" {
		t.Errorf("ReadByID = %+v, %v, want the game renamed", got, err)
	}
}

func TestAGameDeletedIsNotFound(t *testing.T) {
	t.Parallel()
	c, _ := cachedGame(t)

	if err := c.DeleteByID(context.Background(), 1); err != nil {
		t.Fatalf("DeleteByID returned error %v", err)
	}

	if got, err := c.ReadByID(context.Background(), 1); !errors.Is(err, game.ErrNotFound) {
		t.Errorf("ReadByID = %+v, %v, want %v", got, err, game.ErrNotFound)
	}
}

func TestAFailedWriteIsReported(t *testing.T) {
	t.Parallel()
	c, repo := cachedGame(t)
	repo.err = game.ErrInternal

	_, err := c.UpdateByID(context.Background(), 1, rename("renamed"))
	if !errors.Is(err, repo.err) {
		t.Errorf("UpdateByID = %v, want %v", err, repo.err)
	}
	if err := c.DeleteByID(context.Background(), 1); !errors.Is(err, repo.err) {
		t.Errorf("DeleteByID = %v, want %v", err, repo.err)
	}
}
