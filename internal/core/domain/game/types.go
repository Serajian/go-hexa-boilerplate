package game

import (
	"encoding/json"
	"strings"

	"github.com/Serajian/go-hexa-boilerplate/pkg/errs"
)

type StatusType string

const (
	ActiveGame   StatusType = "ACTIVE"
	InactiveGame StatusType = "INACTIVE"
)

func (gs *StatusType) Validate() error {
	switch *gs {
	case ActiveGame, InactiveGame:
		return nil
	default:
		return errs.BadRequestErr("invalid game status")
	}
}

func (gs *StatusType) MarshalJSON() ([]byte, error) {
	return json.Marshal(string(*gs))
}

func (gs *StatusType) UnmarshalJSON(s []byte) error {
	var status string
	if err := json.Unmarshal(s, &status); err != nil {
		return err
	}

	normalized := strings.ToUpper(status)

	st := StatusType(normalized)
	if err := st.Validate(); err != nil {
		return err
	}

	*gs = st

	return nil
}
