import SwiftUI

/// The app's home: the rider's saved stations, each one tap from a live board.
/// "Information in ≤1 tap" is the core design principle (docs/PLAN.md §5).
struct HomeView: View {
    let api: APIClient
    @State private var store = SavedStationsStore()
    @State private var stations: [SavedStation] = []

    var body: some View {
        NavigationStack {
            List {
                Section("Saved stations") {
                    ForEach(stations) { station in
                        NavigationLink(value: station) {
                            stationRow(station)
                        }
                    }
                    .onDelete(perform: delete)
                }
            }
            .navigationTitle("SuperTransitNJ")
            .navigationDestination(for: SavedStation.self) { station in
                DeparturesView(station: station.id, stationName: station.name, api: api)
            }
            .overlay {
                if stations.isEmpty {
                    ContentUnavailableView("No saved stations",
                                           systemImage: "star",
                                           description: Text("Add a station to see live departures here."))
                }
            }
            .onAppear { stations = store.load() }
        }
    }

    private func stationRow(_ station: SavedStation) -> some View {
        HStack {
            Image(systemName: station.mode == .rail ? "tram.fill" : "bus.fill")
                .foregroundStyle(.tint)
            VStack(alignment: .leading) {
                Text(station.name).font(.headline)
                Text(station.mode == .rail ? "Rail" : "Bus")
                    .font(.caption).foregroundStyle(.secondary)
            }
        }
    }

    private func delete(at offsets: IndexSet) {
        stations.remove(atOffsets: offsets)
        store.save(stations)
    }
}
