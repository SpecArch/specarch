import Foundation

// How specarch upgrade changes x-risks, the extension that held the risks
// before the section risks (ADR-263). internal/upgrade/risks.go in the Go
// build.

let oldRisksKey = "x-risks"

/// The keys of a risk under x-risks, and what each becomes.
private let riskKeys = [
    "risk": "statement", "can-happen": "effect", "against-it": "mitigations", "watch": "watch",
    "if-it-happens": "scenario", "state": "status", "decisions": "from", oldVerifiedKey: verifiedKey,
]
private let riskStates = ["open", "reduced", "accepted", "closed", "happened"]
private let riskIDPattern = try! NSRegularExpression(pattern: #"^RISK-[0-9]+\z"#)
private let idKeyPattern = try! NSRegularExpression(pattern: #"^[A-Z][A-Z0-9]{1,15}-[A-Za-z0-9._]+\z"#)

/// What the rest of a specification says about its x-risks. target is the
/// file the risks move to when the root file lists the stage requirements,
/// and empty when they stay in it. questions are the questions that block a
/// risk under x-risks.
struct RiskPlace {
    var target = ""
    var targetExists = false
    var hasRisks = false
    var questions: [String] = []
}

/// How the x-risks of a root file become risks: the edits, and for risks
/// that move to a file of their own the part of the text that moves.
struct RiskMove {
    var changes: [UpgradeChange] = []
    var part: Range<Int>?

    /// Makes the changes of a root file whose risks move to a file of their
    /// own, and gives the text of both files. The new file takes the root
    /// file's editor hint, for its own schema.
    func split(_ data: [UInt8], _ changes: [UpgradeChange]) -> (root: [UInt8], target: [UInt8]) {
        guard let part else { return (applyUpgrade(data, changes), []) }
        var root = applyUpgrade(Array(data[part.upperBound...]), changes.filter { $0.offset >= part.upperBound }.map { $0.moved(by: -part.upperBound) })
        root = applyUpgrade(Array(data[..<part.lowerBound]), changes.filter { $0.offset < part.lowerBound }) + root
        var target: [UInt8] = []
        var first = String(decoding: root.prefix { $0 != 0x0A }, as: UTF8.self)
        if first.utf8.last == 0x0D { first = String(decoding: first.utf8.dropLast(), as: UTF8.self) }
        let design = "specarch-design-1.0.schema.json"
        if first.hasPrefix(hintPrefix), first.hasSuffix(design) {
            var folder = String(first.dropFirst(hintPrefix.count).dropLast(design.count))
            if !folder.contains("://") && !folder.hasPrefix("/") { folder = "../../" + folder }
            target = Array((hintPrefix + folder + "specarch-fragment-requirements-1.0.schema.json\n").utf8)
        }
        target += applyUpgrade(Array(data[part]), changes.filter { part.contains($0.offset) }.map { $0.moved(by: -part.lowerBound) })
        if target.last != 0x0A { target.append(0x0A) }
        return (root, target)
    }
}

/// Finds how the x-risks of the root file at path become risks. It is all
/// or nothing: with a step left to the author there is no move. A file the
/// parser cannot read whole has neither, since that is validate's step.
func upgradeRisks(_ path: String, _ data: [UInt8], _ place: RiskPlace) -> (RiskMove?, [UpgradeStep]) {
    let doc = parseYAML(yamlText(Data(data)))
    guard isWhole(doc), let root = doc.root, root.kind == .mapping,
          let key = root.key(oldRisksKey), let old = root.child(oldRisksKey) else { return (nil, []) }
    var steps: [UpgradeStep] = []
    func leave(_ n: YNode, _ why: String, _ fix: String, _ tokens: String...) {
        steps.append(UpgradeStep(line: n.line, column: n.column, pointer: pointer([oldRisksKey] + tokens),
                                 message: "\(why), so specarch upgrade does not change \(oldRisksKey) to risks; \(fix)"))
    }
    if place.hasRisks {
        leave(key, "the specification has risks too", "move each risk of \(oldRisksKey) there and take \(oldRisksKey) out")
    }
    if place.targetExists {
        leave(key, "the risks move to \(place.target), which is there already", "move that file away, or write the risks by hand")
    }
    for q in place.questions {
        leave(key, "question \(q) blocks a risk by its place under \(oldRisksKey)", "take that place out of the question's blocks, and name the risk under risks after the upgrade")
    }
    guard old.kind == .mapping else {
        leave(key, "\(oldRisksKey) does not hold risks by ID", "write each risk under a key such as RISK-1")
        return (nil, steps)
    }

    let text = YAMLBytes(data)
    func unread() -> (RiskMove?, [UpgradeStep]) {
        leave(key, "the text of \(oldRisksKey) cannot be changed without losing a part of it", "write the risks by hand")
        return (nil, steps)
    }
    func inFlow(_ n: YNode) -> Bool { offsetOf(data, n.line, n.column).map { data[$0] == UInt8(ascii: "{") } ?? false }
    let flow = inFlow(root)
    guard let at = offsetOf(data, key.line, key.column) else { return unread() }
    let line = (data[..<at].lastIndex(of: 0x0A) ?? -1) + 1
    if !place.target.isEmpty && (flow || data[line..<at].contains { $0 != 0x20 }) { return unread() }
    var move = RiskMove()
    if var top = keyChange(path, data, root, oldRisksKey, "risks") {
        top.into = place.target
        move.changes.append(top)
    } else if !place.hasRisks {
        return unread()
    }

    var want: [String: Canon] = [:]
    var seen = Set<String>()
    for (k, v) in old.pairs {
        let id = k.value
        if !matches(riskIDPattern, id) { leave(k, "\(id) is not the ID of a risk", "write it as RISK- and a number, such as RISK-1", id) }
        if !seen.insert(id).inserted { leave(k, "\(id) stands twice", "give each risk an ID of its own", id) }
        guard v.kind == .mapping else {
            leave(k, "\(id) does not hold the keys of a risk", "write it with risk, can-happen and state", id)
            continue
        }
        var r = RiskEdit(path: path, text: text, risk: v, flow: flow || inFlow(old) || inFlow(v))
        r.read(id, k) { n, why, fix, key in
            if key.isEmpty { leave(n, why, fix, id) } else { leave(n, why, fix, id, key) }
        }
        if r.lost {
            leave(k, "the text of \(id) cannot be changed without losing a part of it", "write each of its texts on one line, with no comment inside", id)
        }
        move.changes += r.changes
        want[id] = .object(r.want)
    }
    if !steps.isEmpty { return (nil, steps) }

    // The text is changed only when it then holds exactly what it held.
    guard case .object(var rest) = Canon(doc.value) else { return unread() }
    rest[oldRisksKey] = nil
    func holds(_ text: [UInt8], _ v: [String: Canon]) -> Bool {
        let d = parseYAML(yamlText(Data(text)))
        return isWhole(d) && canonicalJSON(Canon(d.value)) == canonicalJSON(.object(v))
    }
    if place.target.isEmpty {
        rest["risks"] = .object(want)
        return holds(applyUpgrade(data, move.changes), rest) ? (move, []) : unread()
    }
    move.part = line..<text.riskEnd(at, at - line)
    let (left, target) = move.split(data, move.changes)
    return holds(left, rest) && holds(target, ["risks": .object(want)]) ? (move, []) : unread()
}

extension YAMLBytes {
    /// The end of the block whose key starts at an indentation, with the
    /// comments that follow its last line and are deeper than the key.
    func riskEnd(_ start: Int, _ indent: Int) -> Int {
        var end = blockEnd(start, indent), at = end
        while at < bytes.count {
            let next = bytes[at...].firstIndex(of: 0x0A).map { $0 + 1 } ?? bytes.count
            let body = bytes[at..<next].drop { $0 == 0x20 }
            if body.contains(where: { $0 != 0x20 && !(0x09...0x0D).contains($0) }) {
                if body.first != UInt8(ascii: "#") || body.startIndex - at <= indent { break }
                end = next
            }
            at = next
        }
        return end
    }
}

/// The change of one risk.
private struct RiskEdit {
    let path: String
    let text: YAMLBytes
    let risk: YNode
    let flow: Bool // whether it stands between braces
    var changes: [UpgradeChange] = []
    var want: [String: Canon] = [:] // what it holds after the change
    var lost = false // whether a part of its text would be lost

    init(path: String, text: YAMLBytes, risk: YNode, flow: Bool) {
        self.path = path
        self.text = text
        self.risk = risk
        self.flow = flow
    }

    mutating func read(_ id: String, _ at: YNode, _ leave: (_ n: YNode, _ why: String, _ fix: String, _ key: String) -> Void) {
        var seen = Set<String>()
        for (key, v) in risk.pairs {
            let k = key.value
            if seen.contains(k) {
                leave(key, "\(k) stands twice in \(id)", "keep one of them", k)
                continue
            }
            guard let next = riskKeys[k] else {
                if k.hasPrefix("x-") {
                    want[k] = Canon(valueOf(v))
                } else {
                    leave(key, "\(k) is not a key of a risk under \(oldRisksKey)", "use risk, can-happen, against-it, watch, if-it-happens, state, decisions or \(oldVerifiedKey)", k)
                }
                continue
            }
            seen.insert(k)
            switch k {
            case "decisions":
                guard isIDs(v) else {
                    leave(v, "decisions of \(id) is not a list of IDs, each given once", "write it as a list such as [ADR-001]", k)
                    continue
                }
                want[next] = Canon(valueOf(v))
            case oldVerifiedKey:
                guard isTicks(risk, k) else {
                    leave(key, "\(k) of \(id) is not a tick", "write it with by, name, at and text, or take it out", k)
                    continue
                }
                want[next] = Canon(valueOf(v))
            default:
                guard v.kind == .scalar, v.tag == "!!str", !v.value.allSatisfy(\.isWhitespace) else {
                    leave(key, "\(k) of \(id) is not one text", "write it as one text", k)
                    continue
                }
                if k == "state" && !riskStates.contains(v.value) {
                    leave(v, "state of \(id) is \(v.value)", "write \(riskStates.dropLast().joined(separator: ", ")) or \(riskStates[riskStates.count - 1])", k)
                    continue
                }
                want[next] = Canon(.string(v.value))
                if k == "against-it" || k == "watch" || k == "if-it-happens" { list(k, next, key, v) }
            }
            if next == k { continue }
            if let c = keyChange(path, text.bytes, risk, k, next) {
                changes.append(c)
            } else if risk.child(next) == nil {
                lost = true
            }
        }
        for k in ["risk", "can-happen", "state"] where risk.child(k) == nil {
            leave(at, "\(id) has no \(k)", "add it", "")
        }
    }

    /// Writes the one text of a key as a list: the steps of the scenario, or
    /// one entry with a statement.
    private mutating func list(_ k: String, _ next: String, _ key: YNode, _ v: YNode) {
        guard let start = offsetOf(text.bytes, v.line, v.column), let from = offsetOf(text.bytes, key.line, key.column),
              let end = valueEnd(start, from) else {
            lost = true
            return
        }
        let raw = text.bytes[start..<end], first = raw.first
        let old = String(decoding: raw, as: UTF8.self)
        var words = v.value
        if first == UInt8(ascii: "|") || first == UInt8(ascii: ">") {
            while words.unicodeScalars.last == "\n" { words.unicodeScalars.removeLast() }
        }
        var token = quote(words)
        if first == UInt8(ascii: "\"") || first == UInt8(ascii: "'"), !raw.contains(0x0A) { token = old }
        var value = "[{ statement: \(token) }]"
        want[next] = Canon(.array([.object([("statement", .string(words))])]))
        if k == "if-it-happens" {
            let steps = scenarioSteps(words)
            value = steps == [words] ? "[\(token)]" : "[" + steps.map(quote).joined(separator: ", ") + "]"
            want[next] = Canon(.array(steps.map { .string($0) }))
        }
        changes.append(UpgradeChange(file: path, line: v.line, column: v.column, old: old, new: value, offset: start))
    }

    /// The end of the text that starts at an offset, whose key starts at
    /// from; nil when a comment stands inside it.
    private func valueEnd(_ start: Int, _ from: Int) -> Int? {
        let data = text.bytes
        let indent = from - (data[..<from].lastIndex(of: 0x0A) ?? -1) - 1
        func blockEnd() -> Int { text.blockEnd(from, indent) }
        func trimmed(_ end: Int) -> Int {
            var end = end
            while end > start, [0x20, 0x09, 0x0D, 0x0A].contains(data[end - 1]) { end -= 1 }
            return end
        }
        let q = data[start], double = UInt8(ascii: "\""), single = UInt8(ascii: "'"), hash = UInt8(ascii: "#")
        switch q {
        case double, single:
            var i = start + 1
            while i < data.count {
                if q == double && data[i] == UInt8(ascii: "\\") || q == single && data[i] == q && i + 1 < data.count && data[i + 1] == q {
                    i += 1
                } else if data[i] == q {
                    return i + 1
                }
                i += 1
            }
            return nil
        case UInt8(ascii: "|"), UInt8(ascii: ">"):
            // A last line that starts with # is of the text or a comment.
            let end = blockEnd()
            return data[start...].prefix { $0 != 0x0A }.contains(hash) || text.riskEnd(from, indent) != end ? nil : trimmed(end)
        case UInt8(ascii: "&"), UInt8(ascii: "!"), UInt8(ascii: "*"):
            return nil
        default:
            let limit = flow ? data.count : blockEnd()
            let ends: [UInt8] = [UInt8(ascii: ","), UInt8(ascii: "}"), UInt8(ascii: "]")]
            for i in start..<limit where flow && ends.contains(data[i]) || data[i] == hash && [0x20, 0x09, 0x0A].contains(data[i - 1]) {
                return trimmed(i)
            }
            return trimmed(limit)
        }
    }
}

/// Splits a text such as "1. Stop the release. 2. Put the file back." at
/// its numbers. A text that does not count from 1 is one step.
private func scenarioSteps(_ text: String) -> [String] {
    let all = Array(text.utf8)
    guard all.starts(with: Array("1. ".utf8)) else { return [text] }
    var rest = all[3...]
    var out: [String] = []
    var n = 2
    while true {
        let mark = Array("\(n). ".utf8)
        var step = rest, found = false
        var i = rest.startIndex
        while i + mark.count <= rest.endIndex {
            if i == rest.startIndex || rest[i - 1] == 0x20 || rest[i - 1] == 0x0A, rest[i...].starts(with: mark) {
                step = rest[..<i]
                rest = rest[(i + mark.count)...]
                found = true
                break
            }
            i += 1
        }
        while let c = step.first, c == 0x20 || c == 0x0A { step = step.dropFirst() }
        while let c = step.last, c == 0x20 || c == 0x0A { step = step.dropLast() }
        if step.isEmpty { return [text] }
        out.append(String(decoding: step, as: UTF8.self))
        if !found { return out }
        n += 1
    }
}

/// Whether a node is a list of IDs, each given once.
private func isIDs(_ n: YNode) -> Bool {
    var seen = Set<String>()
    guard n.kind == .sequence, !n.items.isEmpty else { return false }
    return n.items.allSatisfy { $0.kind == .scalar && $0.tag == "!!str" && matches(idKeyPattern, $0.value) && seen.insert($0.value).inserted }
}
