package game

import (
	"encoding/json"
	"strings"

	"boilerplate/pkg/errs"
)

type Status string

const (
	ActiveGame   Status = "ACTIVE"
	InactiveGame Status = "INACTIVE"
)

func (gs *Status) Validate() error {
	switch *gs {
	case ActiveGame, InactiveGame:
		return nil
	default:
		return errs.BadRequestErr("invalid game status")
	}
}

func (gs *Status) MarshalJSON() ([]byte, error) {
	return json.Marshal(string(*gs))
}

func (gs *Status) UnmarshalJSON(s []byte) error {
	var status string
	if err := json.Unmarshal(s, &status); err != nil {
		return err
	}

	normalized := strings.ToUpper(status)

	st := Status(normalized)
	if err := st.Validate(); err != nil {
		return err
	}

	*gs = st

	return nil
}
