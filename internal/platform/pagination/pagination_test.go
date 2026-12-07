package pagination

import "testing"

func TestParsePage(t *testing.T) {
	cases := []struct {
		raw  string
		want int
	}{
		{"", 1},
		{"0", 1},
		{"-1", 1},
		{"abc", 1},
		{"1", 1},
		{"5", 5},
		{"100", 100},
	}
	for _, tc := range cases {
		got := ParsePage(tc.raw)
		if got != tc.want {
			t.Errorf("ParsePage(%q) = %d, want %d", tc.raw, got, tc.want)
		}
	}
}

func TestParsePageSize(t *testing.T) {
	cases := []struct {
		raw  string
		want int
	}{
		{"", DefaultPageSize},
		{"0", DefaultPageSize},
		{"abc", DefaultPageSize},
		{"10", 10},
		{"25", 25},
		{"50", 50},
		{"100", 100},
		{"15", DefaultPageSize},  // not in AllowedPageSizes → default
		{"200", DefaultPageSize}, // not in AllowedPageSizes → default
	}
	for _, tc := range cases {
		got := ParsePageSize(tc.raw)
		if got != tc.want {
			t.Errorf("ParsePageSize(%q) = %d, want %d", tc.raw, got, tc.want)
		}
	}
}
