package logger

// callerSkip is how many frames zerolog skips to reach the caller of
// Logger.Info and friends: Msg, emit and the level method itself.
const callerSkip = 4

// traceIDField is the field that carries the trace id of the context.
const traceIDField = "trace_id"
