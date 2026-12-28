package validate

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/SpecArch/specarch/internal/source"
	"github.com/SpecArch/specarch/internal/spec"
)

// The checks of the records that keep who said what and when: a
// communication, a session, a test session and a deploy (ADR-220).

// roles checks that every item of a list is a stakeholder.
func (rc *recordChecks) roles(r *record, key string) {
	for i, item := range source.Items(source.Child(r.root, key)) {
		v := item.Value
		if v == "" {
			continue
		}
		if rc.d.stakeholders[v] == nil {
			r.c.add(item, source.Pointer(key, fmt.Sprint(i)), RuleRecordRef, "%s is not a stakeholder of the specification%s", v, suggest(v, rc.d.stakeholders))
		}
		r.c.givesAt(source.Pointer(key, fmt.Sprint(i)), v)
	}
}

// session checks that a communication's session is a session or a test
// session record.
func (rc *recordChecks) session(r *record) {
	n := source.Child(r.root, "session")
	v := source.Str(n)
	if n == nil || v == "" || rc.set.has("session", v) || rc.set.has("test-session", v) {
		return
	}
	r.c.add(n, "/session", RuleRecordRef, "%s is not a session or a test session: there is no records/sessions/%s.yaml or records/test-sessions/%s.yaml", v, v, v)
}

// checkLinks checks what a record links: questions open or answered,
// decisions, elements, and the change, defect and idea records.
func (rc *recordChecks) checkLinks(r *record) {
	links := source.Child(r.root, "links")
	if r.str("type") == "answer" && links != nil && source.Child(links, "questions") == nil && source.Child(links, "changes") == nil {
		r.c.add(links, "/links", RuleRecordRef, "%s is an answer that links neither a question nor a change request; name the question it answers under links.questions, or the change request it settles under links.changes", r.str("id"))
	}
	for i, item := range source.Items(source.Child(links, "questions")) {
		if v := item.Value; v != "" && rc.d.questions[v] == nil && !rc.answeredQuestion(v) {
			r.c.add(item, source.Pointer("links", "questions", fmt.Sprint(i)), RuleRecordRef, "%s is not a question of the specification: it is not open under questions and no decision answers it", v)
		}
	}
	for i, item := range source.Items(source.Child(links, "decisions")) {
		if v := item.Value; v != "" && rc.d.decisions[v] == nil {
			r.c.add(item, source.Pointer("links", "decisions", fmt.Sprint(i)), RuleRecordRef, "%s is not a decision of the specification%s", v, suggest(v, rc.d.decisions))
		}
	}
	for i, item := range source.Items(source.Child(links, "elements")) {
		rc.reference(r, item, source.Pointer("links", "elements", fmt.Sprint(i)))
	}
	for _, list := range []struct{ key, kind string }{{"changes", "change"}, {"defects", "defect"}, {"ideas", "idea"}} {
		for i, item := range source.Items(source.Child(links, list.key)) {
			rc.recordID(r, item, source.Pointer("links", list.key, fmt.Sprint(i)), list.kind)
		}
	}
}

// checkEvidence checks that each file a record names as evidence is under
// records/ and still has the SHA-256 the record holds.
func (rc *recordChecks) checkEvidence(r *record) {
	for i, item := range source.Items(source.Child(r.root, "evidence")) {
		pathNode := source.Child(item, "path")
		p := source.Str(pathNode)
		if p == "" {
			continue
		}
		ptr := source.Pointer("evidence", fmt.Sprint(i), "path")
		full := filepath.Join(rc.dir, filepath.FromSlash(p))
		if rel, err := filepath.Rel(rc.dir, full); err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			r.c.add(pathNode, ptr, RuleEvidence, "%s is not under records/; evidence lives under records/, named by its path from there", p)
			continue
		}
		data, err := os.ReadFile(full)
		if err != nil {
			r.c.add(pathNode, ptr, RuleEvidence, "%s is not under records/: there is no records/%s; put the file there, or correct the path", p, p)
			continue
		}
		sum := sha256.Sum256(data)
		got := "sha256:" + hex.EncodeToString(sum[:])
		if want := source.Str(source.Child(item, "sha256")); want != "" && want != got {
			r.c.add(source.Child(item, "sha256"), source.Pointer("evidence", fmt.Sprint(i), "sha256"), RuleEvidence, "records/%s has changed since it was recorded: its SHA-256 is now %s, not %s; restore the file, or record it again as it is now", p, got, want)
		}
	}
}

// citedTypes are the types of a communication record an element may cite:
// what a stakeholder said, not what they asked for.
var citedTypes = map[string]bool{"answer": true, "information": true}

// checkCitedRecords checks every citation that names a communication
// record: the record exists, its type is one a citation may rest on, and a
// decision that answers questions and cites an answer cites one to one of
// them, said by the role that decided; information cited by a decision is
// held to neither, since it answers nothing (ADR-220).
func (rc *recordChecks) checkCitedRecords(c *checker) {
	walk(rc.d.root, nil, func(n *yaml.Node, path []string) {
		for i, item := range source.Items(source.Child(n, "cites")) {
			recNode := source.Child(item, "record")
			id := source.Str(recNode)
			if id == "" {
				continue
			}
			ptr := source.Pointer(append(path, "cites", fmt.Sprint(i), "record")...)
			rec := rc.set["communication"][id]
			if rec == nil {
				c.add(recNode, ptr, RuleRecordCited, "%s is not a communication record: there is no records/communications/%s.yaml; record what was said with specarch log, then cite it", id, id)
				continue
			}
			typ := rec.str("type")
			if !citedTypes[typ] {
				c.add(recNode, ptr, RuleRecordCited, "%s is %s, which settles nothing by itself: cite the record of the answer given, or the decision it led to; a citation rests on an answer or on information", id, typeArticle(typ))
				continue
			}
			if len(path) == 2 && path[0] == "decisions" && typ == "answer" {
				answers := itemValues(source.Child(n, "answers"))
				if len(answers) == 0 {
					continue
				}
				// An answer links the question it answers, or the change
				// request it settles (ADR-221).
				links := source.Child(rec.root, "links")
				var names []string
				linked := map[string]bool{}
				for _, key := range []string{"questions", "changes"} {
					for _, q := range itemValues(source.Child(links, key)) {
						linked[q] = true
						names = append(names, q)
					}
				}
				found := false
				for _, q := range answers {
					found = found || linked[q]
				}
				if !found {
					c.add(recNode, ptr, RuleRecordCited, "%s answers %s, not %s, which %s answers; cite the record of the answer to %s, or link %s to it under questions or changes", id, eitherOf(names), eitherOf(answers), path[1], eitherOf(answers), id)
					continue
				}
				if from, by := rec.str("from"), source.Str(source.Child(n, "decidedBy")); from != by {
					c.add(recNode, ptr, RuleRecordCited, "%s was said by %s, not %s, which %s names as decidedBy; a decision that answers a question is decided by the role that answered it: write decidedBy %s, or cite the record of the answer %s gave", id, from, by, path[1], from, by)
					c.gives(from, by)
				}
			}
		}
	})
}

// typeArticle is a communication's type with its article, for a message.
func typeArticle(typ string) string {
	switch typ {
	case "answer", "objection", "information":
		return "an " + typ
	case "":
		return "of no type"
	}
	return "a " + typ
}

// eitherOf joins names with "or".
func eitherOf(items []string) string {
	switch len(items) {
	case 0:
		return "nothing"
	case 1:
		return items[0]
	}
	return strings.Join(items[:len(items)-1], ", ") + " or " + items[len(items)-1]
}

// checkUnheard warns of a stakeholder that an accepted requirement needs,
// or that an approved specification's page is for, while no communication,
// session, interview or decision shows it was ever heard (ADR-220). A
// specification that keeps no communication, session or test session
// record has heard nobody yet, and the warning says to log the first
// conversation.
func (rc *recordChecks) checkUnheard(c *checker) {
	hint := ""
	if len(rc.set["communication"])+len(rc.set["session"])+len(rc.set["test-session"]) == 0 {
		hint = unheardFirstHint
	}
	heard := rc.heard()
	relies := map[string][]string{} // role -> what relies on it, as named
	add := func(role, what string) {
		if role == "" || heard[role] || rc.d.stakeholders[role] == nil {
			return
		}
		for _, w := range relies[role] {
			if w == what {
				return
			}
		}
		relies[role] = append(relies[role], what)
	}
	for _, id := range sortedKeys(rc.d.requirements) {
		req := rc.d.requirements[id]
		if source.Str(source.Child(req, "status")) != "accepted" {
			continue
		}
		add(source.Str(source.Child(req, "ownedBy")), "requirement "+id)
		for _, needID := range itemValues(source.Child(req, "needs")) {
			for _, role := range itemValues(source.Child(rc.d.needs[needID], "stakeholders")) {
				add(role, "requirement "+id)
			}
		}
	}
	version := source.Str(source.Child(source.Child(rc.d.root, "info"), "version"))
	if rc.set.has("approval", version) {
		for _, name := range sortedKeys(rc.d.pages) {
			perm := source.Str(source.Child(rc.d.pages[name], "permission"))
			if perm == "" || perm == "public" || perm == permissionSignedIn {
				continue
			}
			for _, role := range sortedKeys(rc.d.roles) {
				if rc.d.roleHolds(rc.d.roles[role])[perm] {
					add(role, "page "+name)
				}
			}
		}
	}
	roles := make([]string, 0, len(relies))
	for role := range relies {
		roles = append(roles, role)
	}
	sort.Strings(roles)
	for _, role := range roles {
		c.warn(rc.d.stakeholders[role], source.Pointer("stakeholders", role), RuleUnheard, "%s was never heard: no communication record names it, no session lists it present, no interview lists it and no decision is by it, while %s %s on it; hear it before acceptance, and record what it said with specarch log%s", role, joinAnd(relies[role]), relyVerb(len(relies[role])), hint)
	}
}

// heard is the set of roles some record or the specification shows were
// heard: named as from or to by a communication record, listed under
// present by a session or test session, among an interview source's
// participants, or under a decision's decidedBy (ADR-220). The rule
// unheard and specarch approve read the same set (ADR-239).
func (rc *recordChecks) heard() map[string]bool {
	heard := map[string]bool{}
	for _, r := range rc.set["communication"] {
		heard[r.str("from")] = true
		heard[r.str("to")] = true
	}
	for _, kind := range []string{"session", "test-session"} {
		for _, r := range rc.set[kind] {
			for _, v := range itemValues(source.Child(r.root, "present")) {
				heard[v] = true
			}
		}
	}
	for _, src := range rc.d.sources {
		for _, v := range itemValues(source.Child(src, "participants")) {
			heard[v] = true
		}
	}
	for _, dec := range rc.d.decisions {
		heard[source.Str(source.Child(dec, "decidedBy"))] = true
	}
	delete(heard, "")
	return heard
}

// sessionKinds are the kinds of record an approval's session may name,
// each with its folder as the messages name it.
var sessionKinds = []struct{ kind, folder string }{
	{"session", "sessions"}, {"test-session", "test-sessions"}, {"communication", "communications"},
}

// approvalSession is the problem with the record an approval names as the
// session in which role read the documents, or "" with no rule when there
// is none: the ID is a session, a test session or a communication record,
// under exactly one of those kinds, and it lists the role under present,
// or as from or to (ADR-239). gives are the roles the text gives.
func (rc *recordChecks) approvalSession(id, role string) (rule Rule, msg string, gives []string) {
	var found []*record
	var kinds []string
	for _, k := range sessionKinds {
		if r := rc.set[k.kind][id]; r != nil {
			found = append(found, r)
			kinds = append(kinds, "records/"+k.folder+"/"+id+".yaml")
		}
	}
	switch len(found) {
	case 0:
		return RuleRecordRef, fmt.Sprintf("%s is not a session, a test session or a communication: there is no records/sessions/%s.yaml, records/test-sessions/%s.yaml or records/communications/%s.yaml; name the record in which %s read the documents", id, id, id, id, role), []string{role}
	case 1:
	default:
		return RuleRecordRef, fmt.Sprintf("%s names more than one record: %s; give each record an ID of its own, and name the one in which %s read the documents", id, joinAnd(kinds), role), []string{role}
	}
	r := found[0]
	if r.kind == "communication" {
		from, to := r.str("from"), r.str("to")
		if from == role || to == role {
			return "", "", nil
		}
		return RuleApprovalSession, fmt.Sprintf("%s is from %s to %s, not from or to %s, so it does not show that %s read the documents; name the session or the communication in which %s read them", id, from, to, role, role, role), []string{role, from, to}
	}
	present := itemValues(source.Child(r.root, "present"))
	for _, v := range present {
		if v == role {
			return "", "", nil
		}
	}
	what := "lists nobody under present"
	if len(present) > 0 {
		what = "lists " + joinAnd(present) + " under present"
	}
	return RuleApprovalSession, fmt.Sprintf("%s %s, not %s, so it does not show that %s read the documents there; name the session in which %s read them, or add %s under present when it took part", id, what, role, role, role, role), append([]string{role}, present...)
}

// checkApprovalSession checks the session an approval record names.
func (rc *recordChecks) checkApprovalSession(r *record) {
	n := source.Child(r.root, "session")
	id := source.Str(n)
	if n == nil || id == "" {
		return
	}
	if rule, msg, gives := rc.approvalSession(id, r.str("approvedBy")); rule != "" {
		r.c.add(n, "/session", rule, "%s", msg)
		r.c.gives(gives...)
	}
}

// Heard reports whether some record beside the specification, or the
// specification itself, shows that role was heard, as the rule unheard
// reads it (ADR-239).
func Heard(s *spec.Spec, role string) bool {
	_, set := readRecords(s)
	rc := &recordChecks{d: newDesign(s.Root), set: set, dir: s.RecordsDir}
	return rc.heard()[role]
}

// ApprovalSession is the problem with id as the session of an approval by
// role, as validate reports it at the record's session, or "" with no rule
// when the record exists and lists the role (ADR-239).
func ApprovalSession(s *spec.Spec, id, role string) (Rule, string) {
	_, set := readRecords(s)
	rc := &recordChecks{d: newDesign(s.Root), set: set, dir: s.RecordsDir}
	rule, msg, _ := rc.approvalSession(id, role)
	return rule, msg
}

// unheardFirstHint ends the unheard warning of a specification that keeps
// no communication, session or test session record yet.
const unheardFirstHint = "; no communication, session or test session record is kept yet, so start by logging the first conversation"

func relyVerb(n int) string {
	if n == 1 {
		return "relies"
	}
	return "rely"
}
