// Package sqlscan runs queries and turns their rows into values, so a
// repository writes only its SQL and one scan function per entity. Queries use
// PostgreSQL placeholders ($1, $2, …).
package sqlscan

import (
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/lib/pq"
)

// uniqueViolation is the PostgreSQL error code of a write that breaks a unique
// constraint or index.
const uniqueViolation pq.ErrorCode = "23505"

// IsUniqueViolation reports whether err, or an error it wraps, is PostgreSQL
// refusing a write that breaks a unique constraint or index.
func IsUniqueViolation(err error) bool {
	var pqErr *pq.Error
	return errors.As(err, &pqErr) && pqErr.Code == uniqueViolation
}

// Row is what a scan function reads from: *sql.Row or *sql.Rows.
type Row interface {
	Scan(dest ...any) error
}

// ScanFunc turns one row into a T.
type ScanFunc[T any] func(Row) (T, error)

// Querier runs queries: *sql.DB, *sql.Tx and *sql.Conn all do.
type Querier interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// ErrInvalidCursor reports a cursor this package did not encode.
var ErrInvalidCursor = errors.New("sqlscan: invalid cursor")

// One returns the first row of query. With no row it returns sql.ErrNoRows,
// for the repository to map to its domain's not-found error.
func One[T any](
	ctx context.Context,
	q Querier,
	query string,
	scan ScanFunc[T],
	args ...any,
) (T, error) {
	return scan(q.QueryRowContext(ctx, query, args...))
}

// All returns every row of query, in order.
func All[T any](
	ctx context.Context,
	q Querier,
	query string,
	scan ScanFunc[T],
	args ...any,
) ([]T, error) {
	rows, err := q.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var out []T
	for rows.Next() {
		v, err := scan(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	// an error that ended the loop early would otherwise pass as a short list
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

// Page returns limit rows of query starting at offset, and the number of rows
// countQuery counts. Both take the same args; query must be ordered and must
// not carry its own LIMIT or OFFSET.
func Page[T any](
	ctx context.Context,
	q Querier,
	countQuery, query string,
	limit, offset int,
	scan ScanFunc[T],
	args ...any,
) ([]T, int, error) {
	var total int
	if err := q.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count: %w", err)
	}
	if total == 0 || offset >= total {
		return nil, total, nil
	}
	n := len(args)
	paged := fmt.Sprintf("%s LIMIT $%d OFFSET $%d", query, n+1, n+2)
	items, err := All(ctx, q, paged, scan, append(args[:n:n], limit, offset)...)
	if err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

// After returns up to size rows of query and whether more follow. query
// selects the rows after the cursor in a stable order (… WHERE id > $1 ORDER
// BY id) and must not carry its own LIMIT; one extra row is fetched to tell
// whether another page exists.
func After[T any](
	ctx context.Context,
	q Querier,
	query string,
	size int,
	scan ScanFunc[T],
	args ...any,
) ([]T, bool, error) {
	limited := fmt.Sprintf("%s LIMIT $%d", query, len(args)+1)
	items, err := All(ctx, q, limited, scan, append(args[:len(args):len(args)], size+1)...)
	if err != nil {
		return nil, false, err
	}
	if len(items) > size {
		return items[:size], true, nil
	}
	return items, false, nil
}

// EncodeCursor turns the sort key of the last item into an opaque cursor.
func EncodeCursor(key any) (string, error) {
	b, err := json.Marshal(key)
	if err != nil {
		return "", fmt.Errorf("encode cursor: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// DecodeCursor reads a cursor made by EncodeCursor into key.
func DecodeCursor(cursor string, key any) error {
	b, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidCursor, err)
	}
	if err := json.Unmarshal(b, key); err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidCursor, err)
	}
	return nil
}
