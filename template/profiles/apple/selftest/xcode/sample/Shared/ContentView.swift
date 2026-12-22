import SwiftUI

struct ContentView: View {
    var body: some View {
        Text(Greeting.hello("agentloop"))
            .accessibilityIdentifier("greeting")
            .padding()
    }
}
