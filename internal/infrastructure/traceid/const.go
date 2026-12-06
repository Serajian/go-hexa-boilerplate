package traceid

const (
	// HTTPHeader carries the trace id on HTTP requests and responses.
	HTTPHeader = "X-Trace-ID"
	// KafkaHeader carries the trace id on Kafka messages.
	KafkaHeader = "trace_id"

	maxLen = 128 // longest trace id accepted from outside
)
