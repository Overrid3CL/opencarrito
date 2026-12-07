package authctx

import "testing"

func TestNormalizePlatformRole(t *testing.T) {
	for in, want := range map[string]string{"": RoleUser, "user": RoleUser, " Admin ": RoleAdmin, "ADMIN": RoleAdmin} {
		got, err := NormalizePlatformRole(in)
		if err != nil || got != want {
			t.Errorf("NormalizePlatformRole(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	for _, bad := range []string{"owner", "root", "admin;", "superuser"} {
		if _, err := NormalizePlatformRole(bad); err == nil {
			t.Errorf("NormalizePlatformRole(%q) should fail", bad)
		}
	}
}
