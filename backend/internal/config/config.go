// Package config loads backend configuration from environment variables. NJ
// Transit credentials are never compiled into the app or committed — they are
// supplied here as secrets (see docs/OPEN-QUESTIONS.md Q2).
package config

import (
	"os"
	"strconv"
	"time"
)

// Config holds runtime settings for the backend.
type Config struct {
	Addr            string        // HTTP listen address, e.g. ":8080"
	UseTestEndpoint bool          // hit NJ Transit test hosts until prod creds land
	NJTUsername     string        // NJ Transit developer-portal username
	NJTPassword     string        // NJ Transit developer-portal password
	PollInterval    time.Duration // how often the poller refreshes cached data
	Stations        []string      // station IDs to poll for the MVP
}

// Load reads configuration from the environment, applying sensible defaults.
func Load() Config {
	return Config{
		Addr:            getenv("STNJ_ADDR", ":8080"),
		UseTestEndpoint: getbool("STNJ_USE_TEST_ENDPOINT", true),
		NJTUsername:     os.Getenv("STNJ_NJT_USERNAME"),
		NJTPassword:     os.Getenv("STNJ_NJT_PASSWORD"),
		PollInterval:    getduration("STNJ_POLL_INTERVAL", 30*time.Second),
		Stations:        getlist("STNJ_STATIONS", []string{"NY", "NWK", "HOB", "SEC"}),
	}
}

// HasCredentials reports whether live NJ Transit access is configured.
func (c Config) HasCredentials() bool {
	return c.NJTUsername != "" && c.NJTPassword != ""
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func getbool(key string, def bool) bool {
	if v := os.Getenv(key); v != "" {
		if b, err := strconv.ParseBool(v); err == nil {
			return b
		}
	}
	return def
}

func getduration(key string, def time.Duration) time.Duration {
	if v := os.Getenv(key); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return def
}

func getlist(key string, def []string) []string {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	var out []string
	start := 0
	for i := 0; i <= len(v); i++ {
		if i == len(v) || v[i] == ',' {
			if seg := trim(v[start:i]); seg != "" {
				out = append(out, seg)
			}
			start = i + 1
		}
	}
	if len(out) == 0 {
		return def
	}
	return out
}

func trim(s string) string {
	for len(s) > 0 && (s[0] == ' ' || s[0] == '\t') {
		s = s[1:]
	}
	for len(s) > 0 && (s[len(s)-1] == ' ' || s[len(s)-1] == '\t') {
		s = s[:len(s)-1]
	}
	return s
}
