package password

import (
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const hibpAPI = "https://api.pwnedpasswords.com/range/"

// IsPwned checks the password against Have I Been Pwned (k-anonymity).
func IsPwned(password string) (bool, error) {
	sum := sha1.Sum([]byte(password))
	hexHash := strings.ToUpper(hex.EncodeToString(sum[:]))
	prefix := hexHash[:5]
	suffix := hexHash[5:]

	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get(hibpAPI + prefix)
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
