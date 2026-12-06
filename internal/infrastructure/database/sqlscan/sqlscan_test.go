package sqlscan

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/lib/pq"
)

type item struct {
	ID   int64
	Name string
}

func scanItem(r Row) (item, error) {
	var it item
	err := r.Scan(&it.ID, &it.Name)
	return it, err
}

var cols = []string{"id", "name"}

func row(id int64, name string) []driver.Value { return []driver.Value{id, name} }

func TestOneReturnsTheFirstRow(t *testing.T) {
	t.Parallel()
	f, db := newFakeDB(t)
	f.answer("SELECT", cols, row(1, "a"))

	got, err := One(
		context.Background(),
		db,
		"SELECT id, name FROM items WHERE id = $1",
		scanItem,
		1,
	)
	if err != nil || got != (item{1, "a"}) {
		t.Errorf("One = %+v, %v; want {1 a}, nil", got, err)
	}
}

func TestOneReportsNoRowsAsSqlErrNoRows(t *testing.T) {
	t.Parallel()
	f, db := newFakeDB(t)
	f.answer("SELECT", cols)

	if _, err := One(context.Background(), db, "SELECT id, name FROM items", scanItem); !errors.Is(
		err,
		sql.ErrNoRows,
	) {
		t.Errorf("One error = %v; want sql.ErrNoRows, for the repository to map", err)
	}
}

func TestAllReturnsEveryRowInOrder(t *testing.T) {
	t.Parallel()
	f, db := newFakeDB(t)
	f.answer("SELECT", cols, row(1, "a"), row(2, "b"))

	got, err := All(context.Background(), db, "SELECT id, name FROM items", scanItem)
	if err != nil || len(got) != 2 || got[0].ID != 1 || got[1].ID != 2 {
		t.Errorf("All = %+v, %v; want items 1 and 2", got, err)
	}
}

func TestAllFailsWhenIterationBreaksHalfway(t *testing.T) {
	t.Parallel()
	f, db := newFakeDB(t)
	f.results["SELECT"] = fakeResult{
		cols:   cols,
		rows:   [][]driver.Value{row(1, "a"), row(2, "b")},
		failAt: 1,
	}

	if got, err := All(
		context.Background(),
		db,
		"SELECT id, name FROM items",
		scanItem,
	); err == nil {
		t.Errorf("All = %+v, nil; want the iteration error, not a short list", got)
	}
}

func TestPageCountsThenFetchesTheRequestedSlice(t *testing.T) {
	t.Parallel()
	f, db := newFakeDB(t)
	f.answer("SELECT count", []string{"count"}, []driver.Value{int64(5)})
	f.answer("SELECT id", cols, row(3, "c"), row(4, "d"))

	items, total, err := Page(context.Background(), db,
		"SELECT count(*) FROM items WHERE kind = $1",
		"SELECT id, name FROM items WHERE kind = $1 ORDER BY id",
		2, 2, scanItem, "k")
	if err != nil || total != 5 || len(items) != 2 || items[0].ID != 3 {
		t.Fatalf("Page = %+v, %d, %v; want items 3 and 4 of 5", items, total, err)
	}
	last := f.queries()[1]
	if !strings.HasSuffix(last.query, "LIMIT $2 OFFSET $3") || len(last.args) != 3 ||
		last.args[1] != int64(2) ||
		last.args[2] != int64(2) {
		t.Errorf(
			"page query %q with args %v; want LIMIT $2 OFFSET $3 bound to 2, 2",
			last.query,
			last.args,
		)
	}
}

func TestPageSkipsTheFetchWhenNothingMatches(t *testing.T) {
	t.Parallel()
	f, db := newFakeDB(t)
	f.answer("SELECT count", []string{"count"}, []driver.Value{int64(0)})

	items, total, err := Page(
		context.Background(),
		db,
		"SELECT count(*) FROM items",
		"SELECT id, name FROM items",
		10,
		0,
		scanItem,
	)
	if err != nil || total != 0 || len(items) != 0 || len(f.queries()) != 1 {
		t.Errorf(
			"Page = %+v, %d, %v after %d queries; want empty, 0, nil after only the count",
			items,
			total,
			err,
			len(f.queries()),
		)
	}
}

func TestAfterFetchesOneExtraRowToKnowIfMoreFollow(t *testing.T) {
	t.Parallel()
	f, db := newFakeDB(t)
	f.answer("SELECT", cols, row(5, "e"), row(6, "f"), row(7, "g"))

	items, more, err := After(
		context.Background(),
		db,
		"SELECT id, name FROM items WHERE id > $1 ORDER BY id",
		2,
		scanItem,
		4,
	)
	if err != nil || !more || len(items) != 2 || items[1].ID != 6 {
		t.Fatalf("After = %+v, %v, %v; want items 5 and 6 with more", items, more, err)
	}
	q := f.queries()[0]
	if !strings.HasSuffix(q.query, "LIMIT $2") || q.args[1] != int64(3) {
		t.Errorf("query %q with args %v; want LIMIT $2 bound to 3", q.query, q.args)
	}
}

func TestAfterReportsNoMoreOnTheLastPage(t *testing.T) {
	t.Parallel()
	f, db := newFakeDB(t)
	f.answer("SELECT", cols, row(5, "e"))

	if items, more, err := After(
		context.Background(),
		db,
		"SELECT id, name FROM items",
		2,
		scanItem,
	); err != nil ||
		more ||
		len(items) != 1 {
		t.Errorf("After = %+v, %v, %v; want one item and no more", items, more, err)
	}
}

func TestCursorRoundTripsItsKey(t *testing.T) {
	t.Parallel()
	type key struct{ ID int64 }
	c, err := EncodeCursor(key{ID: 42})
	if err != nil {
		t.Fatal(err)
	}
	var got key
	if err := DecodeCursor(c, &got); err != nil || got.ID != 42 {
		t.Errorf("DecodeCursor = %+v, %v; want ID 42", got, err)
	}
}

func TestDecodeCursorRejectsGarbage(t *testing.T) {
	t.Parallel()
	var k struct{ ID int64 }

	if err := DecodeCursor("not a cursor!", &k); !errors.Is(err, ErrInvalidCursor) {
		t.Errorf("DecodeCursor error = %v; want ErrInvalidCursor", err)
	}
}

func TestIsUniqueViolationKnowsOnlyPostgresUniqueErrors(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		err  error
		want bool
	}{
		"unique violation":         {&pq.Error{Code: "23505"}, true},
		"wrapped unique violation": {fmt.Errorf("insert: %w", &pq.Error{Code: "23505"}), true},
		"foreign key violation":    {&pq.Error{Code: "23503"}, false},
		"not a postgres error":     {errors.New("23505"), false},
		"no error":                 {nil, false},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if got := IsUniqueViolation(tc.err); got != tc.want {
				t.Errorf("IsUniqueViolation(%v) = %v, want %v", tc.err, got, tc.want)
			}
		})
	}
}
