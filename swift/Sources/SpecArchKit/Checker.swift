import Foundation

/// The kind of a SpecArch file, read from its name.
public enum Kind: Sendable {
    case none, design, implementation, record, idiom, estate
}

public let implementationSuffix = ".specarch-implementation.yaml"

/// Tells the kind of a file from its name: the root file of a
/// specification, an implementation file, an estate, or none of them.
public func kindOf(_ name: String) -> Kind {
    if name == rootFile || name.hasSuffix("/" + rootFile) { return .design }
    if name == estateFile || name.hasSuffix("/" + estateFile) { return .estate }
    if name.hasSuffix(implementationSuffix) { return .implementation }
    return .none
}

/// Reads the specification rooted at a folder: the one an implementation
/// file names under implements.
typealias Loader = (String) -> Spec

/// Runs every check on a specification and on the implementation files
/// inside it, and returns the diagnostics to report, sorted. What an open
/// question covers is left out; checkSpecCovered returns it too.
func checkSpec(_ s: Spec, _ given: Given = [:]) -> [Diagnostic] {
    checkSpecCovered(s, given).kept
}

/// Runs every check and returns the diagnostics to report and, apart, the
/// ones an open must question covers (see covered), both sorted.
func checkSpecCovered(_ s: Spec, _ given: Given = [:]) -> (kept: [Diagnostic], covered: [Diagnostic]) {
    var all = checkSpecAll(s, given)
    let placer = Placer(spec: s)
    guard let root = s.root else {
        placer.place(&all)
        sortDiagnostics(&all)
        return (all, [])
    }
    var (kept, covered) = coveredByQuestions(all, root)
    placer.place(&kept)
    placer.place(&covered)
    sortDiagnostics(&kept)
    sortDiagnostics(&covered)
    return (kept, covered)
}

private func checkSpecAll(_ s: Spec, _ given: Given) -> [Diagnostic] {
    let c = Checker(file: s.rootPath, files: s.files)
    c.given = given
    for p in s.problems {
        c.addFile(p.file, p.line, p.path, Rule(rawValue: p.rule)!, p.message, detail: p.detail)
    }
    var out: [Diagnostic] = []
    var design: Design?
    if let root = s.root {
        c.root = root
        if c.rootIsSpec() {
            c.checkSchema(.design, s.value)
            c.checkChangeLog()
            c.checkWritingStandard()
            c.checkBoundaryDesign()
            let d = Design(root)
            d.spec = s
            c.checkDesign(d)
            design = d
        }
    }
    var own = withoutEchoes(withoutHeld(c.diags, s.held))
    if let design, !MetaModelFormat.design.isEarlier(design.metaModelVersion) {
        own = modeSettingShapes(own)
    }
    out += own
    for impl in s.implementations {
        let ic = Checker(file: impl.path)
        ic.runImplementation(impl.data, s, nil)
        out += withoutEchoes(ic.diags)
    }
    if let design {
        out += checkRecords(s, design)
    }
    sortDiagnostics(&out)
    return out
}

/// Checks one implementation file given on its own. The specification it
/// implements is loaded through load.
func checkImplementationFile(path: String, data: Data, load: @escaping Loader) -> [Diagnostic] {
    let c = Checker(file: path)
    c.runImplementation(data, nil, load)
    var ds = withoutEchoes(c.diags)
    Placer(dir: dirPath(path)).place(&ds)
    sortDiagnostics(&ds)
    return ds
}

/// Reports a file given by name that is neither a root file nor an
/// implementation file.
func checkNamed(_ path: String) -> [Diagnostic] {
    let c = Checker(file: path)
    if let root = rootOf(path) {
        c.addLine(1, "/", .fileKind, "this file is part of the specification whose root file is \(joinPath(root, rootFile)); run specarch validate on that specification's folder")
    } else {
        c.addLine(1, "/", .fileKind, "the file is neither \(rootFile) nor an implementation file (*\(implementationSuffix)); name a specification's folder or root file")
    }
    var ds = c.diags
    Placer(dir: dirPath(path)).place(&ds)
    return ds
}

/// Drops what is reported at or inside an entry of a file that did not
/// parse, kept by its name only or left out (ADR-080), and the schema's
/// report that it is missing: its value is not read, so whatever is said of
/// it only repeats the syntax error.
func withoutHeld(_ ds: [Diagnostic], _ held: [SpecHeld]) -> [Diagnostic] {
    if held.isEmpty { return ds }
    return ds.filter { !isHeld($0, held) }
}

/// Whether a diagnostic is about a held entry. A layout problem is kept: it
/// says what was not read, such as a stage folder that a broken stages
/// leaves unlisted.
private func isHeld(_ d: Diagnostic, _ held: [SpecHeld]) -> Bool {
    if d.rule == .yamlSyntax || d.rule == .layout { return false }
    for h in held where d.file == h.file {
        if d.path == h.path || d.path.hasPrefix(h.path + "/") { return true }
        let cut = h.path.range(of: "/", options: .backwards)!
        let parent = String(h.path[..<cut.lowerBound])
        if d.rule == .schema && (parent.isEmpty ? "/" : parent) == d.path
            && d.message == unescapeToken(String(h.path[cut.upperBound...])) + " is missing; add it here" {
            return true
        }
    }
    return false
}

/// The entries of one file read on its own that did not parse.
func heldIn(_ file: String, _ doc: Doc) -> [SpecHeld] {
    doc.held.map { SpecHeld(file: file, path: $0) }
}

/// Drops a diagnostic that only repeats a schema error: one at the same
/// path, or inside a key the schema refused. A missing key is reported at
/// the object that lacks it, so it says nothing wrong about what the object
/// does hold; it makes no echo of the other errors there. A syntax error is
/// never an echo: it is the reason for the schema error.
func withoutEchoes(_ ds: [Diagnostic]) -> [Diagnostic] {
    var schemaAt = Set<String>()
    var refused: [String] = []
    for d in ds where d.rule == .schema {
        if !d.message.hasSuffix(" is missing; add it here") {
            schemaAt.insert(d.path)
        }
        if d.message.contains("is not a key this object can have") {
            refused.append(d.path + "/")
        }
    }
    return ds.filter { d in
        guard d.rule != .schema, d.rule != .yamlSyntax, d.severity == .error else { return true }
        if schemaAt.contains(d.path) { return false }
        return !refused.contains { (d.path + "/").hasPrefix($0) }
    }
}

final class Checker {
    let file: String                       // the file diagnostics name when a node is not known
    let files: [ObjectIdentifier: String]  // the file of each node of a merged specification
    var root: YNode!
    var diags: [Diagnostic] = []
    let text = Placer(dir: "") // the lines of the files read, for an expression's column
    var given: Given = [:]     // the specifications given with this one, by name
    /// The specification's timeZone, UTC when it declares none or one the
    /// database does not hold, and whether it declares one (ADR-193);
    /// checkTimeZone sets both.
    var zone: TimeZone?
    var zoneDeclared = false

    /// The zone date() of an instant reads: the specification's timeZone,
    /// and UTC when none is set.
    func zoneOf() -> TimeZone { zone ?? TimeZone(identifier: "UTC")! }

    init(file: String, files: [ObjectIdentifier: String] = [:]) {
        self.file = file
        self.files = files
    }

    func fileOf(_ n: YNode?) -> String {
        guard let n else { return file }
        return files[ObjectIdentifier(n)] ?? file
    }

    func add(_ n: YNode?, _ path: String, _ rule: Rule, _ message: String) {
        addFile(fileOf(n), n?.line ?? 1, path, rule, message)
    }

    func addLine(_ line: Int, _ path: String, _ rule: Rule, _ message: String, detail: String = "") {
        addFile(file, line, path, rule, message, detail: detail)
    }

    func addFile(_ file: String, _ line: Int, _ path: String, _ rule: Rule, _ message: String, detail: String = "") {
        diags.append(Diagnostic(file: file, line: max(line, 1), severity: .error, path: path.isEmpty ? "/" : path, rule: rule, message: message, detail: detail))
    }

    func warn(_ n: YNode?, _ path: String, _ rule: Rule, _ message: String) {
        add(n, path, rule, message)
        diags[diags.count - 1].severity = .warning
    }

    /// Refuses a root file that starts with specarchImplementation, since
    /// every later check would only repeat that one mistake.
    func rootIsSpec() -> Bool {
        guard root.kind == .mapping else { return true } // the schema reports it
        if root.key("specarchImplementation") != nil && root.key("specarch") == nil {
            add(root.key("specarchImplementation"), "/specarchImplementation", .fileKind,
                "\(rootFile) is a specification's root file but starts with specarchImplementation; an implementation file is named <name>.<stack>\(implementationSuffix)")
            return false
        }
        return true
    }

    /// Checks an implementation file. With s given, the file is part of that
    /// specification; otherwise load reads the one it names.
    func runImplementation(_ data: Data, _ s: Spec?, _ load: Loader?) {
        let doc = parseYAML(yamlText(data))
        for p in doc.problems {
            addLine(p.line, p.path, Rule(rawValue: p.rule)!, p.message, detail: p.detail)
        }
        guard let root = doc.root else { return }
        self.root = root
        if root.kind == .mapping && root.key("specarch") != nil && root.key("specarchImplementation") == nil {
            add(root.key("specarch"), "/specarch", .fileKind,
                "the file is named as an implementation file but starts with specarch; a specification's root file is named \(rootFile)")
            return
        }
        checkSchema(.implementation, doc.value)
        checkChangeLog()
        checkBoundaryImplementation()
        checkTargetFormats()
        checkImplementation(s, load)
        diags = withoutHeld(diags, heldIn(file, doc))
    }
}
