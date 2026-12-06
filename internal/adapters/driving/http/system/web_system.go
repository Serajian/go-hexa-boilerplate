package system

import (
	"bytes"
	"io"
	"net/http"

	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driving/http/httpres"
)

// pages is what this handler needs from the templates infrastructure loaded.
type pages interface {
	ExecuteTemplate(w io.Writer, name string, data any) error
}

type WebHandler struct {
	pages pages
}

func NewWebHandler(p pages) *WebHandler {
	return &WebHandler{pages: p}
}

// RegisterRoutes hands each route to handle, which mounts it under its group.
func (h *WebHandler) RegisterRoutes(handle func(method, path string, h http.HandlerFunc)) {
	handle(http.MethodGet, "/web/a", h.Welcome)
}

func (h *WebHandler) Welcome(w http.ResponseWriter, r *http.Request) {
	var page bytes.Buffer // rendered whole first, so a template error can still answer 500
	err := h.pages.ExecuteTemplate(&page, "index.html", map[string]string{
		"title":   "Welcome",
		"message": "Welcome to the web API",
	})
	if err != nil {
		httpres.Err(w, r, errPage.Wrap(err))
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = page.WriteTo(w) // a write error is a client that hung up
}
