package gameadmin

import "context"

func (u *UseCase) DeleteGame(ctx context.Context, id int) error {
	return u.games.RemoveByID(ctx, id)
}
