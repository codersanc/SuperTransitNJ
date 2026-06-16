import SwiftUI

/// Service alerts filtered to the rider's lines. Proactive, timely disruption
/// info is one of the biggest gaps in the official app (docs/PLAN.md §3, #5/#8).
struct AlertsView: View {
    let api: APIClient
    @State private var alerts: [ServiceAlert] = []
    @State private var errorMessage: String?

    var body: some View {
        List {
            ForEach(alerts) { alert in
                VStack(alignment: .leading, spacing: 4) {
                    Text(alert.header).font(.headline)
                    if !alert.description.isEmpty {
                        Text(alert.description).font(.subheadline).foregroundStyle(.secondary)
                    }
                    Text(alert.lines.joined(separator: " · "))
                        .font(.caption).foregroundStyle(.tint)
                }
                .padding(.vertical, 4)
            }
        }
        .overlay {
            if let errorMessage {
                ContentUnavailableView("Can't load alerts", systemImage: "exclamationmark.triangle", description: Text(errorMessage))
            } else if alerts.isEmpty {
                ContentUnavailableView("No active alerts", systemImage: "checkmark.circle")
            }
        }
        .navigationTitle("Alerts")
        .task { await load() }
        .refreshable { await load() }
    }

    private func load() async {
        do {
            alerts = try await api.alerts().alerts
            errorMessage = nil
        } catch {
            errorMessage = (error as? LocalizedError)?.errorDescription ?? "Something went wrong."
        }
    }
}
