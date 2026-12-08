import Foundation

// The check of Bahasa Indonesia Teknik Sederhana, the writing standard bits
// (ADR-258). The Go package in standards/bahasa-indonesia-teknik-sederhana
// is the same check; both read the same aturan.json, which
// embed-schemas.sh embeds here as bitsRulesJSON.

struct BitsPhrase: Decodable {
    let teks: String
    let ganti: String?
    let pakai: String?
}

struct BitsRules: Decodable {
    let batasKataInstruksi: Int
    let batasKataDeskripsi: Int
    let batasYang: Int
    let batasRangkaianKataBenda: Int
    let singkatan: [String]
    let awalanPasif: [String]
    let ungkapan: [String]
    let kataPengisi: [BitsPhrase]
    let istilahKaku: [BitsPhrase]
    let kataTugas: [String]
    let awalanKerja: [String]
    let penandaBahasa: [String]
}

let bitsRules: BitsRules = {
    do {
        return try JSONDecoder().decode(BitsRules.self, from: Data(bitsRulesJSON.utf8))
    } catch {
        fatalError("bits: aturan.json cannot be read: \(error)")
    }
}()

let bitsHint = "tulis kalimat pendek, satu ide per kalimat"

private let bitsAbbreviations = Set(bitsRules.singkatan)
private let bitsFunctionWords = Set(bitsRules.kataTugas)
private let bitsMarkers = Set(bitsRules.penandaBahasa)

/// What a text of the given kind breaks of the measurable rules of bits,
/// sentence by sentence, in Indonesian; see Findings in the Go package.
func bitsFindings(_ text: String, _ kind: String) -> [String] {
    let (limit, name) = kind == "instruction" ? (bitsRules.batasKataInstruksi, "instruksi") : (bitsRules.batasKataDeskripsi, "deskripsi")
    var out: [String] = []
    for (i, s) in sentences(text, abbreviations: bitsAbbreviations, asciiOnly: true).enumerated() {
        let n = i + 1
        let w = wordCount(s)
        if w > limit {
            out.append("kalimat \(n) punya \(w) kata, lebih dari \(limit) untuk \(name)")
        }
        let used = quotedText.stringByReplacingMatches(in: s, range: NSRange(location: 0, length: (s as NSString).length), withTemplate: "\"\"")
        let lower = asciiLower(used)
        let passive = bitsPassiveWithAgent(used)
        if !passive.isEmpty {
            out.append("kalimat \(n) pakai pasif dengan oleh (\(quote(passive))); tulis pelakunya di depan, atau buang oleh kalau pelakunya tidak penting")
        }
        for m in bitsMatches(lower, bitsRules.ungkapan) {
            out.append("kalimat \(n) pakai ungkapan \(quote(m)); tulis dengan kata biasa")
        }
        for m in bitsMatches(lower, bitsRules.kataPengisi.map(\.teks)) {
            let r = bitsRules.kataPengisi.first { $0.teks == m }?.ganti ?? ""
            if r.isEmpty {
                out.append("kalimat \(n) pakai kata pengisi \(quote(m)); buang saja")
            } else {
                out.append("kalimat \(n) pakai kata pengisi \(quote(m)); ganti dengan \(quote(r))")
            }
        }
        for m in bitsMatches(lower, bitsRules.istilahKaku.map(\.teks)) {
            let use = bitsRules.istilahKaku.first { $0.teks == m }?.pakai ?? ""
            out.append("kalimat \(n) pakai istilah \(quote(m)); di tim biasanya disebut \(quote(use))")
        }
        let yang = fields(lower).filter { trimNotWordChar($0) == "yang" }.count
        if yang > bitsRules.batasYang {
            out.append("kalimat \(n) punya \(yang) kata yang, lebih dari \(bitsRules.batasYang); pecah jadi dua kalimat")
        }
        for chain in bitsNounChains(used, instruction: kind == "instruction") {
            out.append("kalimat \(n) punya rangkaian \(chain.count) kata benda (\(quote(chain.joined(separator: " ")))); sambungkan dengan untuk, dari atau milik")
        }
    }
    return out
}

/// The count of the words of a text that mark it as Indonesian; see Score
/// in the Go package.
func bitsScore(_ text: String) -> Int {
    fields(asciiLower(text)).filter { bitsMarkers.contains(trimNotWordChar($0)) }.count
}

/// s with its ASCII letters in lower case and every other character as it
/// is, as asciiLower in the Go builds.
func asciiLower(_ s: String) -> String {
    var v = String.UnicodeScalarView()
    for c in s.unicodeScalars {
        if c.value >= 0x41 && c.value <= 0x5A {
            v.append(Unicode.Scalar(c.value + 0x20)!)
        } else {
            v.append(c)
        }
    }
    return String(v)
}

private func isASCIILetter(_ c: Unicode.Scalar) -> Bool {
    (c.value >= 0x61 && c.value <= 0x7A) || (c.value >= 0x41 && c.value <= 0x5A)
}

private func isWordChar(_ c: Unicode.Scalar) -> Bool {
    isASCIILetter(c) || (c.value >= 0x30 && c.value <= 0x39) || c == "-"
}

private func isWordByte(_ b: UInt8) -> Bool {
    (b >= 0x61 && b <= 0x7A) || (b >= 0x41 && b <= 0x5A) || (b >= 0x30 && b <= 0x39) || b == 0x5F
}

/// w without the characters at its ends that are not an ASCII letter, a
/// digit or a hyphen.
func trimNotWordChar(_ w: String) -> String {
    var s = Array(w.unicodeScalars)
    while let f = s.first, !isWordChar(f) { s.removeFirst() }
    while let l = s.last, !isWordChar(l) { s.removeLast() }
    var v = String.UnicodeScalarView()
    v.append(contentsOf: s)
    return String(v)
}

private func plainWord(_ w: String) -> Bool {
    !w.isEmpty && w.unicodeScalars.allSatisfy { isASCIILetter($0) || $0 == "-" }
}

private func passiveVerb(_ w: String) -> Bool {
    guard plainWord(w) else { return false }
    for p in bitsRules.awalanPasif where w.hasPrefix(p) {
        var rest = String(w.dropFirst(p.count))
        if rest.hasPrefix("-") { rest.removeFirst() }
        if rest.utf8.count >= 3 { return true }
    }
    return false
}

/// The words from a di- or ter- verb to "oleh", at most one word between,
/// and not "oleh karena" or "oleh sebab"; see passiveWithAgent in the Go package.
func bitsPassiveWithAgent(_ s: String) -> String {
    let bitsNotAgent: Set<String> = ["karena", "sebab"]
    let words = fields(asciiLower(s))
    for (i, w) in words.enumerated() where passiveVerb(w) {
        var j = i + 1
        while j <= i + 2 && j < words.count {
            if words[j] == "oleh" {
                if j + 1 < words.count && bitsNotAgent.contains(trimNotWordChar(words[j + 1])) { break }
                return words[i...j].joined(separator: " ")
            }
            if !plainWord(words[j]) { break }
            j += 1
        }
    }
    return ""
}

/// Each phrase of list found in the lower-case text s as a whole phrase,
/// in the order the phrases stand in the text.
func bitsMatches(_ s: String, _ list: [String]) -> [String] {
    let b = Array(s.utf8)
    var hits: [(at: Int, phrase: String)] = []
    for p in list {
        let pb = Array(p.utf8)
        guard !pb.isEmpty, pb.count <= b.count else { continue }
        for at in 0...(b.count - pb.count) where b[at] == pb[0] && Array(b[at..<(at + pb.count)]) == pb {
            let end = at + pb.count
            if (at == 0 || !isWordByte(b[at - 1])) && (end == b.count || !isWordByte(b[end])) {
                hits.append((at, p))
            }
        }
    }
    hits.sort { $0.at != $1.at ? $0.at < $1.at : Array($0.phrase.utf8).lexicographicallyPrecedes(Array($1.phrase.utf8)) }
    return hits.map(\.phrase)
}

private func likelyNoun(_ core: String, _ first: Bool) -> Bool {
    guard plainWord(core), !core.unicodeScalars.allSatisfy({ $0 == "-" }) else { return false }
    let lower = asciiLower(core)
    if bitsFunctionWords.contains(lower) || (!first && lower != core) { return false }
    for p in bitsRules.awalanKerja where lower.hasPrefix(p) && lower.utf8.count >= p.utf8.count + 3 {
        return false
    }
    return !(lower.hasSuffix("kan") && lower.utf8.count >= 6)
}

/// Each run of more than the limit of words that are likely nouns; see
/// nounChains in the Go package. In an instruction the first plain word
/// that is not a function word, the bare verb, starts no run.
func bitsNounChains(_ s: String, instruction: Bool) -> [[String]] {
    var out: [[String]] = []
    var run: [String] = []
    func closeRun() {
        if run.count > bitsRules.batasRangkaianKataBenda { out.append(run) }
        run = []
    }
    var verbSeen = !instruction
    for (i, raw) in fields(s).enumerated() {
        let core = trimNotWordChar(raw)
        if !verbSeen && plainWord(core) && !core.unicodeScalars.allSatisfy({ $0 == "-" })
            && !bitsFunctionWords.contains(asciiLower(core)) {
            verbSeen = true
            closeRun()
            continue
        }
        if !likelyNoun(core, i == 0) {
            closeRun()
            continue
        }
        if !raw.unicodeScalars.starts(with: core.unicodeScalars) { closeRun() }
        run.append(core)
        if !Array(raw.unicodeScalars).reversed().starts(with: Array(core.unicodeScalars).reversed()) { closeRun() }
    }
    closeRun()
    return out
}
