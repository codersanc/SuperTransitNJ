package njt

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
)

// errInvalidToken is a sentinel meaning the API rejected our token; callers renew.
var errInvalidToken = errors.New("njt: invalid token")

func isInvalidToken(err error) bool { return errors.Is(err, errInvalidToken) }

// apiError carries a non-200 HTTP response from an NJ Transit endpoint.
type apiError struct {
	status int
	body   string
}

func (e *apiError) Error() string {
	return fmt.Sprintf("njt: http %d: %s", e.status, truncate(e.body, 200))
}

// looksLikeInvalidToken detects NJ Transit's invalid/expired-token responses,
// which arrive as 200s with an error string rather than a distinct status code.
func looksLikeInvalidToken(body []byte) bool {
	s := strings.ToLower(string(body))
	return strings.Contains(s, "invalid token") ||
		strings.Contains(s, "token is invalid") ||
		strings.Contains(s, "not a valid token") ||
		strings.Contains(s, "expired token")
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}

// cloneValues returns a shallow copy so we can add a token without mutating the
// caller's url.Values.
func cloneValues(v url.Values) url.Values {
	out := make(url.Values, len(v)+1)
	for k, vs := range v {
		cp := make([]string, len(vs))
		copy(cp, vs)
		out[k] = cp
	}
	return out
}
