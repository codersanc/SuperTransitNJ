# SuperTransitNJ

A best-in-class iOS app for NJ Transit riders — fast, trustworthy real-time
departures, proactive disruption alerts, and the micro-features riders keep
asking for (prominent track numbers, transfer flags, honest data confidence).
Built on NJ Transit's official data feeds, with a backend that respects the
agency's rate limits and licensing.

> **Not a ticketing app.** A third-party app can't legally sell or display NJ
> Transit tickets, so SuperTransitNJ hands off to the official app for that and
> focuses on being the best *information* experience. See
> [`docs/PLAN.md`](docs/PLAN.md) §4.

## Repository layout
| Path | What |
|---|---|
| [`docs/PLAN.md`](docs/PLAN.md) | Product + technical plan (pain points, features, architecture, roadmap) |
| [`docs/OPEN-QUESTIONS.md`](docs/OPEN-QUESTIONS.md) | Resolution log for the open questions/risks |
| [`backend/`](backend/) | Go service: polls NJ Transit, reconciles, caches, serves JSON API |
| [`ios/`](ios/) | SwiftUI app (iOS 17+) |

## Quick start (backend)
```bash
cd backend
go test ./...
go run ./cmd/server   # :8080
```

## Quick start (iOS)
```bash
cd ios
xcodegen generate && open SuperTransitNJ.xcodeproj
```

## Status
MVP scaffold (rail + bus) in progress. The backend builds and is tested; the iOS
app is a reviewed SwiftUI skeleton (requires Xcode to compile). Live NJ Transit
data needs developer-portal credentials — see `docs/OPEN-QUESTIONS.md` (Q2), and
a legal read on the data terms before monetizing (Q1).

Data provided by NJ TRANSIT, which is the sole owner of the Data. This app is
not endorsed by, and is independent of, NJ TRANSIT.
