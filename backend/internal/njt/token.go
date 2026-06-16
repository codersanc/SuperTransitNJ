package njt

import (
	"errors"
	"sync"
)

// ErrTokenQuotaExhausted is returned when a token refresh is needed but the daily
// token-generation cap (rail: 5/day) has been reached.
var ErrTokenQuotaExhausted = errors.New("njt: daily token generation quota exhausted")

// ErrNoCredentials is returned when a refresh is attempted without credentials.
var ErrNoCredentials = errors.New("njt: no credentials configured")

// TokenStore persists a token across restarts so we don't burn the scarce daily
// token-generation budget. A file- or DB-backed implementation can be supplied in
// production; the zero value (nil store) keeps the token in memory only.
type TokenStore interface {
	Load() (string, error)
	Save(token string) error
}

// tokenManager owns the current API token and refreshes it reactively. It is safe
// for concurrent use. Refresh is gated by the QuotaGuard so we never exceed the
// rail token cap.
type tokenManager struct {
	mu      sync.Mutex
	token   string
	creds   Credentials
	store   TokenStore
	guard   *QuotaGuard
	refresh func() (string, error) // performs the actual getToken/authenticate call
}

func newTokenManager(creds Credentials, store TokenStore, guard *QuotaGuard, refresh func() (string, error)) *tokenManager {
	tm := &tokenManager{creds: creds, store: store, guard: guard, refresh: refresh}
	if store != nil {
		if t, err := store.Load(); err == nil && t != "" {
			tm.token = t
		}
	}
	return tm
}

// current returns the cached token (possibly empty).
func (tm *tokenManager) current() string {
	tm.mu.Lock()
	defer tm.mu.Unlock()
	return tm.token
}

// ensure returns a usable token, generating one only if we don't already have a
// cached token. It does NOT proactively refresh — refresh happens via renew()
// after the API rejects a token, matching NJ Transit's reactive model.
func (tm *tokenManager) ensure(resource string) (string, error) {
	tm.mu.Lock()
	defer tm.mu.Unlock()
	if tm.token != "" {
		return tm.token, nil
	}
	return tm.generateLocked(resource)
}

// renew forces a new token (called after an invalid-token API response).
func (tm *tokenManager) renew(resource string) (string, error) {
	tm.mu.Lock()
	defer tm.mu.Unlock()
	return tm.generateLocked(resource)
}

// generateLocked performs a quota-checked token generation. Caller holds the lock.
func (tm *tokenManager) generateLocked(resource string) (string, error) {
	if tm.creds.Username == "" || tm.creds.Password == "" {
		return "", ErrNoCredentials
	}
	if tm.guard != nil && !tm.guard.Allow(resource) {
		return "", ErrTokenQuotaExhausted
	}
	t, err := tm.refresh()
	if err != nil {
		return "", err
	}
	tm.token = t
	if tm.store != nil {
		_ = tm.store.Save(t)
	}
	return t, nil
}
