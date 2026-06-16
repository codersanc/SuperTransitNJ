# SuperTransitNJ iOS App

SwiftUI app (iOS 17+) that talks to the SuperTransitNJ backend. It does **not**
talk to NJ Transit directly and does **not** sell or display tickets — for
ticketing it hands off to the official NJ Transit app (see `../docs/PLAN.md` §4).

## Generating the Xcode project
The `.xcodeproj` is not committed; it's generated from `project.yml` so the
project file never drifts or causes merge conflicts.

```bash
brew install xcodegen
cd ios
xcodegen generate
open SuperTransitNJ.xcodeproj
```

Set your Apple Developer Team ID in `project.yml` (`DEVELOPMENT_TEAM`) before
running on a device.

## Backend URL
The app reads `STNJBackendBaseURL` from Info.plist (defined in `project.yml`),
defaulting to `http://localhost:8080` for local development against the Go
backend. Local HTTP is permitted via `NSAllowsLocalNetworking`; production must
use HTTPS.

## Structure
```
App/                 app entry point
Models/              Codable models mirroring the backend JSON
Networking/          APIClient (URLSession, offline-resilient reads)
DesignSystem/        ConfidenceBadge (data-honesty UI)
Features/Home/       saved stations (persisted favorites)
Features/Departures/ live board: prominent track #, status, confidence
Features/Alerts/     service alerts
Tickets/             hand-off to the official NJ Transit app
```

## MVP scope (rail + bus)
Implemented as a skeleton: home/saved stations, live departures board (track #
front-and-center, confidence/freshness badges), service alerts, ticket hand-off.

## Not yet built (next)
- Add-station search UI; persist favorites via SwiftData
- Map view (MapKit) + live vehicle positions
- Onboard "upcoming stops" view; transfer flags in trip planner
- Push notifications (APNs) for saved-trip alerts
- Widgets / Live Activities / Watch app

> Note: these sources are written for Xcode and cannot be compiled on Linux
> (no Apple SDKs). They are validated by review and by the matching backend
> contract tests; build them in Xcode.
