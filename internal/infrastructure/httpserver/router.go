package httpserver

import (
	"crypto/subtle"
	"fmt"
	"html/template"
	"net/http"
	"path/filepath"

	_ "github.com/Serajian/go-hexa-boilerplate/docs" // registers the generated Swagger spec

	httpSwagger "github.com/swaggo/http-swagger/v2"
)

// NewRouter returns the router the driving HTTP adapter registers its routes
// on; hand it to New to serve it. Patterns are "METHOD /path/{name}".
func NewRouter() *http.ServeMux {
	return http.NewServeMux()
}

// Templates loads the HTML templates of the web pages.
func Templates() (*template.Template, error) {
	files, err := filepath.Glob(templatesGlob)
	if err != nil {
		return nil, fmt.Errorf("httpserver: templates %q: %w", templatesGlob, err)
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("httpserver: no template matches %q", templatesGlob)
	}
	t, err := template.ParseFiles(files...)
	if err != nil {
		return nil, fmt.Errorf("httpserver: parse templates: %w", err)
	}
	return t, nil
}

// Docs serves the Swagger UI and spec behind basic auth. Mount it on a pattern
// ending in a slash, such as "GET /api/swagger/".
func Docs(password string) http.Handler {
	ui := httpSwagger.Handler()
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, pass, ok := r.BasicAuth()
		if !ok || !equal(user, docsUser) || !equal(pass, password) {
			w.Header().Set("WWW-Authenticate", `Basic realm="docs"`)
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		ui.ServeHTTP(w, r)
	})
}

// equal compares in constant time, so the time taken does not reveal the secret.
func equal(a, b string) bool { return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1 }
