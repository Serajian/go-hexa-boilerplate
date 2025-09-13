package dbscanner

import "boilerplate/internal/core/entities"

func ScanGame(row scanner) (*entities.GameEntity, error) {
	var game entities.GameEntity
	err := row.Scan(
		&game.ID,
		&game.Name,
		&game.DefaultLeagueID,
		&game.StartDate,
		&game.EndDate,
		&game.Status,
		&game.IAT,
		&game.UAT,
		&game.DAT,
	)
	if err != nil {
		return nil, err
	}
	return &game, nil
}
