import XCTest
@testable import SuperTransitNJ

/// Verifies the iOS models decode the backend's `/v1/departures` JSON exactly,
/// keeping the Swift `Departure` in lockstep with the Go `transit.Departure`.
final class DepartureDecodingTests: XCTestCase {
    private func decoder() -> JSONDecoder {
        let d = JSONDecoder()
        d.dateDecodingStrategy = .iso8601
        return d
    }

    func testDecodeDeparturesResponse() throws {
        let json = """
        {
          "station": "NY",
          "fetchedAt": "2026-06-16T08:00:00Z",
          "departures": [
            {
              "mode": "rail",
              "tripId": "3850",
              "line": "Northeast Corridor",
              "destination": "New York Penn",
              "scheduledTime": "2026-06-16T08:10:00Z",
              "track": "5",
              "status": "on_time",
              "confidence": "high",
              "lastUpdated": "2026-06-16T07:59:55Z"
            }
          ],
          "disclaimer": "Data provided by NJ TRANSIT…"
        }
        """.data(using: .utf8)!

        let response = try decoder().decode(DeparturesResponse.self, from: json)
        XCTAssertEqual(response.station, "NY")
        XCTAssertEqual(response.departures.count, 1)

        let dep = try XCTUnwrap(response.departures.first)
        XCTAssertEqual(dep.tripId, "3850")
        XCTAssertEqual(dep.track, "5")
        XCTAssertEqual(dep.status, .onTime)
        XCTAssertEqual(dep.confidence, .high)
        XCTAssertNil(dep.delayMinutes) // omitted in JSON -> nil, not invented
    }

    func testDecodeCancelledWithoutTrack() throws {
        let json = """
        {
          "station": "NWK",
          "fetchedAt": "2026-06-16T08:00:00Z",
          "departures": [
            {
              "mode": "rail",
              "tripId": "3854",
              "line": "NEC",
              "destination": "Trenton",
              "scheduledTime": "2026-06-16T08:20:00Z",
              "status": "cancelled",
              "confidence": "high",
              "lastUpdated": "2026-06-16T07:40:00Z"
            }
          ],
          "disclaimer": "…"
        }
        """.data(using: .utf8)!

        let response = try decoder().decode(DeparturesResponse.self, from: json)
        let dep = try XCTUnwrap(response.departures.first)
        XCTAssertEqual(dep.status, .cancelled)
        XCTAssertNil(dep.track)
    }
}
