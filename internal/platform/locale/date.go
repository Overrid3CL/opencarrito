package locale

import "time"

const (
	DisplayDateLayout     = "02-01-2006"
	DisplayDateTimeLayout = "02-01-2006 15:04"
)

func FormatDisplayDate(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format(DisplayDateLayout)
}

func FormatDisplayDateTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format(DisplayDateTimeLayout)
}

// FormatDisplayDateRaw parses common stored date strings and returns dd-mm-yyyy.
func FormatDisplayDateRaw(raw string) string {
	if raw == "" {
		return ""
	}
	for _, layout := range []string{time.RFC3339, time.RFC3339Nano, "2006-01-02T15:04:05Z07:00", "2006-01-02"} {
		if t, err := time.Parse(layout, raw); err == nil {
			return FormatDisplayDate(t)
		}
	}
	return raw
}
