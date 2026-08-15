package errs

import (
	"database/sql"
	"errors"

	"github.com/lib/pq"
	"github.com/redis/go-redis/v9"
)

func IsSQLNoRowsErr(err error) bool {
	return errors.Is(err, sql.ErrNoRows)
}

func IsSQLDoneConnErr(err error) bool {
	return errors.Is(err, sql.ErrConnDone)
}

func IsConstraintDBError(err error, constraint string) bool {
	var pqErr *pq.Error
	if !errors.As(err, &pqErr) {
		return false
	}

	return pqErr.Constraint == constraint
}

func IsRedisNil(err error) bool {
	return errors.Is(err, redis.Nil)
}
