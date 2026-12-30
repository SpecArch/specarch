import Foundation

// Whether a value of an enum is of the type of its field, with the same
// patterns and the same messages as the Go build's package enumvalue
// (ADR-268). Whole numbers and decimals are compared by their digits, since
// a Decimal holds 38 of them.

private let numberForm = try! NSRegularExpression(pattern: "\\A-?[0-9]+(\\.[0-9]+)?([eE][+-]?[0-9]{1,3})?\\z")
private let dateForm = try! NSRegularExpression(pattern: "\\A[0-9]{4}-[0-9]{2}-[0-9]{2}\\z")
private let clockForm = try! NSRegularExpression(pattern: "\\A([01][0-9]|2[0-3]):[0-5][0-9]:[0-5][0-9](\\.[0-9]+)?\\z")
private let instantForm = try! NSRegularExpression(pattern: "\\A[0-9]{4}-[0-9]{2}-[0-9]{2}T([01][0-9]|2[0-3]):[0-5][0-9]:[0-5][0-9](\\.[0-9]+)?(Z|[+-]([01][0-9]|2[0-3]):[0-5][0-9])\\z")
private let durationForm = try! NSRegularExpression(pattern: "\\AP(?:([0-9]+)W|(?:([0-9]+)Y)?(?:([0-9]+)M)?(?:([0-9]+)D)?(?:T(?:([0-9]+)H)?(?:([0-9]+)M)?(?:([0-9]+)(\\.[0-9]+)?S)?)?)\\z")
private let uuidForm = try! NSRegularExpression(pattern: "\\A[0-9A-Fa-f]{8}(-[0-9A-Fa-f]{4}){3}-[0-9A-Fa-f]{12}\\z")
private let base64Form = try! NSRegularExpression(pattern: "\\A([A-Za-z0-9+/]{4})*([A-Za-z0-9+/]{2}==|[A-Za-z0-9+/]{3}=)?\\z")

/// The most digits for which the check of an enum computes a decimal, as in
/// the Go build.
private let maxDecimalDigits: Int64 = 1000

/// A number as its digits and a power of ten: 1.50 is 15 and -1. Zero has no
/// digits.
private struct Digits {
    let negative: Bool
    let digits: String
    let exponent: Int

    init?(_ text: String) {
        guard matches(numberForm, text) else { return nil }
        let halves = text.split(whereSeparator: { $0 == "e" || $0 == "E" })
        let mantissa = halves[0].drop { $0 == "-" }.split(separator: ".")
        let fraction = mantissa.count > 1 ? String(mantissa[1]) : ""
        let all = (String(mantissa[0]) + fraction).drop { $0 == "0" }
        let kept = String(all.reversed().drop { $0 == "0" }.reversed())
        negative = text.hasPrefix("-") && !kept.isEmpty
        digits = kept
        exponent = kept.isEmpty ? 0 : (halves.count > 1 ? Int(halves[1])! : 0) - fraction.count + (all.count - kept.count)
    }

    /// Whether it is a whole number of an integer format.
    func fits(_ format: String) -> Bool {
        guard exponent >= 0 else { return false }
        let most: String
        switch (format, negative) {
        case ("int32", false): most = "2147483647"
        case ("int32", true): most = "2147483648"
        case ("uint64", false): most = "18446744073709551615"
        case ("uint64", true): return false
        case (_, false): most = "9223372036854775807"
        case (_, true): most = "9223372036854775808"
        }
        let whole = digits + String(repeating: "0", count: exponent)
        return whole.count < most.count || whole.count == most.count && whole <= most
    }
}

/// What the type of a field says of its values.
struct EnumField {
    var type = "", format = ""
    var precision: Int? // of a decimal
    var scale = 0

    /// The type of a field that lists its values; nil for a field without a
    /// list, and for one of no type or of more than one.
    init?(_ n: YNode) {
        guard n.child("enum")?.kind == .sequence else { return nil }
        let types = n.child("type")
        type = str(types)
        for t in items(types) where str(t) != "null" {
            if !type.isEmpty { return nil }
            type = str(t)
        }
        if type.isEmpty { return nil }
        format = str(n.child("format"))
        let places = intValue(n.child("scale")) ?? 0
        if let p = intValue(n.child("precision")), p > 0, p <= maxDecimalDigits, places >= 0, places <= maxDecimalDigits {
            precision = Int(p)
            scale = Int(places)
        }
    }

    /// Why no field of the type can hold a value, "is not a date, such as
    /// 2026-01-31", or nil.
    func wrong(_ v: String) -> String? {
        switch (type, format) {
        case ("boolean", _):
            return v == "true" || v == "false" ? nil : "is not true or false"
        case ("number", _):
            guard matches(numberForm, v), let d = Double(v), d.isFinite else { return "is not a number" }
            return nil
        case ("integer", _), ("string", "int64"), ("string", "uint64"):
            if let n = Digits(v), n.fits(format) { return nil }
            return format.isEmpty ? "is not an integer" : "is not an " + format
        case ("string", "decimal"):
            guard let precision else { return nil }
            guard let n = Digits(v) else { return "is not a decimal" }
            if n.digits.isEmpty { return nil }
            let places = n.exponent + scale
            return places >= 0 && n.digits.count + places <= precision
                ? nil : "is not a decimal of \(precision) digits with \(scale) after the point"
        case ("string", "date"):
            return matches(dateForm, v) && isDate(v) ? nil : "is not a date, such as 2026-01-31"
        case ("string", "time"):
            return matches(clockForm, v) ? nil : "is not a time of day, such as 15:04:05"
        case ("string", "date-time"):
            return matches(instantForm, v) && isDate(String(v.prefix(10)))
                ? nil : "is not a date-time with its offset, such as 2026-01-31T09:00:00Z"
        case ("string", "duration"):
            return matches(durationForm, v) && !v.hasSuffix("P") && !v.hasSuffix("T")
                ? nil : "is not an ISO 8601 duration, such as P7D or PT36H"
        case ("string", "uuid"):
            return matches(uuidForm, v) ? nil : "is not a UUID"
        case ("string", "byte"):
            return matches(base64Form, v) ? nil : "is not base64"
        default:
            return nil
        }
    }

    /// Why the field cannot hold a value of its enum, or nil. The kind of the
    /// value comes first: "3" in quotes is text, and no integer is equal to
    /// it. A null and a value under a tag of its own have no kind here.
    func wrongValue(_ v: YNode) -> String? {
        guard v.kind == .scalar else { return nil }
        var shown = v.value, value = v.value
        let kind: String
        switch v.tag {
        case "!!str", "!!timestamp":
            shown = quote(v.value)
            kind = "text"
        case "!!bool":
            kind = "a boolean"
            value = v.value.lowercased()
        case "!!int", "!!float":
            kind = "a number"
            switch resolveScalar(v.tag, v.value)?.value {
            case .int(let i)?: value = String(i)
            case .uint(let u)?: value = String(u)
            case .float(let f)?: value = "\(f)"
            default: return nil // the schema check reports a text that is no number
            }
        default:
            return nil
        }
        let want = ["string": "text", "boolean": "a boolean", "integer": "a number", "number": "a number"][type]
        if let want, want != kind {
            return want == "text"
                ? "the enum value \(shown) is \(kind), and the type of the field is string; write the value in quotes, or correct the type"
                : "the enum value \(shown) is \(kind), and the type of the field is \(type); correct the value, or the type"
        }
        return wrong(value).map {
            "the enum value \(v.value) \($0), so the field cannot hold it; correct the value, or the type or the format of the field"
        }
    }
}
