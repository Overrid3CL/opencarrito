package config

import "testing"

func TestLoadPublicLinkConfig(t *testing.T) {
	cases := map[string]int{
		"":    DefaultPublicLinkMaxDays,
		"7":   7,
		"90":  90,
		"0":   DefaultPublicLinkMaxDays,
		"-3":  DefaultPublicLinkMaxDays,
		"abc": DefaultPublicLinkMaxDays,
	}
	for env, want := range cases {
		t.Setenv("PUBLIC_LINK_MAX_DAYS", env)
		if got := loadPublicLinkConfig().MaxDays; got != want {
			t.Errorf("PUBLIC_LINK_MAX_DAYS=%q: got %d, want %d", env, got, want)
		}
	}
}
