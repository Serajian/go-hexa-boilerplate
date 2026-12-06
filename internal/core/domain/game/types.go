package game

import (
	"encoding/json"
	"strings"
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
		return ErrInvalidStatus
	}
}

// ParseStatus turns user input into a StatusType, case-insensitively.
func ParseStatus(s string) (StatusType, error) {
	st := StatusType(strings.ToUpper(s))
	if err := st.Validate(); err != nil {
		return "", err
	}
	return st, nil
}

func (gs *StatusType) MarshalJSON() ([]byte, error) {
	return json.Marshal(string(*gs))
}

func (gs *StatusType) UnmarshalJSON(s []byte) error {
	var status string
	if err := json.Unmarshal(s, &status); err != nil {
		return ErrInvalidStatus.Wrap(err)
	}

	st, err := ParseStatus(status)
	if err != nil {
		return err
	}

	*gs = st

	return nil
}
