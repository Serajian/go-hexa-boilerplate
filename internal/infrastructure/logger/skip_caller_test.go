package logger

import "context"

// callWrapper lives in its own file so the test can tell its line from wrapInfo's.
func callWrapper(ctx context.Context, l *Logger) { wrapInfo(ctx, l) }
