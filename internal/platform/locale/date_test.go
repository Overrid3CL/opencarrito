package locale

import (
	"testing"
	"time"
)

func TestFormatDisplayDate(t *testing.T) {
	t.Parallel()
	got := FormatDisplayDate(time.Date(2026, 5, 23, 14, 30, 0, 0, time.UTC))
	if got != "23-05-2026" {
		t.Fatalf("FormatDisplayDate() = %q, want 23-05-2026", got)
	}
}

func TestFormatDisplayDateTime(t *testing.T) {
	t.Parallel()
	got := FormatDisplayDateTime(time.Date(2026, 5, 23, 14, 30, 0, 0, time.UTC))
	if got != "23-05-2026 14:30" {
		t.Fatalf("FormatDisplayDateTime() = %q, want 23-05-2026 14:30", got)
	}
}

func TestFormatDisplayDateRaw(t *testing.T) {
	t.Parallel()
	tests := []struct {
		in   string
		want string
	}{
		{"2026-05-23T10:00:00Z", "23-05-2026"},
		{"2026-05-23", "23-05-2026"},
		{"", ""},
		{"already-formatted", "already-formatted"},
	}
	for _, tc := range tests {
		if got := FormatDisplayDateRaw(tc.in); got != tc.want {
			t.Fatalf("FormatDisplayDateRaw(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}
