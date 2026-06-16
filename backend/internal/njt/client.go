// Package njt provides clients for NJ Transit's official developer APIs:
// the RailData REST API and the BUSDV2 / GTFS-RT REST API.
//
// Endpoints, the token auth flow, and the daily caps were derived from NJ
// Transit's docs and the maintained open-source client libraries (jtarrio/raildata,
// errornil/njtransit, bamnet/njtapi) — see docs/OPEN-QUESTIONS.md Q3.
//
// Key constraints this package is built around:
//   - One shared backend credential serves all devices (rail allows only 5 token
//     generations/day, so the token is persisted and reused; refresh is reactive,
//     triggered by an invalid-token response, not a timer).
//   - QuotaGuard caps usage to stay under NJ Transit's per-credential limits.
package njt

import (
	"context"
	"net/http"
)

// HTTPDoer is the subset of *http.Client the clients depend on, so tests can
// inject canned responses without real network access.
type HTTPDoer interface {
	Do(req *http.Request) (*http.Response, error)
}

// Endpoints holds the base URLs for the NJ Transit APIs. Use Production() or
// Test() for the documented hosts.
type Endpoints struct {
	RailBase string // e.g. https://raildata.njtransit.com/api/TrainData
	BusBase  string // e.g. https://pcsdata.njtransit.com/api/BUSDV2
	GTFSBase string // e.g. https://pcsdata.njtransit.com/api/GTFS
}

// Production returns the live NJ Transit endpoints.
func Production() Endpoints {
	return Endpoints{
		RailBase: "https://raildata.njtransit.com/api/TrainData",
		BusBase:  "https://pcsdata.njtransit.com/api/BUSDV2",
		GTFSBase: "https://pcsdata.njtransit.com/api/GTFS",
	}
}

// Test returns the NJ Transit test endpoints, used until production credentials
// are issued (see docs/OPEN-QUESTIONS.md Q2).
func Test() Endpoints {
	return Endpoints{
		RailBase: "https://testraildata.njtransit.com/api/TrainData",
		BusBase:  "https://testpcsdata.njtransit.com/api/BUSDV2",
		GTFSBase: "https://testpcsdata.njtransit.com/api/GTFS",
	}
}

// Credentials are the single developer-portal username/password the backend uses.
type Credentials struct {
	Username string
	Password string
}

// contextWithDefault returns ctx or context.Background if ctx is nil.
func contextWithDefault(ctx context.Context) context.Context {
	if ctx == nil {
		return context.Background()
	}
	return ctx
}
