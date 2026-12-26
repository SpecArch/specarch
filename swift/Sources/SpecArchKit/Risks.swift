import Foundation

/// A key of a mitigation or of an entry of watch that names an element,
/// with the section that holds it and what the element is called.
private typealias RiskLink = (key: String, section: String, what: String)

private let mitigationLinks: [RiskLink] = [
    ("decision", "decisions", "a decision"),
    ("requirement", "requirements", "a requirement"),
    ("test", "tests", "a test"),
    ("monitor", "monitors", "a monitor"),
    ("job", "jobs", "a job"),
]
private let watchLinks: [RiskLink] = [("job", "jobs", "a job"), ("monitor", "monitors", "a monitor")]

/// The sections a risk can come from, in the order a name is looked up.
private let riskSources = ["decisions", "assumptions", "constraints", "requirements"]

/// Finds the element a from entry of a risk names, and its section.
func riskSource(_ root: YNode?, _ id: String) -> (section: String, node: YNode)? {
    for s in riskSources {
        if let n = root?.child(s)?.child(id) { return (s, n) }
    }
    return nil
}

private func entries(_ root: YNode?, _ section: String) -> [String: YNode] {
    var out: [String: YNode] = [:]
    for p in pairs(root?.child(section)) { out[p.key.value] = p.value }
    return out
}

extension Checker {
    /// Warns at each gap of a risk (ADR-263): no scenario, an open risk with
    /// no mitigation, an accepted one that names nobody, one that happened
    /// with no record, a name that is not there, and a source that no longer
    /// holds. Each is a warning, since a risk with a gap is still one that
    /// people must read. An acceptedBy that is no stakeholder is the
    /// stakeholder rule's error, as every other role is.
    func checkRisks(_ d: Design) {
        if MetaModelFormat.design.isEarlier(d.metaModelVersion) { return }
        let risks = entries(d.root, "risks")
        for p in pairs(d.root.child("decisions")) {
            for (i, n) in items(p.value.child("risks")).enumerated() where !str(n).isEmpty && risks[str(n)] == nil {
                warn(n, pointer("decisions", p.key.value, "risks", "\(i)"), .riskReference,
                     "\(str(n)) is not a risk of the specification\(suggest(str(n), risks))")
            }
        }
        let prefixes = d.requirementSetPrefixes()
        for p in pairs(d.root.child("risks")) { checkRisk(d, p.key, p.value, prefixes) }
    }

    private func checkRisk(_ d: Design, _ key: YNode, _ risk: YNode, _ prefixes: [String: YNode]) {
        let id = key.value
        let ptr = pointer("risks", id)
        if items(risk.child("scenario")).isEmpty {
            warn(key, ptr, .riskScenario,
                 "risk \(id) has no scenario, so nobody knows what to do when it happens; add scenario, the steps to take in order")
        }
        switch str(risk.child("status")) {
        case "open" where items(risk.child("mitigations")).isEmpty:
            warn(key, ptr, .riskUnmitigated,
                 "risk \(id) is open and has no mitigation, so nothing is planned against it; add mitigations, or set status to accepted and name who accepts it in acceptedBy")
        case "accepted" where str(risk.child("acceptedBy")).isEmpty:
            warn(key, ptr, .riskAcceptedBy,
                 "risk \(id) is accepted and does not say who accepts it; add acceptedBy, the stakeholder who takes the risk")
        case "happened" where items(risk.child("defects")).isEmpty && items(risk.child("changes")).isEmpty:
            warn(key, ptr, .riskHappened,
                 "risk \(id) happened and names no record of it; add defects or changes, the records that say what happened and what is done")
        default:
            break
        }
        if let by = risk.child("acceptedBy"), !str(by).isEmpty, d.stakeholders[str(by)] == nil {
            add(by, pointer("risks", id, "acceptedBy"), .stakeholder,
                "\(str(by)) is not a stakeholder of the specification\(suggest(str(by), d.stakeholders))")
        }
        for (list, links) in [("mitigations", mitigationLinks), ("watch", watchLinks)] {
            for (i, entry) in items(risk.child(list)).enumerated() {
                for l in links {
                    guard let n = entry.child(l.key), !str(n).isEmpty else { continue }
                    if l.key == "requirement" && prefixes[prefixOf(str(n))] != nil { continue }
                    let known = entries(d.root, l.section)
                    if known[str(n)] == nil {
                        warn(n, pointer("risks", id, list, "\(i)", l.key), .riskReference,
                             "\(str(n)) is not \(l.what) of the specification\(suggest(str(n), known))")
                    }
                }
            }
        }
        for (i, n) in items(risk.child("from")).enumerated() where !str(n).isEmpty {
            let at = pointer("risks", id, "from", "\(i)"), name = str(n)
            guard let from = riskSource(d.root, name) else {
                if prefixes[prefixOf(name)] != nil { continue }
                var known: [String: YNode] = [:]
                for s in riskSources { known.merge(entries(d.root, s)) { $1 } }
                warn(n, at, .riskReference,
                     "\(name) is not a decision, an assumption, a constraint or a requirement of the specification\(suggest(name, known))")
                continue
            }
            let status = str(from.node.child("status"))
            if from.section == "decisions" && status == "superseded" {
                var by = str(from.node.child("supersededBy"))
                if by.isEmpty { by = "a later decision" }
                warn(n, at, .riskFrom,
                     "\(name) is superseded by \(by), so risk \(id) comes from what no longer holds; read the risk again, then name what it comes from now, or take \(name) out of from")
            } else if from.section == "decisions" && status == "deprecated" {
                warn(n, at, .riskFrom,
                     "\(name) is deprecated, so risk \(id) comes from what no longer holds; read the risk again, then name what it comes from now, or take \(name) out of from")
            } else if from.section == "requirements" && (status == "rejected" || status == "retired") {
                warn(n, at, .riskFrom,
                     "requirement \(name) is \(status), so risk \(id) comes from what no longer holds; read the risk again, then name what it comes from now, or take \(name) out of from")
            }
        }
    }
}

extension RecordChecks {
    /// Checks that each defect and change request a risk names is a record,
    /// or falls in a declared defect-set or change-set.
    func checkRiskRecords(_ root: Checker) {
        for p in pairs(d.root.child("risks")) {
            for (key, kind) in [("defects", "defect"), ("changes", "change")] {
                for (i, n) in items(p.value.child(key)).enumerated() {
                    recordID(root, n, pointer("risks", p.key.value, key, "\(i)"), [kind])
                }
            }
        }
    }
}
