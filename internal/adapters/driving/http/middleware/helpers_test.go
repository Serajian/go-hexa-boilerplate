package middleware

import (
	"net/http"
	"net/http/httptest"
)

// route serves h on pattern behind mws, chained the way Register chains them:
// the first one outermost.
func route(pattern string, h http.HandlerFunc, mws ...Middleware) *http.ServeMux {
	var next http.Handler = h
	for i := len(mws) - 1; i >= 0; i-- {
		next = mws[i](next)
	}
	mux := http.NewServeMux()
	mux.Handle(pattern, next)
	return mux
}

func get(h http.Handler, path string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
	return w
}
