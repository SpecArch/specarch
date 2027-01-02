import SwiftUI

struct NoteView: View {
    let title: () -> () -> String
    let key: () -> () -> String

    var mode: String? {
        ProcessInfo.processInfo.environment[key()()]
    }

    var body: some View {
        Text("Note")
            .navigationTitle(title()())
    }
}
