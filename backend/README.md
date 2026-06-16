# SuperTransitNJ Backend

Go service that polls NJ Transit's official feeds, reconciles departures into a
"best estimate + confidence" view, caches them, and serves a rider-facing JSON
API to the iOS app. See `../docs/PLAN.md` (§7) and `../docs/OPEN-QUESTIONS.md`.

## Why a backend (not device-direct)
NJ Transit's daily caps are **per credential** — rail allows only **5 token
generations/day** and bus **40,000 requests/day**. One backend holds **one**
credential, polls on a schedule, and fans out cached data to every device. It
also satisfies the license term that redistributed data be served from a
non-NJT server, and keeps credentials out of the app binary.

## Layout
```
cmd/server         main: wires config, poller, HTTP API
internal/config    env-based configuration
internal/njt       NJ Transit clients (RailData REST, BUSDV2), token mgmt, quota guard
internal/transit   domain model + reconciliation (confidence/freshness)
internal/store     cache (in-memory; Redis-ready interface)
internal/poller    background polling loop
internal/api       rider-facing JSON HTTP API
```

## Run
```bash
go test ./...        # unit tests
go run ./cmd/server  # starts on :8080 (no live data without credentials)
```

Without NJ Transit credentials the API still serves `/healthz` and returns 404s
for departures — useful for running the scaffold before portal registration.

## Configuration (env vars)
| Var | Default | Meaning |
|---|---|---|
| `STNJ_ADDR` | `:8080` | HTTP listen address |
| `STNJ_USE_TEST_ENDPOINT` | `true` | Hit NJ Transit **test** hosts until prod creds are issued |
| `STNJ_NJT_USERNAME` / `STNJ_NJT_PASSWORD` | — | Developer-portal credentials (secrets) |
| `STNJ_POLL_INTERVAL` | `30s` | Cache refresh cadence |
| `STNJ_STATIONS` | `NY,NWK,HOB,SEC` | Station IDs to poll (MVP) |

## API
- `GET /healthz` — liveness.
- `GET /v1/departures?station=<id>` — cached reconciled departures.
- `GET /v1/alerts` — service alerts.

Every data response carries the NJ Transit attribution disclaimer required by
the developer terms.

## Status / TODO
- [x] Rail (RailData REST) departures + reactive token refresh + quota guard
- [x] Reconciliation with confidence/freshness; in-memory cache; JSON API
- [ ] Wire bus polling into the poller (BusClient exists; multi-source fan-in)
- [ ] GTFS-RT protobuf ingestion (TripUpdates/VehiclePositions/Alerts)
- [ ] APNs push for saved-trip delay/cancellation/track-change alerts
- [ ] Persistent TokenStore + Redis cache
- [ ] Confirm exact endpoints/limits against the live portal once registered
