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
