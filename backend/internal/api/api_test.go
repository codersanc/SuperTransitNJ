package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/codersanc/SuperTransitNJ/backend/internal/store"
	"github.com/codersanc/SuperTransitNJ/backend/internal/transit"
)

func TestHandleDepartures(t *testing.T) {
	st := store.NewMemoryStore(nil)
	tr := "5"
	st.PutDepartures("NY", []transit.Departure{{
		Mode:        transit.ModeRail,
		TripID:      "3850",
		Destination: "New York Penn",
		Track:       &tr,
		Status:      transit.StatusOnTime,
		Confidence:  transit.ConfidenceHigh,
	}})

	srv := NewServer(st)
	ts := httptest.NewServer(srv.Routes())
	defer ts.Close()

	// Missing station -> 400.
	resp, _ := http.Get(ts.URL + "/v1/departures")
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("no station: got %d, want 400", resp.StatusCode)
	}

	// Unknown station -> 404.
	resp, _ = http.Get(ts.URL + "/v1/departures?station=ZZZ")
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("unknown station: got %d, want 404", resp.StatusCode)
	}

	// Known station -> 200 with departures + disclaimer.
	resp, _ = http.Get(ts.URL + "/v1/departures?station=NY")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("known station: got %d, want 200", resp.StatusCode)
	}
	var payload struct {
		Station    string              `json:"station"`
		Departures []transit.Departure `json:"departures"`
		Disclaimer string              `json:"disclaimer"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if payload.Station != "NY" || len(payload.Departures) != 1 {
		t.Fatalf("unexpected payload: %+v", payload)
	}
	if payload.Disclaimer == "" {
		t.Error("response must include NJ Transit attribution disclaimer")
	}
}

func TestHandleHealth(t *testing.T) {
	srv := NewServer(store.NewMemoryStore(nil))
	ts := httptest.NewServer(srv.Routes())
	defer ts.Close()
	resp, _ := http.Get(ts.URL + "/healthz")
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("health: got %d, want 200", resp.StatusCode)
	}
}
