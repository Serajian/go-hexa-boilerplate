package valueobj

import (
	"encoding/json"
	"fmt"
	"strings"

	"boilerplate/pkg/apperror"
)

type GameStatus string

const (
	ActiveGame   GameStatus = "ACTIVE"
	InactiveGame GameStatus = "INACTIVE"
)

func (gs *GameStatus) MarshalJSON() ([]byte, error) {
	return json.Marshal(string(*gs))
}

func (gs *GameStatus) UnmarshalJSON(s []byte) error {
	var status string
	if err := json.Unmarshal(s, &status); err != nil {
		return err
	}
	normalized := strings.ToUpper(status)
	switch normalized {
	case string(ActiveGame), string(InactiveGame):
		*gs = GameStatus(normalized)
		return nil
	default:
		return fmt.Errorf("%w: unknown game status: %s", apperror.ErrInvalidInput, normalized)
	}
}
