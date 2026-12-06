package httpserver

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func docsRequest(user, password string) *httptest.ResponseRecorder {
	mux := NewRouter()
	mux.Handle("GET /swagger/", Docs("secret"))
	req := httptest.NewRequest(http.MethodGet, "/swagger/doc.json", nil)
	if user != "" {
		req.SetBasicAuth(user, password)
	}
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	return w
}

func TestDocsRefusesARequestWithoutTheRightPassword(t *testing.T) {
	t.Parallel()
	for _, cred := range [][2]string{{"", ""}, {docsUser, "wrong"}, {"guest", "secret"}} {
		w := docsRequest(cred[0], cred[1])
		if w.Code != http.StatusUnauthorized || w.Body.Len() != 0 {
			t.Errorf("credentials %q: status %d body %q, want 401 and no spec",
				cred, w.Code, w.Body.String())
		}
	}
}

func TestDocsServesTheGeneratedSpecWithTheRightPassword(t *testing.T) {
	t.Parallel()
	w := docsRequest(docsUser, "secret")

	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"swagger"`) {
		t.Errorf("status %d body %.80q, want 200 and the generated spec", w.Code, w.Body.String())
	}
}

func TestTemplatesFailsWhenNoTemplateMatches(t *testing.T) {
	t.Chdir(t.TempDir()) // no public/templates here

	if _, err := Templates(); err == nil {
		t.Error("Templates returned no error, want one that fails the start-up")
	}
}

func TestTemplatesLoadsTheTemplatesUnderTheWorkingDirectory(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	if err := os.MkdirAll(filepath.Join(dir, "public", "templates"), 0o750); err != nil {
		t.Fatal(err)
	}
	page := filepath.Join(dir, "public", "templates", "page.html")
	if err := os.WriteFile(page, []byte("<p>{{.}}</p>"), 0o600); err != nil {
		t.Fatal(err)
	}

	tmpl, err := Templates()
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := tmpl.ExecuteTemplate(&out, "page.html", "<hi>"); err != nil {
		t.Fatal(err)
	}

	if out.String() != "<p>&lt;hi&gt;</p>" {
		t.Errorf("rendered %q, want the template with its data escaped", out.String())
	}
}
