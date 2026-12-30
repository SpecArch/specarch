package validate

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/SpecArch/specarch/internal/enumvalue"
	"github.com/SpecArch/specarch/internal/source"
	"github.com/SpecArch/specarch/internal/spec"
)

// design indexes the named objects of a specification.
type design struct {
	root         *yaml.Node
	spec         *spec.Spec // the specification on disk, when known
	entities     map[string]*yaml.Node
	views        map[string]*yaml.Node
	schemas      map[string]*yaml.Node
	enums        map[string]*yaml.Node
	permissions  map[string]*yaml.Node
	roles        map[string]*yaml.Node
	commands     map[string]*yaml.Node
	channels     map[string]*yaml.Node
	dependencies map[string]*yaml.Node
	handshakes   map[string]*yaml.Node
	pages        map[string]*yaml.Node
	algorithms   map[string]*yaml.Node
	decisions    map[string]*yaml.Node
	sources      map[string]*yaml.Node
	stakeholders map[string]*yaml.Node
	needs        map[string]*yaml.Node
	requirements map[string]*yaml.Node
	environments map[string]*yaml.Node
	settings     map[string]*yaml.Node
	checks       map[string]*yaml.Node
	monitors     map[string]*yaml.Node
	questions    map[string]*yaml.Node
	operations   map[string]operation // by operationId, the first definition
	opList       []operation          // every operation in document order
	// identity is the identity module given in the same run, when the
	// design names one and it is given (ADR-171).
	identity *other
}

type operation struct {
	id       string
	node     *yaml.Node
	path     string // the path template
	method   string
	pathItem *yaml.Node
}

var methods = []string{"get", "post", "put", "patch", "delete"}

func topMap(root *yaml.Node, key string) map[string]*yaml.Node {
	m := map[string]*yaml.Node{}
	for _, p := range source.Pairs(source.Child(root, key)) {
		m[p.Key.Value] = p.Value
	}
	return m
}

func newDesign(root *yaml.Node) *design {
	d := &design{
		root:         root,
		entities:     topMap(root, "entities"),
		views:        topMap(root, "views"),
		schemas:      topMap(root, "schemas"),
		enums:        topMap(root, "enums"),
		permissions:  topMap(root, "permissions"),
		roles:        topMap(root, "roles"),
		commands:     topMap(root, "commands"),
		channels:     topMap(root, "channels"),
		dependencies: topMap(root, "dependencies"),
		handshakes:   topMap(root, "handshakes"),
		pages:        topMap(root, "pages"),
		algorithms:   topMap(root, "algorithms"),
		decisions:    topMap(root, "decisions"),
		sources:      topMap(root, "sources"),
		stakeholders: topMap(root, "stakeholders"),
		needs:        topMap(root, "needs"),
		requirements: topMap(root, "requirements"),
		environments: topMap(root, "environments"),
		settings:     topMap(root, "configuration"),
		checks:       topMap(root, "checks"),
		monitors:     topMap(root, "monitors"),
		questions:    topMap(root, "questions"),
		operations:   map[string]operation{},
	}
	for _, p := range source.Pairs(source.Child(root, "paths")) {
		for _, m := range methods {
			op := source.Child(p.Value, m)
			if op == nil {
				continue
			}
			o := operation{id: source.Str(source.Child(op, "operationId")), node: op, path: p.Key.Value, method: m, pathItem: p.Value}
			d.opList = append(d.opList, o)
			if _, dup := d.operations[o.id]; !dup && o.id != "" {
				d.operations[o.id] = o
			}
		}
	}
	return d
}

func (o operation) pointer(tokens ...string) string {
	return source.Pointer(append([]string{"paths", o.path, o.method}, tokens...)...)
}

// message returns a channel's message node for "channel/Message", or nil.
func (d *design) message(ref string) *yaml.Node {
	ch, msg, ok := strings.Cut(ref, "/")
	if !ok {
		return nil
	}
	return source.Child(source.Child(d.channels[ch], "messages"), msg)
}

// fields returns an entity's property names, in order.
func fieldsOf(entity *yaml.Node) map[string]*yaml.Node {
	m := map[string]*yaml.Node{}
	for _, p := range source.Pairs(source.Child(entity, "properties")) {
		m[p.Key.Value] = p.Value
	}
	return m
}

// suggest returns "; did you mean X?" for a close name, or a list of the
// valid names when there are few, or "".
func suggest(name string, valid map[string]*yaml.Node) string {
	names := make([]string, 0, len(valid))
	for n := range valid {
		names = append(names, n)
	}
	sort.Strings(names)
	best, bestDist := "", 3
	for _, n := range names {
		if dist := distance(strings.ToLower(name), strings.ToLower(n)); dist < bestDist {
			best, bestDist = n, dist
		}
	}
	switch {
	case best != "":
		return "; did you mean " + best + "?"
	case len(names) == 0:
		return "; there are none in the specification"
	case len(names) <= 8:
		return "; use one of " + strings.Join(names, ", ")
	}
	return ""
}

func distance(a, b string) int {
	ra, rb := []rune(a), []rune(b)
	prev := make([]int, len(rb)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(ra); i++ {
		cur := make([]int, len(rb)+1)
		cur[0] = i
		for j := 1; j <= len(rb); j++ {
			cost := 1
			if ra[i-1] == rb[j-1] {
				cost = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
		}
		prev = cur
	}
	return prev[len(rb)]
}

func (c *checker) checkDesign(d *design) {
	c.checkRefs(d)
	c.checkReferences(d)
	c.checkAudience(d)
	c.checkIntegers()
	c.checkRequirementLinks(d.root, nil, d)
	c.checkCitations(d.root, nil, d)
	c.checkRequirementsStage(d)
	c.checkEnums(d)
	c.checkEntities(d)
	c.checkLookups(d)
	c.checkOperations(d)
	c.checkMiddlewares(d)
	c.checkGateways(d)
	c.checkHandshakes(d)
	c.checkCommands(d)
	c.checkDependencies(d)
	c.checkIntegrations(d)
	c.checkChannels(d)
	c.checkJobs(d)
	c.checkProcesses(d)
	c.checkRoutes(d)
	c.checkWorkflows(d)
	c.checkMenus(d)
	c.checkViews(d)
	c.checkValueObjects(d)
	c.checkWireNames(d)
	c.checkSession(d)
	c.checkPages(d)
	c.checkEnabledBy(d)
	c.checkPageEvents(d)
	c.checkFlows(d)
	c.checkScenarios(d)
	c.checkPrinciples(d)
	c.checkRoleHomes(d)
	c.checkNavigation(d)
	c.checkPageStates(d)
	c.checkMakerChecker(d)
	c.checkCompactColumns(d)
	c.checkAccessibility(d)
	c.checkTheme(d)
	c.checkSections(d)
	c.checkChildRows(d)
	c.checkPageElements(d)
	c.checkDecisions(d)
	c.checkAccess(d)
	c.checkCaller(d)
	c.checkRoleRows(d)
	c.checkTenant(d)
	c.checkClients(d)
	c.checkTrustDomain(d)
	c.checkTimeZone(d)
	c.checkThrough(d)
	c.checkCallers(d)
	c.checkTokens(d)
	c.checkSignIn(d)
	c.checkImplies(d)
	c.checkSeparationOfDuties(d)
	c.checkSecurity(d)
	c.checkExpressions(d)
	c.checkMetaModelVersion(d)
	c.checkProfile(d)
	c.checkDeprecated(d)
	c.checkTests(d)
	c.checkTestData(d)
	c.checkDeploymentStage(d)
	c.checkTraceability(d)
	c.checkQuestions(d)
	c.checkOrigin(d.root, d.decisions, func(path []string) bool { return len(path) == 2 && path[0] == "decisions" })
	c.checkOriginTracked(d)
}

// checkRefs finds every $ref in the file and checks its target exists.
func (c *checker) checkRefs(d *design) {
	walk(d.root, nil, func(n *yaml.Node, path []string) {
		for _, p := range source.Pairs(n) {
			if p.Key.Value != "$ref" || !source.IsScalar(p.Value) {
				continue
			}
			ref := p.Value.Value
			ptr := source.Pointer(append(path, "$ref")...)
			switch {
			case strings.HasPrefix(ref, "#/entities/"):
				name := strings.TrimPrefix(ref, "#/entities/")
				if d.entities[name] == nil {
					c.add(p.Value, ptr, RuleRefType, "%s is not an entity of the specification%s", name, suggest(name, d.entities))
				}
			case strings.HasPrefix(ref, "#/views/"):
				name := strings.TrimPrefix(ref, "#/views/")
				if d.views[name] == nil {
					c.add(p.Value, ptr, RuleRefType, "%s is not a view of the specification%s", name, suggest(name, d.views))
				}
			case strings.HasPrefix(ref, "#/schemas/"):
				name := strings.TrimPrefix(ref, "#/schemas/")
				if d.schemas[name] == nil {
					c.add(p.Value, ptr, RuleRefType, "%s is not a schema of the specification%s", name, suggest(name, d.schemas))
				}
			case strings.HasPrefix(ref, "#/enums/"):
				name := strings.TrimPrefix(ref, "#/enums/")
				if d.enums[name] == nil {
					c.add(p.Value, ptr, RuleRefType, "%s is not an enum of the specification%s", name, suggest(name, d.enums))
				}
			}
		}
	})
}

// walk calls fn on every mapping in the tree, with its path.
func walk(n *yaml.Node, path []string, fn func(*yaml.Node, []string)) {
	n = source.Deref(n)
	if n == nil {
		return
	}
	switch n.Kind {
	case yaml.MappingNode:
		fn(n, path)
		for _, p := range source.Pairs(n) {
			walk(p.Value, append(append([]string{}, path...), p.Key.Value), fn)
		}
	case yaml.SequenceNode:
		for i, item := range source.Items(n) {
			walk(item, append(append([]string{}, path...), fmt.Sprint(i)), fn)
		}
	}
}

// requirementSetPrefixes lists the prefixes of the external requirement
// sets declared under sources.
func (d *design) requirementSetPrefixes() map[string]*yaml.Node {
	out := map[string]*yaml.Node{}
	for name, src := range d.sources {
		if source.Str(source.Child(src, "kind")) == "requirement-set" {
			if prefix := source.Str(source.Child(src, "prefix")); prefix != "" {
				out[prefix] = d.sources[name]
			}
		}
	}
	return out
}

// checkRequirementLinks checks every satisfies and verifies list names a
// requirement of the specification, or one of an external set declared
// under sources.
func (c *checker) checkRequirementLinks(root *yaml.Node, base []string, d *design) {
	prefixes := d.requirementSetPrefixes()
	walk(root, base, func(n *yaml.Node, path []string) {
		for _, key := range []string{"satisfies", "verifies"} {
			list := source.Child(n, key)
			for i, item := range source.Items(list) {
				c.checkRequirementLink(d, prefixes, item, source.Pointer(append(path, key, fmt.Sprint(i))...))
			}
		}
	})
}

// checkRequirementLink checks that one link names a requirement of the
// specification or of a requirement set declared under sources.
func (c *checker) checkRequirementLink(d *design, prefixes map[string]*yaml.Node, item *yaml.Node, ptr string) {
	link := source.Str(item)
	if d.requirements[link] != nil {
		return
	}
	prefix, _, ok := strings.Cut(link, "-")
	if ok && prefixes[prefix] != nil {
		return
	}
	switch {
	case len(d.requirements) == 0 && len(prefixes) == 0:
		c.add(item, ptr, RuleRequirement, "%s is not a requirement: the specification has none under requirements and no source of kind requirement-set; add the requirement, or declare the set under sources with prefix %s", link, prefix)
	case len(d.requirements) > 0:
		c.add(item, ptr, RuleRequirement, "%s is not a requirement of the specification%s", link, suggest(link, d.requirements))
	default:
		c.add(item, ptr, RuleRequirement, "%s is not in a declared requirement set; the sets under sources have the prefixes %s", link, strings.Join(sortedKeys(prefixes), ", "))
	}
}

// checkCitations checks every citation names a declared source and, when
// that source lists its clauses, a clause of its outline.
func (c *checker) checkCitations(root *yaml.Node, base []string, d *design) {
	walk(root, base, func(n *yaml.Node, path []string) {
		for i, item := range source.Items(source.Child(n, "cites")) {
			srcNode := source.Child(item, "source")
			name := source.Str(srcNode)
			if name == "" {
				continue
			}
			if src := d.sources[name]; src != nil {
				c.checkClause(item, append(path, "cites", fmt.Sprint(i)), name, src)
				continue
			}
			ptr := source.Pointer(append(path, "cites", fmt.Sprint(i), "source")...)
			if len(d.sources) == 0 {
				c.add(srcNode, ptr, RuleSource, "%s is not a declared source: the specification declares none; add it under sources in %s", name, spec.RootFile)
				continue
			}
			c.add(srcNode, ptr, RuleSource, "%s is not a source declared under sources%s", name, suggest(name, d.sources))
		}
	})
}

// checkClause warns when a citation of a source that lists its clauses
// names none, or names one that falls under no clause of that outline: the
// clause itself, or one of its parts (3.3.1 under 3.3, file.go:14 under
// file.go). A source without clauses has no outline to check against.
func (c *checker) checkClause(cite *yaml.Node, path []string, name string, src *yaml.Node) {
	listed := source.Items(source.Child(src, "clauses"))
	if len(listed) == 0 {
		return
	}
	clauseNode := source.Child(cite, "clause")
	clause := source.Str(clauseNode)
	if clause == "" {
		c.warn(cite, source.Pointer(path...), RuleSourceClause, "the citation of %s names no clause, and %s lists its clauses; add clause: with the section or file cited", name, name)
		return
	}
	valid := map[string]*yaml.Node{}
	for _, cl := range listed {
		if v := source.Str(source.Child(cl, "clause")); v != "" {
			if spec.ClauseUnder(clause, v) {
				return
			}
			valid[v] = cl
		}
	}
	c.warn(clauseNode, source.Pointer(append(path, "clause")...), RuleSourceClause, "%s is not a clause of %s nor under one; correct the citation, or add the clause to the source's clauses%s", clause, name, suggest(clause, valid))
}

func (c *checker) checkEnums(d *design) {
	for name, e := range d.enums {
		values := map[string]*yaml.Node{}
		for _, v := range source.Items(source.Child(e, "enum")) {
			values[v.Value] = v
		}
		for _, p := range source.Pairs(source.Child(e, "valueDescriptions")) {
			if values[p.Key.Value] == nil {
				c.add(p.Key, source.Pointer("enums", name, "valueDescriptions", p.Key.Value), RuleEnumValue,
					"%s is not a value of enum %s; describe only its values%s", p.Key.Value, name, suggest(p.Key.Value, values))
			}
		}
	}
	walk(d.root, nil, func(n *yaml.Node, path []string) {
		field, ok := enumField(n)
		if !ok {
			return
		}
		for i, v := range source.Items(source.Child(n, "enum")) {
			if wrong := wrongEnumValue(field, source.Deref(v)); wrong != "" {
				c.add(v, source.Pointer(append(path, "enum", fmt.Sprint(i))...), RuleEnumValue, "%s", wrong)
			}
		}
	})
}

// maxDecimalDigits is the most digits for which the check of an enum computes
// a decimal. No dialect has a decimal that wide, and the schema check reports
// a precision outside its own limits.
const maxDecimalDigits = 1000

// enumField reads the type of a field that lists its values. It answers false
// for a field without a list, and for one of no type or of more than one.
func enumField(n *yaml.Node) (enumvalue.Field, bool) {
	var f enumvalue.Field
	if e := source.Deref(source.Child(n, "enum")); e == nil || e.Kind != yaml.SequenceNode {
		return f, false
	}
	types := source.Child(n, "type")
	f.Type = source.Str(types)
	for _, t := range source.Items(types) {
		switch name := source.Str(t); {
		case name == "null":
		case f.Type != "":
			return f, false
		default:
			f.Type = name
		}
	}
	f.Format = source.Str(source.Child(n, "format"))
	precision, ok := source.Int(source.Child(n, "precision"))
	scale, _ := source.Int(source.Child(n, "scale"))
	if ok && precision > 0 && precision <= maxDecimalDigits && scale >= 0 && scale <= maxDecimalDigits {
		p := int(precision)
		f.Precision, f.Scale = &p, int(scale)
	}
	return f, f.Type != ""
}

// wrongEnumValue says why the field cannot hold a value of its enum, or "".
// The kind of the value comes first: "3" in quotes is text, and no integer
// is equal to it. A null and a value under a tag of its own have no kind here.
func wrongEnumValue(f enumvalue.Field, v *yaml.Node) string {
	if v == nil || v.Kind != yaml.ScalarNode {
		return ""
	}
	shown, kind, value := v.Value, "", v.Value
	switch v.ShortTag() {
	case "!!str", "!!timestamp":
		shown, kind = fmt.Sprintf("%q", v.Value), "text"
	case "!!bool":
		kind, value = "a boolean", strings.ToLower(v.Value)
	case "!!int":
		kind = "a number"
		var whole uint64
		if i, ok := source.Int(v); ok {
			value = strconv.FormatInt(i, 10)
		} else if v.Decode(&whole) == nil {
			value = strconv.FormatUint(whole, 10)
		} else {
			return "" // the schema check reports a text that is no integer
		}
	case "!!float":
		kind = "a number"
		var x float64
		if v.Decode(&x) != nil {
			return ""
		}
		value = strconv.FormatFloat(x, 'g', -1, 64)
	default:
		return ""
	}
	want := map[string]string{"string": "text", "boolean": "a boolean", "integer": "a number", "number": "a number"}[f.Type]
	switch {
	case want == "" || kind == want:
	case want == "text":
		return fmt.Sprintf("the enum value %s is %s, and the type of the field is string; write the value in quotes, or correct the type", shown, kind)
	default:
		return fmt.Sprintf("the enum value %s is %s, and the type of the field is %s; correct the value, or the type", shown, kind, f.Type)
	}
	if wrong := f.Wrong(value); wrong != "" {
		return fmt.Sprintf("the enum value %s %s, so the field cannot hold it; correct the value, or the type or the format of the field", v.Value, wrong)
	}
	return ""
}

func (c *checker) checkFieldList(list *yaml.Node, ptr []string, fields map[string]*yaml.Node, entity, what string) {
	for i, item := range source.Items(list) {
		name := source.Str(item)
		if name != "" && fields[name] == nil {
			c.add(item, source.Pointer(append(ptr, fmt.Sprint(i))...), RuleField,
				"%s is not a field of %s, so it cannot be %s%s", name, entity, what, suggest(name, fields))
		}
	}
}

func (c *checker) checkEntities(d *design) {
	for name, e := range d.entities {
		fields := fieldsOf(e)
		base := []string{"entities", name}
		c.checkFieldList(source.Child(e, "required"), append(base, "required"), fields, name, "required")
		c.checkFieldList(source.Child(e, "primaryKey"), append(base, "primaryKey"), fields, name, "part of the primary key")
		for _, p := range source.Pairs(source.Child(e, "constraints")) {
			if source.Str(source.Child(p.Value, "kind")) == "unique" {
				c.checkFieldList(source.Child(p.Value, "fields"), append(base, "constraints", p.Key.Value, "fields"), fields, name, "part of a unique constraint")
			}
		}
		for _, p := range source.Pairs(source.Child(e, "relations")) {
			c.checkRelation(d, name, fields, p)
		}
		c.checkStates(d, name, e, fields)
		c.checkValidity(name, e, fields)
		c.checkStored(name, e, fields)
	}
}

func (c *checker) checkRelation(d *design, entity string, fields map[string]*yaml.Node, p source.Pair) {
	base := []string{"entities", entity, "relations", p.Key.Value}
	targetNode := source.Child(p.Value, "target")
	target := source.Str(targetNode)
	if isCross(target) {
		// Another specification's entity: the reference is checked
		// there; only the field this entity keeps is checked here.
		kind := source.Str(source.Child(p.Value, "kind"))
		if via := source.Child(p.Value, "via"); via != nil && (kind == "many-to-one" || kind == "one-to-one") && fields[via.Value] == nil {
			c.add(via, source.Pointer(append(base, "via")...), RuleRelationVia, "%s is not a field of %s; for this kind of relation, via names the field on %s that holds the key%s", via.Value, entity, entity, suggest(via.Value, fields))
		}
		return
	}
	if target != "" && d.entities[target] == nil && d.schemas[target] != nil {
		c.add(targetNode, source.Pointer(append(base, "target")...), RuleValueObject,
			"%s is a schema, a value with no identity, and a relation leads to a record; give %s a key and make it an entity, or hold its fields in %s", target, target, entity)
		return
	}
	if target != "" && d.entities[target] == nil {
		c.add(targetNode, source.Pointer(append(base, "target")...), RuleRelationTarget,
			"%s is not an entity of the specification%s", target, suggest(target, d.entities))
		return
	}
	viaNode := source.Child(p.Value, "via")
	via := source.Str(viaNode)
	if via == "" || target == "" {
		return
	}
	ptr := source.Pointer(append(base, "via")...)
	switch source.Str(source.Child(p.Value, "kind")) {
	case "many-to-one", "one-to-one":
		if fields[via] == nil {
			c.add(viaNode, ptr, RuleRelationVia, "%s is not a field of %s; for this kind of relation, via names the field on %s that holds the key%s", via, entity, entity, suggest(via, fields))
		}
	case "one-to-many":
		targetFields := fieldsOf(d.entities[target])
		if targetFields[via] == nil {
			c.add(viaNode, ptr, RuleRelationVia, "%s is not a field of %s; for one-to-many, via names the field on the target that points back%s", via, target, suggest(via, targetFields))
		}
	case "many-to-many":
		if d.entities[via] == nil {
			c.add(viaNode, ptr, RuleRelationVia, "%s is not an entity of the specification; for many-to-many, via names the join entity%s", via, suggest(via, d.entities))
		}
	}
}

// enumValues returns the values a field may take when it is an enum, by
// $ref or inline, and whether it is one.
func (d *design) enumValues(field *yaml.Node) (map[string]*yaml.Node, string, bool) {
	if ref := source.Str(source.Child(field, "$ref")); strings.HasPrefix(ref, "#/enums/") {
		name := strings.TrimPrefix(ref, "#/enums/")
		e := d.enums[name]
		if e == nil {
			return nil, name, false
		}
		values := map[string]*yaml.Node{}
		for _, v := range source.Items(source.Child(e, "enum")) {
			values[v.Value] = v
		}
		return values, name, true
	}
	if list := source.Child(field, "enum"); list != nil {
		values := map[string]*yaml.Node{}
		for _, v := range source.Items(list) {
			values[v.Value] = v
		}
		return values, "", true
	}
	return nil, "", false
}

func (c *checker) checkStates(d *design, name string, e *yaml.Node, fields map[string]*yaml.Node) {
	sfNode := source.Child(e, "stateField")
	sf := source.Str(sfNode)
	if sf == "" {
		return
	}
	base := []string{"entities", name}
	field := fields[sf]
	if field == nil {
		c.add(sfNode, source.Pointer(append(base, "stateField")...), RuleStateField, "%s is not a field of %s%s", sf, name, suggest(sf, fields))
		return
	}
	values, _, ok := d.enumValues(field)
	if !ok {
		if strings.HasPrefix(source.Str(source.Child(field, "$ref")), "#/enums/") {
			return // the dangling $ref is reported as ref_type
		}
		c.add(sfNode, source.Pointer(append(base, "stateField")...), RuleStateField, "%s is not an enum field, so its values cannot be states; give it a $ref to an enum", sf)
		return
	}
	for i, t := range source.Items(source.Child(e, "transitions")) {
		tp := append(base, "transitions", fmt.Sprint(i))
		for _, end := range []string{"from", "to"} {
			n := source.Child(t, end)
			v := source.Str(n)
			if v != "" && values[v] == nil {
				c.add(n, source.Pointer(append(tp, end)...), RuleStateValue, "%s is not a value of %s%s", v, sf, suggest(v, values))
			}
		}
		trig := source.Child(t, "trigger")
		if tr := source.Str(trig); tr != "" && !d.isTrigger(tr) {
			c.add(trig, source.Pointer(append(tp, "trigger")...), RuleTrigger,
				"%s is not an operationId, a command, a channel/Message or an algorithm of the specification; name the one that causes this move", tr)
		}
	}
}

func (d *design) isTrigger(t string) bool {
	if _, ok := d.operations[t]; ok {
		return true
	}
	return d.commands[t] != nil || d.algorithms[t] != nil || d.message(t) != nil
}

var pathParam = regexp.MustCompile(`\{([^{}]+)\}`)

func (c *checker) checkOperations(d *design) {
	seen := map[string]bool{}
	for _, o := range d.opList {
		if o.id != "" {
			if seen[o.id] {
				first := d.operations[o.id]
				c.add(source.Child(o.node, "operationId"), o.pointer("operationId"), RuleDuplicateOperation,
					"operationId %s is already used by %s %s; give this operation its own name", o.id, strings.ToUpper(first.method), first.path)
			}
			seen[o.id] = true
		}
		if alg := source.Child(o.node, "algorithm"); alg != nil && d.algorithms[alg.Value] == nil {
			c.add(alg, o.pointer("algorithm"), RuleAlgorithm, "%s is not an algorithm of the specification%s", alg.Value, suggest(alg.Value, d.algorithms))
		}
		for i, e := range source.Items(source.Child(o.node, "emits")) {
			if d.message(e.Value) == nil {
				c.add(e, o.pointer("emits", fmt.Sprint(i)), RuleEmits, "%s does not name a channel and one of its messages; write channel/Message for a message declared under channels", e.Value)
			}
		}
		c.checkPathParameters(o)
		c.checkCalls(d, o)
		c.checkIdempotencyKey(o)
		c.checkExposed(d, o)
		c.checkListOf(d, o)
		c.checkLimits(o)
		c.checkHandshake(d, o)
		c.checkStream(o)
		c.checkProblems(d, o)
		c.checkInterface(o)
		c.checkOperationMiddlewares(d, o)
		c.checkGuard(d, source.Child(o.node, "guard"), o.pointer("guard"), o.id, o.method, o.path,
			source.Str(source.Child(source.Child(source.Child(source.Child(source.Child(o.node, "requestBody"), "content"), "application/json"), "schema"), "$ref")))
	}
}

func (c *checker) checkPathParameters(o operation) {
	inTemplate := map[string]bool{}
	for _, m := range pathParam.FindAllStringSubmatch(o.path, -1) {
		inTemplate[m[1]] = true
	}
	declared := map[string]bool{}
	check := func(list *yaml.Node, base []string) {
		for i, p := range source.Items(list) {
			if source.Str(source.Child(p, "in")) != "path" {
				continue
			}
			name := source.Str(source.Child(p, "name"))
			declared[name] = true
			if !inTemplate[name] {
				c.add(source.Child(p, "name"), source.Pointer(append(base, fmt.Sprint(i), "name")...), RulePathParameter,
					"path parameter %s does not appear in %s; add {%s} to the path or remove the parameter", name, o.path, name)
			}
		}
	}
	check(source.Child(o.pathItem, "parameters"), []string{"paths", o.path, "parameters"})
	check(source.Child(o.node, "parameters"), []string{"paths", o.path, o.method, "parameters"})
	names := make([]string, 0, len(inTemplate))
	for n := range inTemplate {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		if !declared[n] {
			c.add(o.node, o.pointer(), RulePathParameter, "{%s} in %s has no path parameter; declare it with in: path and required: true", n, o.path)
		}
	}
}

func (c *checker) checkCommands(d *design) {
	for name, cmd := range d.commands {
		if alg := source.Child(cmd, "algorithm"); alg != nil && d.algorithms[alg.Value] == nil {
			c.add(alg, source.Pointer("commands", name, "algorithm"), RuleAlgorithm, "%s is not an algorithm of the specification%s", alg.Value, suggest(alg.Value, d.algorithms))
		}
		args := source.Items(source.Child(cmd, "arguments"))
		for i, a := range args {
			if source.Str(source.Child(a, "repeatable")) == "true" && i != len(args)-1 {
				c.add(source.Child(a, "repeatable"), source.Pointer("commands", name, "arguments", fmt.Sprint(i), "repeatable"), RuleSchema,
					"only the last argument may be repeatable; move this argument to the end or make it a single value")
			}
		}
		c.checkGuard(d, source.Child(cmd, "guard"), source.Pointer("commands", name, "guard"), name, "", "", "")
		codes := source.Child(cmd, "exitCodes")
		for _, r := range source.Pairs(source.Child(cmd, "remedies")) {
			ptr := source.Pointer("commands", name, "remedies", r.Key.Value)
			switch {
			case r.Key.Value == "0":
				c.add(r.Key, ptr, RuleExitCode, "status 0 is success and needs no remedy; remove it, or key the remedy by the status it answers")
			case codes != nil && source.Child(codes, r.Key.Value) == nil:
				c.add(r.Key, ptr, RuleExitCode, "%s is not an exit status of %s; list it under exitCodes or key the remedy by one that is", r.Key.Value, name)
			}
		}
	}
}

func (c *checker) checkPages(d *design) {
	opNames := map[string]*yaml.Node{}
	for id, o := range d.operations {
		opNames[id] = o.node
	}
	for name, pg := range d.pages {
		base := []string{"pages", name}
		entNode := source.Child(pg, "entity")
		ent := source.Str(entNode)
		if kind := source.Str(source.Child(pg, "kind")); kind != "" && kind != "content" && source.Child(pg, "blocks") != nil {
			c.add(source.Key(pg, "blocks"), source.Pointer(append(base, "blocks")...), RulePage, "%s is a %s, and blocks are what a content page shows; leave them out", name, kind)
		}
		if kind := source.Str(source.Child(pg, "kind")); kind == "task" {
			c.checkTaskPage(d, name, pg)
		} else if kind == "content" {
			c.checkContentPage(d, name, pg)
		} else if kind == "custom" {
			c.checkCustomPage(d, name, pg)
		} else if isCross(ent) {
			// A list of another specification: its fields are checked
			// with the reference.
		} else if ent != "" && d.entities[ent] == nil {
			c.add(entNode, source.Pointer(append(base, "entity")...), RuleRefType, "%s is not an entity of the specification%s", ent, suggest(ent, d.entities))
		} else if ent != "" {
			fields := fieldsOf(d.entities[ent])
			c.checkFieldList(source.Child(pg, "columns"), append(base, "columns"), fields, ent, "a column")
			c.checkFieldList(source.Child(pg, "fields"), append(base, "fields"), fields, ent, "shown on this page")
			for i, sec := range source.Items(source.Child(pg, "sections")) {
				c.checkFieldList(source.Child(sec, "fields"), append(base, "sections", fmt.Sprint(i), "fields"), fields, ent, "shown on this page")
			}
			c.checkFieldList(source.Child(pg, "filters"), append(base, "filters"), fields, ent, "a filter")
		}
		for _, key := range []string{"source", "submit"} {
			n := source.Child(pg, key)
			if id := source.Str(n); id != "" && !isCross(id) && d.operations[id].node == nil {
				c.add(n, source.Pointer(append(base, key)...), RuleOperation, "%s is not an operationId of the specification%s", id, suggest(id, opNames))
			}
		}
		for i, a := range source.Items(source.Child(pg, "actions")) {
			tn := source.Child(a, "target")
			t := source.Str(tn)
			ptr := source.Pointer(append(base, "actions", fmt.Sprint(i), "target")...)
			switch source.Str(source.Child(a, "kind")) {
			case "navigate":
				if t != "" && d.pages[t] == nil {
					c.add(tn, ptr, RulePage, "%s is not a page of the specification%s", t, suggest(t, d.pages))
				}
			case "operation":
				if t != "" && d.operations[t].node == nil {
					c.add(tn, ptr, RuleOperation, "%s is not an operationId of the specification%s", t, suggest(t, opNames))
				}
			}
		}
	}
}

// checkEnabledBy checks that an operation, command or page served only
// when a setting is on names a boolean setting of configuration.
func (c *checker) checkEnabledBy(d *design) {
	check := func(n *yaml.Node, ptr string) {
		name := source.Str(n)
		if n == nil || name == "" {
			return
		}
		setting := d.settings[name]
		if setting == nil {
			c.add(n, ptr, RuleSetting, "%s is not a setting of the specification's configuration%s", name, suggest(name, d.settings))
			return
		}
		if t := source.Child(source.Child(setting, "schema"), "type"); source.Str(t) != "boolean" {
			c.add(n, ptr, RuleSetting, "%s is not a boolean setting, so it cannot switch this on or off; name a setting whose schema is type: boolean", name)
		}
	}
	closed := func(n *yaml.Node, ptr, who string) {
		if source.Str(source.Child(n, "permission")) == permissionNobody && source.Child(n, "enabledBy") != nil {
			c.add(source.Child(n, "enabledBy"), ptr, RuleSetting, "%s is closed with permission nobody, so %s would switch on nothing; remove enabledBy, or give it a permission a role grants", who, source.Str(source.Child(n, "enabledBy")))
		}
	}
	for _, o := range d.opList {
		check(source.Child(o.node, "enabledBy"), o.pointer("enabledBy"))
		closed(o.node, o.pointer("enabledBy"), "operation "+o.id)
	}
	for name, cmd := range d.commands {
		check(source.Child(cmd, "enabledBy"), source.Pointer("commands", name, "enabledBy"))
		closed(cmd, source.Pointer("commands", name, "enabledBy"), "command "+name)
	}
	for name, pg := range d.pages {
		check(source.Child(pg, "enabledBy"), source.Pointer("pages", name, "enabledBy"))
	}
}

// checkDecisions checks the names a decision gives: who decided is a
// stakeholder, whatever the decision's status, and the decisions it links to
// exist.
func (c *checker) checkDecisions(d *design) {
	for id, dec := range d.decisions {
		if by := source.Child(dec, "decidedBy"); by != nil && by.Value != "" && d.stakeholders[by.Value] == nil {
			c.add(by, source.Pointer("decisions", id, "decidedBy"), RuleStakeholder, "%s is not a stakeholder of the specification%s", by.Value, suggest(by.Value, d.stakeholders))
		}
		if s := source.Child(dec, "supersededBy"); s != nil && d.decisions[s.Value] == nil {
			c.add(s, source.Pointer("decisions", id, "supersededBy"), RuleDecision, "%s is not a decision of the specification%s", s.Value, suggest(s.Value, d.decisions))
		}
	}
	c.checkDecisionChain(source.Child(d.root, "decisions"), d.decisions)
}

// checkDecisionChain checks the restsOn links of the decisions under
// decisions against known, the decisions a link may name (ADR-188): a link
// to a decision that is not there is an error at the entry; a chain of
// links that comes back to its own decision is an error at the entry that
// closes it, naming the chain in the order the links are written; and a
// link from a decision that is not itself superseded to a superseded one
// is a warning naming the successor, unless the linking decision is that
// successor. A superseded decision's links were true when it held and a
// record is never edited, so they warn nothing.
func (c *checker) checkDecisionChain(decisions *yaml.Node, known map[string]*yaml.Node) {
	for _, p := range source.Pairs(decisions) {
		id, dec := p.Key.Value, p.Value
		superseded := source.Str(source.Child(dec, "status")) == "superseded"
		for i, link := range source.Items(source.Child(dec, "restsOn")) {
			ptr := source.Pointer("decisions", id, "restsOn", fmt.Sprint(i))
			target := known[link.Value]
			if target == nil {
				c.add(link, ptr, RuleDecision, "%s is not a decision of the specification%s", link.Value, suggest(link.Value, known))
				continue
			}
			if chain := restsChain(link.Value, id, known, map[string]bool{}); chain != nil {
				c.add(link, ptr, RuleDecisionCycle, "%s; a decision rests on earlier decisions only, so take one link out", chainText(id, chain))
				continue
			}
			if !superseded && source.Str(source.Child(target, "status")) == "superseded" {
				if by := source.Str(source.Child(target, "supersededBy")); by != "" && by != id {
					c.warn(link, ptr, RuleDecisionSuperseded, "%s is superseded by %s, so this decision rests on what no longer holds; supersede it with a decision that rests on %s", link.Value, by, by)
				}
			}
		}
	}
}

// restsChain is the chain of restsOn links from one decision back to
// another, the decisions on it from the first to the last in the order
// the links are written, or nil when there is none; seen keeps the walk
// out of a cycle that does not reach the last.
func restsChain(from, to string, known map[string]*yaml.Node, seen map[string]bool) []string {
	if from == to {
		return []string{to}
	}
	if seen[from] || known[from] == nil {
		return nil
	}
	seen[from] = true
	for _, link := range source.Items(source.Child(known[from], "restsOn")) {
		if rest := restsChain(link.Value, to, known, seen); rest != nil {
			return append([]string{from}, rest...)
		}
	}
	return nil
}

// chainText says how a decision's chain of restsOn links comes back to it.
func chainText(id string, chain []string) string {
	if len(chain) == 1 {
		return id + " rests on itself"
	}
	return id + " rests on " + strings.Join(chain, ", which rests on ") + ", so the chain comes back to " + id
}

// checkAccess is the fail-closed rule: every permission used is declared,
// and every declared permission is granted by a role, or implied by one a
// role grants, or is public.
func (c *checker) checkAccess(d *design) {
	use := func(n *yaml.Node, ptr string, who string) {
		p := source.Str(n)
		if p != "" && d.permissions[p] == nil && !isCross(p) {
			c.add(n, ptr, RulePermissionUndeclared, "%s needs permission %s, which is not declared; add it under permissions%s", who, p, strings.Replace(suggest(p, d.permissions), "; there are none in the specification", "", 1))
		}
	}
	for _, o := range d.opList {
		use(source.Child(o.node, "permission"), o.pointer("permission"), "operation "+o.id)
	}
	for name, cmd := range d.commands {
		use(source.Child(cmd, "permission"), source.Pointer("commands", name, "permission"), "command "+name)
	}
	for _, r := range source.Pairs(source.Child(d.root, "routes")) {
		use(source.Child(r.Value, "permission"), source.Pointer("routes", r.Key.Value, "permission"), "route "+r.Key.Value)
	}
	for name, pg := range d.pages {
		use(source.Child(pg, "permission"), source.Pointer("pages", name, "permission"), "page "+name)
		for _, f := range source.Pairs(source.Child(pg, "fieldConditions")) {
			for _, k := range []string{"readOnlyUnless", "hiddenUnless"} {
				use(source.Child(f.Value, k), source.Pointer("pages", name, "fieldConditions", f.Key.Value, k), "field "+f.Key.Value+" of page "+name)
			}
		}
		for i, a := range source.Items(source.Child(pg, "actions")) {
			use(source.Child(a, "permission"), source.Pointer("pages", name, "actions", fmt.Sprint(i), "permission"), "an action of page "+name)
		}
	}
	for _, w := range source.Pairs(source.Child(d.root, "workflows")) {
		for _, v := range workflowVariants(w) {
			for i, st := range source.Items(source.Child(v.node, "steps")) {
				use(source.Child(st, "permission"), source.Pointer(append(append([]string{}, v.base...), "steps", fmt.Sprint(i), "permission")...), v.label)
			}
		}
	}
	for name, r := range d.roles {
		for i, p := range source.Items(source.Child(r, "permissions")) {
			if p.Value == permissionNobody {
				c.add(p, source.Pointer("roles", name, "permissions", fmt.Sprint(i)), RuleReservedName, "nobody is the reserved permission of a route closed on purpose, which no role grants; remove it from role %s", name)
				continue
			}
			if p.Value == permissionSignedIn {
				c.add(p, source.Pointer("roles", name, "permissions", fmt.Sprint(i)), RuleReservedName, "signedIn is the reserved permission every caller holds once signed in, which no role grants; remove it from role %s", name)
				continue
			}
			use(p, source.Pointer("roles", name, "permissions", fmt.Sprint(i)), "role "+name)
		}
	}
	// A permission no role here grants may be granted by a role of the
	// identity module; while that module is not given, it is counted as an
	// unresolved reference (ADR-107).
	granted := d.grantedHere()
	rv := newResolver(d, c.given)
	for _, p := range source.Pairs(source.Child(d.root, "permissions")) {
		if p.Key.Value == permissionPublic || p.Key.Value == permissionNobody || p.Key.Value == permissionSignedIn || granted[p.Key.Value] {
			continue
		}
		switch ok, waits, identity := rv.identityGrant(p.Key.Value); {
		case ok || waits != "":
		case identity != "":
			c.add(p.Key, source.Pointer("permissions", p.Key.Value), RulePermissionUngranted,
				"no role grants %s, here or in %s, so nobody can use what it guards; add it to a role of %s through its dependency on this module, or use public if it is meant for everyone", p.Key.Value, identity, identity)
		default:
			c.add(p.Key, source.Pointer("permissions", p.Key.Value), RulePermissionUngranted,
				"no role grants %s, so nobody can use what it guards; add it to a role, or use public if it is meant for everyone", p.Key.Value)
		}
	}
}

// stackSpecificKey in the design schema, the same pattern.
var stackKeyPattern = regexp.MustCompile(`^x-(oapi-codegen|ogen|openapi-generator|codegen|protoc|grpc|go|java|kotlin|python|typescript|javascript|rust|swift|dotnet|csharp|php|ruby|framework|router|middleware|cli-library|server|servers|host|port|deploy|deployment|environment)(-|$)`)

func (c *checker) checkBoundaryDesign() {
	walk(c.root, nil, func(n *yaml.Node, path []string) {
		for _, p := range source.Pairs(n) {
			if stackKeyPattern.MatchString(p.Key.Value) {
				c.add(p.Key, source.Pointer(append(path, p.Key.Value)...), RuleStackKey,
					"%s belongs to one implementation, not to the design; move it to the implementation file (%s), under mappings or generators", p.Key.Value, "*"+ImplementationSuffix)
			}
		}
	})
}
