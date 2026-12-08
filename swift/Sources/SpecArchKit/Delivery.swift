import Foundation

// The delivery modes (ADR-259, ADR-260): simplified scrum for a product
// and simplified waterfall for a client project. The modes are plain data,
// the tables below, the same as spec/design/enums/delivery.yaml; the rules
// that read them are written once. Every rule of a mode is a warning: a
// record of a mode is read whole, whatever it lacks.

/// One mode: the record kinds that belong to it, and the keys of a change
/// request that belong to it.
struct DeliveryMode {
    let name: String
    let kinds: [String]
    let changeKeys: [String]
}

/// One gate of the simplified waterfall: the stages, each a folder of the
/// specification, whose YAML files its sign-off locks.
struct DeliveryGate {
    let name: String
    let stages: [String]
}

/// The modes, in the order of the design's enum.
let deliveryModes: [DeliveryMode] = [
    DeliveryMode(name: "scrum", kinds: ["cycle"], changeKeys: []),
    DeliveryMode(name: "waterfall", kinds: ["gate-signoff"], changeKeys: ["waitsFor", "lockedFiles"]),
]

/// The gates of the waterfall, in their order.
let deliveryGates: [DeliveryGate] = [
    DeliveryGate(name: "specification-and-scope", stages: ["requirements"]),
    DeliveryGate(name: "design-and-contract", stages: ["design", "tests"]),
    DeliveryGate(name: "build-and-quality", stages: ["implementation"]),
    DeliveryGate(name: "acceptance-and-handover", stages: ["deployment", "commissioning", "operation"]),
]

private let cycleQueueMin = 3
private let cycleQueueMax = 7
private let cycleStatuses = ["planned", "open", "closed"]

private func deliveryMode(_ name: String) -> DeliveryMode? {
    deliveryModes.first { $0.name == name }
}

/// The place of a gate in the order, -1 for a name that is not a gate.
func gateIndex(_ name: String) -> Int {
    deliveryGates.firstIndex { $0.name == name } ?? -1
}

private func gateNames() -> String { deliveryGates.map(\.name).joined(separator: ", ") }

private func modeNames() -> String { deliveryModes.map(\.name).joined(separator: " or ") }

/// The mode a specification names in info.deliveryMode, "" when it names
/// none or a value that is not a mode.
func deliveryModeOf(_ root: YNode?) -> String {
    let v = str(root?.child("info")?.child("deliveryMode"))
    return deliveryMode(v) == nil ? "" : v
}

extension Checker {
    /// Warns when a specification on meta-model 1.0.0 or later names no
    /// delivery mode, or a value that is not one: the tool never picks a
    /// mode for a project.
    func checkDeliveryMode(_ d: Design) {
        if MetaModelFormat.design.isEarlier(d.metaModelVersion) { return }
        let info = d.root.child("info")
        let n = info?.child("deliveryMode")
        let v = str(n)
        if n == nil {
            warn(info ?? d.root, "/info", .deliveryModeMissing, "the specification names no delivery mode, and the tool does not pick one; add info.deliveryMode: scrum for a product the team owns, or waterfall for a client project with gates and change requests (see docs/delivery-modes.md)")
        } else if deliveryMode(v) == nil {
            warn(n, "/info/deliveryMode", .deliveryModeMissing, "\(v) is not a delivery mode, so the specification is read as one with no mode; write \(modeNames())")
        }
    }
}

/// One file a gate sign-off locks, with its digest.
struct LockedFile {
    let path: String
    let digest: String
}

/// The YAML files of the stages a gate locks, each with its digest, the
/// paths relative to the specification's folder, in byte order. A stage
/// with no folder adds nothing.
func lockedFiles(_ specDir: String, _ stages: [String]) throws -> [LockedFile] {
    var out: [LockedFile] = []
    for st in stages {
        let root = joinPath(specDir, st)
        var isDir: ObjCBool = false
        guard FileManager.default.fileExists(atPath: root, isDirectory: &isDir), isDir.boolValue else { continue }
        for rel in try walkFiles(root) where rel.hasSuffix(".yaml") {
            let p = st + "/" + rel
            guard let dg = fileDigest(joinPath(specDir, p)) else {
                throw NSError(domain: NSPOSIXErrorDomain, code: Int(EIO))
            }
            out.append(LockedFile(path: p, digest: dg))
        }
    }
    return out.sorted { byteLess($0.path, $1.path) }
}

/// sha256: and the SHA-256 of a file without its problem marks, as the
/// approval digest takes each file; nil when the file cannot be read.
func fileDigest(_ p: String) -> String? {
    var isDir: ObjCBool = false
    guard FileManager.default.fileExists(atPath: p, isDirectory: &isDir), !isDir.boolValue,
          let data = FileManager.default.contents(atPath: p) else { return nil }
    return "sha256:" + sha256Hex(stripMarks(data))
}

private let markPrefix = Array("# specarch-problem:".utf8)

/// A file's text without its problem marks: what the author wrote, which
/// the marks of a run do not change.
func stripMarks(_ data: Data) -> Data {
    let bytes = [UInt8](data)
    guard bytes.count >= markPrefix.count,
          (0...(bytes.count - markPrefix.count)).contains(where: { i in bytes[i..<(i + markPrefix.count)].elementsEqual(markPrefix) })
    else { return data }
    var out: [UInt8] = []
    out.reserveCapacity(bytes.count)
    var start = 0
    while start < bytes.count {
        var end = start
        while end < bytes.count && bytes[end] != 0x0A { end += 1 }
        if end < bytes.count { end += 1 } // keep the newline with its line
        if !isMarkLine(bytes[start..<end]) { out.append(contentsOf: bytes[start..<end]) }
        start = end
    }
    return Data(out)
}

private func isMarkLine(_ line: ArraySlice<UInt8>) -> Bool {
    var body = line
    if body.last == 0x0A { body = body.dropLast() }
    if body.last == 0x0D { body = body.dropLast() }
    while let f = body.first, f == 0x20 || f == 0x09 { body = body.dropFirst() }
    return body.starts(with: markPrefix)
}

private func countOf(_ n: Int, _ what: String) -> String {
    n == 1 ? "1 " + what : "\(n) \(what)s"
}

private func hasHave(_ n: Int) -> String { n == 1 ? "has" : "have" }

private func statusText(_ s: String) -> String { s.isEmpty ? "without a status" : s }

private func bleedRemedy(_ mode: String) -> String {
    if mode == "waterfall" {
        return "a client project with locked scope is not run as a backlog: take the work into a change request, or change info.deliveryMode when the project is a product"
    }
    return "a product build does not carry a client's gate ceremony: take the record out, or change info.deliveryMode when the project is a client project"
}

private func signoffDate(_ r: Record) -> String { str(r.root?.child("signoff")?.child("date")) }

private func insideSpec(_ p: String) -> Bool {
    if p.hasPrefix("/") { return false }
    var depth = 0
    for part in p.split(separator: "/", omittingEmptySubsequences: true) {
        switch part {
        case ".": continue
        case "..":
            if depth == 0 { return false }
            depth -= 1
        default: depth += 1
        }
    }
    return true
}

extension RecordChecks {
    /// Applies the rules of the delivery modes across the records:
    /// mode_bleed, cycle_check, gate_signoff and scope_lock.
    func checkDelivery(_ recs: [Record]) {
        if let m = deliveryMode(deliveryModeOf(d.root)) {
            checkModeBleed(recs, m)
        }
        for r in recs {
            switch r.kind {
            case "cycle": checkCycle(r)
            case "gate-signoff": checkGateSignoff(r)
            default: break
            }
        }
        checkCycleTests(recs)
        checkScopeLock(recs)
    }

    /// Warns at each record, and at each key of a change request, that
    /// belongs to the other mode.
    func checkModeBleed(_ recs: [Record], _ m: DeliveryMode) {
        for other in deliveryModes where other.name != m.name {
            for r in recs {
                if other.kinds.contains(r.kind) {
                    r.c.warn(r.root?.child("kind"), "/kind", .modeBleed, "a record of kind \(r.kind) belongs to the \(other.name) mode, and the specification's delivery mode is \(m.name); \(bleedRemedy(m.name))")
                }
                if r.kind != "change" { continue }
                for k in other.changeKeys {
                    if let n = r.root?.child(k) {
                        r.c.warn(n, "/" + k, .modeBleed, "\(k) of \(r.str("id")) belongs to the \(other.name) mode, and the specification's delivery mode is \(m.name); \(bleedRemedy(m.name))")
                    }
                }
            }
        }
    }

    /// Applies cycle_check to one cycle: the queue of 3 to 7 work packages,
    /// each with its boundary, data impacts, invariants and the acceptance
    /// criteria of its requirements, the rules codified, and the checks
    /// that run before a cycle closes.
    func checkCycle(_ r: Record) {
        let id = r.str("id")
        if let n = r.root?.child("status"), !cycleStatuses.contains(str(n)) {
            r.c.warn(n, "/status", .cycleCheck, "\(str(n)) is not a status of a cycle, so the close check is not run; write planned, open or closed")
        }
        let queue = r.root?.child("workPackages")
        let list = items(queue)
        if list.count < cycleQueueMin || list.count > cycleQueueMax {
            r.c.warn(queue ?? r.root?.child("id"), "/workPackages", .cycleCheck, "the queue of \(id) holds \(countOf(list.count, "work package")), and a cycle's queue holds \(cycleQueueMin) to \(cycleQueueMax) work packages; split the cycle, or add the packages it needs")
        }
        let closed = r.str("status") == "closed"
        var inQueue = Set<String>()
        for (i, item) in list.enumerated() {
            let v = str(item)
            let ptr = pointer("workPackages", String(i))
            inQueue.insert(v)
            guard let wp = set["work-package"]?[v] else {
                r.c.warn(item, ptr, .cycleCheck, "\(v) is not a work package: there is no records/work-packages/\(v).yaml; an item of the queue is a work-package record")
                continue
            }
            let missing = ["boundary", "dataImpacts", "invariants"].filter { wp.root?.child($0) == nil }
            if !missing.isEmpty {
                r.c.warn(item, ptr, .cycleCheck, "\(v) states no \(missing.joined(separator: ", ")); an item of a cycle states each, and an empty list says none on purpose")
            }
            for req in items(wp.root?.child("requirements")) {
                if let node = d.requirements[req.value], items(node.child("acceptance")).isEmpty {
                    r.c.warn(item, ptr, .cycleCheck, "requirement \(req.value) of \(v) has no acceptance criteria, so nobody can tell when the item is done; add acceptance to the requirement")
                }
            }
            if !closed { continue }
            let st = wp.str("status")
            if st != "done" && st != "withdrawn" {
                r.c.warn(item, ptr, .cycleCheck, "\(id) is closed and \(v) is \(statusText(st)); a closed cycle holds only done or withdrawn packages, so finish it, move it to the next cycle or withdraw it")
            }
        }
        let codified = r.root?.child("rulesCodified")
        if closed && codified == nil {
            r.c.warn(r.root?.child("status"), "/status", .cycleCheck, "\(id) is closed and has no rulesCodified; list each repeated mistake or gap the cycle turned into a rule or a check, or write rulesCodified: [] when it codified nothing")
        }
        for (i, item) in items(codified).enumerated() {
            if let n = item.child("from") {
                let v = str(n)
                if !v.isEmpty && !inQueue.contains(v) {
                    r.c.warn(n, pointer("rulesCodified", String(i), "from"), .cycleCheck, "\(v) is not in the queue of \(id); a codified rule comes from an item of the cycle")
                }
            }
        }
    }

    /// The cycle_check of the tests of a closed cycle's done packages: each
    /// golden or red test that verifies one of their requirements has a
    /// passed result.
    func checkCycleTests(_ recs: [Record]) {
        for r in recs where r.kind == "cycle" && r.str("status") == "closed" {
            for (i, item) in items(r.root?.child("workPackages")).enumerated() {
                guard let wp = set["work-package"]?[item.value], wp.str("status") == "done" else { continue }
                let tests = unverified(wp, recs)
                if !tests.isEmpty {
                    r.c.warn(item, pointer("workPackages", String(i)), .cycleCheck, "\(r.str("id")) is closed and \(item.value) is done, but \(tests.joined(separator: ", ")) \(hasHave(tests.count)) no passed result in a test-run record; run the tests and record the run before the cycle closes")
                }
            }
        }
    }

    /// Applies gate_signoff to one sign-off: its gate is a gate, the gate in
    /// front of it is signed off on or before its date, its signer is a
    /// stakeholder, and it holds what it locks.
    func checkGateSignoff(_ r: Record) {
        let id = r.str("id")
        let gateNode = r.root?.child("gate")
        let gate = str(gateNode)
        let idx = gateIndex(gate)
        if gateNode == nil {
            r.c.warn(r.root?.child("id"), "/gate", .gateSignoff, "\(id) names no gate, so the scope lock cannot read it; add gate: one of \(gateNames())")
        } else if idx < 0 {
            var names: [String: YNode] = [:]
            for g in deliveryGates { names[g.name] = gateNode! }
            r.c.warn(gateNode, "/gate", .gateSignoff, "\(gate) is not a gate\(suggest(gate, names)); a gate is one of \(gateNames())")
        }
        let signoff = r.root?.child("signoff")
        let by = signoff?.child("by")
        let date = str(signoff?.child("date"))
        if by == nil || date.isEmpty {
            r.c.warn(signoff ?? r.root?.child("id"), "/signoff", .gateSignoff, "\(id) has no signoff with by and date, so nobody is named as the one who signed the gate; add by, the stakeholder role that signed it, and date")
        } else if let by, d.stakeholders[by.value] == nil {
            r.c.warn(by, "/signoff/by", .gateSignoff, "\(by.value) is not a stakeholder of the specification\(suggest(by.value, d.stakeholders)); the signer of a gate is a stakeholder role, never a person's name")
        }
        if idx > 0 && !date.isEmpty {
            let prev = deliveryGates[idx - 1].name
            let signed = (set["gate-signoff"] ?? [:]).values.contains { other in
                let od = signoffDate(other)
                return other.str("gate") == prev && !od.isEmpty && od <= date
            }
            if !signed {
                r.c.warn(gateNode, "/gate", .gateSignoff, "\(id) signs off \(gate) on \(date), and the gate in front of it, \(prev), has no sign-off on or before that date; sign the gates off in their order")
            }
        }
        if r.root?.child("locked") == nil {
            r.c.warn(r.root?.child("id"), "/locked", .gateSignoff, "\(id) holds no locked files, so the scope lock has nothing to compare; write the sign-off with specarch log signoff, which takes the digest of each locked file")
        }
    }

    /// The latest sign-off of each gate, by its date and then by its path:
    /// the one whose locks hold now.
    func latestSignoffs(_ recs: [Record]) -> [String: Record] {
        var out: [String: Record] = [:]
        for r in recs where r.kind == "gate-signoff" && gateIndex(r.str("gate")) >= 0 {
            let g = r.str("gate")
            if let cur = out[g], signoffDate(cur) > signoffDate(r) { continue }
            out[g] = r
        }
        return out
    }

    /// Compares the latest sign-off of each gate with the files on disk,
    /// and warns at the sign-off of each locked file that changed, was
    /// removed or was added after it, unless an approved change request
    /// covers it.
    func checkScopeLock(_ recs: [Record]) {
        let latest = latestSignoffs(recs)
        if latest.isEmpty { return }
        var covered = Set<String>()
        var pending: [String: [String]] = [:] // path -> why each change request that names it does not cover it
        for r in recs where r.kind == "change" {
            var why = ""
            let w = r.str("waitsFor")
            if str(r.root?.child("decision")?.child("outcome")) != "approved" {
                why = r.str("id") + " names it and is not approved"
            } else if !w.isEmpty && latest[w] == nil {
                why = r.str("id") + " names it and waits for " + w + ", which is not signed off"
            }
            for f in items(r.root?.child("lockedFiles")) {
                if why.isEmpty {
                    covered.insert(f.value)
                } else {
                    pending[f.value, default: []].append(why)
                }
            }
        }
        func noRequest(_ p: String) -> String {
            guard let why = pending[p], !why.isEmpty else {
                return "with no approved change request that names it in lockedFiles"
            }
            return "and no change request covers it yet (" + why.joined(separator: "; ") + ")"
        }
        for g in deliveryGates {
            guard let r = latest[g.name] else { continue }
            let id = r.str("id")
            let date = signoffDate(r)
            let files = r.root?.child("locked")?.child("files")
            var locked = Set<String>()
            for (i, item) in items(files).enumerated() {
                let pathNode = item.child("path")
                let p = str(pathNode)
                let ptr = pointer("locked", "files", String(i), "path")
                if p.isEmpty { continue }
                locked.insert(p)
                if !insideSpec(p) {
                    r.c.warn(pathNode, ptr, .scopeLock, "\(p) is outside the specification's folder, and a lock holds only the specification's own files; write the path relative to the folder of specarch.yaml")
                    continue
                }
                if covered.contains(p) { continue }
                if let got = fileDigest(joinPath(specDir, p)) {
                    if got != str(item.child("digest")) {
                        r.c.warn(pathNode, ptr, .scopeLock, "\(p) is locked by \(id) (\(g.name), \(date)) and changed after the sign-off, \(noRequest(p)); undo the change, or raise a change request and name the file in its lockedFiles")
                    }
                } else {
                    r.c.warn(pathNode, ptr, .scopeLock, "\(p) is locked by \(id) (\(g.name), \(date)) and is removed, \(noRequest(p)); restore the file, or raise a change request")
                }
            }
            guard let now = try? lockedFiles(specDir, g.stages) else { continue }
            for f in now where !locked.contains(f.path) && !covered.contains(f.path) {
                r.c.warn(r.root?.child("locked"), "/locked", .scopeLock, "\(f.path) is in a stage that \(id) (\(g.name), \(date)) locks and was added after the sign-off, \(noRequest(f.path)); take it out, or raise a change request")
            }
        }
    }
}
