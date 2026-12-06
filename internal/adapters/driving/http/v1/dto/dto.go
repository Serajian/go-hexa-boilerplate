package dto

import (
	"errors"
	"slices"
)

// required joins one error per field that is not set, in name order.
func required(set map[string]bool) error {
	names := make([]string, 0, len(set))
	for name := range set {
		names = append(names, name)
	}
	slices.Sort(names)
	var missing []error
	for _, name := range names {
		if !set[name] {
			missing = append(missing, errors.New(name+" is required"))
		}
	}
	return errors.Join(missing...)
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
