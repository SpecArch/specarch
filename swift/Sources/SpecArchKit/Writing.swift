import Foundation

// The writing standard (ADR-256): the text of a specification follows
// Simplified Technical English, in the style of ASD-STE100, unless
// info.writingStandard names bits, Bahasa Indonesia Teknik Sederhana
// (ADR-258, Bits.swift), a list of ste and bits, or none. The check finds
// only what a rule can
// measure: a sentence over the word limit, a passive that names its agent
// with "by", and an idiom from a short closed list. Every finding is a
// warning. The Go build's internal/validate/writing.go is the same check.

let writingStandardSTE = "ste"
let writingStandardBITS = "bits"

/// The common English function words that mark a text as English, counted
/// against bitsScore when a specification names both standards.
let englishMarkers: Set<String> = [
    "a", "an", "and", "are", "as", "at", "be", "by",
    "each", "for", "from", "if", "in", "is", "it", "must",
    "not", "of", "on", "or", "that", "the", "this", "to",
    "when", "will", "with",
]

/// The count of the English marker words of a text, as bitsScore counts
/// the Indonesian ones.
func englishScore(_ text: String) -> Int {
    fields(text).filter { englishMarkers.contains(asciiLower(trimNotWordChar($0))) }.count
}

/// The standard a text is checked by: the only one, or, when the file names
/// ste and bits, the one whose language has more marker words in the text,
/// and the first named on a tie.
func standardOf(_ standards: [String], _ text: String) -> String {
    if standards.count == 1 { return standards[0] }
    let id = bitsScore(text), en = englishScore(text)
    if id > en { return writingStandardBITS }
    if en > id { return writingStandardSTE }
    return standards[0]
}

let instructionWordLimit = 20
let descriptionWordLimit = 25

/// The keys whose text the check reads, with the kind of text each holds.
/// An instruction key is read only in a step (isStep).
let writingKeys: [String: String] = [
    "description": "description",
    "summary": "description",
    "statement": "description",
    "definition": "description",
    "acceptance": "description",
    "context": "description",
    "decision": "description",
    "consequences": "description",
    "why": "description",
    "effect": "description",
    "scenario": "description",
    "action": "instruction",
    "check": "instruction",
]

/// A form of "be", at most one adverb in -ly, a past participle and "by".
let passiveWithAgent = try! NSRegularExpression(pattern: "(?:^|[^A-Za-z0-9_])((?:is|are|was|were|be|been|being) (?:[A-Za-z]+ly )?(?:[A-Za-z]+ed|built|chosen|done|drawn|found|given|held|kept|known|left|made|meant|put|read|run|seen|sent|set|shown|taken|told|written) by)(?:$|[^A-Za-z0-9_])", options: [.caseInsensitive])

/// SpecArch's own short closed list of idioms and figures of speech.
let writingIdioms = [
    "a piece of cake",
    "at the end of the day",
    "back to square one",
    "ballpark figure",
    "bells and whistles",
    "bite the bullet",
    "by and large",
    "cut corners",
    "drop the ball",
    "game changer",
    "heavy lifting",
    "hit the ground running",
    "in a nutshell",
    "jump through hoops",
    "keep an eye on",
    "low-hanging fruit",
    "move the needle",
    "moving target",
    "on the back burner",
    "on the fly",
    "on the same page",
    "out of the box",
    "rule of thumb",
    "silver bullet",
    "the bottom line",
    "think outside the box",
    "touch base",
    "under the hood",
    "up in the air",
]

let idiomPattern = try! NSRegularExpression(pattern: "(?:^|[^A-Za-z0-9_])(" + writingIdioms.joined(separator: "|") + ")(?:$|[^A-Za-z0-9_])", options: [.caseInsensitive])

/// A span in double quotes, straight or curly: a phrase the text mentions.
/// The passive and idiom rules do not read it; its words still count.
let quotedText = try! NSRegularExpression(pattern: "\"[^\"]*\"|\u{201C}[^\u{201D}]*\u{201D}")

/// The keys that hold a list of steps whose action and check are
/// instructions.
let stepLists: Set<String> = ["steps", "rollback", "response"]

/// Whether the mapping at path is a step whose action and check hold an
/// instruction: an item of a list of steps, and not a step of a flow.
func isStep(_ path: [String]) -> Bool {
    let n = path.count
    guard n >= 2, stepLists.contains(path[n - 2]), Int(path[n - 1]) != nil else { return false }
    return n < 4 || path[n - 4] != "flows"
}

/// The keys read only in a rule of a principle, whose design, code and
/// named review are prose (ADR-264); elsewhere they are names.
private let principleKeys: Set<String> = ["design", "code", "review"]

/// The kind of text the check reads under key in the mapping at path, or
/// nil when it does not read it.
func proseKind(_ key: String, _ path: [String]) -> String? {
    let kind = writingKeys[key]
    if kind == "instruction" && !isStep(path) { return nil }
    if principleKeys.contains(key), path.count >= 4, path[0] == "principles", path[2] == "rules" { return "description" }
    return kind
}

/// Calls fn on every mapping in the tree, with its path, as walk does, but
/// does not go into a value that is data (dataValue).
func walkProse(_ n: YNode?, _ path: [String], _ fn: (YNode, [String]) -> Void) {
    guard let n else { return }
    switch n.kind {
    case .mapping:
        fn(n, path)
        for p in n.pairs where !dataValue(n, p.key.value, p.value, path) {
            walkProse(p.value, path + [p.key.value], fn)
        }
    case .sequence:
        for (i, item) in n.items.enumerated() { walkProse(item, path + ["\(i)"], fn) }
    case .scalar:
        break
    }
}

/// Whether the value v of key in the mapping m at path holds names or data
/// of the system and no prose; see dataValue in the Go build.
func dataValue(_ m: YNode, _ key: String, _ v: YNode, _ path: [String]) -> Bool {
    switch key {
    case "valueDescriptions", "$value":
        return true
    case "examples":
        return v.kind == .sequence
    case "when", "then":
        let n = path.count
        return n >= 2 && path[n - 2] == "rules" && Int(path[n - 1]) != nil
    case "default", "const":
        guard let t = child(m, "type") else { return false }
        return t.kind == .scalar || t.kind == .sequence
    default:
        return false
    }
}

let sentenceAbbreviations: Set<String> = ["e.g.", "i.e.", "etc.", "cf.", "vs."]

let headingLine = try! NSRegularExpression(pattern: "^#{1,6} ")
let listMarker = try! NSRegularExpression(pattern: "^(?:[-*+]|[0-9]+[.)]) ")
let codeSpan = try! NSRegularExpression(pattern: "`[^`]*`")

extension Checker {
    /// The standards the text of the file follows, in the order its
    /// info.writingStandard names them: ste when the file gives none, and
    /// none when it says none. A value the check does not know is left out;
    /// the schema reports it.
    func writingStandards() -> [String] {
        guard let v = child(child(root, "info"), "writingStandard") else { return [writingStandardSTE] }
        let names = v.kind == .sequence ? v.items.map { str($0) } : [str(v)]
        var out: [String] = []
        for n in names where (n == writingStandardSTE || n == writingStandardBITS) && !out.contains(n) {
            out.append(n)
        }
        if out.isEmpty && names.count == 1 && names[0].isEmpty { return [writingStandardSTE] }
        return out
    }

    /// Warns of each text that breaks a measurable rule of the writing
    /// standard, once per text, naming every rule it breaks.
    func checkWritingStandard() {
        let standards = writingStandards()
        guard !standards.isEmpty else { return }
        walkProse(root, []) { n, path in
            for p in n.pairs {
                guard let kind = proseKind(p.key.value, path) else { continue }
                let at = path + [p.key.value]
                switch p.value.kind {
                case .scalar:
                    self.checkWriting(p.value, at, kind, standards)
                case .sequence:
                    for (i, item) in p.value.items.enumerated() where item.kind == .scalar {
                        self.checkWriting(item, at + ["\(i)"], kind, standards)
                    }
                case .mapping:
                    break
                }
            }
        }
    }

    func checkWriting(_ n: YNode, _ path: [String], _ kind: String, _ standards: [String]) {
        if standardOf(standards, n.value) == writingStandardBITS {
            let findings = bitsFindings(n.value, kind)
            if !findings.isEmpty {
                warn(n, pointer(path), .writingStandard,
                     "the text breaks the writing standard bits: \(findings.joined(separator: "; ")); \(bitsHint), or set info.writingStandard to none")
            }
            return
        }
        let findings = writingFindings(n.value, kind)
        if !findings.isEmpty {
            warn(n, pointer(path), .writingStandard,
                 "the text breaks the writing standard ste: \(findings.joined(separator: "; ")); write short active sentences, one idea each, or set info.writingStandard to none")
        }
    }
}

/// What a text of the given kind, instruction or description, breaks of the
/// measurable rules, sentence by sentence.
func writingFindings(_ text: String, _ kind: String) -> [String] {
    let (limit, name) = kind == "instruction" ? (instructionWordLimit, "an instruction") : (descriptionWordLimit, "a description")
    var out: [String] = []
    for (i, s) in sentences(text).enumerated() {
        let w = wordCount(s)
        if w > limit {
            out.append("sentence \(i + 1) has \(w) words, more than \(limit) for \(name)")
        }
        let used = quotedText.stringByReplacingMatches(in: s, range: NSRange(location: 0, length: (s as NSString).length), withTemplate: "\"\"")
        let ns = used as NSString
        if let m = passiveWithAgent.firstMatch(in: used, range: NSRange(location: 0, length: ns.length)) {
            out.append("sentence \(i + 1) is in the passive voice (\(quote(ns.substring(with: m.range(at: 1)).lowercased()))); put who acts first")
        }
        for m in idiomPattern.matches(in: used, range: NSRange(location: 0, length: ns.length)) {
            out.append("sentence \(i + 1) has the idiom \(quote(ns.substring(with: m.range(at: 1)).lowercased())); say it in plain words")
        }
    }
    return out
}

/// Whether a scalar is a space for the check: the White_Space characters,
/// as Go's unicode.IsSpace has them.
private func isSpace(_ c: Unicode.Scalar) -> Bool {
    CharacterSet.whitespacesAndNewlines.contains(c)
}

/// The parts of a text between runs of spaces, as Go's strings.Fields.
func fields(_ s: String) -> [String] {
    var out: [String] = []
    var cur = String.UnicodeScalarView()
    for c in s.unicodeScalars {
        if isSpace(c) {
            if !cur.isEmpty { out.append(String(cur)); cur = String.UnicodeScalarView() }
        } else {
            cur.append(c)
        }
    }
    if !cur.isEmpty { out.append(String(cur)) }
    return out
}

private func trimSpace(_ s: String) -> String {
    var scalars = Array(s.unicodeScalars)
    while let f = scalars.first, isSpace(f) { scalars.removeFirst() }
    while let l = scalars.last, isSpace(l) { scalars.removeLast() }
    var v = String.UnicodeScalarView()
    v.append(contentsOf: scalars)
    return String(v)
}

/// The words of a sentence: the parts between spaces that hold a letter or
/// a digit.
func wordCount(_ s: String) -> Int {
    fields(s).filter { w in
        w.unicodeScalars.contains { c in
            switch c.properties.generalCategory {
            case .uppercaseLetter, .lowercaseLetter, .titlecaseLetter, .modifierLetter, .otherLetter, .decimalNumber:
                return true
            default:
                return false
            }
        }
    }.count
}

private func matchLength(_ re: NSRegularExpression, _ s: String) -> Int? {
    let ns = s as NSString
    guard let m = re.firstMatch(in: s, range: NSRange(location: 0, length: ns.length)) else { return nil }
    return m.range.length
}

/// The sentences the check counts; see Sentences in the Go build. The
/// abbreviations end in a full stop that ends no sentence; asciiOnly lowers
/// only ASCII letters before it looks one up, as the bits check does.
func sentences(_ text: String, abbreviations: Set<String> = sentenceAbbreviations, asciiOnly: Bool = false) -> [String] {
    var blocks: [String] = []
    var cur: [String] = []
    func flush() {
        if !cur.isEmpty {
            blocks.append(cur.joined(separator: " "))
            cur = []
        }
    }
    var fenced = false
    for line in textLines(text) {
        let t = trimSpace(line)
        if t.hasPrefix("```") || t.hasPrefix("~~~") {
            fenced.toggle()
            flush()
        } else if fenced {
            continue
        } else if t.isEmpty || t.hasPrefix("|") {
            flush()
        } else if matchLength(headingLine, t) != nil {
            flush()
            cur.append(String(t.drop { $0 == "#" }))
            flush()
        } else if let n = matchLength(listMarker, t) {
            flush()
            cur.append((t as NSString).substring(from: n))
        } else {
            cur.append(t)
        }
    }
    flush()
    var out: [String] = []
    for b in blocks {
        let ns = b as NSString
        let replaced = codeSpan.stringByReplacingMatches(in: b, range: NSRange(location: 0, length: ns.length), withTemplate: "code")
        let quotes = quotedText.matches(in: replaced, range: NSRange(location: 0, length: (replaced as NSString).length)).map { $0.range }
        var words: [String] = []
        var start = 0
        for (w, end) in fieldEnds(replaced) {
            words.append(w)
            if endsSentence(w, abbreviations: abbreviations, asciiOnly: asciiOnly) && !quotes.contains(where: { $0.location < end && end < $0.location + $0.length }) {
                out.append(words[start...].joined(separator: " "))
                start = words.count
            }
        }
        if start < words.count {
            out.append(words[start...].joined(separator: " "))
        }
    }
    return out
}

/// The words of s, as fields gives them, each with the UTF-16 offset of its
/// end, so it compares with the ranges of a regular expression.
private func fieldEnds(_ s: String) -> [(String, Int)] {
    var out: [(String, Int)] = []
    var cur = String.UnicodeScalarView()
    var offset = 0
    for c in s.unicodeScalars {
        if isSpace(c) {
            if !cur.isEmpty { out.append((String(cur), offset)); cur = String.UnicodeScalarView() }
        } else {
            cur.append(c)
        }
        offset += c.utf16.count
    }
    if !cur.isEmpty { out.append((String(cur), offset)) }
    return out
}

/// Whether a word ends its sentence. The opening and closing marks are
/// brackets and quotes, straight or curly.
func endsSentence(_ w: String, abbreviations: Set<String> = sentenceAbbreviations, asciiOnly: Bool = false) -> Bool {
    let opening: Set<Unicode.Scalar> = ["(", "\"", "'", "[", "\u{201C}", "\u{2018}"]
    let closing: Set<Unicode.Scalar> = [")", "\"", "'", "*", "_", "]", "\u{201D}", "\u{2019}"]
    var head = Array(w.unicodeScalars)
    while let f = head.first, opening.contains(f) { head.removeFirst() }
    var v = String.UnicodeScalarView()
    v.append(contentsOf: head)
    let opened = String(v)
    if abbreviations.contains(asciiOnly ? asciiLower(opened) : opened.lowercased()) { return false }
    var core = Array(w.unicodeScalars)
    while let l = core.last, closing.contains(l) { core.removeLast() }
    guard let last = core.last else { return false }
    return last == "." || last == "?" || last == "!"
}
