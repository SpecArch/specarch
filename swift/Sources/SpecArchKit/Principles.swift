import Foundation

extension Checker {
    /// Checks the names in the principles (ADR-264): a check that names a
    /// test which is not there says that something checks the rule and
    /// nothing does, so it is an error, and restsOn names a decision as it
    /// does in a decision record. A rule without its use in the design, its
    /// meaning for the code or its check is the schema's error at the rule.
    func checkPrinciples(_ d: Design) {
        if MetaModelFormat.design.isEarlier(d.metaModelVersion) { return }
        var tests: [String: YNode] = [:]
        for t in pairs(d.root.child("tests")) { tests[t.key.value] = t.value }
        for p in pairs(d.root.child("principles")) {
            let name = p.key.value
            for (i, r) in items(p.value.child("rules")).enumerated() {
                let at = ["principles", name, "rules", "\(i)"]
                if let t = r.child("check")?.child("test"), !t.value.isEmpty, tests[t.value] == nil {
                    add(t, pointer(at + ["check", "test"]), .principleCheck,
                        "\(t.value) is not a test of the specification, so nothing checks the rule\(suggest(t.value, tests))")
                }
                checkPrincipleRestsOn(d, r, at, "rule")
            }
            checkPrincipleRestsOn(d, p.value, ["principles", name], "principle")
        }
    }

    private func checkPrincipleRestsOn(_ d: Design, _ n: YNode, _ at: [String], _ what: String) {
        for (i, link) in items(n.child("restsOn")).enumerated() {
            let ptr = pointer(at + ["restsOn", "\(i)"])
            guard let target = d.decisions[link.value] else {
                add(link, ptr, .decision, "\(link.value) is not a decision of the specification\(suggest(link.value, d.decisions))")
                continue
            }
            let by = str(target.child("supersededBy"))
            if !by.isEmpty, str(target.child("status")) == "superseded" {
                warn(link, ptr, .decisionSuperseded, "\(link.value) is superseded by \(by), so this \(what) rests on what no longer holds; read the \(what) again, then name \(by) in restsOn")
            }
        }
    }
}
