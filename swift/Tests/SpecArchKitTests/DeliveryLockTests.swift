import Foundation
import Testing
@testable import SpecArchKit

/// A stage under a folder that cannot be searched is a read error with the
/// system's text, never a stage with no folder, and a locked file under it
/// is not a file that does not exist. The Go build has the same test: both
/// skip a stage only when it does not exist.
@Test func lockedFilesNamesAFolderThatCannotBeSearched() throws {
    if geteuid() == 0 { return } // taking the search permission off a folder does not stop root
    let dir = NSTemporaryDirectory() + "specarch-lock-" + UUID().uuidString
    let specDir = dir + "/spec"
    let file = specDir + "/requirements/loans.yaml"
    try FileManager.default.createDirectory(atPath: specDir + "/requirements", withIntermediateDirectories: true)
    try Data("requirements: {}\n".utf8).write(to: URL(fileURLWithPath: file))
    defer {
        chmod(specDir, 0o755)
        try? FileManager.default.removeItem(atPath: dir)
    }
    // The stage design has no folder, so it adds nothing.
    #expect(try lockedFiles(specDir, ["design", "requirements"]).map(\.path) == ["requirements/loans.yaml"])

    #expect(chmod(specDir, 0) == 0)
    do {
        _ = try lockedFiles(specDir, ["requirements"])
        Issue.record("lockedFiles read a stage under a folder that cannot be searched")
    } catch let e as LockReadError {
        #expect(e.path == "requirements")
        #expect(e.text == "permission denied")
    }
    do {
        _ = try fileDigest(specDir, "requirements/loans.yaml")
        Issue.record("fileDigest read a file under a folder that cannot be searched")
    } catch {
        // Not "no such file or directory", so the scope lock does not say removed.
        #expect(plainIOError(error) == "permission denied")
    }
}
