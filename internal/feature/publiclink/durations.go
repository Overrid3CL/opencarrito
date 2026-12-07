package publiclink

import "time"

// DurationOption is one of the bounded lifetimes a creator can choose.
type DurationOption struct {
	Key      string
	Label    string
	Duration time.Duration
	days     int
}

// allDurations lists every lifetime ever offered, shortest first. The creator
// can never pick anything else, and the configured maximum trims the list.
var allDurations = []DurationOption{
	{Key: "1d", Label: "1 día", Duration: 24 * time.Hour, days: 1},
	{Key: "7d", Label: "7 días", Duration: 7 * 24 * time.Hour, days: 7},
	{Key: "30d", Label: "30 días", Duration: 30 * 24 * time.Hour, days: 30},
	{Key: "90d", Label: "90 días", Duration: 90 * 24 * time.Hour, days: 90},
}

// DefaultDurationKey is preselected in the UI when allowed by the maximum.
const DefaultDurationKey = "7d"

// DurationOptions returns the options whose length does not exceed maxDays
// (always at least the shortest one).
func DurationOptions(maxDays int) []DurationOption {
	out := make([]DurationOption, 0, len(allDurations))
	for _, d := range allDurations {
		if d.days <= maxDays || len(out) == 0 {
			out = append(out, d)
		}
	}
	return out
}

// ParseDuration resolves a duration key against the allowed options.
func ParseDuration(key string, maxDays int) (time.Duration, error) {
	for _, d := range DurationOptions(maxDays) {
		if d.Key == key {
			return d.Duration, nil
		}
	}
	return 0, ErrInvalidDuration
}

// DefaultDuration returns the preselected key: DefaultDurationKey when allowed,
// else the longest allowed option.
func DefaultDuration(maxDays int) string {
	opts := DurationOptions(maxDays)
	for _, o := range opts {
		if o.Key == DefaultDurationKey {
			return o.Key
		}
	}
	return opts[len(opts)-1].Key
}
