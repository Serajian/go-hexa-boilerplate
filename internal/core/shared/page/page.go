// Package page holds the pagination types every domain uses for its lists: by
// page number (Request, Result) and by cursor (CursorRequest, CursorResult). It
// imports nothing but the standard library.
package page

// Request asks for one page of a list, counted from 1.
type Request struct {
	Number int
	Size   int
}

// Normalize returns the request with a page number between 1 and maxNumber and
// a size between 1 and MaxSize, DefaultSize when none was given.
func (p Request) Normalize() Request {
	p.Number = min(max(p.Number, 1), maxNumber)
	p.Size = normalizeSize(p.Size)
	return p
}

// Offset is how many items come before this page; call it on a normalized request.
func (p Request) Offset() int { return (p.Number - 1) * p.Size }

// Result is one page of a list and the size of the whole list.
type Result[T any] struct {
	Items  []T
	Total  int
	Number int
	Size   int
}

// TotalPages is how many pages of Size the whole list fills.
func (p Result[T]) TotalPages() int {
	if p.Size <= 0 {
		return 0
	}
	return (p.Total + p.Size - 1) / p.Size
}

// CursorRequest asks for the items after a cursor; an empty After starts at
// the beginning. The cursor is opaque: it comes from a previous CursorResult.
type CursorRequest struct {
	After string
	Size  int
}

// Normalize returns the request with a size between 1 and MaxSize.
func (c CursorRequest) Normalize() CursorRequest {
	c.Size = normalizeSize(c.Size)
	return c
}

// CursorResult is a run of items and the cursor of the next run; Next is empty
// when no item follows.
type CursorResult[T any] struct {
	Items []T
	Next  string
}

func normalizeSize(size int) int {
	switch {
	case size < 1:
		return DefaultSize
	case size > MaxSize:
		return MaxSize
	default:
		return size
	}
}
