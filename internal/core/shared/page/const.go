package page

import "math"

const (
	// DefaultSize is the page size when a request gives none.
	DefaultSize = 20
	// MaxSize caps any requested page size.
	MaxSize = 100
	// maxNumber caps the page number, so no offset overflows.
	maxNumber = math.MaxInt / MaxSize
)
