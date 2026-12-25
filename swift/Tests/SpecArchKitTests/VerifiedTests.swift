import Foundation
import Testing
@testable import SpecArchKit

/// What an approval and a gate's lock leave out of a file, and what they do
/// not: the table of the Go build's TestStrip, so both builds give a file
/// the same digest. Without a want, the text stays as it is.
@Test(arguments: [
    ("by hand, over lines, last", "design/d.yaml", "enums:\n  A:\n    type: string\n    verified:\n      - by: a\n\n        text: x\n    # of B\n  B: {}\n", "enums:\n  A:\n    type: string\n    # of B\n  B: {}\n"),
    ("list at the key's own depth", "design/d.yaml", "enums:\n  A:\n    verified:\n    - by: a\n    type: string\n", "enums:\n  A:\n    type: string\n"),
    ("flow, last, both keys", "design/d.yaml", "enums:\n  A: { type: string, verified: { name: \"a, }\" }, x-verified: 1 }\n", "enums:\n  A: { type: string }\n"),
    ("flow, between", "design/d.yaml", "enums:\n  A: { type: string, x-verified: [1, 2], enum: [a] }\n", "enums:\n  A: { type: string, enum: [a] }\n"),
    ("flow, alone", "design/d.yaml", "enums:\n  A: { verified: { by: a } }\n", "enums:\n  A: {  }\n"),
    ("flow, characters of more than one byte", "design/d.yaml", "enums:\n  A: { title: \"é𝄞\", verified: { name: \"É\" }, type: string }\n", "enums:\n  A: { title: \"é𝄞\", type: string }\n"),
    ("a test", "tests/one/test.yaml", "level: unit\nverified: { by: a }\n", "level: unit\n"),
    ("a property of that name", "design/d.yaml", "entities:\n  A:\n    properties:\n      verified: { type: boolean }\n", nil),
    ("a section of that name", "design/d.yaml", "enums:\n  verified:\n    type: string\n", nil),
    ("a path item", "design/d.yaml", "paths:\n  /a:\n    x-verified: 1\n    get: {}\n", nil),
    ("a case's own files", "tests/one/input/specarch.yaml", "info:\n  verified: 1\n", nil),
    ("an implementation file", "implementation/go/a.go.specarch-implementation.yaml", "decisions:\n  A:\n    verified: 1\n", nil),
    ("carriage returns", "design/d.yaml", "enums:\r\n  A:\r\n    verified:\r\n      by: a\r\n    type: string\r\n", "enums:\r\n  A:\r\n    type: string\r\n"),
    ("an unquoted time", "design/d.yaml", "enums:\n  A:\n    verified: { at: 2026-12-25T23:50:00+07:00 }\n    type: string\n", "enums:\n  A:\n    type: string\n"),
    ("the key twice", "design/d.yaml", "enums:\n  A:\n    verified: 1\n    type: string\n    verified: 2\n", "enums:\n  A:\n    type: string\n"),
    ("an alias", "design/d.yaml", "enums:\n  A: &a\n    verified: 1\n    type: string\n  B: *a\n", "enums:\n  A: &a\n    type: string\n  B: *a\n"),
    ("unreadable", "design/d.yaml", "enums:\n  A:\n    verified: 1\n    type: string\n  B: [\n", nil),
] as [(String, String, String, String?)])
func stripTicksLeavesOutTicksAlone(name: String, rel: String, text: String, want: String?) {
    #expect(String(decoding: stripTicks(rel, Data(text.utf8)), as: UTF8.self) == want ?? text, "\(name)")
}

/// The time of a tick, as the Go build's TestInstant reads it.
@Test(arguments: [
    ("2026-12-25T23:50:00+07:00", true), ("2026-12-25t23:50:00.125z", true), ("2028-02-29T00:00:00-23:59", true),
    ("2026-12-31T23:59:60Z", true), ("2027-01-01T06:59:60+07:00", true), ("2026-12-31T18:59:60-05:00", true),
    ("2026-12-31T23:59:60+07:00", false), ("2026-02-29T00:00:00Z", false), ("2026-12-25T9:50:00Z", false),
    ("2026-12-25T23:50:00,5Z", false), ("2026-12-25T23:50:00", false), ("2026-12-25 23:50:00Z", false),
    ("2026-12-25T24:00:00Z", false), ("2026-12-25T23:50:00+24:00", false), ("2026-12-25T23:50:00Z\n", false),
    ("2026-12-25T23:50:00+07:00 ", false),
])
func tickTimeIsAnInstant(text: String, want: Bool) {
    #expect(isDateTime(text) == want, "\(text)")
}

/// The digest of a tick is of the element's canonical JSON without its
/// ticks, so its layout does not count. The Go build's TestDigest has the
/// same texts and the same digest.
@Test(arguments: ["b: 0x10\na: \"é\"\n", "# note\na: é\nverified: { by: a }\nx-verified: 1\nb: 16.0\n"])
func tickDigestIsOfTheContent(text: String) throws {
    #expect(tickDigest(try #require(parseYAML(text).root)) == "2cfb385b41e2")
}
