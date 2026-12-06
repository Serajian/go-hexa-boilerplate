// Package password hashes passwords with bcrypt, so that a stolen database
// shows none of them. A driven adapter uses it to implement a domain's port.
package password

import (
	"errors"
	"fmt"

	"golang.org/x/crypto/bcrypt"
)

// Hash returns the hash to store in place of plain, a different one every time.
// It fails for a plain of more than maxLen bytes.
func Hash(plain string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(plain), cost)
	if err != nil {
		return "", fmt.Errorf("password: hash: %w", err)
	}
	return string(hash), nil
}

// Matches reports whether hash was made from plain. It fails for a hash that is
// not one of Hash.
func Matches(hash, plain string) (bool, error) {
	if len(plain) > maxLen {
		return false, nil // bcrypt would pass over what comes after
	}
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(plain))
	switch {
	case errors.Is(err, bcrypt.ErrMismatchedHashAndPassword):
		return false, nil
	case err != nil:
		return false, fmt.Errorf("password: check: %w", err)
	}
	return true, nil
}
