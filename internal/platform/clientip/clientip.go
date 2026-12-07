// Package clientip derives the real client IP for requests served behind
// Cloudflare and a reverse proxy (Coolify/Traefik).
package clientip

import (
	"net"
	"net/http"
	"strings"
)

// From returns the best-effort real client IP.
//
// Cloudflare sets CF-Connecting-IP to the true client IP and overwrites any
// client-supplied value, so when the origin only accepts traffic through
// Cloudflare it cannot be spoofed. We deliberately do NOT trust a raw
// X-Forwarded-For (a direct client can forge it). Without Cloudflare we fall
// back to the TCP peer (RemoteAddr), which is not spoofable — at worst it groups
// requests behind a shared proxy, a safe failure mode (API-09 / AC-RL-01).
//
// Lock the origin down to Cloudflare's IP ranges (Coolify network / Cloudflare
// Tunnel) so CF-Connecting-IP stays trustworthy.
func From(r *http.Request) string {
	if cf := strings.TrimSpace(r.Header.Get("CF-Connecting-IP")); cf != "" {
		return cf
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return strings.TrimSpace(r.RemoteAddr)
	}
	return host
}
