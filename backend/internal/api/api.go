// Package api exposes SuperTransitNJ's rider-facing JSON HTTP API. The iOS app
// talks only to this service — never directly to NJ Transit — so credentials and
// rate limits stay server-side (see docs/PLAN.md §7).
package api

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/codersanc/SuperTransitNJ/backend/internal/store"
)

// dataDisclaimer is required by NJ Transit's developer terms and is attached to
// every data response (see docs/OPEN-QUESTIONS.md Q1).
const dataDisclaimer = "Data provided by NJ TRANSIT, which is the sole owner of the Data. " +
	"This app is not endorsed by, and is independent of, NJ TRANSIT."

// Server wires the HTTP handlers to the cache store.
type Server struct {
	store store.Store
}

// NewServer builds the API server.
func NewServer(s store.Store) *Server {
	return &Server{store: s}
}

// Routes returns the configured HTTP handler.
func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.handleHealth)
	mux.HandleFunc("GET /v1/departures", s.handleDepartures)
	mux.HandleFunc("GET /v1/alerts", s.handleAlerts)
	return mux
}

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"status": "ok",
		"time":   time.Now().UTC(),
	})
}

// handleDepartures serves cached, reconciled departures for ?station=<id>.
func (s *Server) handleDepartures(w http.ResponseWriter, r *http.Request) {
	station := r.URL.Query().Get("station")
	if station == "" {
		writeError(w, http.StatusBadRequest, "missing required query param: station")
		return
	}
	snap, ok := s.store.GetDepartures(station)
	if !ok {
		writeError(w, http.StatusNotFound, "no cached departures for station")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"station":    snap.Station,
		"fetchedAt":  snap.FetchedAt,
		"departures": snap.Departures,
		"disclaimer": dataDisclaimer,
	})
}

// handleAlerts serves cached service alerts.
func (s *Server) handleAlerts(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"alerts":     s.store.GetAlerts(),
		"disclaimer": dataDisclaimer,
	})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
