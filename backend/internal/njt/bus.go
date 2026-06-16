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

// BusClient talks to NJ Transit's BUSDV2 REST API
// (https://pcsdata.njtransit.com/api/BUSDV2). Bus uses authenticateUser (no
// documented daily token cap), but vehicle/prediction calls count against the
// 40,000/day limit, so they are guarded.
type BusClient struct {
	doer  HTTPDoer
	ep    Endpoints
	creds Credentials
	guard *QuotaGuard

	token string
}

// NewBusClient builds a bus client. A nil doer defaults to http.DefaultClient.
func NewBusClient(doer HTTPDoer, ep Endpoints, creds Credentials, guard *QuotaGuard) *BusClient {
	if doer == nil {
		doer = http.DefaultClient
	}
	return &BusClient{doer: doer, ep: ep, creds: creds, guard: guard}
}

type busAuthResponse struct {
	Authenticated string `json:"Authenticated"`
	UserToken     string `json:"UserToken"`
}

// authenticate obtains and caches a bus token.
func (c *BusClient) authenticate(ctx context.Context) error {
	form := url.Values{
		"username": {c.creds.Username},
		"password": {c.creds.Password},
	}
	body, err := c.post(ctx, "authenticateUser", form)
	if err != nil {
		return err
	}
	var ar busAuthResponse
	if err := json.Unmarshal(body, &ar); err != nil {
		return fmt.Errorf("njt bus: decode auth: %w", err)
	}
	if !strings.EqualFold(ar.Authenticated, "true") || ar.UserToken == "" {
		return fmt.Errorf("njt bus: authentication failed")
	}
	c.token = ar.UserToken
	return nil
}

// busDVPrediction mirrors the relevant fields of a getBusDV prediction record.
// Field names follow NJ Transit's bus DepartureVision payload; exact shape should
// be confirmed against the live feed once credentials are issued.
type busDVPrediction struct {
	Route        string `json:"rt"`
	Destination  string `json:"fd"`
	VehicleID    string `json:"v"`
	PredictedMin string `json:"pt"` // minutes until arrival, e.g. "7"
}

type busDVResponse struct {
	Predictions []busDVPrediction `json:"bustime-response"`
}

// StationDepartures returns raw departures for a bus stop via getBusDV.
func (c *BusClient) StationDepartures(ctx context.Context, stop string) ([]transit.RawDeparture, error) {
	if c.guard != nil && !c.guard.Allow(ResourceBusVehicle) {
		return nil, fmt.Errorf("njt bus: %w", ErrTokenQuotaExhausted)
	}
	if c.creds.Username == "" || c.creds.Password == "" {
		return nil, ErrNoCredentials
	}
	if c.token == "" {
		if err := c.authenticate(ctx); err != nil {
			return nil, err
		}
	}
	form := url.Values{"token": {c.token}, "stop": {stop}}
	body, err := c.post(ctx, "getBusDV", form)
	if err != nil {
		return nil, err
	}
	var resp busDVResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("njt bus: decode predictions: %w", err)
	}

	now := time.Now()
	out := make([]transit.RawDeparture, 0, len(resp.Predictions))
	for _, p := range resp.Predictions {
		d := transit.RawDeparture{
			Mode:        transit.ModeBus,
			Line:        p.Route,
			Destination: p.Destination,
			RawStatus:   "", // predictions imply on-time; status inferred downstream
			UpdatedAt:   now,
		}
		if v := strings.TrimSpace(p.VehicleID); v != "" {
			d.VehicleID = &v
		}
		if min, perr := strconv.Atoi(strings.TrimSpace(p.PredictedMin)); perr == nil {
			d.ScheduledTime = now.Add(time.Duration(min) * time.Minute)
		}
		out = append(out, d)
	}
	return out, nil
}

func (c *BusClient) post(ctx context.Context, method string, form url.Values) ([]byte, error) {
	endpoint := c.ep.BusBase + "/" + method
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
	return data, nil
}
