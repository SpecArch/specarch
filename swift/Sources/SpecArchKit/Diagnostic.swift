import Foundation

/// Every check the validator makes: the Rule enum of
/// the specification in spec/.
public enum Rule: String, CaseIterable, Sendable {
    case fileKind = "file_kind"
    case yamlSyntax = "yaml_syntax"
    case unquotedDate = "unquoted_date"
    case duplicateKey = "duplicate_key"
    case schema = "schema"
    case stackKey = "stack_key"
    case designKey = "design_key"
    case refType = "ref_type"
    case relationTarget = "relation_target"
    case relationVia = "relation_via"
    case reference = "reference"
    case module = "module"
    case field = "field"
    case stateField = "state_field"
    case stateValue = "state_value"
    case trigger = "trigger"
    case requirement = "requirement"
    case emits = "emits"
    case dependency = "dependency"
    case integration = "integration"
    case channel = "channel"
    case idempotencyKey = "idempotency_key"
    case validity = "validity"
    case timeZone = "time_zone"
    case session = "session"
    case guardRule = "guard"
    case operation = "operation"
    case page = "page"
    case algorithm = "algorithm"
    case decision = "decision"
    case enumValue = "enum_value"
    case pathParameter = "path_parameter"
    case duplicateOperation = "duplicate_operation"
    case permissionUndeclared = "permission_undeclared"
    case permissionUngranted = "permission_ungranted"
    case separationOfDuties = "separation_of_duties"
    case implies = "implies"
    case expressionSyntax = "expression_syntax"
    case expressionName = "expression_name"
    case expressionType = "expression_type"
    case exampleInput = "example_input"
    case exampleExpected = "example_expected"
    case exampleMismatch = "example_mismatch"
    case exampleError = "example_error"
    case decisionTable = "decision_table"
    case tableOverlap = "table_overlap"
    case tableGap = "table_gap"
    case implements = "implements"
    case designRef = "design_ref"
    case unsafeInteger = "unsafe_integer"
    case changeLog = "change_log"
    case testSubject = "test_subject"
    case testCase = "test_case"
    case testGoldenMissing = "test_golden_missing"
    case testRedMissing = "test_red_missing"
    case testCaseMissing = "test_case_missing"
    case suite = "suite"
    case testData = "test_data"
    case layout = "layout"
    case dependsOn = "depends_on"
    case server = "server"
    case link = "link"
    case linkMissing = "link_missing"
    case need = "need"
    case stakeholder = "stakeholder"
    case stakeholdersUnconfirmed = "stakeholders_unconfirmed"
    case verifiedChanged = "verified_changed"
    case verifiedBy = "verified_by"
    case source = "source"
    case sourceClause = "source_clause"
    case environment = "environment"
    case setting = "setting"
    case secretValue = "secret_value"
    case monitor = "monitor"
    case recordName = "record_name"
    case recordRef = "record_ref"
    case changeApplied = "change_applied"
    case changeDecision = "change_decision"
    case changeAnswered = "change_answered"
    case environmentTrace = "environment_trace"
    case defectTest = "defect_test"
    case defectDuplicate = "defect_duplicate"
    case incidentLink = "incident_link"
    case ideaDecision = "idea_decision"
    case ideaQuestion = "idea_question"
    case evidence = "evidence"
    case recordCited = "record_cited"
    case unheard = "unheard"
    case approvalSession = "approval_session"
    case testUnmapped = "test_unmapped"
    case commissioningRecord = "commissioning_record"
    case releaseContents = "release_contents"
    case releaseBump = "release_bump"
    case releaseVersion = "release_version"
    case needUnrefined = "need_unrefined"
    case acceptanceMissing = "acceptance_missing"
    case requirementUnsatisfied = "requirement_unsatisfied"
    case requirementUnverified = "requirement_unverified"
    case questionBlock = "question_block"
    case questionStage = "question_stage"
    case questionAnswered = "question_answered"
    case originCitation = "origin_citation"
    case originReason = "origin_reason"
    case originDecision = "origin_decision"
    case originMissing = "origin_missing"
    case idiomUnknown = "idiom_unknown"
    case idiomPartUnknown = "idiom_part_unknown"
    case idiomOverrideReason = "idiom_override_reason"
    case idiomStack = "idiom_stack"
    case idiomVersionBehind = "idiom_version_behind"
    case idiomContract = "idiom_contract"
    case sensitivityExposed = "sensitivity_exposed"
    case atRest = "at_rest"
    case audited = "audited"
    case listOf = "list_of"
    case limits = "limits"
    case problem = "problem"
    case job = "job"
    case gateway = "gateway"
    case menu = "menu"
    case view = "view"
    case flow = "flow"
    case roleHome = "role_home"
    case navigation = "navigation"
    case state = "state"
    case accessibility = "accessibility"
    case theme = "theme"
    case workflow = "workflow"
    case picker = "picker"
    case action = "action"
    case formField = "form_field"
    case valueObject = "value_object"
    case valueObjectUnchecked = "value_object_unchecked"
    case wireName = "wire_name"
    case outputFolder = "output_folder"
    case documentFormat = "document_format"
    case metaModelVersion = "meta_model_version"
    case metaModelDeprecated = "meta_model_deprecated"
    case audience = "audience"
    case questionOpened = "question_opened"
    case handover = "handover"
    case buildTask = "build_task"
    case requestBodyOpen = "request_body_open"
    case successResponseMissing = "success_response_missing"
    case middleware = "middleware"
    case middlewareMissing = "middleware_missing"
    case handlerSource = "handler_source"
    case handshake = "handshake"
    case stream = "stream"
    case callerProperty = "caller_property"
    case rowPolicies = "row_policies"
    case tenant = "tenant"
    case reservedName = "reserved_name"
    case client = "client"
    case clientUnused = "client_unused"
    case softwareVersion = "software_version"
    case through = "through"
    case callers = "callers"
    case proof = "proof"
    case token = "token"
    case claim = "claim"
    case via = "via"
    case tokenAudience = "token_audience"
    case securityEvents = "security_events"
    case signIn = "sign_in"
    case exitCode = "exit_code"
    case decisionCycle = "decision_cycle"
    case decisionSuperseded = "decision_superseded"
    case profile = "profile"
    case process = "process"
    case route = "route"
    case technologyUnjustified = "technology_unjustified"
    case goal = "goal"
    case qualityGoal = "quality_goal"
    case problemMissing = "problem_missing"
    case goalUnmeasured = "goal_unmeasured"
    case goalUnserved = "goal_unserved"
    case needWithoutGoal = "need_without_goal"
    case scopeConflict = "scope_conflict"
    case qualityGoalRank = "quality_goal_rank"
    case workPackageCycle = "work_package_cycle"
    case workPackageOrder = "work_package_order"
    case workPackageOverlap = "work_package_overlap"
    case workPackageRelease = "work_package_release"
    case workPackageNotReady = "work_package_not_ready"
    case workPackageUnverified = "work_package_unverified"
    case workPackageUnconfigured = "work_package_unconfigured"
    case objectUnscoped = "object_unscoped"
    case internalKeyExposed = "internal_key_exposed"
    case refusalRevealsRecord = "refusal_reveals_record"
    case queryFromCaller = "query_from_caller"
    case dutiesUnseparated = "duties_unseparated"
    case secretUnprotected = "secret_unprotected"
    case auditNotAppendOnly = "audit_not_append_only"
    case scenario = "scenario"
    case scenarioUncovered = "scenario_uncovered"
    case questionConsequences = "question_consequences"
    case writingStandard = "writing_standard"
    case deliveryModeMissing = "delivery_mode_missing"
    case modeBleed = "mode_bleed"
    case cycleCheck = "cycle_check"
    case gateSignoff = "gate_signoff"
    case scopeLock = "scope_lock"
    case changeRequestCheck = "change_request_check"
    case diagramBudget = "diagram_budget"
    case riskScenario = "risk_scenario"
    case riskUnmitigated = "risk_unmitigated"
    case riskAcceptedBy = "risk_accepted_by"
    case riskReference = "risk_reference"
    case riskFrom = "risk_from"
    case riskHappened = "risk_happened"
    case principleCheck = "principle_check"
}

/// Whether a diagnostic makes the file invalid.
public enum Severity: String, Sendable {
    case error
    case warning
}

/// One problem in one file.
public struct Diagnostic: CustomStringConvertible {
    public let file: String
    public let line: Int
    public var column: Int = 0
    public var severity: Severity
    public let path: String
    public var rule: Rule
    public let message: String
    /// Names what is wrong, not where it is printed (ADR-065): set by a
    /// Placer.
    public var id: String = ""
    /// The YAML parser's own message for a yaml_syntax error, which differs
    /// between parsers; it is printed on standard error, never in the
    /// problem line (ADR-177).
    public var detail: String = ""

    /// The problem line: file:line:column: severity: /yaml/path: rule:
    /// message [id].
    public var description: String {
        "\(file):\(line):\(column): \(severity.rawValue): \(path): \(rule.rawValue): \(message) [\(id)]"
    }

    /// The line that prints the YAML parser's own message on standard
    /// error, after the fixed marker "yaml parser"; nil when there is none.
    public var detailLine: String? {
        detail.isEmpty ? nil : "\(file):\(line):\(column): yaml parser (\(parserName)): \(detail)"
    }
}

/// Compares strings byte by byte, as every SpecArch implementation sorts.
public func byteLess(_ a: String, _ b: String) -> Bool {
    a.utf8.lexicographicallyPrecedes(b.utf8)
}

/// Orders diagnostics by file, line, column, path, rule, message and id.
public func sortDiagnostics(_ ds: inout [Diagnostic]) {
    ds = ds.enumerated().sorted { x, y in
        let a = x.element, b = y.element
        if a.file != b.file { return byteLess(a.file, b.file) }
        if a.line != b.line { return a.line < b.line }
        if a.column != b.column { return a.column < b.column }
        if a.path != b.path { return byteLess(a.path, b.path) }
        if a.rule != b.rule { return byteLess(a.rule.rawValue, b.rule.rawValue) }
        if a.message != b.message { return byteLess(a.message, b.message) }
        if a.id != b.id { return byteLess(a.id, b.id) }
        return x.offset < y.offset
    }.map { $0.element }
}

/// Counts the diagnostics that make a file invalid.
public func errorCount(_ ds: [Diagnostic]) -> Int {
    ds.filter { $0.severity == .error }.count
}
