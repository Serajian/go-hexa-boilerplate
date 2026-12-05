package sqlscan

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"io"
	"strings"
	"sync"
	"testing"
)

// fakeDB is an in-memory database/sql driver: each query whose text starts
// with a registered prefix answers the registered rows, and every call is
// recorded, so the helpers run through the real database/sql code paths.
type fakeDB struct {
	mu      sync.Mutex
	results map[string]fakeResult
	calls   []fakeCall
}

type fakeResult struct {
	cols    []string
	rows    [][]driver.Value
	failAt  int // a row index at which iteration fails; -1 never
	nothing bool
}

type fakeCall struct {
	query string
	args  []driver.Value
}

func newFakeDB(t *testing.T) (*fakeDB, *sql.DB) {
	t.Helper()
	f := &fakeDB{results: map[string]fakeResult{}}
	db := sql.OpenDB(f)
	t.Cleanup(func() { _ = db.Close() })
	return f, db
}

func (f *fakeDB) answer(prefix string, cols []string, rows ...[]driver.Value) {
	f.results[prefix] = fakeResult{cols: cols, rows: rows, failAt: -1}
}

func (f *fakeDB) queries() []fakeCall {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]fakeCall(nil), f.calls...)
}

func (f *fakeDB) Connect(context.Context) (driver.Conn, error) { return fakeConn{f}, nil }
func (f *fakeDB) Driver() driver.Driver                        { return nil }

type fakeConn struct{ f *fakeDB }

func (c fakeConn) Prepare(
	string,
) (driver.Stmt, error) {
	return nil, errors.New("fake: no prepare")
}
func (c fakeConn) Close() error              { return nil }
func (c fakeConn) Begin() (driver.Tx, error) { return nil, errors.New("fake: no tx") }

func (c fakeConn) QueryContext(
	_ context.Context,
	query string,
	args []driver.NamedValue,
) (driver.Rows, error) {
	c.f.mu.Lock()
	defer c.f.mu.Unlock()
	vals := make([]driver.Value, len(args))
	for i, a := range args {
		vals[i] = a.Value
	}
	c.f.calls = append(c.f.calls, fakeCall{query: query, args: vals})
	for prefix, r := range c.f.results {
		if strings.HasPrefix(strings.TrimSpace(query), prefix) {
			return &fakeRows{r: r}, nil
		}
	}
	return nil, errors.New("fake: no answer for " + query)
}

type fakeRows struct {
	r fakeResult
	i int
}

func (r *fakeRows) Columns() []string { return r.r.cols }
func (r *fakeRows) Close() error      { return nil }
func (r *fakeRows) Next(dest []driver.Value) error {
	if r.i == r.r.failAt {
		return errors.New("fake: connection lost")
	}
	if r.i >= len(r.r.rows) {
		return io.EOF
	}
	copy(dest, r.r.rows[r.i])
	r.i++
	return nil
}
