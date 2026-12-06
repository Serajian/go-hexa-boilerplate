package page

import (
	"math"
	"testing"
)

func TestRequestNormalizeFillsDefaultsAndCapsTheSize(t *testing.T) {
	t.Parallel()
	cases := []struct {
		in, want Request
	}{
		{Request{}, Request{Number: 1, Size: DefaultSize}},
		{Request{Number: -3, Size: -1}, Request{Number: 1, Size: DefaultSize}},
		{Request{Number: 4, Size: MaxSize + 1}, Request{Number: 4, Size: MaxSize}},
		{Request{Number: 2, Size: 10}, Request{Number: 2, Size: 10}},
	}
	for _, c := range cases {
		if got := c.in.Normalize(); got != c.want {
			t.Errorf("%+v.Normalize() = %+v; want %+v", c.in, got, c.want)
		}
	}
}

func TestRequestOffsetSkipsTheEarlierPages(t *testing.T) {
	t.Parallel()

	if got := (Request{Number: 3, Size: 10}).Offset(); got != 20 {
		t.Errorf("Offset() = %d; want 20", got)
	}
}

func TestRequestNormalizeKeepsTheOffsetOfAHugePageNumberFromOverflowing(t *testing.T) {
	t.Parallel()

	got := Request{Number: math.MaxInt, Size: MaxSize}.Normalize()

	if got.Offset() < 0 {
		t.Errorf("%+v.Offset() = %d; want it positive", got, got.Offset())
	}
}

func TestPageTotalPagesRoundsUp(t *testing.T) {
	t.Parallel()
	cases := map[int]int{0: 0, 1: 1, 10: 1, 11: 2}
	for total, want := range cases {
		if got := (Result[int]{Total: total, Size: 10}).TotalPages(); got != want {
			t.Errorf("TotalPages() with total %d = %d; want %d", total, got, want)
		}
	}
}

func TestCursorRequestNormalizeFillsDefaultsAndCapsTheSize(t *testing.T) {
	t.Parallel()
	got := CursorRequest{After: "abc", Size: MaxSize + 5}.Normalize()

	if got != (CursorRequest{After: "abc", Size: MaxSize}) {
		t.Errorf("Normalize() = %+v; want the cursor kept and size capped at %d", got, MaxSize)
	}
	if got := (CursorRequest{}).Normalize().Size; got != DefaultSize {
		t.Errorf("Normalize().Size = %d; want %d", got, DefaultSize)
	}
}
