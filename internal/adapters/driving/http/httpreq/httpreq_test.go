package httpreq

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Serajian/go-hexa-boilerplate/internal/errs"
)

// payload is a request body with one required field.
type payload struct {
	Name string `json:"name"`
}

func (p *payload) Validate() error {
	if p.Name == "" {
		return errors.New("name is required")
	}
	return nil
}

// countingReader counts the bytes read from it.
type countingReader struct {
	io.Reader
	read int
}

func (c *countingReader) Read(p []byte) (int, error) {
	n, err := c.Reader.Read(p)
	c.read += n
	return n, err
}

// bodyOf is a valid body of size bytes: JSON after spaces.
func bodyOf(size int) *countingReader {
	const valid = `{"name":"cup"}`
	return &countingReader{Reader: strings.NewReader(strings.Repeat(" ", size-len(valid)) + valid)}
}

// decode hands Decode a request with that body.
func decode(body io.Reader) (payload, error) {
	var p payload
	r := httptest.NewRequest(http.MethodPost, "/", body)
	err := Decode(httptest.NewRecorder(), r, &p)
	return p, err
}

func TestDecodeRejectsABodyOverTheLimitWithoutReadingItAll(t *testing.T) {
	t.Parallel()
	body := bodyOf(4 * maxBody)

	_, err := decode(body)

	if !errors.Is(err, errInvalidBody) {
		t.Errorf("Decode = %v, want %v", err, errInvalidBody)
	}
	// one byte over the limit is what tells the body is too long
	if body.read > maxBody+1 {
		t.Errorf("read %d bytes of the body, want at most %d", body.read, maxBody+1)
	}
}

func TestDecodeAcceptsABodyOfTheLimit(t *testing.T) {
	t.Parallel()

	got, err := decode(bodyOf(maxBody))

	if err != nil || got.Name != "cup" {
		t.Errorf("Decode = %+v, %v, want the name cup", got, err)
	}
}

func TestDecodeRejectsABodyThatIsNotValid(t *testing.T) {
	t.Parallel()
	for name, body := range map[string]string{
		"empty":           "",
		"not JSON":        "name=cup",
		"wrong type":      `{"name":7}`,
		"a field missing": `{}`,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			_, err := decode(strings.NewReader(body))

			if !errors.Is(err, errInvalidBody) {
				t.Errorf("Decode(%q) = %v, want %v", body, err, errInvalidBody)
			}
		})
	}
}

func TestDecodeTellsTheClientWhichFieldIsMissing(t *testing.T) {
	t.Parallel()

	_, err := decode(strings.NewReader(`{}`))

	if e, ok := errs.As(err); !ok || !strings.Contains(e.Message(), "name is required") {
		t.Errorf("Decode = %v, want a message for the client that says: name is required", err)
	}
}

// requestFor is a request whose route has id as its {id}.
func requestFor(id string) *http.Request {
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.SetPathValue("id", id)
	return r
}

func TestIDReturnsTheIDInTheURL(t *testing.T) {
	t.Parallel()

	got, err := ID(requestFor("5"))

	if err != nil || got != 5 {
		t.Errorf("ID = %d, %v, want 5", got, err)
	}
}

func TestIDRejectsWhatIsNotAnInteger(t *testing.T) {
	t.Parallel()
	for _, id := range []string{"", "abc", "5x", "5.0", " 5", "99999999999999999999"} {
		if got, err := ID(requestFor(id)); !errors.Is(err, errInvalidID) {
			t.Errorf("ID of %q = %d, %v, want %v", id, got, err, errInvalidID)
		}
	}
}

// requestWith is a request with that query string.
func requestWith(query string) *http.Request {
	return httptest.NewRequest(http.MethodGet, "/?"+query, nil)
}

func TestPageReturnsTheNumberAndSizeInTheQuery(t *testing.T) {
	t.Parallel()
	for query, want := range map[string][2]int{
		"page=2&size=10": {2, 10},
		"page=2":         {2, 0},
		"size=10":        {0, 10},
		"":               {0, 0},
		"page=&size=":    {0, 0},
	} {
		number, size, err := Page(requestWith(query))

		if got := [2]int{number, size}; err != nil || got != want {
			t.Errorf("Page of %q = %v, %v, want %v", query, got, err, want)
		}
	}
}

func TestPageRejectsWhatIsNotAnInteger(t *testing.T) {
	t.Parallel()
	for _, query := range []string{
		"page=two", "size=ten", "page=2&size=1.5", "page=2x", "page=99999999999999999999",
	} {
		if number, size, err := Page(requestWith(query)); !errors.Is(err, errInvalidQuery) {
			t.Errorf("Page of %q = %d, %d, %v, want %v", query, number, size, err, errInvalidQuery)
		}
	}
}

func TestCursorReturnsTheCursorAndSizeInTheQuery(t *testing.T) {
	t.Parallel()

	after, size, err := Cursor(requestWith("after=eyJpZCI6Mn0&size=10"))

	if after != "eyJpZCI6Mn0" || size != 10 || err != nil {
		t.Errorf("Cursor = %q, %d, %v, want eyJpZCI6Mn0 and 10", after, size, err)
	}
}

func TestCursorStartsAtTheBeginningWithoutACursor(t *testing.T) {
	t.Parallel()

	after, size, err := Cursor(requestWith(""))

	if after != "" || size != 0 || err != nil {
		t.Errorf("Cursor = %q, %d, %v, want no cursor and no size", after, size, err)
	}
}

func TestCursorRejectsASizeThatIsNotAnInteger(t *testing.T) {
	t.Parallel()

	if _, size, err := Cursor(requestWith("size=ten")); !errors.Is(err, errInvalidQuery) {
		t.Errorf("Cursor = size %d, %v, want %v", size, err, errInvalidQuery)
	}
}
