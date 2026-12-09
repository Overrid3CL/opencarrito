package payment

import "net/url"

type sessionDTO struct {
	PaymentID   string `json:"payment_id"`
	RedirectURL string `json:"redirect_url"`
}

func toSession(p Payment) sessionDTO {
	return sessionDTO{PaymentID: p.ID, RedirectURL: p.RedirectURL}
}

func withOrderToken(raw, token string) (string, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return "", err
	}
	encoded := url.QueryEscape(token)
	if u.RawQuery == "" {
		u.RawQuery = "opencarrito_order=" + encoded
		return u.String(), nil
	}
	if containsParam(u.RawQuery, "opencarrito_order") {
		q := u.Query()
		q.Set("opencarrito_order", token)
		u.RawQuery = q.Encode()
		return u.String(), nil
	}
	u.RawQuery += "&opencarrito_order=" + encoded
	return u.String(), nil
}

func containsParam(raw, key string) bool {
	q, _ := url.ParseQuery(raw)
	_, ok := q[key]
	return ok
}
