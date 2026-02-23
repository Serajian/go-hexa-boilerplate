package dbscanner

// Scanner lets us use both *sql.Row and *sql.Rows in scanQuest.
type Scanner interface {
	Scan(dest ...any) error
}
