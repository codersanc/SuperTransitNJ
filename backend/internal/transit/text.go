package transit

import "strings"

// normalizeText lowercases and trims feed text for status comparison.
func normalizeText(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}
