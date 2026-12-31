// Package gensql writes the SQL migrations of a specification: the logic
// of the specarch-gen-sql plug-in. Every column type comes from the
// type-rendering idiom for the target's dialect, so PostgreSQL, SQL Server,
// Oracle and MariaDB are four renderings of one design, and a field no row
// renders fails generation. Migrations are new files only: the first run
// writes the whole schema and a snapshot of it beside the migration.
package gensql

import (
	"bytes"
	"encoding/json"
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"

	"go.yaml.in/yaml/v3"

	"github.com/SpecArch/specarch/internal/mark"
	"github.com/SpecArch/specarch/internal/ownership"

	"github.com/SpecArch/specarch/internal/expr"
	"github.com/SpecArch/specarch/internal/typerows"
	"github.com/SpecArch/specarch/internal/xref"
)

// Request is what specarch writes on a plug-in's standard input.
type Request struct {
	Specarch string `json:"specarch"`
	// Digest is the specification's digest, as the approval record keeps
	// it, so every generated file names the specification it came from
	// and a remark from acceptance can name the build (ADR-083).
	Digest          string           `json:"digest"`
	Target          string           `json:"target"`
	Root            string           `json:"root"`
	Specification   map[string]any   `json:"specification"`
	Implementations []Implementation `json:"implementations"`
	Output          string           `json:"output"`
	Existing        []File           `json:"existing"`
	// Draft is the notice a draft carries, or "" for the approved output.
	Draft string `json:"draft"`
	// Problems are the problems to mark, in the order of the problems file.
	Problems []mark.Problem `json:"problems"`
	// Dependencies are the specifications of the estate the dependencies
	// name, whose elements a field may be typed by (ADR-184).
	Dependencies map[string]xref.Dependency `json:"dependencies,omitempty"`
	// Modules are the specifications of the estate the dependencies reach
	// through their own dependencies and this one does not name, by
	// info.name, so what an imported element names resolves (ADR-185).
	Modules map[string]xref.Dependency `json:"modules,omitempty"`
}

// Implementation is one implementation file in the request.
type Implementation struct {
	File     string         `json:"file"`
	Content  map[string]any `json:"content"`
	Settings map[string]any `json:"settings,omitempty"`
	Idioms   []Idiom        `json:"idioms"`
}

// Idiom is one idiom an implementation file uses.
type Idiom struct {
	Name     string         `json:"name"`
	Version  string         `json:"version"`
	As       string         `json:"as"`
	Content  map[string]any `json:"content,omitempty"`
	Override map[string]any `json:"override,omitempty"`
}

// File is one file in the output folder, or one the plug-in answers with.
type File struct {
	Path    string `json:"path"`
	Content string `json:"content"`
}

// Diagnostic is one problem the plug-in reports, in the validator's fields.
type Diagnostic struct {
	File     string `json:"file"`
	Line     int    `json:"line"`
	Severity string `json:"severity"`
	Path     string `json:"path"`
	Rule     string `json:"rule"`
	Message  string `json:"message"`
}

// Response is what the plug-in writes on its standard output.
type Response struct {
	Files       []File       `json:"files"`
	Diagnostics []Diagnostic `json:"diagnostics"`
}

// SnapshotName is the snapshot of the schema as it stood after the last
// migration, kept beside the migrations.
const SnapshotName = "snapshot.yaml"

// Decode reads a request, keeping numbers as their text.
func Decode(data []byte) (*Request, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	var r Request
	if err := dec.Decode(&r); err != nil {
		return nil, err
	}
	return &r, nil
}

// Dialects are the SQL dialects the type-rendering idiom renders.
var Dialects = map[string]bool{"postgresql": true, "sqlserver": true, "oracle": true, "mariadb": true}

type gen struct {
	warnings          []Diagnostic // what a dialect cannot write, reported and written around
	spec              map[string]any
	impl              Implementation
	owned             ownership.Owned // elements another stakeholder owns, which get no statement
	dialect           string
	idioms            map[string]Idiom
	diags             []Diagnostic
	root              string
	rows              []typerows.Row
	defaults          map[string]string
	version           string // of type-rendering
	previous          string // the type-rendering version of the last migration's snapshot, while diffing
	previousEnumCheck string // the enum check that snapshot records
	// previousHasEnumCheck tells an empty recorded check from no record.
	previousHasEnumCheck bool
	// previousKeptText says that the last migration wrote each text so that
	// the engine reads every letter of it (textRecords).
	previousKeptText bool
	// bytePairs says that a letter outside the basic plane counts as two in
	// the width of a column, and previousBytePairs that it did so in the last
	// migration.
	bytePairs, previousBytePairs bool
	// previousPairText says that the last migration gave each text column
	// the byte-pairs that its maxLength can take, and asBefore that a type is
	// rendered as that migration wrote it (textwidth.go).
	previousPairText, asBefore bool
	// plainText writes each text as an older generator did, whose text may
	// have lost letters.
	plainText bool
	// bareNames writes each name without quotes, as an older generator did.
	bareNames bool
	// widened are the columns that the expand file makes wider on SQL Server,
	// by entity and field.
	widened map[string]map[string]bool
	// contractColumns are the fields of the entity that is compared whose
	// column the contract file makes narrower or NOT NULL (readers.go).
	contractColumns map[string]bool
	// olderText says that this migration makes a column wider only since the
	// last one counted its characters.
	olderText bool
	// previousConstraints are the constraints of the entity that is compared,
	// in the last migration.
	previousConstraints map[string]any
	// previousValueChecks are the checks that snapshot records of the enums
	// whose row has no check of the values, by the pointer of the field.
	previousValueChecks map[string]any
	// previousDefaults are the records in that snapshot that each default of a
	// format is a literal of its column (defaultRecord).
	previousDefaults map[string]bool
	original         map[string]any // the entities as the design writes them, before their value objects are written out
	problems         []mark.Problem
	placed           map[string][]mark.Problem // the problems marked at each table, column and view, by pointer
}

// Generate writes the migrations of a request.
func Generate(r *Request) Response {
	g, failed := prepare(r)
	if failed != nil {
		return *failed
	}
	resp := g.generate(r)
	resp.Diagnostics = append(append([]Diagnostic{}, g.warnings...), resp.Diagnostics...)
	return resp
}

func (g *gen) generate(r *Request) Response {

	tables := g.tables()
	if len(g.diags) > 0 {
		return Response{Files: []File{}, Diagnostics: g.diags}
	}
	snapshot := g.snapshot()
	var previous string
	var last int
	migration := regexp.MustCompile(`^([0-9]{4})_[a-z]+\.sql$`)
	for _, f := range r.Existing {
		if f.Path == SnapshotName {
			previous = f.Content
		}
		if m := migration.FindStringSubmatch(f.Path); m != nil {
			n, _ := strconv.Atoi(m[1])
			last = max(last, n)
			// A migration is written once and applied in order, so one a
			// draft wrote would ship as part of the approved schema.
			if r.Draft == "" && draftMigration(f.Content) {
				return g.fail("/", "%s was written by a draft, and the specification is approved now; a draft's migrations are not the approved schema, so start a new folder for the approved one", f.Path)
			}
		}
	}
	switch {
	case previous == snapshot:
		return Response{Files: []File{{Path: SnapshotName, Content: snapshot}}, Diagnostics: []Diagnostic{}}
	case previous == "" && last > 0:
		return g.fail("/", "the output folder holds migrations up to %04d but no %s, so what they built cannot be known; restore the snapshot, or start a new folder", last, SnapshotName)
	case previous != "":
		return g.next(r, previous, last, snapshot)
	}
	var b strings.Builder
	for _, stmt := range g.createNamespaces(g.namespaces(), nil) {
		b.WriteString("\n" + stmt + "\n")
	}
	var fks, elsewhere []string
	for _, t := range tables {
		b.WriteString("\n")
		b.WriteString(t.create(g.dialect))
		fks = append(fks, t.foreignKeys...)
		elsewhere = append(elsewhere, t.elsewhere...)
	}
	for _, fk := range fks {
		b.WriteString("\n" + fk + ";\n")
	}
	if len(elsewhere) > 0 {
		b.WriteString("\n" + strings.Join(elsewhere, "\n") + "\n")
	}
	views := g.createViews()
	if len(g.diags) > 0 {
		return Response{Files: []File{}, Diagnostics: g.diags}
	}
	for _, v := range views {
		b.WriteString("\n" + v + ";\n")
	}
	return Response{Files: []File{{Path: "0001_expand.sql", Content: g.header(r) + ReadBackslashes(g.dialect, b.String())}, {Path: SnapshotName, Content: snapshot}}, Diagnostics: []Diagnostic{}}
}

// prepare reads the target's dialect and idioms and writes out the value
// objects, or answers why nothing can be written.
func prepare(r *Request) (*gen, *Response) {
	g := &gen{spec: r.Specification, root: r.Root, idioms: map[string]Idiom{}}
	// A field typed by another module's schema takes its columns from a
	// copy of it, as from a schema of this specification (ADR-184).
	var imports []xref.Problem
	g.spec, imports = xref.Import(r.Specification, r.Dependencies, r.Modules)
	for _, p := range imports {
		g.diags = append(g.diags, Diagnostic{File: g.root, Line: 1, Severity: "error", Path: p.Path, Rule: "reference", Message: p.Message})
	}
	for _, impl := range r.Implementations {
		if t, ok := obj(obj0(impl.Content["targets"])[r.Target]); ok || len(r.Implementations) == 1 {
			g.impl = impl
			g.dialect = text(t["dialect"])
			break
		}
	}
	if g.dialect == "" {
		g.dialect = "postgresql"
	}
	g.bytePairs = g.dialect == "sqlserver"
	g.owned = ownership.Of(g.impl.Content)
	if !Dialects[g.dialect] {
		return nil, g.failed("/", "%s is not a SQL dialect specarch-gen-sql writes; it writes postgresql, sqlserver, oracle and mariadb", g.dialect)
	}
	for _, i := range g.impl.Idioms {
		g.idioms[i.Name] = i
	}
	tr, ok := g.idioms["type-rendering"]
	if !ok || tr.As == "excluded" || tr.Content == nil {
		return nil, g.failed("/", "the implementation file excludes the type-rendering idiom, so there is nothing to render a column type through; keep it, or override it")
	}
	g.version = tr.Version
	g.rows = typerows.RowsOf(list(g.rendering("type-rendering", "types", g.dialect)["rows"]))
	if len(g.rows) == 0 {
		return nil, g.failed("/", "type-rendering %s has no %s rows; add them in an override of its types part", g.version, g.dialect)
	}
	g.defaults = names(g.rendering("type-rendering", "defaults", g.dialect))
	g.place(r)
	g.flattenValueObjects()
	return g, nil
}

// header is the first line of every migration.
func (g *gen) header(r *Request) string {
	info := obj0(g.spec["info"])
	h := fmt.Sprintf("-- Generated by specarch-gen-sql from %s, version %s; meta-model %s; digest %s; %s through type-rendering %s. Do not edit this file: a change to the schema is a new migration.\n", relRoot(r.Root, r.Output), text(info["version"]), r.Specarch, r.Digest, g.dialect, g.version)
	if r.Draft != "" {
		h += "-- " + r.Draft + "\n"
	}
	return h + g.marks(mark.File, "")
}

// next writes the migrations of what changed since the snapshot: an expand
// file, and a contract file when the target's settings allow destructive
// steps.
func (g *gen) next(r *Request, previous string, last int, snapshot string) Response {
	s := g.diff(previous)
	if len(g.diags) > 0 || s == nil {
		return Response{Files: []File{}, Diagnostics: g.diags}
	}
	if len(s.contract) > 0 && g.impl.Settings["destructive"] != true {
		for _, what := range s.destructive {
			g.problem("/", "the change would %s, which can lose data; set destructive: true in the sql target's settings for the run that writes it in a contract migration of its own, then take the setting out", what)
		}
		return Response{Files: []File{}, Diagnostics: g.diags}
	}
	files := []File{}
	write := func(kind string, stmts []string) {
		if len(stmts) == 0 {
			return
		}
		last++
		var b strings.Builder
		for _, stmt := range stmts {
			if strings.HasPrefix(stmt, "-- ") && !strings.Contains(stmt, "\n") {
				b.WriteString("\n" + stmt + "\n") // a comment on its own is no statement
				continue
			}
			b.WriteString("\n" + stmt + ";\n")
		}
		files = append(files, File{Path: fmt.Sprintf("%04d_%s.sql", last, kind), Content: g.header(r) + ReadBackslashes(g.dialect, b.String())})
	}
	write("expand", s.expand)
	write("contract", s.contract)
	files = append(files, File{Path: SnapshotName, Content: snapshot})
	return Response{Files: files, Diagnostics: []Diagnostic{}}
}

func (g *gen) failed(path, format string, args ...any) *Response {
	r := g.fail(path, format, args...)
	return &r
}

func (g *gen) fail(path, format string, args ...any) Response {
	g.problem(path, format, args...)
	return Response{Files: []File{}, Diagnostics: g.diags}
}

func (g *gen) problem(path, format string, args ...any) {
	g.diags = append(g.diags, Diagnostic{File: g.root, Line: 1, Severity: "error", Path: path, Rule: "generator", Message: fmt.Sprintf(format, args...)})
}

// warn reports what the dialect cannot write and the migration goes on
// without; the entry is marked in the migration too.
func (g *gen) warn(path, format string, args ...any) {
	d := Diagnostic{File: g.root, Line: 1, Severity: "warning", Path: path, Rule: "generator", Message: fmt.Sprintf(format, args...)}
	for _, w := range g.warnings {
		if w == d {
			return // a table is rendered more than once on the way to a migration
		}
	}
	g.warnings = append(g.warnings, d)
}

// rendering is one part of an idiom for one stack, by the lookup order:
// the override's part for the stack, the shipped part for the stack, the
// shipped part under any.
func (g *gen) rendering(idiom, part, stack string) map[string]any {
	i, ok := g.idioms[idiom]
	if !ok || i.As == "excluded" {
		return nil
	}
	if i.Override != nil {
		ov := obj0(i.Override["overrides"])
		replaces := ov["whole"] == true
		for _, p := range list(ov["parts"]) {
			replaces = replaces || text(p) == part
		}
		if r, ok := obj(obj0(obj0(obj0(i.Override["parts"])[part])["stack"])[stack]); replaces && ok {
			return r
		}
	}
	stacks := obj0(obj0(obj0(i.Content["parts"])[part])["stack"])
	if r, ok := obj(stacks[stack]); ok {
		return r
	}
	r, _ := obj(stacks["any"])
	return r
}

func names(r map[string]any) map[string]string {
	out := map[string]string{}
	for k, v := range obj0(r["names"]) {
		out[k] = text(v)
	}
	return out
}

// overridden reports whether an override of the project gives a part of an
// idiom for a stack, in place of the shipped one.
func (g *gen) overridden(idiom, part, stack string) bool {
	i, ok := g.idioms[idiom]
	if !ok || i.Override == nil {
		return false
	}
	ov := obj0(i.Override["overrides"])
	replaces := ov["whole"] == true
	for _, p := range list(ov["parts"]) {
		replaces = replaces || text(p) == part
	}
	_, ok = obj(obj0(obj0(obj0(i.Override["parts"])[part])["stack"])[stack])
	return replaces && ok
}

// hasEnumColumn reports whether a field of an entity is an enum.
func (g *gen) hasEnumColumn() bool {
	for _, e := range obj0(g.spec["entities"]) {
		for _, f := range obj0(obj0(e)["properties"]) {
			if len(g.enumValues(obj0(f))) > 0 {
				return true
			}
		}
	}
	return false
}

// snapshot is the part of the specification the schema is made from, with
// the dialect and the type-rendering version, as YAML with sorted keys.
func (g *gen) snapshot() string {
	entities := map[string]any{}
	for name, e := range obj0(g.spec["entities"]) {
		entities[name] = keep(obj0(e), entityKeys)
	}
	enums := map[string]any{}
	for name, e := range obj0(g.spec["enums"]) {
		enums[name] = keep(obj0(e), map[string]any{"type": true, "enum": true})
	}
	s := map[string]any{"dialect": g.dialect, "typeRendering": g.version, "entities": entities, "enums": enums, "mappings": tableMappings(g.impl)}
	if recordsEnumCheck(g.dialect) && g.hasEnumColumn() {
		s["enumCheck"] = g.enumCheckPattern() // the check that the tables have
	}
	if key := textRecords[g.dialect]; key != "" && g.entitiesHoldSpecialText(entities) {
		s[key] = true // only when there is such text, so a schema without any keeps its snapshot
	}
	for _, e := range entities {
		if g.bytePairs && g.holdsWideEnum(obj0(e)) {
			s["bytePairWidth"] = true // only when there is such an enum, so a schema without any keeps its snapshot
		}
	}
	if g.holdsPairText(entities) {
		s["bytePairText"] = true // only when there is such a column, so a schema without any keeps its snapshot
	}
	if checks := g.valueChecks(); len(checks) > 0 {
		s["valueChecks"] = checks // only when there is such an enum, so a schema without any keeps its snapshot
	}
	for key := range g.defaultRecords() {
		s[key] = true // only when there is such a default, so a schema without any keeps its snapshot
	}
	if views := obj0(g.spec["views"]); len(views) > 0 {
		kept := map[string]any{}
		for name, v := range views {
			kept[name] = keep(obj0(v), viewKeys)
		}
		s["views"] = kept // only when there are views, so a schema without any keeps its snapshot
	}
	// The owned entities and views keep their shape above, so taking one
	// back starts from it, and are listed here, so the next migration
	// neither alters nor drops them; only when there are any, so a schema
	// without any keeps its snapshot.
	owned := map[string]any{}
	for _, section := range []string{"entities", "views"} {
		for name := range obj0(g.spec[section]) {
			if ptr := ownership.Entity(section, name); g.owned.Covers(ptr) {
				owned[ptr] = true
			}
		}
	}
	if len(owned) > 0 {
		s["owned"] = sortedKeys(owned)
	}
	// The plain indexes of each table, only when there are any, so a
	// schema without any keeps its snapshot.
	indexes := map[string]any{}
	for name, e := range obj0(g.spec["entities"]) {
		if g.owned.Covers(ownership.Entity("entities", name)) {
			continue
		}
		if ixs := g.plainIndexes(name, g.tableName(name), obj0(obj0(e)["properties"])); len(ixs) > 0 {
			var kept []any
			for _, ix := range ixs {
				kept = append(kept, map[string]any{"name": ix.Name, "columns": ix.Columns})
			}
			indexes["#/entities/"+name] = kept
		}
	}
	if len(indexes) > 0 {
		s["indexes"] = indexes
	}
	// The row security policies of each table, only when there are any,
	// so a schema without any keeps its snapshot.
	if rows := g.snapshotRows(); len(rows) > 0 {
		s["rows"] = rows
	}
	var b bytes.Buffer
	enc := yaml.NewEncoder(&b)
	enc.SetIndent(2)
	if err := enc.Encode(plainValues(s)); err != nil {
		return ""
	}
	return "# The schema as it stood after the last migration, written by specarch-gen-sql. Do not edit this file.\n" + b.String()
}

// fieldKeys are the keys of a field the schema is made from; true keeps a
// key's value whole, a map keeps the listed keys of each entry.
var fieldKeys = map[string]any{"$ref": true, "type": true, "format": true, "enum": true, "maxLength": true,
	"precision": true, "scale": true, "default": true, "generatedDefault": true, "atRest": true, "lookup": true, "items": true, "storage": true}

var entityKeys = map[string]any{
	"namespace": true, "required": true, "primaryKey": true, "audited": true, "deletion": true,
	"properties":  fieldKeys,
	"relations":   map[string]any{"target": true, "kind": true, "via": true, "onDelete": true},
	"constraints": map[string]any{"kind": true, "fields": true, "expression": true, "where": true},
}

// keep is a value with only the listed keys; a key listed with a map
// keeps that map's keys of each of its entries, and items lists of fields.
func keep(v map[string]any, keys map[string]any) map[string]any {
	out := map[string]any{}
	for k, val := range v {
		switch want := keys[k].(type) {
		case bool:
			if k == "items" {
				out[k] = keep(obj0(val), fieldKeys)
			} else {
				out[k] = val
			}
		case map[string]any:
			entries := map[string]any{}
			for name, e := range obj0(val) {
				entries[name] = keep(obj0(e), want)
			}
			out[k] = entries
		}
	}
	return out
}

// plainValues turns json.Number into a YAML-friendly form.
func plainValues(v any) any {
	switch x := v.(type) {
	case map[string]any:
		m := map[string]any{}
		for k, val := range x {
			m[k] = plainValues(val)
		}
		return m
	case []any:
		out := make([]any, len(x))
		for i, val := range x {
			out[i] = plainValues(val)
		}
		return out
	case json.Number:
		if i, err := x.Int64(); err == nil {
			return i
		}
		if u, err := strconv.ParseUint(x.String(), 10, 64); err == nil {
			return u // a float64 would lose the last digits
		}
		f, _ := x.Float64()
		return f
	}
	return v
}

func tableMappings(impl Implementation) map[string]any {
	out := map[string]any{}
	for k, v := range obj0(impl.Content["mappings"]) {
		if strings.HasPrefix(k, "#/entities/") || strings.HasPrefix(k, "#/views/") {
			out[k] = text(obj0(v)["target"])
		}
	}
	return out
}

// table is one table to create.
type table struct {
	tableRef
	marks       string         // the marks above the statement
	columnMarks map[int]string // the marks above a column, by its index in columns
	columns     []string
	constraints []string
	indexes     []string // statements after the table, such as a filtered unique index
	policies    []string // statements after the indexes: row security and its policies, or a comment where the dialect has none
	foreignKeys []string // statements after every table
	elsewhere   []string // comments after every table: a column that keeps another specification's key
	schema      []Column // the columns, for a generator that writes against the table
	keys        Keys     // the keys, constraints and indexes, for a comparison with a database
}

func (t table) create(dialect string) string {
	var b strings.Builder
	b.WriteString(t.marks)
	fmt.Fprintf(&b, "CREATE TABLE %s (\n", t.sql(dialect))
	lines := append(append([]string{}, t.columns...), t.constraints...)
	for i, l := range lines {
		b.WriteString(t.columnMarks[i])
		b.WriteString("    " + l)
		if i < len(lines)-1 {
			b.WriteString(",")
		}
		b.WriteString("\n")
	}
	b.WriteString(");\n")
	for _, ix := range t.indexes {
		b.WriteString(ix + ";\n")
	}
	for _, p := range t.policies {
		if strings.HasPrefix(p, "-- ") {
			b.WriteString(p + "\n")
		} else {
			b.WriteString(p + ";\n")
		}
	}
	return b.String()
}

// column is what a field becomes.
type column struct {
	name, hash string // hash is the companion of an encrypted field looked up by hash
	nullable   bool
}

// tables renders every entity as a table, in name order.
func (g *gen) tables() []table {
	entities := obj0(g.spec["entities"])
	var out []table
	for _, name := range sortedKeys(entities) {
		if g.owned.Covers(ownership.Entity("entities", name)) {
			continue
		}
		t := g.table(name, obj0(entities[name]))
		g.checkMappedSchema(name, t.tableRef)
		g.checkNames(name, t)
		out = append(out, t)
	}
	return out
}

func (g *gen) table(entity string, e map[string]any) table {
	t := table{tableRef: g.tableOf(entity), columnMarks: map[int]string{}}
	at := "/entities/" + entity
	g.checkNamespace(entity, t.tableRef)
	t.marks = "-- specarch: #/entities/" + mark.Escape(entity) + "\n" + g.marks("/entities/"+mark.Escape(entity), "")
	marked := map[string]bool{}
	props := obj0(e["properties"])
	required := map[string]bool{}
	for _, r := range list(e["required"]) {
		required[text(r)] = true
	}
	pk := texts(list(e["primaryKey"]))
	order := append([]string{}, pk...)
	inPK := map[string]bool{}
	for _, p := range pk {
		inPK[p] = true
	}
	for _, f := range sortedKeys(props) {
		if !inPK[f] {
			order = append(order, f)
		}
	}
	cols := map[string]column{}
	for _, f := range order {
		field := obj0(props[f])
		if field == nil {
			continue
		}
		fc, ok := g.fieldColumn(t.name, at, f, field, required[f], inPK[f])
		if !ok {
			continue
		}
		cols[f] = fc.column
		if p := g.fieldOf(entity, f); p != "" && !marked[p] && len(fc.lines) > 0 {
			marked[p] = true
			t.columnMarks[len(t.columns)] = "    -- specarch: #/entities/" + mark.Escape(entity) + "/properties/" + mark.Escape(p) + "\n" + g.marks("/entities/"+mark.Escape(entity)+"/properties/"+mark.Escape(p), "    ")
		}
		t.columns = append(t.columns, fc.lines...)
		from := g.fieldOf(entity, f)
		readOnly := obj0(obj0(obj0(g.originalEntities()[entity])["properties"])[from])["readOnly"] == true
		t.schema = append(t.schema, Column{Name: fc.name, Type: fc.typ, Nullable: fc.nullable, Field: from, Key: inPK[f], ReadOnly: readOnly, Generated: text(field["generatedDefault"]) != "", GeneratedDefault: text(field["generatedDefault"]), Format: text(field["format"]), Definition: field, Values: g.enumValues(field), Literals: fc.literals})
		if fc.hash != "" {
			t.schema = append(t.schema, Column{Name: fc.hash, Type: names(g.rendering("encrypted-column", "column", g.dialect))["hash"], Nullable: fc.nullable, Field: from, ReadOnly: readOnly, Role: RoleHash, Definition: field})
		}
		if fc.check != "" {
			t.constraints = append(t.constraints, fc.check)
			t.keys.Checks = append(t.keys.Checks, Check{Name: fc.checkName, Expression: fc.checkExpression, Field: from})
		}
	}
	if e["audited"] == true {
		audit := names(g.rendering("audit-fields", "columns", "any"))
		for _, a := range []struct{ key, format string }{{"createdAt", "date-time"}, {"createdBy", ""}, {"createdByName", ""}, {"lastModifiedAt", "date-time"}, {"lastModifiedBy", ""}, {"lastModifiedByName", ""}} {
			name := audit[a.key]
			if name == "" {
				continue
			}
			field := auditText
			if a.format != "" {
				field = map[string]any{"type": "string", "format": a.format}
			}
			typ, _, _ := g.render(field, name)
			t.columns = append(t.columns, g.columnLine(name, typ, "", false))
			role := RoleCreated
			if strings.HasPrefix(a.key, "lastModified") {
				role = RoleModified
			}
			t.schema = append(t.schema, Column{Name: name, Type: typ, Format: a.format, Role: role, Definition: field})
		}
	}
	if text(e["deletion"]) == "soft" {
		name := names(g.rendering("soft-delete", "column", "any"))["deleted"]
		field := map[string]any{"type": "boolean"}
		typ, check, _ := g.render(field, name)
		t.columns = append(t.columns, g.columnLine(name, typ, g.defaults["false"], false))
		t.schema = append(t.schema, Column{Name: name, Type: typ, Role: RoleDeleted, Definition: field})
		if check != "" {
			ck := checkName(t.name, name)
			t.constraints = append(t.constraints, fmt.Sprintf("CONSTRAINT %s CHECK (%s)", ck, check))
			t.keys.Checks = append(t.keys.Checks, Check{Name: ck, Expression: check})
		}
	}
	g.addConstraints(&t, at, props, cols, pk, obj0(e["constraints"]))
	for _, ix := range g.plainIndexes(entity, t.name, props) {
		t.indexes = append(t.indexes, g.createIndex(ix, t.tableRef))
		t.keys.Indexes = append(t.keys.Indexes, Index{Name: ix.Name, Columns: ix.Columns})
	}
	ps, comments := g.policies(entity, t.name, props)
	t.policies = append(g.policyStatements(t.sql(g.dialect), ps), comments...)
	rels := obj0(e["relations"])
	for _, rn := range sortedKeys(rels) {
		rel := obj0(rels[rn])
		kind := text(rel["kind"])
		if kind != "many-to-one" && kind != "one-to-one" {
			continue
		}
		// A relation to another specification's entity keeps its key in
		// this table, and the other table is in another database, so the
		// column has no foreign key (ADR-112).
		if elsewhere(rel) {
			dep, ptr, _ := strings.Cut(text(rel["target"]), "#")
			d := obj0(obj0(g.spec["dependencies"])[dep])
			t.elsewhere = append(t.elsewhere, fmt.Sprintf("-- %s.%s keeps the key of %s in %s %s, through the dependency %s, with no foreign key: that table is in another database.",
				t.full(), snake(text(rel["via"])), strings.TrimPrefix(ptr, "/entities/"), text(d["specification"]), text(d["version"]), dep))
			continue
		}
		t.foreignKeys = append(t.foreignKeys, g.foreignKey(t.tableRef, rel))
		t.keys.ForeignKeys = append(t.keys.ForeignKeys, g.foreignKeyOf(rn, rel))
	}
	return t
}

// plainIndex is one index of an entity's mapping, as its table holds it.
type plainIndex struct {
	Name    string   `yaml:"name"`
	Columns []string `yaml:"columns"`
}

func (g *gen) createIndex(ix plainIndex, t tableRef) string {
	return fmt.Sprintf("CREATE INDEX %s ON %s (%s)", g.indexToCreate(t, ix.Name), t.sql(g.dialect), g.names(ix.Columns))
}

// ownName is a table's own name, also where the mapping names its schema:
// the names made of it hold no dot (ADR-265).
func ownName(tableName string) string {
	return tableName[strings.LastIndex(tableName, ".")+1:]
}

// checkName is the derived name of the check of a column, or of a value kept
// in several.
func checkName(tableName, column string) string {
	return "ck_" + ownName(tableName) + "_" + column
}

// plainIndexes are the indexes the entity's mapping lists, each named
// ix_<table>_<columns> unless the mapping names it (ADR-121). <table> is the
// table's own name, also where the mapping names its schema (ADR-265).
func (g *gen) plainIndexes(entity, tableName string, props map[string]any) []plainIndex {
	var out []plainIndex
	at := "/entities/" + entity
	for i, ix := range list(obj0(obj0(g.impl.Content["mappings"])["#/entities/"+entity])["indexes"]) {
		var cols []string
		ok := true
		for _, f := range texts(list(obj0(ix)["fields"])) {
			field := obj0(props[f])
			switch {
			case props[f] == nil:
				g.problem(at, "index %d of the mapping of %s holds %s, which is not one column of %s (a field that holds a schema is kept in several, or in one JSON column); index a field of one column", i+1, entity, f, tableName)
				ok = false
			case !keyable(field):
				g.problem(at+"/properties/"+f, "index %d of the mapping of %s holds %s, and not every engine can index it: a list, an object, or text with no maxLength of at most 255; give it a maxLength, or take it out of the index", i+1, entity, f)
				ok = false
			}
			cols = append(cols, snake(f))
		}
		if !ok || len(cols) == 0 {
			continue
		}
		name := text(obj0(ix)["name"])
		if name == "" {
			name = "ix_" + ownName(tableName) + "_" + strings.Join(cols, "_")
		}
		g.warnKeyBytes(at, "the index "+name, 1700, texts(list(obj0(ix)["fields"])), props)
		out = append(out, plainIndex{name, cols})
	}
	return out
}

// fixedFormats are the string formats whose width the format itself fixes.
var fixedFormats = map[string]bool{"uuid": true, "date": true, "date-time": true, "time": true, "duration": true, "decimal": true, "int64": true, "uint64": true}

// keyable reports whether a field can be part of a key on every engine: not
// a list or an object, and text no wider than 255 characters. MariaDB with
// utf8mb4 indexes at most 3072 bytes. SQL Server keeps at most 900 bytes in a
// primary key and 1700 in another index, and warnKeyBytes says which key can
// hold more.
func keyable(field map[string]any) bool {
	s := typerows.ShapeOf(field)
	switch {
	case s.Type == "array" || s.Type == "object":
		return false
	case s.Type != "string" || s.Enum || fixedFormats[s.Format]:
		return true
	}
	return s.MaxLength != nil && *s.MaxLength <= 255
}

// addConstraints adds a table's primary key and its declared unique and
// check constraints. cols holds the column of each field.
func (g *gen) addConstraints(t *table, at string, props map[string]any, cols map[string]column, pk []string, cs map[string]any) {
	keyCols := func(fields []string) ([]string, bool) {
		var out []string
		nullable := false
		for _, f := range fields {
			if field := obj0(props[f]); field != nil && text(field["atRest"]) != "encrypted" && !keyable(field) {
				g.problem(at+"/properties/"+f, "%s is part of a key or a unique constraint, and its text has no maxLength of at most 255, so not every engine can index it (the key-width statement of type-rendering); give it a maxLength", f)
			}
			c := cols[f]
			name := c.name
			if c.hash != "" {
				name = c.hash
			}
			out = append(out, name)
			nullable = nullable || c.nullable
		}
		return out, nullable
	}
	if len(pk) > 0 {
		k, _ := keyCols(pk)
		t.constraints = append([]string{fmt.Sprintf("CONSTRAINT pk_%s PRIMARY KEY (%s)", t.name, g.names(k))}, t.constraints...)
		g.warnKeyBytes(at+"/primaryKey", "the primary key of "+t.name, 900, pk, props)
		t.keys.PrimaryKey = k
	}
	for _, name := range sortedKeys(cs) {
		c := obj0(cs[name])
		switch text(c["kind"]) {
		case "unique":
			k, nullable := keyCols(texts(list(c["fields"])))
			g.warnKeyBytes(at+"/constraints/"+name, "the unique constraint "+name, 1700, texts(list(c["fields"])), props)
			if where := text(c["where"]); where != "" {
				g.partialUnique(t, at, name, where, props, k, nullable)
				continue
			}
			if g.dialect == "sqlserver" && nullable {
				// SQL Server treats two NULLs as equal in a unique
				// constraint; the other engines do not, so a filtered index
				// gives the same meaning.
				var where []string
				for _, col := range k {
					where = append(where, g.name(col)+" IS NOT NULL")
				}
				t.indexes = append(t.indexes, fmt.Sprintf("CREATE UNIQUE INDEX %s ON %s (%s) WHERE %s", g.name(name), t.sql(g.dialect), g.names(k), strings.Join(where, " AND ")))
				continue
			}
			t.constraints = append(t.constraints, fmt.Sprintf("CONSTRAINT %s UNIQUE (%s)", g.name(name), g.names(k)))
			t.keys.Uniques = append(t.keys.Uniques, Unique{Name: name, Columns: k, Constraint: name})
		case "check":
			sql, err := g.check(text(c["expression"]), props)
			if err != "" {
				g.problem(at+"/constraints/"+name, "the check %s cannot be written in %s: %s", name, g.dialect, err)
				continue
			}
			t.constraints = append(t.constraints, fmt.Sprintf("CONSTRAINT %s CHECK (%s)", g.name(name), sql))
			t.keys.Checks = append(t.keys.Checks, Check{Name: name, Expression: sql, Constraint: name})
		}
	}
}

// partialUnique adds a unique constraint that holds only where its
// condition does, as a partial unique index (PostgreSQL) or a filtered one
// (SQL Server). Oracle and MariaDB have no index with a condition, so the
// constraint is refused there rather than written as a plain unique one,
// which would refuse rows the design allows.
func (g *gen) partialUnique(t *table, at, name, where string, props map[string]any, k []string, nullable bool) {
	at += "/constraints/" + name
	if g.dialect != "postgresql" && g.dialect != "sqlserver" {
		g.problem(at, "the unique constraint %s holds only where %s, and %s has no partial unique index; generate it for postgresql or sqlserver, or take the condition out", name, where, g.dialect)
		return
	}
	n, errs := expr.Parse(where)
	if len(errs) > 0 || n == nil {
		g.problem(at, "the condition of %s cannot be written in %s: it does not parse", name, g.dialect)
		return
	}
	tr := &translator{g: g, props: props, filter: g.dialect == "sqlserver"}
	if tr.filter {
		if why := filterPredicate(n, props); why != "" {
			g.problem(at, "the condition of %s cannot be a SQL Server filtered index: %s", name, why)
			return
		}
	}
	conds := []string{tr.tr(n, true)}
	if tr.err != "" {
		g.problem(at, "the condition of %s cannot be written in %s: %s", name, g.dialect, tr.err)
		return
	}
	if g.dialect == "sqlserver" && nullable {
		// As for a unique constraint without a condition: SQL Server treats
		// two NULLs as equal, the others do not.
		for _, col := range k {
			conds = append(conds, g.name(col)+" IS NOT NULL")
		}
	}
	t.indexes = append(t.indexes, fmt.Sprintf("CREATE UNIQUE INDEX %s ON %s (%s) WHERE %s", g.name(name), t.sql(g.dialect), g.names(k), strings.Join(conds, " AND ")))
}

// filterPredicate says why a condition is not one SQL Server takes in a
// filtered index, or "": its filter is conditions joined by AND, each a
// column compared with a constant (CREATE INDEX, filter_predicate). A
// boolean field on its own, or negated, is the column compared with 1 or 0.
func filterPredicate(n *expr.Node, props map[string]any) string {
	isField := func(a *expr.Node) bool { return a.Op == expr.OpName }
	isBoolField := func(a *expr.Node) bool {
		return isField(a) && text(obj0(props[a.Text])["type"]) == "boolean"
	}
	isConstant := func(a *expr.Node) bool {
		switch a.Op {
		case expr.OpInt, expr.OpUint, expr.OpDouble, expr.OpText, expr.OpBool, expr.OpNull:
			return true
		case expr.OpNeg:
			return a.Args[0].Op == expr.OpInt || a.Args[0].Op == expr.OpDouble
		}
		return false
	}
	switch n.Op {
	case "&&":
		if why := filterPredicate(n.Args[0], props); why != "" {
			return why
		}
		return filterPredicate(n.Args[1], props)
	case "==", "!=", "<", "<=", ">", ">=":
		if isField(n.Args[0]) && isConstant(n.Args[1]) {
			return ""
		}
		if isConstant(n.Args[0]) && isField(n.Args[1]) {
			return "write the field before the value it is compared with"
		}
		return "it compares only a field with a value"
	case expr.OpName:
		if isBoolField(n) {
			return ""
		}
	case expr.OpNot:
		if isBoolField(n.Args[0]) {
			return ""
		}
	case "||":
		return "it joins conditions only with &&"
	}
	return "it takes only fields compared with values, joined with &&"
}

// constraintsOnly renders the declared constraints of an entity given as
// plain values, without its columns, for the differ.
func (g *gen) constraintsOnly(entity string, e map[string]any) table {
	t := table{tableRef: g.tableOf(entity)}
	props := obj0(e["properties"])
	required := map[string]bool{}
	for _, r := range list(e["required"]) {
		required[text(r)] = true
	}
	cols := map[string]column{}
	suffix := names(g.rendering("encrypted-column", "column", "any"))["hashSuffix"]
	for f, v := range props {
		field := obj0(v)
		c := column{name: snake(f), nullable: !required[f] || nullType(field)}
		if text(field["atRest"]) == "encrypted" && text(field["lookup"]) == "hash" {
			c.hash = c.name + suffix
		}
		cols[f] = c
	}
	g.addConstraints(&t, "/entities/"+entity, props, cols, nil, obj0(e["constraints"]))
	return t
}

// foreignKeyOf is the foreign key of a relation, as Keys holds it.
func (g *gen) foreignKeyOf(relation string, rel map[string]any) ForeignKey {
	via, target := text(rel["via"]), text(rel["target"])
	fk := ForeignKey{Relation: relation, Columns: []string{snake(via)}, Table: g.tableOf(target).full(), OnDelete: "restrict"}
	for _, f := range texts(list(obj0(obj0(g.spec["entities"])[target])["primaryKey"])) {
		fk.References = append(fk.References, snake(f))
	}
	switch text(rel["onDelete"]) {
	case "cascade":
		fk.OnDelete = "cascade"
	case "set_null":
		fk.OnDelete = "set null"
	}
	return fk
}

// foreignKey is the statement that adds the foreign key of a relation.
func (g *gen) foreignKey(t tableRef, rel map[string]any) string {
	via, target := text(rel["via"]), text(rel["target"])
	var tk []string
	for _, f := range texts(list(obj0(obj0(g.spec["entities"])[target])["primaryKey"])) {
		tk = append(tk, snake(f))
	}
	fk := fmt.Sprintf("ALTER TABLE %s ADD CONSTRAINT fk_%s_%s FOREIGN KEY (%s) REFERENCES %s (%s)", t.sql(g.dialect), t.name, snake(via), g.name(snake(via)), g.tableOf(target).sql(g.dialect), g.names(tk))
	if on := g.onDelete(text(rel["onDelete"])); on != "" {
		fk += " " + on
	}
	return fk
}

// renderPattern is the render of the row that matches a field, unfilled.
func (g *gen) renderPattern(field map[string]any) (string, bool, bool) {
	row, ok := typerows.Match(typerows.ShapeOf(field), g.rows)
	return row.Render, ok, ok
}

// fieldCol is what one field becomes: its column, the column lines (the
// value, and the hash beside an encrypted value), its type, and the check
// constraint its row asks for.
type fieldCol struct {
	column
	lines []string
	typ   string
	check string
	// checkName and checkExpression are check's name and condition.
	checkName, checkExpression string
	literals                   map[string]string // of the values of an enum, as Column.Literals
}

// fieldColumn renders one field of a table.
func (g *gen) fieldColumn(tableName, at, f string, field map[string]any, required, inPK bool) (fieldCol, bool) {
	fc := fieldCol{column: column{name: snake(f), nullable: !required || nullType(field)}}
	if gd := text(field["generatedDefault"]); gd != "" && g.defaults[gd] == "" {
		g.problem(at+"/properties/"+f+"/generatedDefault", "type-rendering %s names no %s expression for the generated default %s; add one in an override of its defaults part", g.version, g.dialect, gd)
		return fc, false
	}
	var check string
	if text(field["atRest"]) == "hashed" {
		g.problem(at+"/properties/"+f, "%s is hashed at rest, and a column for a one-way hash is not written yet; keep the field encrypted, or leave the entity out of this target", f)
		return fc, false
	}
	if text(field["atRest"]) == "encrypted" {
		enc := names(g.rendering("encrypted-column", "column", g.dialect))
		if enc["ciphertext"] == "" {
			g.problem(at+"/properties/"+f, "%s is encrypted at rest, and the encrypted-column idiom has no %s column for it; add one in an override of its column part", f, g.dialect)
			return fc, false
		}
		fc.typ = enc["ciphertext"]
		if text(field["lookup"]) == "hash" {
			fc.hash = fc.name + names(g.rendering("encrypted-column", "column", "any"))["hashSuffix"]
		}
		if inPK {
			g.problem(at+"/primaryKey", "%s is encrypted at rest and part of the primary key; a key on the hash of a value is not written yet, so give the entity another key", f)
		}
	} else {
		var ok bool
		fc.typ, check, ok = g.render(field, fc.name)
		if !ok {
			g.problem(at+"/properties/"+f, "type-rendering %s has no %s row for %s (%s); add one in an override of its types part", g.version, g.dialect, f, typerows.ShapeOf(field).Describe())
			return fc, false
		}
		_, wrong, cannot := g.defaultLiteral(field, fc.typ)
		if wrong != "" {
			g.problem(at+"/properties/"+f, "the default of %s %s, so no column of it can hold %s; correct the default, or the format of the field", f, wrong, text(field["default"]))
			return fc, false
		}
		if cannot != "" {
			g.problem(at+"/properties/"+f, "the default of %s %s, so no migration can write it; give the field another default, or none", f, cannot)
			return fc, false
		}
		if e, typed := g.typedEnumOf(field, fc.typ, fc.name); typed {
			fc.literals = e.literals
		}
	}
	g.typedEnumProblems(at, f, field, fc.typ)
	fc.lines = append(fc.lines, g.columnLine(fc.name, fc.typ, g.columnDefault(field, fc.typ, fc.name), fc.nullable))
	if fc.hash != "" {
		fc.lines = append(fc.lines, g.columnLine(fc.hash, names(g.rendering("encrypted-column", "column", g.dialect))["hash"], "", fc.nullable))
	}
	if check != "" {
		fc.checkName, fc.checkExpression = checkName(tableName, fc.name), check
		fc.check = fmt.Sprintf("CONSTRAINT %s CHECK (%s)", fc.checkName, check)
	}
	return fc, true
}

// columnDefault is the default of a field, as its column of type typ takes it,
// or "" for a field without one.
func (g *gen) columnDefault(field map[string]any, typ, column string) string {
	def := ""
	v, ok := field["default"]
	if ok {
		def = g.literal(v)
	}
	generated := text(field["generatedDefault"])
	if generated != "" {
		def = g.defaults[generated]
	}
	if text(field["atRest"]) == "encrypted" {
		return def
	}
	if l, _, _ := g.defaultLiteral(field, typ); l != "" && generated == "" {
		def = l
	}
	if e, typed := g.typedEnumOf(field, typ, column); typed && v != nil {
		if l := e.literals[text(v)]; l != "" {
			def = l // the default is one of the values, so the check must take it
		}
	}
	return def
}

// onDelete is the ON DELETE clause of a relation on the dialect.
func (g *gen) onDelete(on string) string {
	switch on {
	case "cascade":
		return "ON DELETE CASCADE"
	case "set_null":
		return "ON DELETE SET NULL"
	}
	switch g.dialect {
	case "oracle":
		return "" // Oracle restricts by default and has no keyword for it
	case "sqlserver":
		return "ON DELETE NO ACTION" // SQL Server's name for restrict
	}
	return "ON DELETE RESTRICT"
}

func (g *gen) columnLine(name, typ, def string, nullable bool) string {
	l := g.name(name) + " " + typ
	if def != "" {
		// DEFAULT before NOT NULL: Oracle refuses the other order, and
		// every engine takes this one.
		l += " DEFAULT " + def
	}
	if !nullable {
		l += " NOT NULL"
	}
	return l
}

// render is a field's column type and its check: the one its row asks for,
// and the one of the values of an enum whose row has none (ADR-268).
func (g *gen) render(field map[string]any, column string) (typ, check string, ok bool) {
	typ, check, ok = g.renderRow(field, column)
	if !ok {
		return "", "", false
	}
	if e, _ := g.typedEnumOf(field, typ, column); e.check != "" {
		if check != "" {
			return typ, "(" + check + ") AND " + e.check, true
		}
		return typ, e.check, true
	}
	return typ, check, true
}

// renderRow is a field's column type and the check its row asks for.
func (g *gen) renderRow(field map[string]any, column string) (typ, check string, ok bool) {
	shape := typerows.ShapeOf(field)
	values := g.enumValues(field)
	row, ok := typerows.Match(shape, g.rows)
	if !ok {
		return "", "", false
	}
	typ = row.Render
	if g.asBefore && !g.previousPairText && g.isPairText(field) {
		typ = "NVARCHAR({maxLength})" // the shipped row before 1.4.3 (BUG-128)
	}
	var quoted []string
	for _, v := range values {
		quoted = append(quoted, g.quote(v))
	}
	scale := text(field["scale"])
	if scale == "" {
		scale = "0"
	}
	repl := map[string]string{
		"{maxLength}": text(field["maxLength"]), "{maxBytePairs}": maxBytePairs(field), "{precision}": text(field["precision"]), "{scale}": scale,
		"{longestValue}": strconv.Itoa(longestValue(values, g.bytePairs)), "{column}": g.name(column), "{values}": strings.Join(quoted, ", "),
	}
	if strings.Contains(typ, "{items}") {
		items, _ := obj(field["items"])
		it, _, ok := g.renderRow(items, column)
		if !ok {
			return "", "", false
		}
		repl["{items}"] = it
	}
	for k, v := range repl {
		typ = strings.ReplaceAll(typ, k, v)
	}
	check = row.Check
	for k, v := range repl {
		check = strings.ReplaceAll(check, k, v)
	}
	return typ, check, true
}

// longestValue is the width of the longest of the values: its number of
// characters, or its number of byte-pairs, which NVARCHAR(n) of SQL Server
// counts. A letter outside the basic plane, such as an emoji, is two of them.
func longestValue(values []string, bytePairs bool) int {
	longest := 0
	for _, v := range values {
		n := utf8.RuneCountInString(v)
		if bytePairs {
			n = len(utf16.Encode([]rune(v)))
		}
		longest = max(longest, n)
	}
	return longest
}

// holdsWideEnum reports whether an entity has an enum whose longest value has
// more byte-pairs than the longest has characters.
func (g *gen) holdsWideEnum(entity map[string]any) bool {
	for _, f := range obj0(entity["properties"]) {
		if g.isWideEnum(g.enumValues(obj0(f))) {
			return true
		}
	}
	return false
}

func (g *gen) isWideEnum(values []string) bool {
	return longestValue(values, true) != longestValue(values, false)
}

// enumValues are the values of an enum field, by $ref or inline.
func (g *gen) enumValues(field map[string]any) []string {
	if ref := text(field["$ref"]); strings.HasPrefix(ref, "#/enums/") {
		return texts(list(obj0(obj0(g.spec["enums"])[strings.TrimPrefix(ref, "#/enums/")])["enum"]))
	}
	return texts(list(field["enum"]))
}

func nullType(field map[string]any) bool {
	for _, t := range list(field["type"]) {
		if text(t) == "null" {
			return true
		}
	}
	return false
}

// literal writes a default value in the dialect.
func (g *gen) literal(v any) string {
	switch x := v.(type) {
	case bool:
		return g.defaults[strconv.FormatBool(x)]
	case json.Number:
		return x.String()
	}
	return g.quote(text(v))
}

// Quote is a SQL text literal in a dialect. SQL Server reads a literal
// without the N prefix through the code page of the database, which changes
// each letter that the code page does not have, so text with a letter
// outside ASCII gets the prefix. Every code page has ASCII, and an N literal
// makes SQL Server convert a VARCHAR column it is compared with, which the
// condition of a filtered index refuses. So ASCII text stays plain (ADR-267).
// MariaDB reads a backslash and the letter after it as one other letter, so a
// backslash is written twice there (ADR-269).
func Quote(dialect, s string) string {
	switch {
	case dialect == "sqlserver" && !isASCII(s):
		return "N" + plainQuote(s)
	case dialect == "mariadb":
		return plainQuote(strings.ReplaceAll(s, `\`, `\\`))
	}
	return plainQuote(s)
}

// ReadBackslashes is the statements of a file for a dialect. On MariaDB a
// session with NO_BACKSLASH_ESCAPES reads a doubled backslash as two, so a file
// with a backslash in a statement takes that mode out of the session first and
// gives the session its mode back at the end (ADR-269).
func ReadBackslashes(dialect, statements string) string {
	if dialect != "mariadb" || !slices.ContainsFunc(strings.Split(statements, "\n"), func(line string) bool {
		return strings.Contains(line, `\`) && !strings.HasPrefix(strings.TrimSpace(line), "-- ")
	}) {
		return statements
	}
	return "\nSET @sql_mode_before = @@SESSION.sql_mode;\nSET SESSION sql_mode = REPLACE(@@SESSION.sql_mode, 'NO_BACKSLASH_ESCAPES', '');\n" +
		statements + "\nSET SESSION sql_mode = @sql_mode_before;\n"
}

func plainQuote(s string) string { return "'" + strings.ReplaceAll(s, "'", "''") + "'" }

func (g *gen) quote(s string) string {
	if g.plainText {
		return plainQuote(s)
	}
	return Quote(g.dialect, s)
}

func isASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= utf8.RuneSelf {
			return false
		}
	}
	return true
}

// textRecords are the snapshot keys that say that the last migration wrote
// each special text of the dialect so that the engine reads every letter.
var textRecords = map[string]string{"sqlserver": "unicodeText", "mariadb": "backslashText"}

// special reports whether the dialect reads a plain literal of the text as
// another text: one with a letter outside ASCII on SQL Server, and one with a
// backslash on MariaDB.
func (g *gen) special(s string) bool {
	switch g.dialect {
	case "sqlserver":
		return !isASCII(s)
	case "mariadb":
		return strings.Contains(s, `\`)
	}
	return false
}

// entitiesHoldSpecialText reports whether the SQL of the snapshot's entities
// holds special text.
func (g *gen) entitiesHoldSpecialText(entities map[string]any) bool {
	for _, e := range entities {
		for part, v := range obj0(e) {
			if part != "constraints" && g.holdsSpecialText(v) {
				return true
			}
		}
		for _, c := range obj0(obj0(e)["constraints"]) {
			if g.constraintHoldsSpecialText(obj0(c)) {
				return true
			}
		}
	}
	return false
}

func (g *gen) holdsSpecialText(v any) bool {
	switch x := v.(type) {
	case string:
		return g.special(x)
	case []any:
		return slices.ContainsFunc(x, g.holdsSpecialText)
	case map[string]any:
		for _, e := range x {
			if g.holdsSpecialText(e) {
				return true
			}
		}
	}
	return false
}

// constraintHoldsSpecialText reads the parsed text of a constraint's expression
// and condition, since they can write a letter as an escape, \u03a9.
func (g *gen) constraintHoldsSpecialText(con map[string]any) bool {
	for _, k := range []string{"expression", "where"} {
		if n, errs := expr.Parse(text(con[k])); len(errs) == 0 && g.nodeHoldsSpecialText(n) {
			return true
		}
	}
	return false
}

func (g *gen) nodeHoldsSpecialText(n *expr.Node) bool {
	return n != nil && (n.Op == expr.OpText && g.special(n.Text) || slices.ContainsFunc(n.Args, g.nodeHoldsSpecialText))
}

// tableName is the entity's table without its namespace, which the names
// of its constraints and indexes are made of.
func (g *gen) tableName(entity string) string { return g.tableOf(entity).name }

// snake writes a camelCase or PascalCase name in snake case: dueOn is
// due_on, LoanStatus is loan_status.
func snake(s string) string {
	var b strings.Builder
	rs := []rune(s)
	for i, r := range rs {
		if unicode.IsUpper(r) {
			if i > 0 && (unicode.IsLower(rs[i-1]) || unicode.IsDigit(rs[i-1]) || i+1 < len(rs) && unicode.IsLower(rs[i+1]) && unicode.IsUpper(rs[i-1])) {
				b.WriteByte('_')
			}
			b.WriteRune(unicode.ToLower(r))
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

// check translates a check expression into the dialect, or says why it
// cannot be.
func (g *gen) check(src string, props map[string]any) (string, string) {
	n, errs := expr.Parse(src)
	if len(errs) > 0 || n == nil {
		return "", "it does not parse"
	}
	t := &translator{g: g, props: props}
	out := t.tr(n, true)
	return out, t.err
}

type translator struct {
	g      *gen
	props  map[string]any
	caller map[string]callerColumn // the caller's properties, in a rows rule
	err    string
	// filter is set for a SQL Server filtered index, whose filter has no
	// NOT: a negated boolean field is written as the field equal to 0.
	filter bool
}

func (t *translator) fail(format string, args ...any) string {
	if t.err == "" {
		t.err = fmt.Sprintf(format, args...)
	}
	return ""
}

func (t *translator) isBoolean(n *expr.Node) bool {
	if n.Op == expr.OpName {
		if c, ok := t.caller[n.Text]; ok {
			return c.boolean
		}
		return text(obj0(t.props[n.Text])["type"]) == "boolean"
	}
	return false
}

// tr writes a node; cond says the node stands where a condition is wanted.
func (t *translator) tr(n *expr.Node, cond bool) string {
	numericBool := t.g.dialect == "sqlserver" || t.g.dialect == "oracle"
	switch n.Op {
	case expr.OpName:
		if c, ok := t.caller[n.Text]; ok {
			return c.sql
		}
		f := obj0(t.props[n.Text])
		if f == nil {
			return t.fail("%s is not a field of the entity", n.Text)
		}
		if at := text(f["atRest"]); at == "encrypted" || at == "hashed" {
			return t.fail("%s is %s at rest, and the engine cannot read it in a check", n.Text, at)
		}
		if cond && numericBool && t.isBoolean(n) {
			return "(" + t.g.name(snake(n.Text)) + " = 1)"
		}
		return t.g.name(snake(n.Text))
	case expr.OpInt, expr.OpUint:
		return n.Int.String()
	case expr.OpDouble:
		return strconv.FormatFloat(n.Double, 'f', -1, 64)
	case expr.OpText:
		return t.g.quote(n.Text)
	case expr.OpBool:
		switch {
		case numericBool && cond && n.Bool:
			return "(1 = 1)"
		case numericBool && cond:
			return "(1 = 0)"
		case numericBool && n.Bool:
			return "1"
		case numericBool:
			return "0"
		case n.Bool:
			return "TRUE"
		}
		return "FALSE"
	case expr.OpNull:
		return "NULL"
	case expr.OpNot:
		if t.filter && t.isBoolean(n.Args[0]) {
			return "(" + t.g.name(snake(n.Args[0].Text)) + " = 0)"
		}
		return "NOT " + t.tr(n.Args[0], true)
	case expr.OpNeg:
		return "(-" + t.tr(n.Args[0], false) + ")"
	case expr.OpCond:
		return "(CASE WHEN " + t.tr(n.Args[0], true) + " THEN " + t.tr(n.Args[1], false) + " ELSE " + t.tr(n.Args[2], false) + " END)"
	case "&&", "||":
		op := "AND"
		if n.Op == "||" {
			op = "OR"
		}
		return "(" + t.tr(n.Args[0], true) + " " + op + " " + t.tr(n.Args[1], true) + ")"
	case "==", "!=":
		l, r := n.Args[0], n.Args[1]
		if r.Op == expr.OpNull || l.Op == expr.OpNull {
			if l.Op == expr.OpNull {
				l = r
			}
			if n.Op == "==" {
				return "(" + t.tr(l, false) + " IS NULL)"
			}
			return "(" + t.tr(l, false) + " IS NOT NULL)"
		}
		op := "="
		if n.Op == "!=" {
			op = "<>"
		}
		return "(" + t.tr(l, false) + " " + op + " " + t.tr(r, false) + ")"
	case "+", "-":
		if d := n.Args[1]; d.Op == expr.OpCall && d.Text == "duration" {
			return t.addDays(n.Op, t.tr(n.Args[0], false), d)
		}
		return "(" + t.tr(n.Args[0], false) + " " + n.Op + " " + t.tr(n.Args[1], false) + ")"
	case "<", "<=", ">", ">=", "*", "/":
		return "(" + t.tr(n.Args[0], false) + " " + n.Op + " " + t.tr(n.Args[1], false) + ")"
	case expr.OpCall:
		return t.call(n)
	}
	return t.fail("%s is not written in SQL by this version", n.Op)
}

// addDays writes a date moved by whole days, which validate has checked
// the duration to be: PostgreSQL and Oracle add a number of days to a date
// and keep a date, where adding an interval would give a timestamp.
func (t *translator) addDays(op, date string, d *expr.Node) string {
	dur, ok := expr.ParseDuration(d.Args[0].Text)
	if !ok || dur%(24*time.Hour) != 0 {
		return t.fail("%s is not a whole number of days", d.Args[0].Text)
	}
	days := int64(dur / (24 * time.Hour))
	if op == "-" {
		days = -days
	}
	switch t.g.dialect {
	case "sqlserver":
		return fmt.Sprintf("DATEADD(day, %d, %s)", days, date)
	case "mariadb":
		return fmt.Sprintf("(%s + INTERVAL %d DAY)", date, days)
	}
	if days < 0 {
		return fmt.Sprintf("(%s - %d)", date, -days)
	}
	return fmt.Sprintf("(%s + %d)", date, days)
}

func (t *translator) call(n *expr.Node) string {
	d := t.g.dialect
	args := make([]string, len(n.Args))
	for i, a := range n.Args {
		args[i] = t.tr(a, false)
	}
	switch n.Text {
	case "date":
		if d == "oracle" {
			return "TRUNC(" + args[0] + ")"
		}
		return "CAST(" + args[0] + " AS DATE)"
	case "size":
		if d == "sqlserver" {
			return "LEN(" + args[0] + ")"
		}
		return "LENGTH(" + args[0] + ")"
	case "round":
		return "ROUND(" + strings.Join(args, ", ") + ")"
	case "floor":
		return "FLOOR(" + args[0] + ")"
	case "ceil":
		if d == "sqlserver" {
			return "CEILING(" + args[0] + ")"
		}
		return "CEIL(" + args[0] + ")"
	case "min":
		return "LEAST(" + strings.Join(args, ", ") + ")" // SQL Server 2022 and later
	case "max":
		return "GREATEST(" + strings.Join(args, ", ") + ")" // SQL Server 2022 and later
	}
	return t.fail("the function %s is not written in SQL by this version", n.Text)
}

// relRoot is the root file's path as seen from the output folder.
func relRoot(root, output string) string {
	absRoot, err1 := filepath.Abs(filepath.FromSlash(root))
	absOut, err2 := filepath.Abs(filepath.FromSlash(output))
	if err1 != nil || err2 != nil {
		return root
	}
	rel, err := filepath.Rel(absOut, absRoot)
	if err != nil {
		return root
	}
	return filepath.ToSlash(rel)
}

func obj(v any) (map[string]any, bool) {
	m, ok := v.(map[string]any)
	return m, ok
}

func obj0(v any) map[string]any {
	m, _ := v.(map[string]any)
	return m
}

func list(v any) []any {
	l, _ := v.([]any)
	return l
}

func texts(l []any) []string {
	var out []string
	for _, v := range l {
		out = append(out, text(v))
	}
	return out
}

func text(v any) string {
	switch x := v.(type) {
	case nil:
		return ""
	case string:
		return x
	case json.Number:
		return x.String()
	}
	return fmt.Sprint(v)
}

func sortedKeys(m map[string]any) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
