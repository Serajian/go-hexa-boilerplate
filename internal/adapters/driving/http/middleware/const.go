package middleware

// unmatchedRoute is the route label of a request no route matched, so stray
// URLs do not each become a metric series.
const unmatchedRoute = "unmatched"

// otherMethod is the method label of a request whose method HTTP does not
// define: a client may send any word, and each would become a metric series.
const otherMethod = "other"

// traceHeader carries the trace id on HTTP requests and responses; outbound
// calls send the same header (internal/infrastructure/traceid.HTTPHeader).
const traceHeader = "X-Trace-ID"

// forwardedHeader lists the addresses a request came through: each proxy adds,
// at the end, the one that called it.
const forwardedHeader = "X-Forwarded-For"
