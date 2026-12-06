// Package httpreq reads the requests of every version of the API, as httpres
// answers them. Handlers read a request body only through this package.
package httpreq

import (
	"encoding/json"
	"net/http"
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
