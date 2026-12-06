package httpreq

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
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
