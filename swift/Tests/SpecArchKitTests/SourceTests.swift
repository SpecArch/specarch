import Foundation
import Testing

@testable import SpecArchKit

/// The line of a second document is its --- line, or its first line of
/// content when it has none, counted by every line break of YAML 1.1. The Go
/// build's TestSecondDocument has the same texts.
@Test func secondDocumentLine() {
    for (name, text, want) in [
        ("one document", "a: 1\n", 0),
        ("one document with markers", "---\na: 1\n...\n", 0),
        ("the marker", "a: 1\n---\n\n# note\nb: 2\n", 2),
        ("after a first marker", "---\na: 1\n---\nb: 2\n", 3),
        ("after a comment and a directive", "# note\n%YAML 1.1\n---\na: 1\n---\nb: 2\n", 5),
        ("a directive before the marker", "a: 1\n...\n%YAML 1.1\n---\nb: 2\n", 4),
        ("no marker", "a: 1\n...\n\nb: 2\n", 4),
        ("nothing after the marker", "a: 1\n---\n", 2),
        ("content on the marker's line", "a: 1\n--- b\n", 2),
        ("not a marker", "a: 1\n---b: 2\n", 0),
        ("other line breaks", "a: 1\r\nb: 2\rc: 3\u{85}---\nd: 4\n", 4),
        ("the line breaks of Unicode", "a: 1\u{2028}b: 2\u{2029}---\nd: 4\n", 3),
        ("a byte order mark before a comment", "\u{FEFF}# note\n---\na: 1\n---\nb: 2\n", 4),
    ] {
        #expect(secondDocument(text) == want, "\(name)")
    }
}

/// The empty value of a key written with ? is at its key. One with an anchor
/// is at the anchor, and so is each alias of it. The Go build's
/// TestEmptyValuePlace and TestEmptyValueOfAlias have the same texts.
@Test func emptyValuePlace() {
    for (name, text, keys, line, column) in [
        ("a question", "k:\n  ? a # note\n", ["a"], 2, 5),
        ("the key on the next line", "k:\n  ?\n\n    a\n  ? b\n", ["a"], 4, 5),
        ("a colon", "k:\n  a:\n  b: 1\n", ["a"], 2, 5),
        ("a key that ends with a question mark", "k:\n  a?:\n", ["a?"], 2, 6),
        ("after other line breaks", "k:\r  ? a # note\r", ["a"], 2, 5),
        ("an anchor", "k:\n  ? a\n  : &e\n", ["a"], 3, 5),
        ("the alias has a question", "k:\n  a: &e\n  ? b\n  : *e\n", ["a", "b"], 2, 6),
        ("the anchor has a question", "k:\n  ? a\n  : &e\n  b: *e\n", ["a", "b"], 3, 5),
    ] {
        let doc = parseYAML(text)
        #expect(doc.problems.isEmpty, "\(name)")
        for key in keys {
            let value = doc.root?.child("k")?.child(key)
            #expect(value?.line == line && value?.column == column, "\(name): \(key)")
        }
    }
}

/// A file with CR LF line ends that does not parse gives the same errors, and
/// keeps the same entries, as the file with a line feed only. The Go build's
/// TestReadableOfCRLF has the same texts.
@Test func readableOfCRLF() {
    for (name, text) in [
        ("a key with entries below it", "k:\n  a:\n    \"b: 1\n  c: 2\n"),
        ("an empty line before a broken entry", "k:\n  a: 1\n\n  b: [1\n  c: 2\n"),
        ("a list item alone on its line", "k:\n  -\n    \"a: 1\n  - b: 2\n"),
        ("only broken lines", "k:\n  \"a: 1\n  \"b: 2\n"),
        ("a line indented with a tab", "k:\n  a: 1\n\tb: 2\n  c: 3\n"),
        ("a second document", "k:\n  \"a: 1\nl: 2\n---\nb: 2\n"),
        ("a marker before the first document", "...\nk:\n  a: [1\n  b: 2\n"),
        ("no line end after the last line", "k:\n  a: 1\n  b: [1"),
    ] {
        let want = parseYAML(text)
        #expect(!want.problems.isEmpty, "\(name)")
        let got = parseYAML(text.replacingOccurrences(of: "\n", with: "\r\n"))
        #expect(got.problems.map { "\($0)" } == want.problems.map { "\($0)" }, "\(name)")
        #expect(got.held == want.held, "\(name)")
        #expect("\(got.value)" == "\(want.value)", "\(name)")
    }
}

/// A flow collection and a repeated key read the same with CR LF line ends as
/// with a line feed only, also in a file that parses. The Go build's
/// TestFlowOfCRLF has the same texts.
@Test func flowOfCRLF() {
    for (name, text, problems) in [
        ("a key's ? alone on its line", "k: [\n  ?\n    a\n    : 1]\n", 0),
        ("a ? inside a value", "k: [a,\n  b?c]\n", 1),
        ("a tag on the line before the collection", "k: !t\n  [a, b?c]\n", 1),
        ("a collection not closed below a block scalar", "a: |\n  x\n\n  - [\nb: !t\n  {a: 1\n", 1),
        ("a repeated key", "k:\n  a: 1\n  a: 2\n", 1),
    ] {
        let want = parseYAML(text).problems.map { "\($0)" }
        #expect(want.count == problems, "\(name)")
        let got = parseYAML(text.replacingOccurrences(of: "\n", with: "\r\n")).problems.map { "\($0)" }
        #expect(got == want, "\(name)")
    }
}

/// The sentences of a text are the same with CR LF line ends as with a line
/// feed only. A quoted value can hold them, written with escapes.
@Test func sentencesOfCRLF() {
    let text = "# Head\n\nOne here. Two here.\n\n- Three\n- Four\n\n```\ncode\n```\n\nFive"
    #expect(sentences(text).count == 6)
    #expect(sentences(text.replacingOccurrences(of: "\n", with: "\r\n")) == sentences(text))
}

/// A text's lines are split at each line feed, without the carriage return
/// before it. The Go build's TestLines has the same texts.
@Test func linesOfText() {
    for (text, want) in [
        ("", [""]),
        ("a\nb\n", ["a", "b", ""]),
        ("a\r\n\r\nb\r\n", ["a", "", "b", ""]),
        ("a\r\nb\nc\r", ["a", "b", "c"]),
        ("a\rb\r\r\nc", ["a\rb\r", "c"]),
    ] {
        #expect(textLines(text) == want)
    }
}
