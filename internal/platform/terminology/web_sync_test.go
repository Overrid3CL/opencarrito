package terminology

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

// The frontend keeps a mirror of DefaultLabels (web/lib/terminology.ts,
// DEFAULT_TERMS) as the fallback for pages without an organization. This test
// fails when the two drift: a key or a value changed on one side only.
func TestWebDefaultTermsMirrorDefaultLabels(t *testing.T) {
	path := filepath.Join("..", "..", "..", "web", "lib", "terminology.ts")
	src, err := os.ReadFile(path)
	if err != nil {
		t.Skipf("web/lib/terminology.ts not readable from this checkout: %v", err)
	}
	entry := regexp.MustCompile(`(?m)^\s*'([^']+)':\s*'([^']*)',\s*$`)
	web := map[string]string{}
	for _, m := range entry.FindAllStringSubmatch(string(src), -1) {
		web[m[1]] = m[2]
	}
	for k, want := range DefaultLabels {
		got, ok := web[k]
		if !ok {
			t.Errorf("DEFAULT_TERMS (web/lib/terminology.ts) is missing key %q", k)
			continue
		}
		if got != want {
			t.Errorf("DEFAULT_TERMS[%q] = %q, but DefaultLabels says %q", k, got, want)
		}
	}
	for k := range web {
		if _, ok := DefaultLabels[k]; !ok {
			t.Errorf("DEFAULT_TERMS has key %q that Go does not declare", k)
		}
	}
}
