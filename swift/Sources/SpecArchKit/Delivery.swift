import Foundation

// The delivery modes (ADR-259, ADR-260): simplified scrum for a product
// and simplified waterfall for a client project. The modes are plain data,
// the tables below, the same as spec/design/enums/delivery.yaml; the rules
// that read them are written once. Every rule of a mode is a warning: a
// record of a mode is read whole, whatever it lacks, and a finding of its
// shape (a wrong type, a date that is not a date, a key it cannot have, a
// file name that is not its ID) is a warning of the mode's rule too
// (modeShapes).

/// One mode: the record kinds that belong to it, the keys of a change
/// request that belong to it, and the keys and rules of a change request
/// whose errors are warnings in a specification of the mode.
struct DeliveryMode {
    let name: String
    let kinds: [String]
    let changeKeys: [String]
    var requestKeys: [String] = []
    var requestRules: [Rule] = []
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
    // The change request is the waterfall's own record: its effort and its
    // decision are what the client reads and signs, so a wrong one is an
    // item of the mode. A scrum project keeps them as errors.
    DeliveryMode(
        name: "waterfall", kinds: ["gate-signoff"], changeKeys: ["waitsFor", "lockedFiles"],
        requestKeys: ["effort", "decision"], requestRules: [.changeDecision]
    ),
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

/// Each record kind of a mode and the rule that carries every finding in
/// a record of that kind.
private let modeRecordRules: [String: Rule] = [
    "cycle": .cycleCheck,
    "gate-signoff": .gateSignoff,
]

/// Each key that the modes add to a record both modes share, and the rule
/// that carries a finding of its shape.
private let modeKeyRules: [String: [String: Rule]] = [
    "work-package": [
        "boundary": .cycleCheck,
        "dataImpacts": .cycleCheck,
        "invariants": .cycleCheck,
    ],
    "change": [
        "risk": .changeRequestCheck,
        "scheduleImpactDays": .changeRequestCheck,
        "waitsFor": .changeRequestCheck,
        "lockedFiles": .changeRequestCheck,
    ],
]

/// Turns the errors of the items of a mode into warnings of the mode's
/// rule, so that a wrong item of a mode never stops a build (ADR-259). In
/// a record of a mode, by its kind, or by its folder when the kind cannot
/// be read, that is every error: the schema's, the file name's and the
/// YAML's. In a record both modes share it is a schema error at a key the
/// modes add. In a change request of a specification whose mode names
/// request keys and rules (the waterfall: effort, decision and
/// change_decision) it is also every error at one of those keys and every
/// error of one of those rules. The message and the place stay.
func modeShapes(_ r: Record, _ m: DeliveryMode?, _ ds: [Diagnostic]) -> [Diagnostic] {
    var whole = modeRecordRules[r.kind]
    if r.kind.isEmpty {
        for (kind, folder) in recordFolders where folder == r.folder {
            if let rule = modeRecordRules[kind] { whole = rule }
        }
    }
    let keys = modeKeyRules[r.kind]
    if whole == nil && keys == nil { return ds }
    return turnShapes(ds) { d in
        if let whole { return whole }
        let first = d.path.dropFirst().split(separator: "/", maxSplits: 1, omittingEmptySubsequences: false).first.map(String.init) ?? ""
        let key = unescapeToken(first)
        if let m, r.kind == "change", m.requestKeys.contains(key) || m.requestRules.contains(d.rule) {
            return .changeRequestCheck
        }
        if d.rule != .schema { return nil }
        return keys?[key]
    }
}

/// Turns a schema error at info.deliveryMode, such as a list where the
/// mode's name stands, into a warning of delivery_mode_missing: the
/// specification is read as one with no mode.
func modeSettingShapes(_ ds: [Diagnostic]) -> [Diagnostic] {
    turnShapes(ds) { d in
        d.rule == .schema && d.path == "/info/deliveryMode" ? .deliveryModeMissing : nil
    }
}

/// Makes each error that ruleOf gives a rule a warning of that rule. A
/// warning that the same rule gives at the same place is dropped: it reads
/// the value the finding is about, so it only repeats the finding. A
/// missing key is reported at the object that lacks it, so it makes no
/// echo of what the object does hold.
private func turnShapes(_ dsIn: [Diagnostic], _ ruleOf: (Diagnostic) -> Rule?) -> [Diagnostic] {
    var ds = dsIn
    var turned = [Bool](repeating: false, count: ds.count)
    var shapeAt: [String: Rule] = [:]
    for i in ds.indices where ds[i].severity == .error {
        guard let to = ruleOf(ds[i]) else { continue }
        if ds[i].rule != .schema || !ds[i].message.hasSuffix(" is missing; add it here") {
            shapeAt[ds[i].path] = to
        }
        ds[i].severity = .warning
        ds[i].rule = to
        turned[i] = true
    }
    var out: [Diagnostic] = []
    for (i, d) in ds.enumerated() {
        if !turned[i] && d.severity == .warning && shapeAt[d.path] == d.rule { continue }
        out.append(d)
    }
    return out
}

/// A sign-off date for a message.
private func dateText(_ date: String) -> String { date.isEmpty ? "no date" : date }

func deliveryMode(_ name: String) -> DeliveryMode? {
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
            warn(info ?? d.root, "/info", .deliveryModeMissing, "the specification names no delivery mode, and the tool does not pick one; add info.deliveryMode: scrum for a product the team owns, or waterfall for a client project with gates and change requests")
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

/// A file or folder of a locked stage that cannot be read: its path
/// relative to the specification's folder, and the error text without the
/// path, the same in both builds.
struct LockReadError: Error, CustomStringConvertible {
    let path: String
    let text: String
    var description: String { "\(path) cannot be read (\(text))" }
}

/// The YAML files of the stages a gate locks, each with its digest, the
/// paths relative to the specification's folder, in byte order. A stage
/// with no folder adds nothing. A file or folder that cannot be read
/// throws a LockReadError.
func lockedFiles(_ specDir: String, _ stages: [String]) throws -> [LockedFile] {
    var out: [LockedFile] = []
    func visit(_ rel: String) throws {
        let entries: [Entry]
        do {
            entries = try readDir(joinPath(specDir, rel))
        } catch {
            throw LockReadError(path: rel, text: plainIOError(error))
        }
        for e in entries {
            let r = rel + "/" + e.name
            if e.isDir {
                if e.name.hasPrefix(".") { continue }
                try visit(r)
            } else if e.name.hasSuffix(".yaml") {
                do {
                    out.append(LockedFile(path: r, digest: try fileDigest(specDir, r)))
                } catch {
                    throw LockReadError(path: r, text: plainIOError(error))
                }
            }
        }
    }
    for st in stages {
        let isDir: Bool
        do {
            isDir = try isDirectory(joinPath(specDir, st))
        } catch let e where isNotExist(e) {
            continue
        } catch {
            throw LockReadError(path: st, text: plainIOError(error))
        }
        guard isDir else { throw LockReadError(path: st, text: "not a directory") }
        try visit(st)
    }
    return out.sorted { byteLess($0.path, $1.path) }
}

/// Whether a path is a folder, from stat. It throws the error stat gives,
/// as a POSIX error that plainIOError turns into Go's text.
/// FileManager.fileExists is not used here: it says false for every error,
/// so a path under a folder that cannot be searched, or under a plain
/// file, would read as a path that does not exist.
private func isDirectory(_ p: String) throws -> Bool {
    var st = stat()
    if stat(p, &st) != 0 {
        let code = Int(errno)
        throw NSError(domain: NSPOSIXErrorDomain, code: code, userInfo: [NSUnderlyingErrorKey: NSError(domain: NSPOSIXErrorDomain, code: code)])
    }
    return (st.st_mode & S_IFMT) == S_IFDIR
}

/// sha256: and the SHA-256 of a specification's file without its problem
/// marks and its ticks, as the approval digest takes each file. rel is its
/// path relative to the specification's folder. It throws the read error,
/// which plainIOError turns into Go's text.
func fileDigest(_ specDir: String, _ rel: String) throws -> String {
    let p = joinPath(specDir, rel)
    if try isDirectory(p) {
        throw NSError(domain: NSPOSIXErrorDomain, code: Int(EISDIR), userInfo: [NSUnderlyingErrorKey: NSError(domain: NSPOSIXErrorDomain, code: Int(EISDIR))])
    }
    let data = try Data(contentsOf: URL(fileURLWithPath: p))
    return "sha256:" + sha256Hex(stripTicks(cleanPath(rel), stripMarks(data)))
}

/// Whether an error from fileDigest or isDirectory says the path does not
/// exist: ENOENT and nothing else, as Go's fs.ErrNotExist.
private func isNotExist(_ error: Error) -> Bool {
    let ns = error as NSError
    if ns.domain == NSPOSIXErrorDomain && ns.code == Int(ENOENT) { return true }
    if let posix = ns.userInfo[NSUnderlyingErrorKey] as? NSError, posix.domain == NSPOSIXErrorDomain, posix.code == Int(ENOENT) { return true }
    return ns.domain == NSCocoaErrorDomain && (ns.code == NSFileReadNoSuchFileError || ns.code == NSFileNoSuchFileError)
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

/// The date of a gate sign-off, "" when it has none or a text that is not
/// a date: a date that cannot be read places nothing in time, so the order
/// of the gates and the scope lock read it as no date.
private func signoffDate(_ r: Record) -> String {
    let v = str(r.root?.child("signoff")?.child("date"))
    return isDate(v) ? v : ""
}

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
        // A queue that is not a list is warned of at the queue: no item of
        // it can be read, so no rule is traced to one.
        let queueRead = queue == nil || queue?.kind == .sequence
        if closed && codified == nil {
            r.c.warn(r.root?.child("status"), "/status", .cycleCheck, "\(id) is closed and has no rulesCodified; list each repeated mistake or gap the cycle turned into a rule or a check, or write rulesCodified: [] when it codified nothing")
        }
        for (i, item) in items(codified).enumerated() {
            if let n = item.child("from") {
                let v = str(n)
                if !v.isEmpty && queueRead && !inQueue.contains(v) {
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
        let date = signoffDate(r)
        if by == nil || signoff?.child("date") == nil {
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
    /// covers it. A change request covers a file of a gate when it names
    /// the file in lockedFiles, is approved, waits for no gate that is not
    /// signed off, and was decided on or after the date of that gate's
    /// sign-off: a request decided before the lock is not a request for a
    /// change after it, and a sign-off with no date that can be read
    /// places no request after it.
    func checkScopeLock(_ recs: [Record]) {
        let latest = latestSignoffs(recs)
        if latest.isEmpty { return }
        struct Request {
            let id: String
            var why: String
            let date: String
            let files: Set<String>
        }
        var requests: [Request] = []
        for r in recs where r.kind == "change" {
            let id = r.str("id")
            let decision = r.root?.child("decision")
            let date = str(decision?.child("date"))
            let w = r.str("waitsFor")
            var why = ""
            if str(decision?.child("outcome")) != "approved" {
                why = id + " names it and is not approved"
            } else if !w.isEmpty && latest[w] == nil {
                why = id + " names it and waits for " + w + ", which is not signed off"
            } else if date.isEmpty {
                why = id + " names it and has no decision date, so it cannot be placed after the sign-off"
            } else if !isDate(date) {
                why = id + " names it and its decision date is not a date, so it cannot be placed after the sign-off"
            }
            requests.append(Request(id: id, why: why, date: date, files: Set(items(r.root?.child("lockedFiles")).map(\.value))))
        }
        for g in deliveryGates {
            guard let r = latest[g.name] else { continue }
            let id = r.str("id")
            let date = signoffDate(r)
            // "" when a change request covers the file, and otherwise the
            // end of the warning: why no change request covers it.
            func cover(_ p: String) -> String {
                var pending: [String] = []
                for q in requests where q.files.contains(p) {
                    if !q.why.isEmpty {
                        pending.append(q.why)
                    } else if date.isEmpty {
                        pending.append(q.id + " names it, and " + id + " has no date that can be read, so the request cannot be placed after the sign-off")
                    } else if q.date < date {
                        pending.append(q.id + " names it and was decided on " + q.date + ", before the sign-off")
                    } else {
                        return ""
                    }
                }
                if pending.isEmpty { return "with no approved change request that names it in lockedFiles" }
                return "and no change request covers it yet (" + pending.joined(separator: "; ") + ")"
            }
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
                let why = cover(p)
                if why.isEmpty { continue }
                do {
                    let got = try fileDigest(specDir, p)
                    if got != str(item.child("digest")) {
                        r.c.warn(pathNode, ptr, .scopeLock, "\(p) is locked by \(id) (\(g.name), \(dateText(date))) and changed after the sign-off, \(why); undo the change, or raise a change request and name the file in its lockedFiles")
                    }
                } catch let e where isNotExist(e) {
                    r.c.warn(pathNode, ptr, .scopeLock, "\(p) is locked by \(id) (\(g.name), \(dateText(date))) and is removed, \(why); restore the file, or raise a change request")
                } catch {
                    r.c.warn(pathNode, ptr, .scopeLock, "\(p) is locked by \(id) (\(g.name), \(dateText(date))) and cannot be read (\(plainIOError(error))), so the lock cannot compare it; make the file readable, then run validate again")
                }
            }
            let lockedAt = r.root?.child("locked") ?? r.root?.child("id")
            let now: [LockedFile]
            do {
                now = try lockedFiles(specDir, g.stages)
            } catch {
                var bad = g.stages.joined(separator: ", "), text = "\(error)"
                if let le = error as? LockReadError { bad = le.path; text = le.text }
                r.c.warn(lockedAt, "/locked", .scopeLock, "\(bad) is in a stage that \(id) (\(g.name), \(dateText(date))) locks and cannot be read (\(text)), so a file added after the sign-off cannot be found; make it readable, then run validate again")
                continue
            }
            for f in now where !locked.contains(f.path) {
                let why = cover(f.path)
                if !why.isEmpty {
                    r.c.warn(lockedAt, "/locked", .scopeLock, "\(f.path) is in a stage that \(id) (\(g.name), \(dateText(date))) locks and was added after the sign-off, \(why); take it out, or raise a change request")
                }
            }
        }
    }
}
