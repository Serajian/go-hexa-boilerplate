package config

// ******* PATH *******

const (
	// DefaultCFGPath default path for config file
	DefaultCFGPath string = "config.example.yaml"
)

// *******CONST in Main*******
type contextKey int

const (
	// TraceIDKey key for traceID
	TraceIDKey contextKey = iota
)
