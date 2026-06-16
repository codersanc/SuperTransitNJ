package transit

import "time"

// Alert is a normalized service alert (from the GTFS-RT alerts feed), filtered
// rider-side to the lines a user follows.
type Alert struct {
	ID          string    `json:"id"`
	Mode        Mode      `json:"mode"`
	Lines       []string  `json:"lines"`
	Header      string    `json:"header"`
	Description string    `json:"description"`
	Severity    string    `json:"severity"`
	UpdatedAt   time.Time `json:"updatedAt"`
}
