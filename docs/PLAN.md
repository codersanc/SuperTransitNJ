# SuperTransitNJ — Product & Technical Plan

> A best-in-class iOS app for NJ Transit riders. Built on NJ Transit's own
> official data feeds, augmented with Google Maps and complementary APIs.
>
> **Status:** Draft plan for review (no build started). Date: 2026-06-02.

---

## 1. Executive Summary

NJ Transit riders are chronically underserved by the official app, even after a
redesign launched **May 12, 2026** under Gov. Sherrill's "Rapid Action Plan."
The redesign added a promised GPS tracking feature ("LiveView") but shipped with
**no firm launch timeline**, did not address core reliability/communication
gaps, and introduced several UX regressions that drew immediate negative reviews.
Riders already vote with their feet — falling back to third-party tools (Clever
Commute, Transit, Google Maps, trains.fyi, tracksontime.com) for trustworthy
arrival data.

**The opportunity:** A focused, fast, reliable companion app that nails the
things riders complain about most — *real-time accuracy, proactive disruption
alerts, track/transfer/stop guidance, and speed-to-information* — without trying
to replace the one thing we legally can't: ticketing.

**The hard constraint (decides the whole strategy):** A third-party app
**cannot legally sell or display NJ Transit tickets** without a contract with
NJ Transit and its fare vendor (Conduent). The public developer feed is
**data-only**, disclaims commercial use, and bars logo/branding use. So our
product is a **trip-planning, real-time, and alerts companion** that *hands off*
to the official app for ticket purchase/activation — not a ticketing app.

---

## 2. Competitive Landscape & Timing

| Player | Strength | Weakness we exploit |
|---|---|---|
| **Official NJ Transit app (redesigned May 2026)** | Only legal ticketing channel; official data | Inaccurate real-time, weak alerts, UX regressions, no GPS tracking yet, hides track #/transfers |
| **Google Maps** | Polished routing; NJT schedule data integrated | Generic; real-time-in-Google for NJT unconfirmed; no NJT-specific alerts/track #/onboard guidance |
| **Transit app** | Good real-time, serves NJ region | Ticketing only where it has agency deals (not NJT); not NJT-specialized |
| **Clever Commute** | Trusted crowdsourced reports ("quicker than official") | $49.99/yr; dated UX; not full trip planner |
| **trains.fyi / tracksontime.com** | Fill the live-tracking/track-# gap | Narrow, hobbyist, web-first |

**Timing note:** The official redesign means we must clearly out-execute a *moving*
target. Our wedge is reliability of information + speed + the specific
micro-features riders beg for (track numbers, transfer flags, onboard stop
progress, proactive alerts) that the official app still fumbles.

---

## 3. Rider Pain Points (synthesized & prioritized)

Ranked by frequency × severity across App Store / Google Play reviews, news, blogs,
design critiques, and advocacy. Each maps to a feature in §6.

### Tier 1 — Core, high-frequency, high-severity
1. **Inaccurate / stale real-time arrivals & status.** Trains show "on time"
   or "departed" incorrectly; statuses lag; NJT itself admits the feed "is not
   100% accurate." Train position is *inferred from track switches, not GPS*.
   [shorenews, njbiz, Google Play]
2. **No true GPS train tracking.** The headline gap; "LiveView" promised but
   undelivered with no timeline. [njbiz, statescoop]
3. **Bus tracking only ~75–80% accurate** — buses appear then vanish ("false
   hope for riders"). [governing.com]
4. **"Ghost trains"** — scheduled trains don't arrive, no announcement/explanation.
   [newsfromthestates]
5. **Poor disruption communication.** Alerts not timely; riders go to
   Twitter/news during incidents; demand for proactive delay texts to *every*
   account. [Google Play, newsfromthestates, shorenews]

### Tier 2 — High-value, frequently requested
6. **Track numbers buried** (~5 clicks) — the single most-requested feature;
   third-party apps exist solely to fix this. [Google Play, tracksontime]
7. **Transfers no longer flagged** on schedule results (redesign regression) —
   riders nearly miss transfers. [Medium, justuseapp]
8. **No onboard "upcoming stops" view** to know when to get off / transfer.
   [App Store reviews]
9. **Lost favorites + GPS picks wrong location** (post-redesign). [Google Play]
10. **Active-ticket screen hijacks the UI** — full screen, hides nav, tiny escape
    arrow; slow when rushing. *(We don't do ticketing, but the trip view must be
    fast to escape/return.)* [Medium, shorenews]

### Tier 3 — App-software reliability (official app's burden, our differentiator)
11. App crashes / freezes / requires reinstall. [justuseapp, Google Play]
12. Login/auth & "failed to connect to server" failures. [justuseapp]
13. **Tickets unusable offline**; activation fails on weak signal. [justuseapp]
14. Payment failures (PayPal crashes, cards declined, payment methods not saved).
    [justuseapp, Google Play]

### Tier 4 — Underserved needs / multimodal
15. **No parking payment / no real-time park-and-ride availability.** [NJT FAQ]
16. **Weak accessibility info**; chronic elevator/escalator outages with no clear
    status/timeline; riders with disabilities "feel excluded." [Pratt IXD, news12]
17. Weak trip-planner mental model; no map/visual aids; no input validation.
    [Pratt IXD]
18. Tiny/unreadable fonts; no quick "just show me the schedule" path. [Google Play]

> **Citations** are collected in §12. Several primary pages (justuseapp, Reddit,
> Bloomberg, Medium) blocked automated fetching; those items are sourced via
> search-engine summaries and corroborated across ≥2 sources where possible.

---

## 4. The Hard Constraint: Ticketing & Licensing

**Findings (high confidence):**
- NJ Transit's fare/mobile-ticketing backend is run by **Conduent** (ATLAS
  platform), not Masabi. No public third-party ticketing SDK for NJT was found.
- The **developer data feed is schedule/real-time only** — it grants *no* right
  to sell or issue tickets.
- NJ Transit Mobile App **Terms of Use** license the app for "non-commercial
  personal use," non-transferable; reselling/redistributing tickets is barred.
- Activated tickets use an **animated/flashing security feature** — a screenshot
  or a copied display is **not valid**, so "displaying" a ticket in our app fails
  validation anyway.
- Developer terms: **commercial use disclaimed**, **NJT logos/marks prohibited**
  without a paid license, must not imply endorsement, data served "as-is,"
  **redistributed data must be served from a non-NJT server** (we host/cache),
  cap ~100,000 requests/day without written consent.

**Strategic consequences:**
1. **We are NOT a ticketing app.** When a rider needs to buy/activate a ticket,
   we **deep-link to the official NJ Transit app** (or App Store if not installed).
2. **Branding:** App is named **SuperTransitNJ** (not "NJ Transit ___"). We use
   **plain factual attribution** — "Data provided by NJ TRANSIT" + required
   disclaimer — and **never** use NJT logos/marks or imply endorsement.
3. **Commercial model risk:** the feed disclaims commercial use. Monetization
   should avoid charging *for the NJT data itself*. Safer paths: free app, or
   paid features around *our* value-add (smart alerts, history, widgets) — but
   the commercial-use clause is a **real legal risk to vet with counsel** and,
   ideally, to resolve by pursuing a data/branding license or partnership with
   NJ Transit.
4. **Long-term upside:** If the app proves popular, approach NJ Transit/Conduent
   for an official ticketing integration + brand license. Design the architecture
   so ticketing can be slotted in later behind a feature flag.

---

## 5. Product Positioning & Principles

**Positioning:** *"The fastest, most trustworthy way to know when your NJ Transit
train or bus is actually coming — and what to do when it isn't."*

**Design principles (each answers a pain point):**
- **Information in ≤1 tap.** Home screen = your saved trips with live status, no
  navigation needed (fixes "5 clicks to a track number," lost favorites, "just
  show me the schedule").
- **Trust the data, but be honest about it.** Show confidence/freshness ("updated
  12s ago," "position estimated") and reconcile multiple sources rather than
  presenting a single wrong number (fixes inaccuracy + "ghost trains").
- **Proactive, not reactive.** Push the alert before the rider checks (fixes
  disruption comms).
- **Fast to escape, fast to return.** No UI hijacking; large legible type;
  Dynamic Type support (fixes UX regressions + font complaints).
- **Offline-resilient.** Cache schedules + last-known status so the app is useful
  underground/in tunnels (fixes offline failures).

---

## 6. Feature Set (mapped to pain points)

> **Scope decision:** MVP targets **rail + bus** together (light rail deferred to
> a later release). Rail uses RailData REST; bus uses BUSDV2 + GTFS-RT.

### MVP (v0.1) — "Reliable real-time + alerts"
- **Saved trips / favorites** with one-tap live status on the home screen. *(→9,18)*
- **Real-time train status & DepartureVision-style board** per station, showing
  **track number prominently** and **delay minutes**. *(→1,6)*
- **Multi-source status reconciliation:** combine GTFS-RT trip updates + RailData
  `getTrainScheduleJSON`/`getVehicleData`, show freshness + estimated-vs-confirmed.
  *(→1,4)*
- **Bus real-time** via BUSDV2 + GTFS-RT vehicle positions, with **honest
  accuracy treatment** (don't show a bus as "1 min" when confidence is low). *(→3)*
- **Proactive push alerts** (APNs) for saved trips: delays, cancellations,
  track changes, service alerts. *(→4,5)*
- **Service alerts feed** (GTFS-RT alerts) filtered to the rider's lines. *(→5)*
- **Offline cache** of schedules + last status. *(→13)*
- **Deep-link "Buy ticket"** → official NJ Transit app. *(→ticketing constraint)*

### v1.0 — "Best trip planner + onboard guidance"
- **Map-based multimodal trip planner** (rail + bus + light rail + walk) with
  **explicit transfer flags** and **map visualization**. *(→7,17)*
- **Onboard mode / "upcoming stops"** progress view with a "get off next"
  reminder. *(→8)*
- **Smart home screen** that auto-surfaces your likely next trip by time/location.
- **Live map** with GPS vehicle positions where available (GTFS-RT
  VehiclePositions / `getVehicleData`). *(→2)*
- **Widgets + Live Activities** (Dynamic Island countdown to your train/bus).
- **Apple Watch** glance for next departure + track.

### v2.0 — "Multimodal & accessibility"
- **Elevator/escalator outage status** per station (from service alerts /
  elevator-status data), with accessibility-aware routing. *(→16)*
- **Park-and-ride info** (static lot list; real-time availability if a source
  exists). *(→15)*
- **Crowding/occupancy** if NJT populates GTFS-RT `OccupancyStatus`. *(→ nice-to-have)*
- **Weather at origin/destination** (WeatherKit). 
- **Commute insights / history** (your on-time record, best alternative trains).
- **Crowdsourced reports** (à la Clever Commute) as a later trust layer.

---

## 7. Data & API Architecture

### Sources (with role)
| Source | Use | Auth / Notes |
|---|---|---|
| **NJT GTFS static** (rail/bus/light rail) | Schedules, stops, routes | Portal login; host/cache ourselves |
| **NJT GTFS-Realtime** (TripUpdates, VehiclePositions, Alerts; protobuf) | Real-time core | Portal account; ~30s refresh (verify) |
| **NJT RailData REST** (`raildata.njtransit.com/api/TrainData`) | DepartureVision board, `getTrainSchedule19Records`, `getVehicleData`, station msgs | Token auth (`getToken` w/ user+pass) |
| **NJT BUSDV2 REST** (`pcsdata.njtransit.com/api/BUSDV2/`) | Bus DepartureVision | Token auth; bus limit ~40k/day |
| **Google Routes API** (transit mode) | Polished multimodal directions | Per-SKU billing; transit doesn't support waypoints |
| **OpenTripPlanner (self-hosted, optional)** | Custom multimodal routing, no per-request fee | Ingests our GTFS+OSM; alternative to Google |
| **Apple WeatherKit** | Weather | 500k calls/mo free per membership |
| **APNs** | Push delay alerts | Free; token-based JWT |
| **Apple MapKit** | Map *rendering only* (native transit routing unsupported) | — |

### Recommended topology
```
NJT feeds (GTFS + GTFS-RT + RailData + BUSDV2)
        │  (poll on our backend, NOT from the device)
        ▼
  SuperTransitNJ Backend (ingest + normalize + cache + reconcile)
   • Polls GTFS-RT every ~30s, RailData/BUSDV2 as needed
   • Stays under NJT rate limits with ONE shared credential
   • Reconciles multi-source status → single "best estimate + confidence"
   • Stores GTFS static (served from our server, per license)
   • Computes/sends push alerts for users' saved trips
        │   (clean JSON API + push)
        ▼
  iOS App (SwiftUI)  ──deep-link──▶ Official NJT app (ticketing)
   • Google Routes API for trip planning (or backend-proxied OTP)
   • MapKit for rendering, WeatherKit, Live Activities/Widgets
```

**Why a backend (not device-direct):** (1) NJT rate limits (e.g., bus 40k/day)
are *per credential* — fan-in through one backend instead of thousands of devices
each holding a token; (2) the license requires redistributed data be served from
a **non-NJT server** — that's literally our backend; (3) reconciliation, alerting,
and caching belong server-side; (4) protects API credentials from being shipped
in the app binary.

---

## 8. iOS Tech Stack (proposed)
- **Language/UI:** Swift 6 + SwiftUI (UIKit only where needed). iOS 17+ target.
- **Architecture:** MVVM + a thin service layer; async/await; Observation framework.
- **Maps:** MapKit (rendering); Google Maps SDK only if we need Google's transit
  layer visuals.
- **Networking:** URLSession + Codable against *our* backend JSON API.
- **Notifications:** APNs + Notification Service Extension; Live Activities.
- **Local store:** SwiftData (or Core Data) for favorites + offline schedule cache.
- **Widgets/Watch:** WidgetKit, Live Activities, watchOS companion.
- **Backend (separate service):** Go or Node/TypeScript for feed ingestion
  (mature NJT client references exist in Go: `jtarrio/raildata`, `errornil/njtransit`,
  `bamnet/njtapi`); Postgres + Redis; hosted on a cloud VM/container.

---

## 9. Risks & Open Questions to Verify (before/early in build)

> **Update (2026-06-02):** Most of these are now resolved — see
> `docs/OPEN-QUESTIONS.md` for the resolution log. Summary: Q3/Q5/Q6/Q7/Q8
> resolved from public client source + docs; **Q1 (legal read on commercial use)
> and Q2 (register on the NJT portal for credentials) need you** and are the only
> blockers (Q2 blocks live data; Q1 blocks monetizing — neither blocks
> scaffolding). Routing recommendation firmed up to **self-hosted OpenTripPlanner**
> because Google Routes is the dominant cost (~$900–$1,350/mo at 100k plans),
> while native iOS map rendering is effectively free.

1. **Commercial-use clause** on the NJT feed — get legal read; consider pursuing
   an official data/branding license. *(Highest-priority risk.)*
2. **Register on developer.njtransit.com** and confirm gated specifics: exact
   GTFS-RT protobuf URLs, **token TTL**, per-method rate limits, refresh cadence.
3. **Does NJT populate GTFS-RT `OccupancyStatus`?** (gates the crowding feature)
4. **Is there a structured elevator-outage / parking-availability API** on the
   new portal? (gates accessibility/parking features)
5. **Google "Live Transit Updates" for NJT** — confirm whether Google Routes
   returns NJT real-time, to decide Google vs. self-hosted OTP for planning.
6. **Google Maps pricing** under the post-March-2025 per-SKU model — model cost
   at projected request volume before committing.
7. **Deep-link scheme** of the official NJT app for the ticketing hand-off.
8. **Data accuracy ceiling:** even NJT's feed is imperfect; set rider expectations
   with confidence indicators rather than overpromising.

---

## 10. Phased Roadmap
- **Phase 0 (1–2 wks):** Register for NJT developer access; legal review of terms;
  spike the feeds (GTFS-RT + RailData) to validate data quality; finalize backend
  language. Verify the §9 open questions.
- **Phase 1 — MVP (4–6 wks):** Backend ingest + reconciliation + push; iOS home
  screen, saved trips, real-time board with track #, alerts, offline cache,
  ticket deep-link. Internal/TestFlight beta.
- **Phase 2 — v1.0 (4–6 wks):** Trip planner (Google Routes or OTP), transfer
  flags, onboard stops, live map, widgets/Live Activities, Watch app. Public launch.
- **Phase 3 — v2.0:** Accessibility/elevator status, parking, crowding, weather,
  commute history, crowdsourced reports.
- **Phase 4 (opportunistic):** Pursue official NJT partnership for in-app
  ticketing + brand license.

---

## 11. Success Metrics
- **Information speed:** time-to-track-number, time-to-status (target: 0 taps for
  saved trips).
- **Alert usefulness:** % of delays/cancellations pushed *before* the rider opens
  the app; alert opt-in rate.
- **Accuracy/trust:** rider-reported "was the status right?" thumbs; crash-free
  sessions; app rating vs. official app.
- **Retention:** weekly active commuters; saved-trip adoption.

---

## 12. Sources (selected, cited)

**Reviews / pain points:**
- App Store listing — https://apps.apple.com/us/app/nj-transit-mobile-app/id589549928
- Google Play — https://play.google.com/store/apps/details?id=com.njtransit.njtapp
- justuseapp problems/reviews — https://justuseapp.com/en/app/589549928/nj-transit-mobile-app/problems
- Pratt IXD design critique — https://ixd.prattsi.org/2025/09/design-critique-nj-transit-mobile-app/
- Medium (M. Lemma) redesign critique — https://mlemma.medium.com/nj-transit-app-has-finally-updated-it-still-hasnt-solved-their-old-problems-9537896893a3
- Shore News (rider demands) — https://www.shorenewsnetwork.com/sherrill-pushes-new-nj-transit-app-as-riders-demand-fixes-for-delays-cancellations/
- News from the States (single-day feedback) — https://www.newsfromthestates.com/article/single-day-nj-transit-feedback-shows-wide-range-rail-rage-and-bus-blues
- Governing (bus tracking "false hope") — https://www.governing.com/quote/youre-waiting-at-the-bus-stop-the-app-says-a-bus-is-coming-and-it-disappears-off-the-app-its-a-false-hope-for-riders
- njbiz (GPS tracking / Rapid Action Plan) — https://njbiz.com/nj-transit-rapid-action-plan-new-app-gps-tracking/
- StateScoop — https://statescoop.com/new-jersey-transit-app-sherill-rapid-action-plan/
- ROI-NJ (redesign launch) — https://www.roi-nj.com/2026/05/12/transportation/gov-sherrill-releases-nj-transit-action-plan-launches-redesigned-mobile-app/
- Bloomberg (reliability analysis) — https://www.bloomberg.com/graphics/2025-njtransit-major-delays/
- news12 (accessibility) — https://newjersey.news12.com/nj-transit-riders-with-disabilities-call-for-accessibility-improvements

**APIs / data:**
- NJT developer portal & terms — https://developer.njtransit.com/registration/ • https://developer.njtransit.com/terms/ • https://www.njtransit.com/developer-tools
- NJT client libraries (endpoints/methods) — https://github.com/jtarrio/raildata • https://github.com/errornil/njtransit • https://github.com/bamnet/njtapi
- GTFS-RT spec — https://gtfs.org/documentation/realtime/feed-entities/vehicle-positions/ • .../service-alerts/
- Transitland (NJT feeds) — https://www.transit.land/feeds/f-dr5-nj~transit~rail
- DepartureVision — https://dv.njtransit.com/
- Google Routes transit — https://developers.google.com/maps/documentation/routes/transit-route
- Google Maps billing — https://developers.google.com/maps/billing-and-pricing/overview
- Google × NJT trip planning — https://www.njtransit.com/press-releases/nj-transit-trip-planning-now-available-google
- Apple MapKit (no native transit) — https://developer.apple.com/documentation/mapkit/mkdirectionstransporttype/transit
- WeatherKit — https://developer.apple.com/weatherkit/
- APNs token auth — https://developer.apple.com/documentation/usernotifications/establishing-a-token-based-connection-to-apns
- OpenTripPlanner — https://github.com/opentripplanner/OpenTripPlanner

**Ticketing / licensing:**
- NJT mobile tickets — https://www.njtransit.com/tickets/app-and-mobile-tickets
- NJT Mobile App Terms of Use — https://njtrewards.com/termsofuse
- NJT copyright/trademark — https://www.njtransit.com/copyright
- Conduent fare-system contract — https://www.roi-nj.com/2024/04/03/industry/nj-transit-renews-contract-with-conduent-transportation-on-fare-collection-system/

> **Verification caveats:** Many primary pages (justuseapp, Reddit, Bloomberg,
> Medium, the NJT portal/terms, Google/Apple pricing) returned HTTP 403 to
> automated fetching. Affected claims were sourced via search-engine summaries
> and corroborated across multiple sources where possible; exact term wording,
> rate limits, token TTL, and pricing must be re-verified directly before relying
> on them. Items that could not be confirmed are flagged in §9.
