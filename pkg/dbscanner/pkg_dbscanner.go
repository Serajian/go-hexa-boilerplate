package dbscanner

// scanner lets us use both *sql.Row and *sql.Rows in scanQuest.
type scanner interface {
	Scan(dest ...any) error
}
