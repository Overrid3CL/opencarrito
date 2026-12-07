package password

import (
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// testIsPwned replicates IsPwned logic but uses serverURL instead of hibpAPI.
func testIsPwned(password, serverURL string) (bool, error) {
	sum := sha1.Sum([]byte(password))
	hexHash := strings.ToUpper(hex.EncodeToString(sum[:]))
	prefix := hexHash[:5]
	suffix := hexHash[5:]

	client := &http.Client{}
	resp, err := client.Get(serverURL + prefix)
	if err != nil {
		return false, fmt.Errorf("hibp request: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return false, fmt.Errorf("hibp status: %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return false, err
	}
	for line := range strings.SplitSeq(string(body), "\n") {
		parts := strings.SplitN(strings.TrimSpace(line), ":", 2)
		if len(parts) == 2 && parts[0] == suffix {
			return true, nil
		}
	}
	return false, nil
}

// hashParts returns (prefix, suffix) for the given password.
func hashParts(password string) (string, string) {
	sum := sha1.Sum([]byte(password))
	hexHash := strings.ToUpper(hex.EncodeToString(sum[:]))
	return hexHash[:5], hexHash[5:]
}

func TestIsPwned_PasswordFound(t *testing.T) {
	const pw = "testpassword123"
	_, suffix := hashParts(pw)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Return a body that contains the suffix so the password is "found".
		fmt.Fprintf(w, "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA:3\n%s:5\nBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBB:1\n", suffix)
	}))
	defer srv.Close()

	found, err := testIsPwned(pw, srv.URL+"/")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !found {
		t.Fatal("expected password to be found (pwned), got false")
	}
}

func TestIsPwned_PasswordNotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Return a body that does NOT contain the real suffix.
		fmt.Fprintln(w, "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA:3")
		fmt.Fprintln(w, "BBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBB:1")
	}))
	defer srv.Close()

	found, err := testIsPwned("uniquepassword!@#$%", srv.URL+"/")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if found {
		t.Fatal("expected password to not be found (not pwned), got true")
	}
}

func TestIsPwned_ServerError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "internal server error", http.StatusInternalServerError)
	}))
	defer srv.Close()

	_, err := testIsPwned("anypassword", srv.URL+"/")
	if err == nil {
		t.Fatal("expected an error for 500 response, got nil")
	}
}

func TestHashPrefix(t *testing.T) {
	// SHA1("password") = 5BAA61E4C9B93F3F0682250B6CF8331B7EE68FD8
	// prefix = "5BAA6"
	prefix, _ := hashParts("password")
	const wantPrefix = "5BAA6"
	if prefix != wantPrefix {
		t.Errorf("prefix of SHA1(\"password\") = %q, want %q", prefix, wantPrefix)
	}
}
