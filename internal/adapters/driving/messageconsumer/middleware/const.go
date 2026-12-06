package middleware

// traceHeader carries the trace id on Kafka messages; the producer writes the
// same header (internal/infrastructure/traceid.KafkaHeader).
const traceHeader = "trace_id"
