# Open Questions — Resolution Log

Tracks the §9 "Risks & Open Questions" from `docs/PLAN.md`. Updated as items are
resolved. Date: 2026-06-02.

Legend: ✅ resolved · 🟡 partially resolved (needs final confirmation) · 🔴 needs
you (legal / account access)

---

## 🔴 Q1 — Commercial-use clause on the NJT data feed *(needs legal read)*
**What we know:** NJT developer terms state the feeds "are not to be relied on
for any commercial purposes," bar use of NJT logos/marks without a paid license,
and require an attribution disclaimer ("Data provided by NJ TRANSIT… not endorsed
by NJ TRANSIT"). Redistributed data must be served from a non-NJT server.

**Why it still needs you:** Whether "not for commercial purposes" forbids a free
app with paid *value-add* features (vs. selling the data itself) is a legal
judgment, and the terms pages blocked automated fetching (wording is paraphrased).

**Action for you:** (a) Have counsel read the verbatim terms at
https://developer.njtransit.com/terms/, https://njtrewards.com/termsofuse, and
https://www.njtransit.com/copyright. (b) Decide monetization posture (recommend:
launch free; gate only *our* features later). (c) Optionally email NJT developer
relations to ask about a data/branding license for a rider companion app.
**Build is not blocked** by this for a free MVP, but resolve before monetizing.

---

## 🔴 Q2 — Register on developer.njtransit.com for credentials *(needs you)*
**What we know:** Registration is at https://developer.njtransit.com/registration/;
credentials are issued after accepting terms + submitting the form. Approval
flow (instant vs. manual) is not publicly documented.

**Action for you:** Create the developer account so we get a User ID + password.
The backend needs exactly **one** shared credential (see Q3). Once you have it,
store it as a backend secret — never in the app binary.

---

## ✅ Q3 — Exact endpoints, token TTL, rate limits *(resolved from client source)*
Extracted from the maintained client libraries (`jtarrio/raildata`,
`errornil/njtransit`, `bamnet/njtapi`):

**New REST stack (use this):**
- **RailData:** `https://raildata.njtransit.com/api/TrainData` (test:
  `testraildata.njtransit.com`). Methods: `getToken`, `isValidToken`,
  `getStationList`, `getStationMSG`, `getStationSchedule`, `getTrainSchedule`,
  `getTrainScheduleX` (19-record / DepartureVision), `getTrainStopList`,
  `getVehicleData` ("train appears if it moved in the last 5 min").
- **BUSDV2:** `https://pcsdata.njtransit.com/api/BUSDV2/` → `authenticateUser`,
  `getBusDV`, `getVehicleLocations` (incl. free-text `VehiclePassengerLoad`).
- **GTFS static + GTFS-RT:** `https://pcsdata.njtransit.com/api/GTFS/` →
  `getGTFS` (zip), `getTripUpdates`, `getVehiclePositions`, `getAlerts`
  (protobuf `FeedMessage`). **There is no separate public GTFS-RT URL** — it's
  fetched through these authenticated endpoints.

**Auth & limits (critical for architecture):**
- Token flow: `getToken`/`authenticateUser` with username+password → token on
  subsequent calls. **Refresh is reactive** (on invalid-token error), not timed;
  no TTL constant in code.
- **Rail: only 5 token generations/day** → must persist/reuse the token.
- **Bus: 40,000 vehicle/current-data requests/day; 10 full-schedule/day**; exceed
  → blocked until midnight reset.
- **Limits are per credential and NOT enforced client-side** → our backend must
  implement its own throttling/quota tracking.

**Implication (confirmed):** Device-direct API access is infeasible. **One
backend holds one credential, polls on a schedule, and fans out to all devices.**

---

## 🟡 Q4 — Does NJT populate GTFS-RT `OccupancyStatus`? *(needs feed inspection)*
**What we know:** No client library references `OccupancyStatus`; the only
crowding-like field is BUSDV2's free-text `VehiclePassengerLoad` (bus only).
Whether the rail/bus `getVehiclePositions` protobuf carries standard
`OccupancyStatus` can only be confirmed by inspecting the live feed (needs Q2
credentials). **Crowding stays a v2 "if available" feature**; bus passenger-load
is usable sooner.

---

## ✅ Q5 — Routing engine: Google vs. self-hosted *(resolved → recommendation)*
- Google Maps **does** show NJT real-time (it ingests NJT's GTFS-RT ~every 30s),
  so Google routing would already reflect live NJT data.
- **But Google Routes is the dominant cost** (see Q6). **Recommendation: self-host
  OpenTripPlanner (OTP2)** for the multimodal trip planner — it ingests our
  cached GTFS + OSM + our GTFS-RT, has no per-request fee, and keeps routing on
  *our* normalized data. Reserve Google Routes as an optional fallback/comparison.

---

## ✅ Q6 — Google Maps pricing *(resolved, secondary sources)*
Post–March 2025 per-SKU model (verify canonical before budgeting):
- Routes `computeRoutes`: ~$5/1k (Basic) to ~$10/1k (Pro, traffic-aware) to
  ~$15/1k (Preferred). Per-SKU free caps ~10k (Essentials)/5k (Pro)/1k (Enterprise).
- Places Details ~$17/1k; Text/Nearby ~$32–40/1k; Autocomplete sessions largely
  bundled/free.
- Maps SDK for iOS Dynamic Maps ~$7/1k loads — **but several sources say native
  mobile SDK map display is non-billable** (confirm).
- **Estimate at 100k trip-plans + 50k map loads/mo: ~$730–$1,230/mo, dominated by
  Routes.** → This is why OTP self-hosting (Q5) is recommended for routing; use
  MapKit (free) for rendering.

---

## ✅ Q7 — NJT official-app deep-link for ticket hand-off *(resolved)*
**No documented custom URL scheme or universal link exists** for the official
app. **Plan:** hand off via the App Store/universal web URL
(`https://apps.apple.com/us/app/nj-transit/id589549928`; Android package
`com.njtransit.njtapp`). If the app is installed, a universal link opens it;
otherwise it opens the store. We can *probe* an undocumented scheme on a real
device later, but must not depend on it. WeatherKit (500k/mo free) and APNs
(free) tiers confirmed unchanged.

---

## ✅ Q8 — Data accuracy ceiling *(resolved → design principle)*
NJT's own feed is imperfect (rail fields `Track`/`Status`/`Delay`/`GpsLocation`
are all *optional* in the data; NJT admits "not 100% accurate"). **Design
response:** never present a single authoritative number — show freshness
("updated 12s ago"), confidence, and "estimated vs. confirmed," and reconcile
RailData + GTFS-RT server-side. This is now a core principle in §5 of the plan.

---

## Net status
- **Resolvable-now questions: resolved** (Q3, Q5, Q6, Q7, Q8).
- **Blocked on you: Q1 (legal read), Q2 (portal registration).** Neither blocks
  starting backend/iOS scaffolding; Q2 blocks *live* data, Q1 blocks *monetizing*.
- **Needs live-feed inspection after Q2: Q4** (occupancy) — defer to v2.
