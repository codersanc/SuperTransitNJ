import SwiftUI

/// One row of the departures board. Surfaces the **track number prominently** —
/// the single most-requested NJ Transit feature, buried ~5 taps deep in the
/// official app (docs/PLAN.md §3, pain point #6).
struct DepartureRow: View {
    let departure: Departure

    var body: some View {
        HStack(alignment: .center, spacing: 12) {
            VStack(alignment: .leading, spacing: 4) {
                Text(departure.destination)
                    .font(.headline)
                    .lineLimit(1)
                HStack(spacing: 8) {
                    Text(departure.line)
                        .font(.subheadline)
                        .foregroundStyle(.secondary)
                    ConfidenceBadge(confidence: departure.confidence,
                                    lastUpdated: departure.lastUpdated)
                }
            }

            Spacer(minLength: 8)

            VStack(alignment: .trailing, spacing: 4) {
                Text(timeText)
                    .font(.title3.weight(.semibold).monospacedDigit())
                statusView
            }

            trackBadge
        }
        .padding(.vertical, 6)
        .accessibilityElement(children: .combine)
    }

    private var timeText: String {
        departure.scheduledTime.formatted(date: .omitted, time: .shortened)
    }

    @ViewBuilder
    private var statusView: some View {
        switch departure.status {
        case .cancelled:
            Text("Cancelled").font(.caption.weight(.bold)).foregroundStyle(.red)
        case .delayed:
            let mins = departure.delayMinutes.map { " \($0)m" } ?? ""
            Text("Delayed\(mins)").font(.caption.weight(.semibold)).foregroundStyle(.orange)
        case .boarding:
            Text("Boarding").font(.caption.weight(.bold)).foregroundStyle(.green)
        case .onTime:
            Text("On time").font(.caption).foregroundStyle(.green)
        case .departed:
            Text("Departed").font(.caption).foregroundStyle(.secondary)
        case .scheduled:
            Text("Scheduled").font(.caption).foregroundStyle(.secondary)
        }
    }

    /// Prominent, glanceable track indicator. Shows a dash when the feed omits it
    /// (NJ Transit marks track optional) rather than inventing a number.
    private var trackBadge: some View {
        VStack(spacing: 2) {
            Text("TRACK")
                .font(.system(size: 9, weight: .heavy))
                .foregroundStyle(.secondary)
            Text(departure.track ?? "—")
                .font(.title2.weight(.bold).monospacedDigit())
                .foregroundStyle(departure.track == nil ? .secondary : .primary)
        }
        .frame(minWidth: 48)
        .padding(.vertical, 6)
        .padding(.horizontal, 8)
        .background(.quaternary, in: RoundedRectangle(cornerRadius: 10))
        .accessibilityLabel(departure.track.map { "Track \($0)" } ?? "Track not yet assigned")
    }
}
