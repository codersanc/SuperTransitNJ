import SwiftUI

/// The live departures board for a station: the core screen of the MVP.
struct DeparturesView: View {
    @State private var viewModel: DeparturesViewModel

    init(station: String, stationName: String, api: APIClient) {
        self.stationName = stationName
        _viewModel = State(initialValue: DeparturesViewModel(station: station, api: api))
    }

    private let stationName: String

    var body: some View {
        content
            .navigationTitle(stationName)
            .toolbar {
                ToolbarItem(placement: .topBarTrailing) {
                    Button {
                        TicketHandoff.openOfficialApp()
                    } label: {
                        Label("Buy ticket", systemImage: "ticket")
                    }
                }
            }
            .task { viewModel.start() }
            .onDisappear { viewModel.stop() }
    }

    @ViewBuilder
    private var content: some View {
        switch viewModel.state {
        case .idle, .loading:
            ProgressView("Loading departures…")
                .frame(maxWidth: .infinity, maxHeight: .infinity)
        case .failed(let message):
            ContentUnavailableView {
                Label("Can't load departures", systemImage: "wifi.exclamationmark")
            } description: {
                Text(message)
            } actions: {
                Button("Try again") { Task { await viewModel.load() } }
            }
        case .loaded(let response):
            List {
                Section {
                    ForEach(response.departures) { DepartureRow(departure: $0) }
                } footer: {
                    Text(response.disclaimer).font(.caption2)
                }
            }
            .listStyle(.plain)
            .refreshable { await viewModel.load() }
            .overlay(alignment: .bottom) {
                if response.departures.isEmpty {
                    ContentUnavailableView("No upcoming departures", systemImage: "tram")
                }
            }
        }
    }
}
