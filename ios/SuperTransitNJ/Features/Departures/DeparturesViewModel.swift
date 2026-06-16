import Foundation
import Observation

/// Drives the departures board for a single station. Auto-refreshes so the board
/// stays live without the rider pulling to refresh (a complaint about the
/// official app, which required exiting and re-entering a stop).
@MainActor
@Observable
final class DeparturesViewModel {
    enum LoadState {
        case idle
        case loading
        case loaded(DeparturesResponse)
        case failed(String)
    }

    let station: String
    private let api: APIClient
    private let refreshInterval: Duration

    private(set) var state: LoadState = .idle
    private var refreshTask: Task<Void, Never>?

    init(station: String, api: APIClient, refreshInterval: Duration = .seconds(30)) {
        self.station = station
        self.api = api
        self.refreshInterval = refreshInterval
    }

    /// Loads once, then keeps refreshing until `stop()` (or the view disappears).
    func start() {
        guard refreshTask == nil else { return }
        refreshTask = Task { [weak self] in
            guard let self else { return }
            await self.load()
            while !Task.isCancelled {
                try? await Task.sleep(for: self.refreshInterval)
                if Task.isCancelled { break }
                await self.load()
            }
        }
    }

    func stop() {
        refreshTask?.cancel()
        refreshTask = nil
    }

    func load() async {
        if case .idle = state { state = .loading }
        do {
            let response = try await api.departures(station: station)
            state = .loaded(response)
        } catch {
            // Keep showing the last good board if we already have one (offline).
            if case .loaded = state { return }
            state = .failed((error as? LocalizedError)?.errorDescription ?? "Couldn't load departures.")
        }
    }
}
