import SwiftUI

/// App entry point. The backend base URL is read from the app's Info.plist key
/// `STNJBackendBaseURL` so it can differ per build configuration (dev/prod).
@main
struct SuperTransitNJApp: App {
    private let api: APIClient

    init() {
        let urlString = Bundle.main.object(forInfoDictionaryKey: "STNJBackendBaseURL") as? String
            ?? "http://localhost:8080"
        let baseURL = URL(string: urlString) ?? URL(string: "http://localhost:8080")!
        api = APIClient(baseURL: baseURL)
    }

    var body: some Scene {
        WindowGroup {
            HomeView(api: api)
        }
    }
}
