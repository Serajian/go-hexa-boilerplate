package scheduler

import "time"

const (
	jobTimeout  = 2 * time.Minute  // a single run is cancelled after this
	stopTimeout = 30 * time.Second // Stop waits this long for running jobs
)
