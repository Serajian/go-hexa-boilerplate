package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"testing"
)

// spyAdmitter admits every client and keeps the address of the last.
type spyAdmitter struct{ clientIP string }

func (s *spyAdmitter) Admit(_ context.Context, clientIP string) error {
	s.clientIP = clientIP
	return nil
}

// limited returns the address RateLimit counts a request under.
func limited(trusted []netip.Prefix, remoteAddr string, forwarded ...string) string {
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.RemoteAddr = remoteAddr
	for _, v := range forwarded {
		r.Header.Add("X-Forwarded-For", v)
	}
	spy := &spyAdmitter{}
	ok := func(http.ResponseWriter, *http.Request) {}
	route("/", ok, RateLimit(spy, trusted)).ServeHTTP(httptest.NewRecorder(), r)
	return spy.clientIP
}

// ours is the network of the proxies the tests trust.
var ours = []netip.Prefix{netip.MustParsePrefix("10.0.0.0/8")}

func TestRateLimitCountsTheClientBehindATrustedProxy(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		remoteAddr string
		forwarded  []string
		want       string
	}{
		"one proxy":              {"10.0.0.9:1", []string{"5.1.1.1"}, "5.1.1.1"},
		"two proxies":            {"10.0.0.9:1", []string{"5.1.1.1, 10.0.0.8"}, "5.1.1.1"},
		"IPv6 client":            {"10.0.0.9:1", []string{"2001:db8::1"}, "2001:db8::1"},
		"IPv4 proxy seen as v6":  {"[::ffff:10.0.0.9]:1", []string{"5.1.1.1"}, "5.1.1.1"},
		"address made up first":  {"10.0.0.9:1", []string{"9.9.9.9, 5.1.1.1, 10.0.0.8"}, "5.1.1.1"},
		"header made up first":   {"10.0.0.9:1", []string{"9.9.9.9", "5.1.1.1"}, "5.1.1.1"},
		"proxy made up first":    {"10.0.0.9:1", []string{"10.0.0.7, 5.1.1.1"}, "5.1.1.1"},
		"client on our network":  {"10.0.0.9:1", []string{"10.0.0.7"}, "10.0.0.7"},
		"nothing forwarded":      {"10.0.0.9:1", nil, "10.0.0.9"},
		"no address forwarded":   {"10.0.0.9:1", []string{"unknown"}, "10.0.0.9"},
		"no address in last hop": {"10.0.0.9:1", []string{"5.1.1.1, unknown"}, "10.0.0.9"},
		"empty last hop":         {"10.0.0.9:1", []string{"5.1.1.1,"}, "10.0.0.9"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if got := limited(ours, tc.remoteAddr, tc.forwarded...); got != tc.want {
				t.Errorf("a request from %s forwarded for %q counted under %q, want %q",
					tc.remoteAddr, tc.forwarded, got, tc.want)
			}
		})
	}
}

func TestRateLimitIgnoresWhatAnUntrustedClientSaysItsAddressIs(t *testing.T) {
	t.Parallel()
	for name, trusted := range map[string][]netip.Prefix{"one network": ours, "none": nil} {
		if got := limited(trusted, "5.1.1.1:1", "9.9.9.9"); got != "5.1.1.1" {
			t.Errorf("trusting %s, a request from 5.1.1.1 counted under %q", name, got)
		}
	}
}
