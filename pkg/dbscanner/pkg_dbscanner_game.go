package dbscanner

import (
	"boilerplate/internal/core/domain/game"
)

func ScanGame(row scanner) (*game.Entity, error) {
	var g game.Entity
	err := row.Scan(
		&g.ID,
		&g.Name,
		&g.DefaultLeagueID,
		&g.StartDate,
		&g.EndDate,
		&g.Status,
		&g.IAT,
		&g.UAT,
		&g.DAT,
	)
	if err != nil {
		return nil, err
	}
	return &g, nil
}
