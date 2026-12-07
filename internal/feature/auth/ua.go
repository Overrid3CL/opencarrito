package auth

import "strings"

// SummarizeUserAgent returns a short human-readable device/browser label.
func SummarizeUserAgent(ua string) string {
	ua = strings.TrimSpace(ua)
	if ua == "" {
		return "Dispositivo desconocido"
	}
	lower := strings.ToLower(ua)
	switch {
	case strings.Contains(lower, "edg/"):
		return "Microsoft Edge"
	case strings.Contains(lower, "chrome/") && !strings.Contains(lower, "chromium"):
		return "Google Chrome"
	case strings.Contains(lower, "firefox/"):
		return "Mozilla Firefox"
	case strings.Contains(lower, "safari/") && !strings.Contains(lower, "chrome"):
		return "Safari"
	case strings.Contains(lower, "iphone") || strings.Contains(lower, "ipad"):
		return "Apple iOS"
	case strings.Contains(lower, "android"):
		return "Android"
	}
	if len(ua) > 48 {
		return ua[:45] + "…"
	}
	return ua
}
