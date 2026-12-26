import Foundation

// Who verified an element of a specification and when (ADR-262): the
// keyword verified inside the element, one tick per role, with a digest of
// what the person read. The Go build has the same in internal/verified,
// and writes the ticks too.

/// The keyword that holds an element's ticks, and the extension that held
/// one before the keyword.
let verifiedKey = "verified", oldVerifiedKey = "x-verified"

/// One element a person can verify.
struct VerifiedElement {
    let tokens: [String]
    let node: YNode
}

/// The sections that are one object, as the design schema defines them.
private let oneObjectSections = singleSections.union(originSections)

private let operationMethods: Set<String> = ["get", "post", "put", "patch", "delete"]

/// The elements of a specification's document in its order: info, each
/// entry of a section of named entries, each section that is one object,
/// and each operation. An entry that is not a mapping is not one: the
/// schema reports it, or its file did not parse.
func verifiedElements(_ root: YNode?) -> [VerifiedElement] {
    var out: [VerifiedElement] = []
    func add(_ n: YNode, _ tokens: String...) {
        if n.kind == .mapping { out.append(VerifiedElement(tokens: tokens, node: n)) }
    }
    for (section, v) in firstPairs(root) {
        if section == "info" || oneObjectSections.contains(section) {
            add(v, section)
        } else if section == "paths" {
            for (path, item) in firstPairs(v) {
                for (method, op) in firstPairs(item) where operationMethods.contains(method) { add(op, section, path, method) }
            }
        } else if section == "sources" || section == questionsSection || sections[section] != nil {
            for (name, entry) in firstPairs(v) { add(entry, section, name) }
        }
    }
    return out
}

/// Every key of a mapping, once, and its value.
private func firstPairs(_ n: YNode?) -> [(String, YNode)] {
    guard let n, n.kind == .mapping else { return [] }
    var seen: Set<String> = []
    return n.pairs.filter { seen.insert($0.key.value).inserted }.map { ($0.key.value, $0.value) }
}

/// The elements one file of a specification holds, by its path relative to
/// the specification's folder: the root file, a file of a stage folder, a
/// questions file and tests/<name>/test.yaml. Any other file, an
/// implementation file among them, holds none.
private func elementsInFile(_ rel: String, _ root: YNode) -> [VerifiedElement] {
    let parts = rel.split(separator: "/", omittingEmptySubsequences: false).map(String.init)
    if rel == rootFile { return verifiedElements(root) }
    if parts.count == 1 { return [] }
    if parts[0] == "tests" && parts.count == 3 && parts[2] == testFile {
        return root.kind == .mapping ? [VerifiedElement(tokens: ["tests", parts[1]], node: root)] : []
    }
    if parts[0] == "tests" || parts[0] == "implementation" {
        return parts.count == 2 ? verifiedElements(root).filter { $0.tokens[0] == questionsSection } : []
    }
    guard stages.contains(parts[0]) else { return [] }
    return verifiedElements(root).filter { $0.tokens[0] == questionsSection || sections[$0.tokens[0]] == parts[0] }
}

// MARK: - Ticks

/// One role's statement that a person read the element.
struct Tick {
    let by, name, at, text: String
    let node: YNode
    /// The tick's place in a list, or nil for one that is not in a list.
    let index: Int?
}

/// The ticks in the value of verified; what is not a tick the schema
/// reports.
func ticksOf(_ element: YNode, _ key: String = verifiedKey) -> [Tick] {
    guard let v = element.child(key) else { return [] }
    if v.kind == .sequence {
        return v.items.enumerated().compactMap { tick($1, $0) }
    }
    return tick(v, nil).map { [$0] } ?? []
}

/// Whether the value of a key is one tick or a list of nothing but ticks.
func isTicks(_ element: YNode, _ key: String) -> Bool {
    guard let v = element.child(key) else { return false }
    return ticksOf(element, key).count == (v.kind == .sequence ? max(v.items.count, 1) : 1)
}

private func tick(_ n: YNode, _ index: Int?) -> Tick? {
    guard n.kind == .mapping else { return nil }
    for (k, v) in n.pairs {
        switch k.value {
        case "by", "name", "at", "text":
            guard v.kind == .scalar, v.tag == "!!str" || k.value == "at" && v.tag == "!!timestamp" else { return nil }
        default:
            guard isExtensionKey(k.value) else { return nil }
        }
    }
    let t = Tick(by: str(n.child("by")), name: str(n.child("name")), at: str(n.child("at")), text: str(n.child("text")), node: n, index: index)
    guard isRole(t.by), !t.name.isEmpty, isDateTime(t.at), t.text.utf8.count == 12,
          t.text.utf8.allSatisfy({ (0x30...0x39).contains($0) || (0x61...0x66).contains($0) }) else { return nil }
    return t
}

/// Whether a word is written as a stakeholder's key.
private func isRole(_ s: String) -> Bool {
    guard let first = s.utf8.first, (0x61...0x7A).contains(first) else { return false }
    return s.utf8.split(separator: 0x2D, omittingEmptySubsequences: false).allSatisfy { word in
        !word.isEmpty && word.allSatisfy { (0x30...0x39).contains($0) || (0x61...0x7A).contains($0) }
    }
}

/// A tick's text: the first 12 hexadecimal digits of the SHA-256 of the
/// element without its ticks, in RFC 8785's canonical JSON, of the value
/// specarch model prints.
func tickDigest(_ element: YNode) -> String {
    let v = Canon(valueOf(element)).without([verifiedKey, oldVerifiedKey], at: [])
    return String(sha256Hex(Data(canonicalJSON(v).utf8)).prefix(12))
}

/// An x-verified of an element: node is the element's mapping, whose key
/// specarch upgrade renames, and why says why it cannot, "" when it can.
struct OldTick {
    let key: YNode, node: YNode
    let pointer: String
    let why: String
}

/// Each x-verified at an element's own level in one file, by the file's
/// path relative to the specification's folder.
func oldTicks(_ rel: String, _ root: YNode) -> [OldTick] {
    var out: [OldTick] = []
    var seen: Set<[Int]> = []
    for e in elementsInFile(rel, root) where seen.insert([e.node.line, e.node.column]).inserted {
        // A second x-verified of one element is duplicate_key's.
        if let k = e.node.key(oldVerifiedKey) {
            var why = ""
            if e.node.child(verifiedKey) != nil {
                why = "the element has \(verifiedKey) too, so specarch upgrade does not rename \(oldVerifiedKey); keep one of them"
            } else if !isTicks(e.node, oldVerifiedKey) {
                why = "\(oldVerifiedKey) is not a tick, so specarch upgrade does not rename it to \(verifiedKey); write it with by, a stakeholder, name, the person, at, a date and time with its time zone, and text, 12 hexadecimal digits, or take it out"
            }
            out.append(OldTick(key: k, node: e.node, pointer: pointer(e.tokens + [oldVerifiedKey]), why: why))
        }
    }
    return out
}

extension Canon {
    /// The value without the keys given in the object the tokens lead to.
    func without(_ keys: [String], at tokens: ArraySlice<String>) -> Canon {
        guard case .object(var m) = self else { return self }
        if let t = tokens.first {
            guard let v = m[t] else { return self }
            m[t] = v.without(keys, at: tokens.dropFirst())
        } else {
            for k in keys { m[k] = nil }
        }
        return .object(m)
    }
}

extension Checker {
    /// Warns at each tick of an element (ADR-262) whose text is not the
    /// element's now, and at one whose role is not a stakeholder. An
    /// element with no tick is no problem. A value that is no tick is the
    /// schema's error, and a file on a meta-model before 1.0.0 has no
    /// ticks.
    func checkVerified(_ d: Design) {
        if MetaModelFormat.design.isEarlier(d.metaModelVersion) { return }
        for e in verifiedElements(d.root) {
            let ticks = ticksOf(e.node)
            if ticks.isEmpty { continue }
            let now = tickDigest(e.node)
            for t in ticks {
                let at = e.tokens + [verifiedKey] + (t.index.map { [String($0)] } ?? [])
                if d.stakeholders[t.by] == nil {
                    warn(t.node.child("by"), pointer(at + ["by"]), .verifiedBy,
                         "\(t.by), the role in which \(t.name) verified the element, is not a stakeholder of the specification\(suggest(t.by, d.stakeholders)); correct by, or add the role under stakeholders")
                }
                if t.text != now {
                    warn(t.node.child("text"), pointer(at + ["text"]), .verifiedChanged,
                         "the element changed after \(t.name) verified it as \(t.by) on \(t.at): its digest is now \(now), not \(t.text); read it again and run `specarch verify --by \(t.by) --name <person> --element '#\(pointer(e.tokens))' <folder>`, or undo the change")
                }
            }
        }
    }
}

// MARK: - A file without its ticks

/// A file's text without the ticks of its elements, under either key: what
/// an approval and a gate's lock are of. rel is the file's path relative to
/// the specification's folder, which says where its elements are. A file
/// with no tick is given as it is. So is one the parser cannot read whole,
/// and one whose ticks cannot be taken out without changing its content,
/// since its digest must then not hide them.
func stripTicks(_ rel: String, _ data: Data) -> Data {
    guard data.range(of: Data(verifiedKey.utf8)) != nil else { return data }
    let doc = parseYAML(yamlText(data))
    guard isWhole(doc), let root = doc.root else { return data }
    let bytes = [UInt8](data), text = YAMLBytes(bytes)
    let keys = [verifiedKey, oldVerifiedKey]
    var want = Canon(doc.value)
    var cuts: [Range<Int>] = []
    var done: Set<[Int]> = []
    for e in elementsInFile(rel, root) {
        // A test is its file's root.
        let tokens = e.tokens[0] == "tests" && rel.hasPrefix("tests/") ? [] : e.tokens
        want = want.without(keys, at: tokens[...])
        // An alias gives its anchor's element again, at the same place.
        if !done.insert([e.node.line, e.node.column]).inserted { continue }
        guard let c = text.cuts(of: e.node, keys) else { return data }
        cuts += c
    }
    if cuts.isEmpty { return data }
    var out: [UInt8] = []
    var at = 0
    for c in cuts.sorted(by: { $0.lowerBound < $1.lowerBound }) {
        if c.lowerBound < at { return data }
        out += bytes[at..<c.lowerBound]
        at = c.upperBound
    }
    out += bytes[at...]
    let left = parseYAML(yamlText(Data(out)))
    guard isWhole(left), canonicalJSON(Canon(left.value)) == canonicalJSON(want) else { return data }
    return Data(out)
}

/// Whether the parser read all of a file. A key given twice and an unquoted
/// date are the author's errors in a file that is read.
func isWhole(_ doc: Doc) -> Bool {
    doc.root != nil && doc.problems.allSatisfy { $0.rule == Rule.duplicateKey.rawValue || $0.rule == Rule.unquotedDate.rawValue }
}

/// A YAML file's bytes, read at the places the parser gives.
struct YAMLBytes {
    let bytes: [UInt8]
    init(_ bytes: [UInt8]) { self.bytes = bytes }

    private static let newline = UInt8(ascii: "\n"), hash = UInt8(ascii: "#"), space = UInt8(ascii: " ")

    /// The parts of the text that hold the keys of a mapping, or nil when
    /// one is not where the parser says.
    func cuts(of n: YNode, _ keys: [String]) -> [Range<Int>]? {
        var out: [Range<Int>] = []
        let pairs = n.pairs, flow = isFlow(n)
        func isCut(_ i: Int) -> Bool { i < pairs.count && keys.contains(pairs[i].key.value) }
        var i = 0
        while i < pairs.count {
            defer { i += 1 }
            if !isCut(i) { continue }
            guard var start = keyAt(pairs[i].key) else { return nil }
            if !flow {
                let line = (bytes[..<start].lastIndex(of: Self.newline) ?? -1) + 1
                if bytes[line..<start].contains(where: { $0 != Self.space }) { return nil }
                out.append(line..<blockEnd(start, start - line))
                continue
            }
            var j = i
            while isCut(j + 1) { j += 1 }
            if j + 1 < pairs.count {
                guard let next = keyAt(pairs[j + 1].key), next >= start else { return nil }
                out.append(start..<next)
            } else {
                let v = pairs[j].value
                guard let at = offsetOf(bytes, v.line, v.column) else { return nil }
                let end = flowEnd(at)
                if i > 0 {
                    var comma = start - 1
                    while comma >= 0, [0x20, 0x09, 0x0D, 0x0A].contains(bytes[comma]) { comma -= 1 }
                    if comma < 0 || bytes[comma] != UInt8(ascii: ",") { return nil }
                    start = comma
                }
                if end < start { return nil }
                out.append(start..<end)
            }
            i = j
        }
        return out
    }

    /// Whether a mapping is written between braces, after its anchor and its
    /// tag, if any: the parser does not give the style of a mapping.
    private func isFlow(_ n: YNode) -> Bool {
        guard var at = offsetOf(bytes, n.line, n.column) else { return false }
        while at < bytes.count {
            switch bytes[at] {
            case 0x20, 0x09, 0x0D, 0x0A: at += 1
            case UInt8(ascii: "&"), UInt8(ascii: "!"):
                while at < bytes.count, ![0x20, 0x09, 0x0D, 0x0A].contains(bytes[at]) { at += 1 }
            case UInt8(ascii: "#"):
                while at < bytes.count, bytes[at] != 0x0A { at += 1 }
            default: return bytes[at] == UInt8(ascii: "{")
            }
        }
        return false
    }

    /// The offset of a key, when the text there is that key.
    private func keyAt(_ k: YNode) -> Int? {
        guard let at = offsetOf(bytes, k.line, k.column) else { return nil }
        let t = bytes[tokenRange(bytes, at)]
        let quoted = t.count > 1 && (t.first == UInt8(ascii: "\"") || t.first == UInt8(ascii: "'"))
        return quoted || t.elementsEqual(k.value.utf8) ? at : nil
    }

    /// The end of the entry of a block mapping whose key starts at an
    /// indentation: after its last line with content that is deeper, or a
    /// list item at the same depth. Blank lines and comments after that
    /// belong to what follows.
    func blockEnd(_ start: Int, _ indent: Int) -> Int {
        func lineEnd(_ at: Int) -> Int { bytes[at...].firstIndex(of: Self.newline).map { $0 + 1 } ?? bytes.count }
        func isBlank(_ b: UInt8) -> Bool { b == Self.space || (0x09...0x0D).contains(b) }
        var end = lineEnd(start), at = end
        while at < bytes.count {
            let next = lineEnd(at)
            var body = bytes[at..<next].drop { $0 == Self.space }
            let deep = body.startIndex - at
            while let l = body.last, isBlank(l) { body = body.dropLast() }
            body = body.drop(while: isBlank)
            if !body.isEmpty && body.first != Self.hash {
                let item = body.first == UInt8(ascii: "-") && (body.count == 1 || body[body.startIndex + 1] == Self.space)
                guard deep > indent || deep == indent && item else { return end }
                end = next
            }
            at = next
        }
        return end
    }

    /// The end of the flow collection or scalar that starts at an offset.
    private func flowEnd(_ at: Int) -> Int {
        let open: [UInt8] = [UInt8(ascii: "{"), UInt8(ascii: "[")], close: [UInt8] = [UInt8(ascii: "}"), UInt8(ascii: "]")]
        if !open.contains(bytes[at]) { return tokenRange(bytes, at).upperBound }
        var depth = 0, i = at
        while i < bytes.count {
            let b = bytes[i]
            if open.contains(b) {
                depth += 1
            } else if close.contains(b) {
                depth -= 1
                if depth == 0 { return i + 1 }
            } else if b == UInt8(ascii: "\"") || b == UInt8(ascii: "'"),
                      Array(" \t\n{[,:".utf8).contains(bytes[i - 1]) {
                // A quote inside a plain word is part of the word.
                let t = tokenRange(bytes, i)
                if t.count > 1 { i = t.upperBound - 1 }
            }
            i += 1
        }
        return bytes.count
    }
}
