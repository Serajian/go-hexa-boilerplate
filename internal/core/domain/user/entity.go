package user

import (
	"strings"
	"time"
	"unicode/utf8"
)

// A password has minPassword characters or more, and maxPassword bytes at most:
// a hash looks at no more of it.
const (
	minPassword = 8
	maxPassword = 72
)

type Entity struct {
	ID           int        `json:"id"`
	Username     string     `json:"username"`
	PasswordHash string     `json:"-"` // the password itself is stored nowhere
	Role         Role       `json:"role"`
	IAT          *time.Time `json:"i_at,omitempty"`
	UAT          *time.Time `json:"u_at,omitempty"`
	DAT          *time.Time `json:"d_at,omitempty"`
}

// validate reports the rule e breaks: a user has a username.
func (e *Entity) validate() error {
	if strings.TrimSpace(e.Username) == "" {
		return ErrInvalidUsername
	}
	return nil
}

// validatePassword reports whether a user may take password as theirs.
func validatePassword(password string) error {
	if utf8.RuneCountInString(password) < minPassword || len(password) > maxPassword {
		return ErrInvalidPassword
	}
	return nil
}
