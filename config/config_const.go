package config

// ******* PATH *******

const (
	DefaultCFGPath string = "config.example.yaml"
)

// *******CONST in Main*******
type contextKey int

const (
	TraceIDKey contextKey = iota
)
