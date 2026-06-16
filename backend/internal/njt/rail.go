package njt

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/codersanc/SuperTransitNJ/backend/internal/transit"
)

// RailClient talks to NJ Transit's RailData REST API
// (https://raildata.njtransit.com/api/TrainData).
type RailClient struct {
	doer  HTTPDoer
	ep    Endpoints
	tm    *tokenManager
	guard *QuotaGuard
}

// NewRailClient builds a rail client. A nil doer defaults to http.DefaultClient;
// a nil guard disables quota enforcement (tests).
func NewRailClient(doer HTTPDoer, ep Endpoints, creds Credentials, store TokenStore, guard *QuotaGuard) *RailClient {
	if doer == nil {
		doer = http.DefaultClient
	}
	c := &RailClient{doer: doer, ep: ep, guard: guard}
	c.tm = newTokenManager(creds, store, guard, c.fetchToken)
	return c
}

// railTokenResponse is the getToken payload.
type railTokenResponse struct {
	Authenticated string `json:"Authenticated"`
	UserToken     string `json:"UserToken"`
}

// fetchToken performs the getToken call. It is invoked by the token manager,
// which has already reserved quota.
func (c *RailClient) fetchToken() (string, error) {
	form := url.Values{
		"username": {c.tm.creds.Username},
		"password": {c.tm.creds.Password},
	}
	body, err := c.post(context.Background(), "getToken", form, "")
	if err != nil {
		return "", err
	}
	var tr railTokenResponse
	if err := json.Unmarshal(body, &tr); err != nil {
		return "", fmt.Errorf("njt rail: decode token: %w", err)
	}
	if !strings.EqualFold(tr.Authenticated, "true") || tr.UserToken == "" {
		return "", fmt.Errorf("njt rail: authentication failed")
	}
	return tr.UserToken, nil
}

// railDVItem mirrors the relevant fields of a getTrainScheduleX (DepartureVision)
// record. NJ Transit marks most real-time fields optional, so we treat absent or
// blank values as "unknown" rather than guessing.
type railDVItem struct {
	TrainID     string `json:"TRAIN_ID"`
	Line        string `json:"LINE"`
	Destination string `json:"DESTINATION"`
	Track       string `json:"TRACK"`
	Status      string `json:"STATUS"`
	SchedDep    string `json:"SCHED_DEP_DATE"`
	SecLate     string `json:"SEC_LATE"`
}

type railDVResponse struct {
	Items []railDVItem `json:"ITEMS"`
}

// schedDepLayout is NJ Transit's DepartureVision timestamp format.
const schedDepLayout = "02-Jan-2006 03:04:05 PM"

// StationDepartures returns reconciled-ready raw departures for a station using
// the 19-record DepartureVision endpoint (getTrainScheduleX).
func (c *RailClient) StationDepartures(ctx context.Context, station string) ([]transit.RawDeparture, error) {
	form := url.Values{"station": {station}}
	body, err := c.authedPost(ctx, "getTrainScheduleX", form)
	if err != nil {
		return nil, err
	}
	var resp railDVResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("njt rail: decode schedule: %w", err)
	}

	now := time.Now()
	out := make([]transit.RawDeparture, 0, len(resp.Items))
	for _, it := range resp.Items {
		d := transit.RawDeparture{
			Mode:        transit.ModeRail,
			TripID:      it.TrainID,
			Line:        it.Line,
			Destination: it.Destination,
			RawStatus:   it.Status,
			UpdatedAt:   now, // DV is a live endpoint; the response time is the freshness
		}
		if t, perr := time.ParseInLocation(schedDepLayout, strings.TrimSpace(it.SchedDep), time.Local); perr == nil {
			d.ScheduledTime = t
		}
		if tr := strings.TrimSpace(it.Track); tr != "" {
			d.Track = &tr
		}
		if sec, perr := strconv.Atoi(strings.TrimSpace(it.SecLate)); perr == nil && sec > 0 {
			m := sec / 60
			d.DelayMinutes = &m
		}
		out = append(out, d)
	}
	return out, nil
}

// authedPost performs a token-authenticated POST, transparently renewing the
// token once if the API reports it invalid (NJ Transit's reactive model).
func (c *RailClient) authedPost(ctx context.Context, method string, form url.Values) ([]byte, error) {
	token, err := c.tm.ensure(ResourceRailToken)
	if err != nil {
		return nil, err
	}
	body, err := c.post(ctx, method, form, token)
	if err == nil {
		return body, nil
	}
	if !isInvalidToken(err) {
		return nil, err
	}
	// Reactive refresh, then one retry.
	token, rerr := c.tm.renew(ResourceRailToken)
	if rerr != nil {
		return nil, rerr
	}
	return c.post(ctx, method, form, token)
}

// post issues a form POST to method, attaching token as the "token" field when set.
func (c *RailClient) post(ctx context.Context, method string, form url.Values, token string) ([]byte, error) {
	if token != "" {
		form = cloneValues(form)
		form.Set("token", token)
	}
	endpoint := c.ep.RailBase + "/" + method
	req, err := http.NewRequestWithContext(contextWithDefault(ctx), http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")

	resp, err := c.doer.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, &apiError{status: resp.StatusCode, body: string(data)}
	}
	if looksLikeInvalidToken(data) {
		return nil, errInvalidToken
	}
	return data, nil
}
