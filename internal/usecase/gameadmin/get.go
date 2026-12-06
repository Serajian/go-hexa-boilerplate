package gameadmin

import "context"

func (u *UseCase) GetGame(ctx context.Context, id int) (*Game, error) {
	g, err := u.games.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return fromEntity(g), nil
}
