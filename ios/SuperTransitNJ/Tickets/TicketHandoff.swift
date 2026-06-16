import UIKit

/// Hands the rider off to the official NJ Transit app to buy/activate a ticket.
///
/// We deliberately do NOT sell or display tickets: a third-party app cannot do so
/// legally, and activated tickets use an anti-screenshot security animation
/// (see docs/PLAN.md §4). No documented deep-link scheme exists for the official
/// app (docs/OPEN-QUESTIONS.md Q7), so we open its App Store / universal link,
/// which launches the app if installed and otherwise offers the install.
enum TicketHandoff {
    /// Apple App Store listing for the official NJ TRANSIT Mobile App (id 589549928).
    static let appStoreURL = URL(string: "https://apps.apple.com/us/app/nj-transit/id589549928")!

    /// Opens the official app (or its store page). Call from the main actor.
    @MainActor
    static func openOfficialApp() {
        UIApplication.shared.open(appStoreURL)
    }
}
