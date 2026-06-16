import Foundation

/// A station the rider has saved to their home screen. Persisted locally so the
/// rider's favorites survive app updates — directly addressing the complaint that
/// the official redesign dropped saved favorites (docs/PLAN.md §3, pain point #9).
struct SavedStation: Codable, Identifiable, Hashable, Sendable {
    let id: String       // NJ Transit station/stop ID, e.g. "NY"
    let name: String     // Display name, e.g. "New York Penn Station"
    let mode: TransitMode
}

/// Lightweight persistence for saved stations using UserDefaults (JSON-encoded).
/// A later version can migrate this to SwiftData (see docs/PLAN.md §8).
@MainActor
final class SavedStationsStore {
    private let key = "saved_stations.v1"
    private let defaults: UserDefaults

    init(defaults: UserDefaults = .standard) {
        self.defaults = defaults
    }

    func load() -> [SavedStation] {
        guard let data = defaults.data(forKey: key),
              let stations = try? JSONDecoder().decode([SavedStation].self, from: data)
        else { return Self.starterStations }
        return stations
    }

    func save(_ stations: [SavedStation]) {
        if let data = try? JSONEncoder().encode(stations) {
            defaults.set(data, forKey: key)
        }
    }

    /// A few common rail hubs so the app isn't empty on first launch.
    static let starterStations: [SavedStation] = [
        SavedStation(id: "NY", name: "New York Penn Station", mode: .rail),
        SavedStation(id: "NWK", name: "Newark Penn Station", mode: .rail),
        SavedStation(id: "HOB", name: "Hoboken Terminal", mode: .rail),
    ]
}
