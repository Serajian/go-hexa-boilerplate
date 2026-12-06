// Package httpreq reads the requests of every version of the API, as httpres
// answers them. Handlers read a body or an id only through this package.
package httpreq

import (
	"encoding/json"
	"net/http"
	"strconv"
)

// Decode reads the JSON body, of at most maxBody bytes, into dst and checks the
// fields it requires.
func Decode(w http.ResponseWriter, r *http.Request, dst interface{ Validate() error }) error {
	body := http.MaxBytesReader(w, r.Body, maxBody)
	if err := json.NewDecoder(body).Decode(dst); err != nil {
		return errInvalidBody.Wrap(err)
	}
	if err := dst.Validate(); err != nil {
		return errInvalidBody.Wrap(err)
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
