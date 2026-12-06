package dto

import (
	"errors"
	"slices"
	"strings"
)

// required names the fields that are not set, in order, for the client to read.
func required(set map[string]bool) error {
	var missing []string
	for name, isSet := range set {
		if !isSet {
			missing = append(missing, name)
		}
	}
	if len(missing) == 0 {
		return nil
	}
	slices.Sort(missing)
	return errors.New("missing " + strings.Join(missing, ", "))
}

// Page answers a list read by page number.
type Page[T any] struct {
	Items []T `json:"items"`
	Total int `json:"total"` // how many items the whole list has
}

// Feed answers a list read by cursor.
type Feed[T any] struct {
	Items []T    `json:"items"`
	Next  string `json:"next"` // the cursor to read on from; empty at the end of the list
}

// All converts every item of a list. The result is never nil, so an empty list
// is [] in JSON, not null.
func All[S, D any](items []S, convert func(S) D) []D {
	out := make([]D, 0, len(items))
	for _, item := range items {
		out = append(out, convert(item))
	}
	return out
}
