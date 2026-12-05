package middleware

// unmatchedRoute is the route label of a request no route matched, so stray
// URLs do not each become a metric series.
const unmatchedRoute = "unmatched"
