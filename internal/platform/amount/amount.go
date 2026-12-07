package amount

import (
	"encoding/json"
	"errors"
	"strconv"
	"strings"
)

type Minor int64

const (
	Max        Minor = 999_999_999_999
	VATPercent int   = 19
)

var (
	ErrOutOfRange = errors.New("amount: out of range")
	ErrInvalid    = errors.New("amount: invalid")
)

func New(v int64) (Minor, error) {
	if v < 0 || v > int64(Max) {
		return 0, ErrOutOfRange
	}
	return Minor(v), nil
}

func Parse(s string) (Minor, error) {
	if len(s) == 0 || len(s) > 12 {
		return 0, ErrInvalid
	}
	
	v, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return 0, ErrInvalid
	}
	
	return New(v)
}

func (m Minor) Mul(quantity int) (Minor, error) {
	if quantity <= 0 {
		return 0, ErrInvalid
	}
	
	if Max/Minor(quantity) < m {
		return 0, ErrOutOfRange
	}
	
	return m * Minor(quantity), nil
}

func Sum(values ...Minor) (Minor, error) {
	var total Minor
	for _, v := range values {
		if Max-total < v {
			return 0, ErrOutOfRange
		}
		total += v
	}
	return total, nil
}

func VATIncluded(total Minor) (net, vat Minor) {
	net = (total*200 + 119) / 238
	vat = total - net
	return
}

func (m Minor) Format() string {
	v := int64(m)
	s := strconv.FormatInt(v, 10)
	
	if len(s) <= 3 {
		return "$" + s
	}
	
	var parts []string
	for len(s) > 3 {
		parts = append([]string{s[len(s)-3:]}, parts...)
		s = s[:len(s)-3]
	}
	if len(s) > 0 {
		parts = append([]string{s}, parts...)
	}
	
	return "$" + strings.Join(parts, ".")
}

func (m Minor) MarshalJSON() ([]byte, error) {
	return json.Marshal(int64(m))
}

func (m *Minor) UnmarshalJSON(data []byte) error {
	var v interface{}
	if err := json.Unmarshal(data, &v); err != nil {
		return err
	}
	
	switch val := v.(type) {
	case float64:
		if val != float64(int64(val)) {
			return ErrInvalid
		}
		if val < 0 || val > float64(Max) {
			return ErrOutOfRange
		}
		*m = Minor(int64(val))
		return nil
	default:
		return ErrInvalid
	}
}
