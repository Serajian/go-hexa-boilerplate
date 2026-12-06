// Package httpreq reads the requests of every version of the API, as httpres
// answers them. Handlers read a body, an id or the part of a list to answer only
// through this package.
package httpreq

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
)

// Decode reads the JSON body, of at most maxBody bytes, into dst and checks the
// fields it requires. What Validate says is missing, the client is told.
func Decode(w http.ResponseWriter, r *http.Request, dst interface{ Validate() error }) error {
	body := http.MaxBytesReader(w, r.Body, maxBody)
	if err := json.NewDecoder(body).Decode(dst); err != nil {
		return errInvalidBody.Wrap(err)
	}
	if err := dst.Validate(); err != nil {
		return errInvalidBody.WithMessage(errInvalidBody.Message() + ": " + err.Error())
	}
	return nil
}

// ID reads the {id} in the URL of the route.
func ID(r *http.Request) (int, error) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		return 0, errInvalidID.Wrap(err)
	}
	return id, nil
}

// Page reads which page of a list the query string asks for: ?page=2&size=20.
// One that is not given is 0, for which the core has a default.
func Page(r *http.Request) (number, size int, err error) {
	query := r.URL.Query()
	if number, err = integer(query, "page"); err != nil {
		return 0, 0, err
	}
	if size, err = integer(query, "size"); err != nil {
		return 0, 0, err
	}
	return number, size, nil
}

// Cursor reads which run of a list the query string asks for:
// ?after=<cursor>&size=20. Without a cursor it starts at the beginning; a size
// that is not given is 0, for which the core has a default.
func Cursor(r *http.Request) (after string, size int, err error) {
	query := r.URL.Query()
	if size, err = integer(query, "size"); err != nil {
		return "", 0, err
	}
	return query.Get("after"), size, nil
}

// integer reads the integer called name in query, 0 when it is not given.
func integer(query url.Values, name string) (int, error) {
	value := query.Get(name)
	if value == "" {
		return 0, nil
	}
	n, err := strconv.Atoi(value)
	if err != nil {
		return 0, errInvalidQuery.Wrap(err)
	}
	return n, nil
}
