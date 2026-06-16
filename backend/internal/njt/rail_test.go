package njt

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
)

// mockDoer returns scripted responses based on the request path and posted form.
type mockDoer struct {
	handler func(path string, form string) (status int, body string)
	calls   int
}

func (m *mockDoer) Do(req *http.Request) (*http.Response, error) {
	m.calls++
	var form string
	if req.Body != nil {
		b, _ := io.ReadAll(req.Body)
		form = string(b)
	}
	status, body := m.handler(req.URL.Path, form)
	return &http.Response{
		StatusCode: status,
		Body:       io.NopCloser(strings.NewReader(body)),
		Header:     make(http.Header),
	}, nil
}

func TestRailClient_ReactiveTokenRefresh(t *testing.T) {
	validItems := `{"ITEMS":[{"TRAIN_ID":"3850","LINE":"NEC","DESTINATION":"New York","TRACK":"5","STATUS":"ON TIME","SCHED_DEP_DATE":"16-Jun-2026 08:10:00 AM","SEC_LATE":"0"}]}`

	tokenCalls := 0
	scheduleCalls := 0
	doer := &mockDoer{handler: func(path, form string) (int, string) {
		switch {
		case strings.HasSuffix(path, "/getToken"):
			tokenCalls++
			if tokenCalls == 1 {
				return 200, `{"Authenticated":"true","UserToken":"tok1"}`
			}
			return 200, `{"Authenticated":"true","UserToken":"tok2"}`
		case strings.HasSuffix(path, "/getTrainScheduleX"):
			scheduleCalls++
			// First attempt (with tok1) is rejected as an invalid token.
			if strings.Contains(form, "token=tok1") {
				return 200, `{"error":"Invalid token"}`
			}
			return 200, validItems
		default:
			return 404, "not found"
		}
	}}

	guard := NewQuotaGuard(DefaultLimits(), nil, nil)
	c := NewRailClient(doer, Test(), Credentials{Username: "u", Password: "p"}, nil, guard)

	deps, err := c.StationDepartures(context.Background(), "NY")
	if err != nil {
		t.Fatalf("StationDepartures: %v", err)
	}
	if len(deps) != 1 {
		t.Fatalf("got %d departures, want 1", len(deps))
	}
	if deps[0].TripID != "3850" || deps[0].Track == nil || *deps[0].Track != "5" {
		t.Fatalf("unexpected departure: %+v", deps[0])
	}
	if tokenCalls != 2 {
		t.Errorf("token generated %d times, want 2 (initial + reactive refresh)", tokenCalls)
	}
	if scheduleCalls != 2 {
		t.Errorf("schedule called %d times, want 2 (reject + retry)", scheduleCalls)
	}
	// We used 2 of the 5 daily token generations.
	if rem := guard.Remaining(ResourceRailToken); rem != 3 {
		t.Errorf("token quota remaining = %d, want 3", rem)
	}
}

func TestRailClient_NoCredentials(t *testing.T) {
	doer := &mockDoer{handler: func(string, string) (int, string) { return 200, "{}" }}
	c := NewRailClient(doer, Test(), Credentials{}, nil, nil)
	if _, err := c.StationDepartures(context.Background(), "NY"); err == nil {
		t.Fatal("expected error without credentials")
	}
}
