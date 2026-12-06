package middleware

// unmatchedRoute is the route label of a request no route matched, so stray
// URLs do not each become a metric series.
const unmatchedRoute = "unmatched"

// traceHeader carries the trace id on HTTP requests and responses; outbound
// calls send the same header (internal/infrastructure/traceid.HTTPHeader).
const traceHeader = "X-Trace-ID"
