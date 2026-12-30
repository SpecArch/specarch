import Foundation

typealias Pair = (key: YNode, value: YNode)

func pairs(_ n: YNode?) -> [Pair] { n?.kind == .mapping ? n!.pairs : [] }
func items(_ n: YNode?) -> [YNode] { n?.kind == .sequence ? n!.items : [] }
func child(_ n: YNode?, _ key: String) -> YNode? { n?.child(key) }
func str(_ n: YNode?) -> String { n?.str ?? "" }

/// One HTTP operation of a specification.
struct Operation {
    let id: String
    let node: YNode
    let path: String
    let method: String
    let pathItem: YNode

    func pointer(_ tokens: String...) -> String {
        SpecArchKit.pointer(["paths", path, method] + tokens)
    }
}

let methods = ["get", "post", "put", "patch", "delete"]

/// Indexes the named objects of a specification.
final class Design {
    let root: YNode
    var spec: Spec? // the specification on disk, when known
    let entities, views, schemas, enums, permissions, roles, commands, channels, dependencies, handshakes, pages, algorithms, decisions, sources: [String: YNode]
    let stakeholders, needs, requirements, environments, settings, checks, monitors, questions: [String: YNode]
    var operations: [String: Operation] = [:] // by operationId, the first definition
    var opList: [Operation] = []              // every operation in document order
    /// The identity module given in the same run, when the design names one
    /// and it is given (ADR-171).
    var identity: (name: String, design: Design)?

    init(_ root: YNode) {
        func topMap(_ key: String) -> [String: YNode] {
            var m: [String: YNode] = [:]
            for p in pairs(root.child(key)) { m[p.key.value] = p.value }
            return m
        }
        self.root = root
        entities = topMap("entities")
        views = topMap("views")
        schemas = topMap("schemas")
        enums = topMap("enums")
        permissions = topMap("permissions")
        roles = topMap("roles")
        commands = topMap("commands")
        channels = topMap("channels")
        dependencies = topMap("dependencies")
        handshakes = topMap("handshakes")
        pages = topMap("pages")
        algorithms = topMap("algorithms")
        decisions = topMap("decisions")
        sources = topMap("sources")
        stakeholders = topMap("stakeholders")
        needs = topMap("needs")
        requirements = topMap("requirements")
        environments = topMap("environments")
        settings = topMap("configuration")
        checks = topMap("checks")
        monitors = topMap("monitors")
        questions = topMap("questions")
        for p in pairs(root.child("paths")) {
            for m in methods {
                guard let op = p.value.child(m) else { continue }
                let o = Operation(id: str(op.child("operationId")), node: op, path: p.key.value, method: m, pathItem: p.value)
                opList.append(o)
                if !o.id.isEmpty && operations[o.id] == nil { operations[o.id] = o }
            }
        }
    }

    /// Reports whether any element of a section (checks or monitors) names
    /// the environment.
    func anyIn(_ section: [String: YNode], _ env: String) -> Bool {
        section.values.contains { str($0.child("environment")) == env }
    }

    /// Reports whether an open must question blocks a section by name, or
    /// the stage it is in: the one licence for the section to be missing.
    func mustBlocked(_ section: String) -> Bool {
        let stage = sections[section] ?? ""
        for (_, q) in questions where str(q.child("priority")) == "must" {
            for item in items(q.child("blocks")) {
                guard let b = parseBlock(item.value), !b.isPointer else { continue }
                if b.section == section || b.section.isEmpty && b.stage == stage { return true }
            }
        }
        return false
    }

    /// Reports whether an open must question holds up an environment: it
    /// blocks the environment itself, the environments section or the
    /// deployment stage (ADR-172).
    func mustBlockedEnvironment(_ env: String) -> Bool {
        if mustBlocked("environments") { return true }
        if env.isEmpty { return false }
        for (_, q) in questions where str(q.child("priority")) == "must" {
            for item in items(q.child("blocks")) {
                guard let b = parseBlock(item.value) else { continue }
                if b.tokens == ["environments", env] { return true }
            }
        }
        return false
    }

    /// A channel's message node for "channel/Message", or nil.
    func message(_ ref: String) -> YNode? {
        guard let slash = ref.firstIndex(of: "/") else { return nil }
        let ch = String(ref[..<slash]), msg = String(ref[ref.index(after: slash)...])
        return child(child(channels[ch], "messages"), msg)
    }

    /// The values a field may take when it is an enum, by $ref or inline,
    /// and whether it is one.
    func enumValues(_ field: YNode?) -> (values: [String: YNode], name: String, isEnum: Bool) {
        let ref = str(child(field, "$ref"))
        if ref.hasPrefix("#/enums/") {
            let name = String(ref.dropFirst("#/enums/".count))
            guard let e = enums[name] else { return ([:], name, false) }
            var values: [String: YNode] = [:]
            for v in items(e.child("enum")) { values[v.value] = v }
            return (values, name, true)
        }
        if let list = child(field, "enum") {
            var values: [String: YNode] = [:]
            for v in items(list) { values[v.value] = v }
            return (values, "", true)
        }
        return ([:], "", false)
    }

    func isTrigger(_ t: String) -> Bool {
        operations[t] != nil || commands[t] != nil || algorithms[t] != nil || message(t) != nil
    }

    /// The prefixes of the external requirement sets declared under sources.
    func requirementSetPrefixes() -> [String: YNode] {
        var out: [String: YNode] = [:]
        for (_, src) in sources where str(src.child("kind")) == "requirement-set" {
            let prefix = str(src.child("prefix"))
            if !prefix.isEmpty { out[prefix] = src }
        }
        return out
    }

    /// Whether the specification has any section of a stage.
    func covers(_ stage: String) -> Bool {
        if let spec { return spec.covers(stage) }
        return sectionsOf(stage).contains { root.child($0) != nil }
    }
}

/// An entity's fields by name.
func fieldsOf(_ entity: YNode?) -> [String: YNode] {
    var m: [String: YNode] = [:]
    for p in pairs(child(entity, "properties")) { m[p.key.value] = p.value }
    return m
}

/// "; did you mean X?" for a close name, or a list of the valid names when
/// there are few, or "".
func suggest(_ name: String, _ valid: [String: YNode]) -> String {
    let names = valid.keys.sorted(by: byteLess)
    var best = "", bestDist = 3
    for n in names {
        let dist = distance(name.lowercased(), n.lowercased())
        if dist < bestDist { best = n; bestDist = dist }
    }
    if !best.isEmpty { return "; did you mean \(best)?" }
    if names.isEmpty { return "; there are none in the specification" }
    if names.count <= 8 { return "; use one of " + names.joined(separator: ", ") }
    return ""
}

/// The chain of restsOn links from one decision back to another, the
/// decisions on it from the first to the last in the order the links are
/// written, or nil when there is none; seen keeps the walk out of a cycle
/// that does not reach the last.
func restsChain(_ from: String, _ to: String, _ known: [String: YNode], _ seen: inout Set<String>) -> [String]? {
    if from == to { return [to] }
    guard !seen.contains(from), let dec = known[from] else { return nil }
    seen.insert(from)
    for link in items(dec.child("restsOn")) {
        if let rest = restsChain(link.value, to, known, &seen) { return [from] + rest }
    }
    return nil
}

/// How a decision's chain of restsOn links comes back to it.
func chainText(_ id: String, _ chain: [String]) -> String {
    if chain.count == 1 { return "\(id) rests on itself" }
    return "\(id) rests on " + chain.joined(separator: ", which rests on ") + ", so the chain comes back to \(id)"
}

func distance(_ a: String, _ b: String) -> Int {
    let ra = Array(a.unicodeScalars), rb = Array(b.unicodeScalars)
    var prev = Array(0...rb.count)
    if ra.isEmpty { return rb.count }
    for i in 1...ra.count {
        var cur = [i] + Array(repeating: 0, count: rb.count)
        for j in stride(from: 1, through: rb.count, by: 1) {
            let cost = ra[i - 1] == rb[j - 1] ? 0 : 1
            cur[j] = min(prev[j] + 1, cur[j - 1] + 1, prev[j - 1] + cost)
        }
        prev = cur
    }
    return prev[rb.count]
}

/// Calls fn on every mapping in the tree, with its path.
func walk(_ n: YNode?, _ path: [String], _ fn: (YNode, [String]) -> Void) {
    guard let n else { return }
    switch n.kind {
    case .mapping:
        fn(n, path)
        for p in n.pairs { walk(p.value, path + [p.key.value], fn) }
    case .sequence:
        for (i, item) in n.items.enumerated() { walk(item, path + ["\(i)"], fn) }
    case .scalar:
        break
    }
}

let pathParam = try! NSRegularExpression(pattern: "\\{([^{}]+)\\}")

func pathParameters(_ path: String) -> [String] {
    pathParam.matches(in: path, range: NSRange(path.startIndex..., in: path)).map {
        String(path[Range($0.range(at: 1), in: path)!])
    }
}

/// The stackSpecificKey pattern of the design schema.
let stackKeyPattern = try! NSRegularExpression(pattern: "^x-(oapi-codegen|ogen|openapi-generator|codegen|protoc|grpc|go|java|kotlin|python|typescript|javascript|rust|swift|dotnet|csharp|php|ruby|framework|router|middleware|cli-library|server|servers|host|port|deploy|deployment|environment)(-|$)")

extension Checker {
    func checkDesign(_ d: Design) {
        checkRefs(d)
        checkReferences(d)
        checkAudience(d)
        checkIntegers()
        checkRequirementLinks(d.root, [], d)
        checkCitations(d.root, [], d)
        checkRequirementsStage(d)
        checkEnums(d)
        checkEntities(d)
        checkLookups(d)
        checkOperations(d)
        checkMiddlewares(d)
        checkGateways(d)
        checkHandshakes(d)
        checkCommands(d)
        checkDependencies(d)
        checkIntegrations(d)
        checkChannels(d)
        checkJobs(d)
        checkProcesses(d)
        checkRoutes(d)
        checkWorkflows(d)
        checkMenus(d)
        checkViews(d)
        checkValueObjects(d)
        checkWireNames(d)
        checkSession(d)
        checkPages(d)
        checkEnabledBy(d)
        checkPageEvents(d)
        checkFlows(d)
        checkScenarios(d)
        checkPrinciples(d)
        checkRoleHomes(d)
        checkNavigation(d)
        checkPageStates(d)
        checkMakerChecker(d)
        checkCompactColumns(d)
        checkAccessibility(d)
        checkTheme(d)
        checkSections(d)
        checkChildRows(d)
        checkPageElements(d)
        checkDecisions(d)
        checkAccess(d)
        checkCaller(d)
        checkRoleRows(d)
        checkTenant(d)
        checkClients(d)
        checkTrustDomain(d)
        checkTimeZone(d)
        checkThrough(d)
        checkCallers(d)
        checkTokens(d)
        checkSignIn(d)
        checkImplies(d)
        checkSeparationOfDuties(d)
        checkSecurity(d)
        checkExpressions(d)
        checkMetaModelVersion(d)
        checkProfile(d)
        checkDeprecated(d)
        checkTests(d)
        checkTestData(d)
        checkDeploymentStage(d)
        checkTraceability(d)
        checkQuestions(d)
        checkOrigin(d.root, d.decisions) { path in path.count == 2 && path[0] == "decisions" }
        checkOriginTracked(d)
    }

    /// Finds every $ref in the file and checks its target exists.
    func checkRefs(_ d: Design) {
        walk(d.root, []) { n, path in
            for p in n.pairs where p.key.value == "$ref" && p.value.kind == .scalar {
                let ref = p.value.value
                let ptr = pointer(path + ["$ref"])
                if ref.hasPrefix("#/entities/") {
                    let name = String(ref.dropFirst("#/entities/".count))
                    if d.entities[name] == nil {
                        add(p.value, ptr, .refType, "\(name) is not an entity of the specification\(suggest(name, d.entities))")
                    }
                } else if ref.hasPrefix("#/views/") {
                    let name = String(ref.dropFirst("#/views/".count))
                    if d.views[name] == nil {
                        add(p.value, ptr, .refType, "\(name) is not a view of the specification\(suggest(name, d.views))")
                    }
                } else if ref.hasPrefix("#/schemas/") {
                    let name = String(ref.dropFirst("#/schemas/".count))
                    if d.schemas[name] == nil {
                        add(p.value, ptr, .refType, "\(name) is not a schema of the specification\(suggest(name, d.schemas))")
                    }
                } else if ref.hasPrefix("#/enums/") {
                    let name = String(ref.dropFirst("#/enums/".count))
                    if d.enums[name] == nil {
                        add(p.value, ptr, .refType, "\(name) is not an enum of the specification\(suggest(name, d.enums))")
                    }
                }
            }
        }
    }

    /// Checks every satisfies and verifies list names a requirement of the
    /// specification, or one of an external set declared under sources.
    func checkRequirementLinks(_ root: YNode?, _ base: [String], _ d: Design) {
        let prefixes = d.requirementSetPrefixes()
        walk(root, base) { n, path in
            for key in ["satisfies", "verifies"] {
                for (i, item) in items(n.child(key)).enumerated() {
                    checkRequirementLink(d, prefixes, item, pointer(path + [key, "\(i)"]))
                }
            }
        }
    }

    /// Checks that one link names a requirement of the specification or of
    /// a requirement set declared under sources.
    func checkRequirementLink(_ d: Design, _ prefixes: [String: YNode], _ item: YNode, _ ptr: String) {
        let link = str(item)
        if d.requirements[link] != nil { return }
        let dash = link.firstIndex(of: "-")
        let prefix = dash.map { String(link[..<$0]) } ?? link
        if dash != nil && prefixes[prefix] != nil { return }
        if d.requirements.isEmpty && prefixes.isEmpty {
            add(item, ptr, .requirement, "\(link) is not a requirement: the specification has none under requirements and no source of kind requirement-set; add the requirement, or declare the set under sources with prefix \(prefix)")
        } else if !d.requirements.isEmpty {
            add(item, ptr, .requirement, "\(link) is not a requirement of the specification\(suggest(link, d.requirements))")
        } else {
            add(item, ptr, .requirement, "\(link) is not in a declared requirement set; the sets under sources have the prefixes \(prefixes.keys.sorted(by: byteLess).joined(separator: ", "))")
        }
    }

    /// Warns when a citation of a source that lists its clauses names none,
    /// or names one that falls under no clause of that outline: the clause
    /// itself, or one of its parts (3.3.1 under 3.3, file.go:14 under
    /// file.go). A source without clauses has no outline to check against.
    func checkClause(_ cite: YNode, _ path: [String], _ name: String, _ src: YNode) {
        let listed = items(src.child("clauses"))
        if listed.isEmpty { return }
        let clauseNode = cite.child("clause")
        let clause = str(clauseNode)
        if clause.isEmpty {
            warn(cite, pointer(path), .sourceClause, "the citation of \(name) names no clause, and \(name) lists its clauses; add clause: with the section or file cited")
            return
        }
        var valid: [String: YNode] = [:]
        for cl in listed {
            let v = str(cl.child("clause"))
            if v.isEmpty { continue }
            if clauseUnder(clause, v) { return }
            valid[v] = cl
        }
        warn(clauseNode, pointer(path + ["clause"]), .sourceClause, "\(clause) is not a clause of \(name) nor under one; correct the citation, or add the clause to the source's clauses\(suggest(clause, valid))")
    }

    /// Checks every citation names a declared source and, when that source
    /// lists its clauses, a clause of its outline.
    func checkCitations(_ root: YNode?, _ base: [String], _ d: Design) {
        walk(root, base) { n, path in
            for (i, item) in items(n.child("cites")).enumerated() {
                let srcNode = item.child("source")
                let name = str(srcNode)
                if name.isEmpty { continue }
                if let src = d.sources[name] {
                    checkClause(item, path + ["cites", "\(i)"], name, src)
                    continue
                }
                let ptr = pointer(path + ["cites", "\(i)", "source"])
                if d.sources.isEmpty {
                    add(srcNode, ptr, .source, "\(name) is not a declared source: the specification declares none; add it under sources in \(rootFile)")
                    continue
                }
                add(srcNode, ptr, .source, "\(name) is not a source declared under sources\(suggest(name, d.sources))")
            }
        }
    }

    /// Checks the links inside the requirements stage: a requirement's
    /// needs exist, a need's stakeholders exist.
    func checkRequirementsStage(_ d: Design) {
        for (name, need) in d.needs {
            for (i, sh) in items(need.child("stakeholders")).enumerated() where !sh.value.isEmpty && d.stakeholders[sh.value] == nil {
                add(sh, pointer("needs", name, "stakeholders", "\(i)"), .stakeholder,
                    "\(sh.value) is not a stakeholder of the specification\(suggest(sh.value, d.stakeholders))")
            }
        }
        for (name, src) in d.sources {
            for (i, sh) in items(src.child("participants")).enumerated() where !sh.value.isEmpty && d.stakeholders[sh.value] == nil {
                add(sh, pointer("sources", name, "participants", "\(i)"), .stakeholder,
                    "\(sh.value) is not a stakeholder of the specification\(suggest(sh.value, d.stakeholders))")
            }
        }
        for (name, req) in d.requirements {
            if let by = req.child("ownedBy"), !by.value.isEmpty, d.stakeholders[by.value] == nil {
                add(by, pointer("requirements", name, "ownedBy"), .stakeholder,
                    "\(by.value) is not a stakeholder of the specification\(suggest(by.value, d.stakeholders))")
            }
            for (i, n) in items(req.child("needs")).enumerated() where !n.value.isEmpty && d.needs[n.value] == nil {
                add(n, pointer("requirements", name, "needs", "\(i)"), .need,
                    "\(n.value) is not a need of the specification\(suggest(n.value, d.needs))")
            }
        }
        checkStakeholdersComplete(d)
        checkVerified(d)
        checkRisks(d)
        checkDeliveryMode(d)
        checkIntent(d)
    }

    /// Warns while no role has confirmed that the stakeholder list is
    /// complete (ADR-234): the warning stands at the list until the root
    /// holds stakeholdersComplete, whose by is a stakeholder and whose
    /// source, when given, is a declared source. A must question that
    /// blocks the stakeholders holds the warning. The warning is anchored
    /// at the list itself, whose line is its first entry's in the file
    /// that holds it, and at line 1 of the root file when there is no
    /// list; a specification with no stakeholders is told to list them
    /// first, since by must be one of them. A file on a meta-model before
    /// 1.0.0, whose schema has no stakeholdersComplete, is not warned: it
    /// could not follow the remedy, and its meta_model_version warning
    /// already tells it to upgrade.
    func checkStakeholdersComplete(_ d: Design) {
        guard let complete = d.root.child("stakeholdersComplete") else {
            if !d.mustBlocked("stakeholders") && !MetaModelFormat.design.isEarlier(d.metaModelVersion) {
                warn(d.root.child("stakeholders"), "/stakeholders", .stakeholdersUnconfirmed, d.stakeholders.isEmpty ? stakeholdersNone : stakeholdersUnconfirmed)
            }
            return
        }
        if let by = complete.child("by"), !by.value.isEmpty, d.stakeholders[by.value] == nil {
            add(by, "/stakeholdersComplete/by", .stakeholder, "\(by.value) is not a stakeholder of the specification\(suggest(by.value, d.stakeholders))")
        }
        if let src = complete.child("source"), !src.value.isEmpty, d.sources[src.value] == nil {
            if d.sources.isEmpty {
                add(src, "/stakeholdersComplete/source", .source, "\(src.value) is not a declared source: the specification declares none; add it under sources in \(rootFile)")
            } else {
                add(src, "/stakeholdersComplete/source", .source, "\(src.value) is not a source declared under sources\(suggest(src.value, d.sources))")
            }
        }
    }

    /// Checks the links inside the deployment, commissioning and operation
    /// stages, and that no secret carries a value.
    func checkDeploymentStage(_ d: Design) {
        for (name, env) in d.environments {
            let next = env.child("promotesTo")
            let v = str(next)
            if !v.isEmpty && d.environments[v] == nil {
                add(next, pointer("environments", name, "promotesTo"), .environment,
                    "\(v) is not an environment of the specification\(suggest(v, d.environments))")
            }
            // The last environment is the one its users see; a trace there
            // shows them the inside of the system (ADR-222).
            if let trace = env.child("trace"), next == nil, str(trace) == "true" {
                warn(trace, pointer("environments", name, "trace"), .environmentTrace,
                    "\(name) shows the trace and promotes to no environment, so it is the last one, where the people who use the system would see each screen's pointer into the specification; set trace on the environment they test in, or give \(name) a promotesTo")
            }
        }
        for (name, chk) in d.checks {
            let env = chk.child("environment")
            let v = str(env)
            if !v.isEmpty && d.environments[v] == nil {
                add(env, pointer("checks", name, "environment"), .environment,
                    "\(v) is not an environment of the specification\(suggest(v, d.environments))")
            }
        }
        for (name, mon) in d.monitors {
            let env = mon.child("environment")
            let v = str(env)
            if !v.isEmpty && d.environments[v] == nil {
                add(env, pointer("monitors", name, "environment"), .environment,
                    "\(v) is not an environment of the specification\(suggest(v, d.environments))")
            }
        }
        for (name, setting) in d.settings where str(setting.child("secret")) == "true" {
            if let def = child(setting.child("schema"), "default") {
                add(def, pointer("configuration", name, "schema", "default"), .secretValue,
                    "\(name) is a secret, and a secret's value is never written in a specification; remove the default and say in the description where the value comes from")
            }
        }
        checkHandover(d)
    }

    /// Checks who runs each environment (ADR-129): one the customer runs
    /// needs the handover, release and rollback, and should have a
    /// commissioning check and a monitor in it and the backup and restore
    /// procedures; a handover needs an environment the customer runs, and
    /// goes to a stakeholder. An open must question that blocks the stage
    /// or the section holds the problem about what that section lacks.
    func checkHandover(_ d: Design) {
        let handover = d.root.child("handover")
        let customerRun = d.environments.keys.sorted(by: byteLess).filter { str(child(d.environments[$0], "runBy")) == "customer" }
        for name in customerRun {
            let runBy = child(d.environments[name], "runBy")
            let ptr = pointer("environments", name, "runBy")
            if handover == nil && !d.mustBlocked("handover") {
                add(runBy, ptr, .handover, "\(name) is run by the customer, and the specification has no handover saying what they receive; add handover with description, to, \(d.sourceDeliveryKeyOfFile) and responsibilities")
            }
            for proc in ["release", "rollback"] where d.root.child(proc) == nil && !d.mustBlocked(proc) {
                add(runBy, ptr, .handover, "\(name) is run by the customer from the \(proc) steps, and the specification has none; add \(proc) with its steps")
            }
            if !d.mustBlocked("checks") && !d.anyIn(d.checks, name) {
                warn(runBy, ptr, .handover, "no commissioning check runs in \(name), so the customer has nothing to run after installing it; add a check with environment: \(name)")
            }
            if !d.mustBlocked("monitors") && !d.anyIn(d.monitors, name) {
                warn(runBy, ptr, .handover, "no monitor watches \(name), so the customer is not told what to watch; add a monitor with environment: \(name)")
            }
            let missing = ["backup", "restore"].filter { d.root.child($0) == nil && !d.mustBlocked($0) }
            if !missing.isEmpty {
                let what = missing.joined(separator: " and ")
                warn(runBy, ptr, .handover, "\(name) is run by the customer, and the specification has no \(what) procedure to hand them; add \(what) under operation")
            }
        }
        if let handover, customerRun.isEmpty {
            add(handover, "/handover", .handover, "no environment is run by the customer, so there is nobody to hand over to; add runBy: customer to the environment the customer runs, or remove handover")
        }
        if let to = child(handover, "to"), !to.value.isEmpty, d.stakeholders[to.value] == nil {
            add(to, "/handover/to", .stakeholder, "\(to.value) is not a stakeholder of the specification\(suggest(to.value, d.stakeholders))")
        }
    }

    /// Reports what the stages a specification covers leave open: a need no
    /// requirement refines, a requirement without acceptance criteria, a
    /// requirement nothing satisfies once there is a design, and a
    /// requirement nothing verifies once there are tests, checks or monitors. A
    /// requirement another stakeholder owns (ownedBy) is fulfilled by that
    /// stakeholder's component, so nothing here satisfies or verifies it. All
    /// are warnings.
    func checkTraceability(_ d: Design) {
        var satisfied = Set<String>(), verified = Set<String>()
        walk(d.root, []) { n, _ in
            for item in items(n.child("satisfies")) { satisfied.insert(item.value) }
            for item in items(n.child("verifies")) { verified.insert(item.value) }
        }
        for impl in d.spec?.implementations ?? [] {
            let doc = parseYAML(yamlText(impl.data))
            walk(doc.root, []) { n, _ in
                for item in items(n.child("satisfies")) { satisfied.insert(item.value) }
            }
        }
        var refined = Set<String>()
        for (_, req) in d.requirements {
            for n in items(req.child("needs")) { refined.insert(n.value) }
        }
        let hasDesign = d.covers("design")
        let hasTests = !pairs(d.root.child("tests")).isEmpty || !d.checks.isEmpty || !d.monitors.isEmpty
        for p in pairs(d.root.child("needs")) {
            if str(p.value.child("status")) == "rejected" { continue } // a rejected need will not be met, so no requirement refines it
            if !refined.contains(p.key.value) {
                warn(p.key, pointer("needs", p.key.value), .needUnrefined,
                     "no requirement refines need \(p.key.value); add a requirement with needs: [\(p.key.value)], or set the need's status to rejected")
            }
        }
        for p in pairs(d.root.child("requirements")) {
            let id = p.key.value
            let ptr = pointer("requirements", id)
            let status = str(p.value.child("status"))
            if status == "rejected" || status == "retired" { continue }
            if p.value.child("acceptance") == nil {
                warn(p.key, ptr, .acceptanceMissing, "requirement \(id) has no acceptance criteria, so no test can show it is met; add acceptance with one verifiable sentence per criterion")
            }
            if !str(p.value.child("ownedBy")).isEmpty { continue }
            if hasDesign && !satisfied.contains(id) {
                warn(p.key, ptr, .requirementUnsatisfied, "no design element satisfies requirement \(id); add satisfies: [\(id)] to the entity, operation, command, page, algorithm or decision that meets it")
            }
            if hasTests && !verified.contains(id) {
                warn(p.key, ptr, .requirementUnverified, "no test, commissioning check or monitor verifies requirement \(id); add verifies: [\(id)] to the test that shows it is met")
            }
        }
    }

    func checkEnums(_ d: Design) {
        for (name, e) in d.enums {
            var values: [String: YNode] = [:]
            for v in items(e.child("enum")) { values[v.value] = v }
            for p in pairs(e.child("valueDescriptions")) where values[p.key.value] == nil {
                add(p.key, pointer("enums", name, "valueDescriptions", p.key.value), .enumValue,
                    "\(p.key.value) is not a value of enum \(name); describe only its values\(suggest(p.key.value, values))")
            }
        }
        walk(d.root, []) { n, path in
            guard let field = EnumField(n) else { return }
            for (i, v) in items(n.child("enum")).enumerated() {
                if let wrong = field.wrongValue(v) { add(v, pointer(path + ["enum", "\(i)"]), .enumValue, wrong) }
            }
        }
    }

    func checkFieldList(_ list: YNode?, _ ptr: [String], _ fields: [String: YNode], _ entity: String, _ what: String) {
        for (i, item) in items(list).enumerated() {
            let name = str(item)
            if !name.isEmpty && fields[name] == nil {
                add(item, pointer(ptr + ["\(i)"]), .field, "\(name) is not a field of \(entity), so it cannot be \(what)\(suggest(name, fields))")
            }
        }
    }

    func checkEntities(_ d: Design) {
        for (name, e) in d.entities {
            let fields = fieldsOf(e)
            let base = ["entities", name]
            checkFieldList(e.child("required"), base + ["required"], fields, name, "required")
            checkFieldList(e.child("primaryKey"), base + ["primaryKey"], fields, name, "part of the primary key")
            for p in pairs(e.child("constraints")) where str(p.value.child("kind")) == "unique" {
                checkFieldList(p.value.child("fields"), base + ["constraints", p.key.value, "fields"], fields, name, "part of a unique constraint")
            }
            for p in pairs(e.child("relations")) {
                checkRelation(d, name, fields, p)
            }
            checkStates(d, name, e, fields)
            checkValidity(name, e, fields)
            checkStored(name, e, fields)
        }
    }

    func checkRelation(_ d: Design, _ entity: String, _ fields: [String: YNode], _ p: Pair) {
        let base = ["entities", entity, "relations", p.key.value]
        let targetNode = p.value.child("target")
        let target = str(targetNode)
        if isCross(target) {
            // Another specification's entity: the reference is checked
            // there; only the field this entity keeps is checked here.
            let kind = str(p.value.child("kind"))
            if let via = p.value.child("via"), kind == "many-to-one" || kind == "one-to-one", fields[via.value] == nil {
                add(via, pointer(base + ["via"]), .relationVia, "\(via.value) is not a field of \(entity); for this kind of relation, via names the field on \(entity) that holds the key\(suggest(via.value, fields))")
            }
            return
        }
        if !target.isEmpty && d.entities[target] == nil && d.schemas[target] != nil {
            add(targetNode, pointer(base + ["target"]), .valueObject, "\(target) is a schema, a value with no identity, and a relation leads to a record; give \(target) a key and make it an entity, or hold its fields in \(entity)")
            return
        }
        if !target.isEmpty && d.entities[target] == nil {
            add(targetNode, pointer(base + ["target"]), .relationTarget, "\(target) is not an entity of the specification\(suggest(target, d.entities))")
            return
        }
        let viaNode = p.value.child("via")
        let via = str(viaNode)
        if via.isEmpty || target.isEmpty { return }
        let ptr = pointer(base + ["via"])
        switch str(p.value.child("kind")) {
        case "many-to-one", "one-to-one":
            if fields[via] == nil {
                add(viaNode, ptr, .relationVia, "\(via) is not a field of \(entity); for this kind of relation, via names the field on \(entity) that holds the key\(suggest(via, fields))")
            }
        case "one-to-many":
            let targetFields = fieldsOf(d.entities[target])
            if targetFields[via] == nil {
                add(viaNode, ptr, .relationVia, "\(via) is not a field of \(target); for one-to-many, via names the field on the target that points back\(suggest(via, targetFields))")
            }
        case "many-to-many":
            if d.entities[via] == nil {
                add(viaNode, ptr, .relationVia, "\(via) is not an entity of the specification; for many-to-many, via names the join entity\(suggest(via, d.entities))")
            }
        default:
            break
        }
    }

    func checkStates(_ d: Design, _ name: String, _ e: YNode, _ fields: [String: YNode]) {
        let sfNode = e.child("stateField")
        let sf = str(sfNode)
        if sf.isEmpty { return }
        let base = ["entities", name]
        guard let field = fields[sf] else {
            add(sfNode, pointer(base + ["stateField"]), .stateField, "\(sf) is not a field of \(name)\(suggest(sf, fields))")
            return
        }
        let (values, _, isEnum) = d.enumValues(field)
        if !isEnum {
            if str(field.child("$ref")).hasPrefix("#/enums/") { return }
            add(sfNode, pointer(base + ["stateField"]), .stateField, "\(sf) is not an enum field, so its values cannot be states; give it a $ref to an enum")
            return
        }
        for (i, t) in items(e.child("transitions")).enumerated() {
            let tp = base + ["transitions", "\(i)"]
            for end in ["from", "to"] {
                let n = t.child(end)
                let v = str(n)
                if !v.isEmpty && values[v] == nil {
                    add(n, pointer(tp + [end]), .stateValue, "\(v) is not a value of \(sf)\(suggest(v, values))")
                }
            }
            let trig = t.child("trigger")
            let tr = str(trig)
            if !tr.isEmpty && !d.isTrigger(tr) {
                add(trig, pointer(tp + ["trigger"]), .trigger, "\(tr) is not an operationId, a command, a channel/Message or an algorithm of the specification; name the one that causes this move")
            }
        }
    }

    func checkOperations(_ d: Design) {
        var seen = Set<String>()
        for o in d.opList {
            if !o.id.isEmpty {
                if seen.contains(o.id), let first = d.operations[o.id] {
                    add(o.node.child("operationId"), o.pointer("operationId"), .duplicateOperation,
                        "operationId \(o.id) is already used by \(first.method.uppercased()) \(first.path); give this operation its own name")
                }
                seen.insert(o.id)
            }
            if let alg = o.node.child("algorithm"), d.algorithms[alg.value] == nil {
                add(alg, o.pointer("algorithm"), .algorithm, "\(alg.value) is not an algorithm of the specification\(suggest(alg.value, d.algorithms))")
            }
            for (i, e) in items(o.node.child("emits")).enumerated() where d.message(e.value) == nil {
                add(e, o.pointer("emits", "\(i)"), .emits, "\(e.value) does not name a channel and one of its messages; write channel/Message for a message declared under channels")
            }
            checkPathParameters(o)
            checkCalls(d, o)
            checkIdempotencyKey(o)
            checkExposed(d, o)
            checkListOf(d, o)
            checkLimits(o)
            checkHandshake(d, o)
            checkStream(o)
            checkProblems(d, o)
            checkInterface(o)
            checkOperationMiddlewares(d, o)
            checkGuard(d, o.node.child("guard"), o.pointer("guard"), o.id, o.method, o.path,
                       str(o.node.child("requestBody")?.child("content")?.child("application/json")?.child("schema")?.child("$ref")))
        }
    }

    func checkPathParameters(_ o: Operation) {
        let inTemplate = Set(pathParameters(o.path))
        var declared = Set<String>()
        func check(_ list: YNode?, _ base: [String]) {
            for (i, p) in items(list).enumerated() where str(p.child("in")) == "path" {
                let name = str(p.child("name"))
                declared.insert(name)
                if !inTemplate.contains(name) {
                    add(p.child("name"), pointer(base + ["\(i)", "name"]), .pathParameter,
                        "path parameter \(name) does not appear in \(o.path); add {\(name)} to the path or remove the parameter")
                }
            }
        }
        check(o.pathItem.child("parameters"), ["paths", o.path, "parameters"])
        check(o.node.child("parameters"), ["paths", o.path, o.method, "parameters"])
        for n in inTemplate.sorted(by: byteLess) where !declared.contains(n) {
            add(o.node, o.pointer(), .pathParameter, "{\(n)} in \(o.path) has no path parameter; declare it with in: path and required: true")
        }
    }

    func checkCommands(_ d: Design) {
        for (name, cmd) in d.commands {
            if let alg = cmd.child("algorithm"), d.algorithms[alg.value] == nil {
                add(alg, pointer("commands", name, "algorithm"), .algorithm, "\(alg.value) is not an algorithm of the specification\(suggest(alg.value, d.algorithms))")
            }
            let args = items(cmd.child("arguments"))
            for (i, a) in args.enumerated() where str(a.child("repeatable")) == "true" && i != args.count - 1 {
                add(a.child("repeatable"), pointer("commands", name, "arguments", "\(i)", "repeatable"), .schema,
                    "only the last argument may be repeatable; move this argument to the end or make it a single value")
            }
            checkGuard(d, cmd.child("guard"), pointer("commands", name, "guard"), name, "", "", "")
            let codes = cmd.child("exitCodes")
            for r in pairs(cmd.child("remedies")) {
                let ptr = pointer("commands", name, "remedies", r.key.value)
                if r.key.value == "0" {
                    add(r.key, ptr, .exitCode, "status 0 is success and needs no remedy; remove it, or key the remedy by the status it answers")
                } else if let codes, codes.child(r.key.value) == nil {
                    add(r.key, ptr, .exitCode, "\(r.key.value) is not an exit status of \(name); list it under exitCodes or key the remedy by one that is")
                }
            }
        }
    }

    func checkPages(_ d: Design) {
        var opNames: [String: YNode] = [:]
        for (id, o) in d.operations { opNames[id] = o.node }
        for (name, pg) in d.pages {
            let base = ["pages", name]
            let entNode = pg.child("entity")
            let ent = str(entNode)
            let kind = str(pg.child("kind"))
            if kind != "" && kind != "content" && pg.child("blocks") != nil {
                add(pg.key("blocks"), pointer(base + ["blocks"]), .page, "\(name) is a \(kind), and blocks are what a content page shows; leave them out")
            }
            if kind == "task" {
                checkTaskPage(d, name, pg)
            } else if kind == "content" {
                checkContentPage(d, name, pg)
            } else if kind == "custom" {
                checkCustomPage(d, name, pg)
            } else if isCross(ent) {
                // A list of another specification: its fields are checked
                // with the reference.
            } else if !ent.isEmpty && d.entities[ent] == nil {
                add(entNode, pointer(base + ["entity"]), .refType, "\(ent) is not an entity of the specification\(suggest(ent, d.entities))")
            } else if !ent.isEmpty {
                let fields = fieldsOf(d.entities[ent])
                checkFieldList(pg.child("columns"), base + ["columns"], fields, ent, "a column")
                checkFieldList(pg.child("fields"), base + ["fields"], fields, ent, "shown on this page")
                for (i, sec) in items(pg.child("sections")).enumerated() {
                    checkFieldList(sec.child("fields"), base + ["sections", "\(i)", "fields"], fields, ent, "shown on this page")
                }
                checkFieldList(pg.child("filters"), base + ["filters"], fields, ent, "a filter")
            }
            for key in ["source", "submit"] {
                let n = pg.child(key)
                let id = str(n)
                if !id.isEmpty && !isCross(id) && d.operations[id] == nil {
                    add(n, pointer(base + [key]), .operation, "\(id) is not an operationId of the specification\(suggest(id, opNames))")
                }
            }
            for (i, a) in items(pg.child("actions")).enumerated() {
                let tn = a.child("target")
                let t = str(tn)
                let ptr = pointer(base + ["actions", "\(i)", "target"])
                switch str(a.child("kind")) {
                case "navigate":
                    if !t.isEmpty && d.pages[t] == nil {
                        add(tn, ptr, .page, "\(t) is not a page of the specification\(suggest(t, d.pages))")
                    }
                case "operation":
                    if !t.isEmpty && d.operations[t] == nil {
                        add(tn, ptr, .operation, "\(t) is not an operationId of the specification\(suggest(t, opNames))")
                    }
                default:
                    break
                }
            }
        }
    }

    /// Checks that an operation, command or page served only when a setting
    /// is on names a boolean setting of configuration.
    func checkEnabledBy(_ d: Design) {
        func check(_ n: YNode?, _ ptr: String) {
            let name = str(n)
            guard let n, !name.isEmpty else { return }
            guard let setting = d.settings[name] else {
                add(n, ptr, .setting, "\(name) is not a setting of the specification's configuration\(suggest(name, d.settings))")
                return
            }
            if str(setting.child("schema")?.child("type")) != "boolean" {
                add(n, ptr, .setting, "\(name) is not a boolean setting, so it cannot switch this on or off; name a setting whose schema is type: boolean")
            }
        }
        func closed(_ n: YNode, _ ptr: String, _ who: String) {
            if str(n.child("permission")) == permissionNobody, let e = n.child("enabledBy") {
                add(e, ptr, .setting, "\(who) is closed with permission nobody, so \(str(e)) would switch on nothing; remove enabledBy, or give it a permission a role grants")
            }
        }
        for o in d.opList {
            check(o.node.child("enabledBy"), o.pointer("enabledBy"))
            closed(o.node, o.pointer("enabledBy"), "operation " + o.id)
        }
        for (name, cmd) in d.commands {
            check(cmd.child("enabledBy"), pointer("commands", name, "enabledBy"))
            closed(cmd, pointer("commands", name, "enabledBy"), "command " + name)
        }
        for (name, pg) in d.pages {
            check(pg.child("enabledBy"), pointer("pages", name, "enabledBy"))
        }
    }

    /// Checks the names a decision gives: who decided is a stakeholder,
    /// whatever the decision's status, and the decisions it links to exist.
    func checkDecisions(_ d: Design) {
        for (id, dec) in d.decisions {
            if let by = dec.child("decidedBy"), !by.value.isEmpty, d.stakeholders[by.value] == nil {
                add(by, pointer("decisions", id, "decidedBy"), .stakeholder, "\(by.value) is not a stakeholder of the specification\(suggest(by.value, d.stakeholders))")
            }
            if let s = dec.child("supersededBy"), d.decisions[s.value] == nil {
                add(s, pointer("decisions", id, "supersededBy"), .decision, "\(s.value) is not a decision of the specification\(suggest(s.value, d.decisions))")
            }
        }
        checkDecisionChain(d.root.child("decisions"), d.decisions)
    }

    /// Checks the restsOn links of the decisions under decisions against
    /// known, the decisions a link may name (ADR-188): a link to a decision
    /// that is not there is an error at the entry; a chain of links that
    /// comes back to its own decision is an error at the entry that closes
    /// it, naming the chain in the order the links are written; and a link
    /// from a decision that is not itself superseded to a superseded one is
    /// a warning naming the successor, unless the linking decision is that
    /// successor. A superseded decision's links were true when it held and
    /// a record is never edited, so they warn nothing.
    func checkDecisionChain(_ decisions: YNode?, _ known: [String: YNode]) {
        for p in pairs(decisions) {
            let id = p.key.value, dec = p.value
            let superseded = str(dec.child("status")) == "superseded"
            for (i, link) in items(dec.child("restsOn")).enumerated() {
                let ptr = pointer("decisions", id, "restsOn", String(i))
                guard let target = known[link.value] else {
                    add(link, ptr, .decision, "\(link.value) is not a decision of the specification\(suggest(link.value, known))")
                    continue
                }
                var seen = Set<String>()
                if let chain = restsChain(link.value, id, known, &seen) {
                    add(link, ptr, .decisionCycle, "\(chainText(id, chain)); a decision rests on earlier decisions only, so take one link out")
                    continue
                }
                if !superseded, str(target.child("status")) == "superseded" {
                    let by = str(target.child("supersededBy"))
                    if !by.isEmpty, by != id {
                        warn(link, ptr, .decisionSuperseded, "\(link.value) is superseded by \(by), so this decision rests on what no longer holds; supersede it with a decision that rests on \(by)")
                    }
                }
            }
        }
    }

    /// The fail-closed rule: every permission used is declared, and every
    /// declared permission is granted by a role, or implied by one a role
    /// grants, or is public.
    func checkAccess(_ d: Design) {
        func use(_ n: YNode?, _ ptr: String, _ who: String) {
            let p = str(n)
            if !p.isEmpty && d.permissions[p] == nil && !isCross(p) {
                let hint = suggest(p, d.permissions).replacingOccurrences(of: "; there are none in the specification", with: "")
                add(n, ptr, .permissionUndeclared, "\(who) needs permission \(p), which is not declared; add it under permissions\(hint)")
            }
        }
        for o in d.opList { use(o.node.child("permission"), o.pointer("permission"), "operation " + o.id) }
        for (name, cmd) in d.commands { use(cmd.child("permission"), pointer("commands", name, "permission"), "command " + name) }
        for r in pairs(d.root.child("routes")) { use(r.value.child("permission"), pointer("routes", r.key.value, "permission"), "route " + r.key.value) }
        for (name, pg) in d.pages {
            use(pg.child("permission"), pointer("pages", name, "permission"), "page " + name)
            for f in pairs(pg.child("fieldConditions")) {
                for k in ["readOnlyUnless", "hiddenUnless"] {
                    use(f.value.child(k), pointer("pages", name, "fieldConditions", f.key.value, k), "field \(f.key.value) of page \(name)")
                }
            }
            for (i, a) in items(pg.child("actions")).enumerated() {
                use(a.child("permission"), pointer("pages", name, "actions", "\(i)", "permission"), "an action of page " + name)
            }
        }
        for w in pairs(d.root.child("workflows")) {
            for v in workflowVariants(w) {
                for (i, st) in items(v.node.child("steps")).enumerated() {
                    use(st.child("permission"), pointer(v.base + ["steps", "\(i)", "permission"]), v.label)
                }
            }
        }
        for (name, r) in d.roles {
            for (i, p) in items(r.child("permissions")).enumerated() {
                if p.value == permissionNobody {
                    add(p, pointer("roles", name, "permissions", "\(i)"), .reservedName, "nobody is the reserved permission of a route closed on purpose, which no role grants; remove it from role \(name)")
                    continue
                }
                if p.value == permissionSignedIn {
                    add(p, pointer("roles", name, "permissions", "\(i)"), .reservedName, "signedIn is the reserved permission every caller holds once signed in, which no role grants; remove it from role \(name)")
                    continue
                }
                use(p, pointer("roles", name, "permissions", "\(i)"), "role " + name)
            }
        }
        // A permission no role here grants may be granted by a role of the
        // identity module; while that module is not given, it is counted as
        // an unresolved reference (ADR-107).
        let granted = d.grantedHere
        for p in pairs(d.root.child("permissions")) where p.key.value != permissionPublic && p.key.value != permissionNobody && p.key.value != permissionSignedIn && !granted.contains(p.key.value) {
            let g = identityGrant(d, p.key.value)
            if g.granted || !g.waits.isEmpty { continue }
            if !g.identity.isEmpty {
                add(p.key, pointer("permissions", p.key.value), .permissionUngranted,
                    "no role grants \(p.key.value), here or in \(g.identity), so nobody can use what it guards; add it to a role of \(g.identity) through its dependency on this module, or use public if it is meant for everyone")
            } else {
                add(p.key, pointer("permissions", p.key.value), .permissionUngranted,
                    "no role grants \(p.key.value), so nobody can use what it guards; add it to a role, or use public if it is meant for everyone")
            }
        }
    }

    func checkBoundaryDesign() {
        walk(root, []) { n, path in
            for p in n.pairs where matches(stackKeyPattern, p.key.value) {
                add(p.key, pointer(path + [p.key.value]), .stackKey,
                    "\(p.key.value) belongs to one implementation, not to the design; move it to the implementation file (*\(implementationSuffix)), under mappings or generators")
            }
        }
    }
}

/// The remedy both messages of stakeholders_unconfirmed end with, the same
/// in both validators.
let stakeholdersUnconfirmedRemedy = "add stakeholdersComplete with by, the role that confirms it, and date, and name under source the declared source that records the confirmation, when there is one; the key ends this warning, the banner on every generated document and the warning of specarch approve"

/// The message of stakeholders_unconfirmed at a list nobody has confirmed,
/// and the one at a specification that lists no stakeholders yet, where by
/// has nothing to name until the list is written.
let stakeholdersUnconfirmed = "the stakeholder list is not confirmed complete, so a role with an interest in the system may still be missing from it; once it is complete, " + stakeholdersUnconfirmedRemedy
let stakeholdersNone = "the specification lists no stakeholders, so no role has confirmed that the list is complete; list under stakeholders every role with an interest in the system, then " + stakeholdersUnconfirmedRemedy
