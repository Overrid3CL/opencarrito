package clientip

import (
	"net/http"
	"testing"
)

func TestFrom(t *testing.T) {
	cases := []struct {
		name       string
		cfHeader   string
		xff        string
		remoteAddr string
		want       string
	}{
		{"cloudflare header wins", "203.0.113.7", "1.2.3.4", "10.0.0.1:5000", "203.0.113.7"},
		{"ignores spoofable xff", "", "9.9.9.9", "10.0.0.1:5000", "10.0.0.1"},
		{"remote addr without port", "", "", "10.0.0.1", "10.0.0.1"},
		{"trims cf header", "  203.0.113.7  ", "", "10.0.0.1:5000", "203.0.113.7"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := &http.Request{Header: http.Header{}, RemoteAddr: tc.remoteAddr}
			if tc.cfHeader != "" {
				r.Header.Set("CF-Connecting-IP", tc.cfHeader)
			}
			if tc.xff != "" {
				r.Header.Set("X-Forwarded-For", tc.xff)
			}
			if got := From(r); got != tc.want {
				t.Fatalf("From() = %q, want %q", got, tc.want)
			}
		})
	}
}
