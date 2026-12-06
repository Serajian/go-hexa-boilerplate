package cache

import (
	"context"
	"strconv"

	"github.com/Serajian/go-hexa-boilerplate/internal/core/domain/game"
	"github.com/Serajian/go-hexa-boilerplate/internal/core/shared/page"
	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/cacher"
	"github.com/Serajian/go-hexa-boilerplate/internal/infrastructure/registry"
)

// GameCache is the layer in front of the game repository: it answers the games
// it holds and passes everything else on to next.
type GameCache struct {
	// a named field, not embedded: a method added to the port does not compile
	// until it is decided here what it does to the cache
	next  game.DrivenRepository
	cache *cacher.Cache
}

func NewGameCache(next game.DrivenRepository, cache *registry.CacheRegistry) *GameCache {
	return &GameCache{next: next, cache: cache.Cache()}
}

var _ game.DrivenRepository = (*GameCache)(nil)

// gameKey is the cache key of the game with that id.
func gameKey(id int) string { return "CACHE:game:by_id:" + strconv.Itoa(id) }

func (c *GameCache) ReadByID(ctx context.Context, id int) (*game.Entity, error) {
	return cacher.Read(ctx, c.cache, gameKey(id), cacher.ShortTTL, func() (*game.Entity, error) {
		return c.next.ReadByID(ctx, id)
	})
}

// ReadForEdit passes the cache by: an edit writes every field back, so an
// out-of-date game would undo someone else's change.
func (c *GameCache) ReadForEdit(ctx context.Context, id int) (*game.Entity, error) {
	return c.next.ReadForEdit(ctx, id)
}

func (c *GameCache) UpdateByID(ctx context.Context, g *game.Entity) (*game.Entity, error) {
	updated, err := c.next.UpdateByID(ctx, g)
	if err != nil {
		return nil, err
	}
	c.cache.Invalidate(ctx, gameKey(g.ID))
	return updated, nil
}

func (c *GameCache) DeleteByID(ctx context.Context, id int) error {
	if err := c.next.DeleteByID(ctx, id); err != nil {
		return err
	}
	c.cache.Invalidate(ctx, gameKey(id))
	return nil
}

func (c *GameCache) Create(ctx context.Context, g *game.Entity) error {
	return c.next.Create(ctx, g)
}

func (c *GameCache) List(
	ctx context.Context,
	req page.Request,
) (page.Result[*game.Entity], error) {
	return c.next.List(ctx, req)
}

func (c *GameCache) ListAfter(
	ctx context.Context,
	req page.CursorRequest,
) (page.CursorResult[*game.Entity], error) {
	return c.next.ListAfter(ctx, req)
}
