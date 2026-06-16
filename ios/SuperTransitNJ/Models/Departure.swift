import Foundation

/// Mode of NJ Transit service. Mirrors the backend `transit.Mode`.
enum TransitMode: String, Codable, Sendable {
    case rail
    case bus
}

/// How much we trust a departure's real-time fields. Mirrors `transit.Confidence`.
///
/// SuperTransitNJ never shows a bare number: every departure is tagged with the
/// confidence the backend derived from how fresh the underlying NJ Transit data
/// was (see docs/PLAN.md §5).
enum Confidence: String, Codable, Sendable {
    case high
    case medium
    case low
}

/// Normalized departure status. Mirrors `transit.Status`.
enum DepartureStatus: String, Codable, Sendable {
    case scheduled
    case onTime = "on_time"
    case delayed
    case boarding
    case departed
    case cancelled
}

/// A reconciled, rider-facing departure as served by the backend `/v1/departures`.
struct Departure: Codable, Identifiable, Sendable {
    let mode: TransitMode
    let tripId: String
    let line: String
    let destination: String
    let scheduledTime: Date
    let track: String?
    let status: DepartureStatus
    let delayMinutes: Int?
    let vehicleId: String?
    let confidence: Confidence
    let lastUpdated: Date

    /// Stable identity for SwiftUI lists.
    var id: String { "\(mode.rawValue)-\(tripId)-\(scheduledTime.timeIntervalSince1970)" }
}

/// Response envelope for `/v1/departures`.
struct DeparturesResponse: Codable, Sendable {
    let station: String
    let fetchedAt: Date
    let departures: [Departure]
    let disclaimer: String
}

/// A service alert as served by `/v1/alerts`. Mirrors `transit.Alert`.
struct ServiceAlert: Codable, Identifiable, Sendable {
    let id: String
    let mode: TransitMode
    let lines: [String]
    let header: String
    let description: String
    let severity: String
    let updatedAt: Date
}

/// Response envelope for `/v1/alerts`.
struct AlertsResponse: Codable, Sendable {
    let alerts: [ServiceAlert]
    let disclaimer: String
}
