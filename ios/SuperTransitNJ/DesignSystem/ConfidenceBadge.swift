import SwiftUI

/// A small badge communicating data trust + freshness. This is the visual
/// embodiment of the "be honest about the data" principle (docs/PLAN.md §5):
/// riders see at a glance whether a time is confirmed-live or just scheduled.
struct ConfidenceBadge: View {
    let confidence: Confidence
    let lastUpdated: Date

    var body: some View {
        HStack(spacing: 4) {
            Circle()
                .fill(color)
                .frame(width: 8, height: 8)
            Text(label)
                .font(.caption2.weight(.semibold))
                .foregroundStyle(color)
        }
        .accessibilityElement(children: .combine)
        .accessibilityLabel("\(label). Updated \(freshnessText).")
    }

    private var color: Color {
        switch confidence {
        case .high: return .green
        case .medium: return .orange
        case .low: return .secondary
        }
    }

    private var label: String {
        switch confidence {
        case .high: return "Live"
        case .medium: return "Live · aging"
        case .low: return "Scheduled"
        }
    }

    /// Relative freshness, e.g. "12s ago".
    private var freshnessText: String {
        let formatter = RelativeDateTimeFormatter()
        formatter.unitsStyle = .short
        return formatter.localizedString(for: lastUpdated, relativeTo: Date())
    }
}
