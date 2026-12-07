package industry

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"testing"
)

// The frontend validates the industry with a mirror of Codes()
// (web/lib/schemas/org.ts, INDUSTRY_CODES). This test fails when the two lists
// drift: a code added on one side only would make the form reject, or the server
// never offer, a registered industry.
func TestWebIndustryCodesMirrorTheRegistry(t *testing.T) {
	path := filepath.Join("..", "..", "..", "web", "lib", "schemas", "org.ts")
	src, err := os.ReadFile(path)
	if err != nil {
		t.Skipf("web/lib/schemas/org.ts not readable from this checkout: %v", err)
	}
	block := regexp.MustCompile(`INDUSTRY_CODES\s*=\s*\[([^\]]*)\]`).FindSubmatch(src)
	if block == nil {
		t.Fatal("INDUSTRY_CODES not found in web/lib/schemas/org.ts")
	}
	var web []string
	for _, m := range regexp.MustCompile(`'([^']+)'`).FindAllSubmatch(block[1], -1) {
		web = append(web, string(m[1]))
	}
	if !slices.Equal(web, Codes()) {
		t.Fatalf("INDUSTRY_CODES = %v, registry Codes() = %v", web, Codes())
	}
}
