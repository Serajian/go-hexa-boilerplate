package middleware

import (
	"context"
	"net/http"
	"net/netip"
	"slices"
	"strings"

	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driving/http/httpres"
)

// admitter is the use case method this middleware calls.
type admitter interface {
	Admit(ctx context.Context, clientIP string) error
}

// RateLimit rejects a request the rate-limit use case does not admit. trusted
// are the networks of the proxies in front of the app.
func RateLimit(uc admitter, trusted []netip.Prefix) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if err := uc.Admit(r.Context(), clientIP(r, trusted)); err != nil {
				httpres.Err(w, r, err)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// clientIP is the address the request came from: the one that connected or, as
// long as that is a trusted proxy, the one the proxy says called it. Any client
// can write the header too, so it is read from the end, where the proxies add to
// it, and no further than the first address that is not a trusted proxy.
func clientIP(r *http.Request, trusted []netip.Prefix) string {
	remote, err := netip.ParseAddrPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	ip := remote.Addr().Unmap()
	isProxy := func(network netip.Prefix) bool { return network.Contains(ip) }

	forwarded := strings.Join(r.Header.Values(forwardedHeader), ",")
	for slices.ContainsFunc(trusted, isProxy) {
		comma := strings.LastIndexByte(forwarded, ',')
		caller, err := netip.ParseAddr(strings.TrimSpace(forwarded[comma+1:]))
		if err != nil {
			break
		}
		ip, forwarded = caller.Unmap(), forwarded[:max(comma, 0)]
	}
	return ip.String()
}
