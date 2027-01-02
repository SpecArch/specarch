import SwiftUI

struct NoteView: View {
    let title: () -> () -> String

    var body: some View {
        Text("Note")
            .navigationTitle(title()())
    }
}
