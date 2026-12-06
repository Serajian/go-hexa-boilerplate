package messaging

import (
	"context"
	"slices"
	"testing"
)

// spyHandler records each payload it is handed.
type spyHandler struct{ values []string }

func (s *spyHandler) handle(_ context.Context, _, value []byte, _ map[string]string) error {
	s.values = append(s.values, string(value))
	return nil
}

func TestDispatchRunsOnlyTheHandlerOfTheTopic(t *testing.T) {
	t.Parallel()
	a, b := &spyHandler{}, &spyHandler{}
	r := NewRouter()
	r.Handle("a", a.handle)
	r.Handle("b", b.handle)

	if err := r.Dispatch(context.Background(), "a", nil, []byte("x"), nil); err != nil {
		t.Fatalf("Dispatch returned error %v", err)
	}
	if !slices.Equal(a.values, []string{"x"}) || len(b.values) != 0 {
		t.Errorf("a got %q, b got %q; want only a, with x", a.values, b.values)
	}
}

func TestDispatchRejectsATopicWithoutAHandler(t *testing.T) {
	t.Parallel()
	if err := NewRouter().Dispatch(context.Background(), "a", nil, nil, nil); err == nil {
		t.Error("Dispatch returned no error for a topic nobody handles")
	}
}

func TestHandlePanicsOnATopicRoutedTwice(t *testing.T) {
	t.Parallel()
	r := NewRouter()
	r.Handle("a", (&spyHandler{}).handle)
	defer func() {
		if recover() == nil {
			t.Error("Handle accepted a second handler for one topic")
		}
	}()
	r.Handle("a", (&spyHandler{}).handle)
}

func TestTopicsListsEveryRoutedTopic(t *testing.T) {
	t.Parallel()
	r := NewRouter()
	r.Handle("b", (&spyHandler{}).handle)
	r.Handle("a", (&spyHandler{}).handle)

	if got := r.Topics(); !slices.Equal(got, []string{"a", "b"}) {
		t.Errorf("Topics() = %q, want [a b]", got)
	}
}
