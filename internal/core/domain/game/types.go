package game

import (
	"encoding/json"
	"fmt"
	"strings"

	"boilerplate/pkg/errs"
)

type Status string

const (
	ActiveGame   Status = "ACTIVE"
	InactiveGame Status = "INACTIVE"
)

func (gs *Status) MarshalJSON() ([]byte, error) {
	return json.Marshal(string(*gs))
}

func (gs *Status) UnmarshalJSON(s []byte) error {
	var status string
	if err := json.Unmarshal(s, &status); err != nil {
		return err
	}
	normalized := strings.ToUpper(status)
	switch normalized {
	case string(ActiveGame), string(InactiveGame):
		*gs = Status(normalized)
		return nil
	default:
		return fmt.Errorf("%w: unknown game status: %s", errs.ErrInvalidInput, normalized)
	}
}
