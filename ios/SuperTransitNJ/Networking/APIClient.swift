import Foundation

/// Errors surfaced by `APIClient`.
enum APIError: Error, LocalizedError {
    case badURL
    case http(Int)
    case decoding(Error)
    case transport(Error)

    var errorDescription: String? {
        switch self {
        case .badURL: return "Invalid request URL."
        case .http(let code): return "Server returned status \(code)."
        case .decoding: return "Couldn't read the server response."
        case .transport: return "Network problem. Check your connection."
        }
    }
}

/// Talks to the SuperTransitNJ backend — never directly to NJ Transit, so API
/// credentials and rate limits stay server-side (see docs/PLAN.md §7).
///
/// Uses URLSession's `URLCache` so the last good response is available offline,
/// addressing the "tickets/data unusable without signal" complaint for read data.
actor APIClient {
    private let baseURL: URL
    private let session: URLSession
    private let decoder: JSONDecoder

    init(baseURL: URL, session: URLSession = .shared) {
        self.baseURL = baseURL
        self.session = session
        let decoder = JSONDecoder()
        decoder.dateDecodingStrategy = .iso8601
        self.decoder = decoder
    }

    /// Cached, reconciled departures for a station ID.
    func departures(station: String) async throws -> DeparturesResponse {
        var components = URLComponents(url: baseURL.appendingPathComponent("v1/departures"),
                                       resolvingAgainstBaseURL: false)
        components?.queryItems = [URLQueryItem(name: "station", value: station)]
        guard let url = components?.url else { throw APIError.badURL }
        return try await get(url)
    }

    /// Current service alerts.
    func alerts() async throws -> AlertsResponse {
        let url = baseURL.appendingPathComponent("v1/alerts")
        return try await get(url)
    }

    private func get<T: Decodable>(_ url: URL) async throws -> T {
        var request = URLRequest(url: url)
        request.cachePolicy = .returnCacheDataElseLoad // offline-resilient reads
        do {
            let (data, response) = try await session.data(for: request)
            guard let http = response as? HTTPURLResponse else { throw APIError.http(-1) }
            guard (200..<300).contains(http.statusCode) else { throw APIError.http(http.statusCode) }
            do {
                return try decoder.decode(T.self, from: data)
            } catch {
                throw APIError.decoding(error)
            }
        } catch let error as APIError {
            throw error
        } catch {
            throw APIError.transport(error)
        }
    }
}
