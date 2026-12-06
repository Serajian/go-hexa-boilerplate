package dto

import (
	"encoding/json"
	"slices"
	"strconv"
	"testing"
)

func TestAllConvertsEachItemInOrder(t *testing.T) {
	t.Parallel()

	got := All([]int{3, 1, 2}, strconv.Itoa)

	if want := []string{"3", "1", "2"}; !slices.Equal(got, want) {
		t.Errorf("All = %q, want %q", got, want)
	}
}

func TestAnEmptyListIsAnEmptyJSONArray(t *testing.T) {
	t.Parallel()

	got, err := json.Marshal(Page[string]{Items: All(nil, strconv.Itoa)})

	if want := `{"items":[],"total":0}`; err != nil || string(got) != want {
		t.Errorf("JSON of an empty page = %s, %v, want %s", got, err, want)
	}
}
