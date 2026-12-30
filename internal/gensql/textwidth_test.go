package gensql

import (
	"encoding/json"
	"strings"
	"testing"
)

// widthRequest is the library lending example on SQL Server with a text of 40
// characters that is optional and unique (nickname of Member), and the last
// migration's snapshot when there is one.
func widthRequest(t *testing.T, snapshot string, edit func(r *Request, member map[string]any)) *Request {
	t.Helper()
	var existing []File
	if snapshot != "" {
		existing = []File{{Path: SnapshotName, Content: snapshot}, {Path: "0001_expand.sql", Content: "..."}}
	}
	r := request(t, "sqlserver", existing...)
	member := obj0(obj0(r.Specification["entities"])["Member"])
	obj0(member["properties"])["nickname"] = map[string]any{"type": []any{"string", "null"}, "maxLength": json.Number("40")}
	if member["constraints"] == nil {
		member["constraints"] = map[string]any{}
	}
	obj0(member["constraints"])["members_nickname_once"] = map[string]any{"kind": "unique", "fields": []any{"nickname"}}
	if edit != nil {
		edit(r, member)
	}
	return r
}

func setNickname(member map[string]any, key string, value any) {
	obj0(obj0(member["properties"])["nickname"])[key] = value
}

// widthSnapshot is the snapshot of a run, as an older generator wrote it when
// older is true: without the record of the width.
func widthSnapshot(t *testing.T, older bool, edit func(r *Request, member map[string]any)) string {
	t.Helper()
	snap := file(Generate(widthRequest(t, "", edit)), SnapshotName)
	if snap == "" {
		t.Fatal("no snapshot")
	}
	if older {
		return strings.Replace(snap, "bytePairText: true\n", "", 1)
	}
	return snap
}

func messages(resp Response, part string) (n int) {
	for _, d := range resp.Diagnostics {
		if strings.Contains(d.Message, part) {
			n++
		}
	}
	return n
}

// inOrder reports whether each part stands in the text after the one before.
func inOrder(text string, parts ...string) bool {
	for _, p := range parts {
		i := strings.Index(text, p)
		if i < 0 {
			return false
		}
		text = text[i+len(p):]
	}
	return true
}

const (
	nicknameColumn = "ALTER TABLE members ALTER COLUMN nickname "
	dropNickname   = "DROP INDEX members_nickname_once ON members;"
	addNickname    = "CREATE UNIQUE INDEX members_nickname_once ON members (nickname) WHERE nickname IS NOT NULL;"
)

// TestTextWidth gives a text column of SQL Server two byte-pairs for each
// character, and NVARCHAR(MAX) where that is more than 4000. The other
// dialects count characters.
func TestTextWidth(t *testing.T) {
	for length, want := range map[string]string{"1": "nickname NVARCHAR(2)", "40": "nickname NVARCHAR(80)", "2000": "nickname NVARCHAR(4000)", "2001": "nickname NVARCHAR(MAX)", "4001": "nickname NVARCHAR(MAX)"} {
		resp := Generate(widthRequest(t, "", func(_ *Request, member map[string]any) {
			setNickname(member, "maxLength", json.Number(length))
			delete(obj0(member["constraints"]), "members_nickname_once")
		}))
		if e := file(resp, "0001_expand.sql"); !strings.Contains(e, want+",") {
			t.Errorf("maxLength %s: no %s: %v\n%s", length, want, resp.Diagnostics, e)
		}
	}
	for dialect, want := range map[string]string{"postgresql": "full_name VARCHAR(200)", "mariadb": "full_name VARCHAR(200)", "oracle": "full_name VARCHAR2(200 CHAR)", "sqlserver": "full_name NVARCHAR(400)"} {
		resp := Generate(request(t, dialect))
		if e := file(resp, "0001_expand.sql"); !strings.Contains(e, want) {
			t.Errorf("%s: no %s", dialect, want)
		}
		if has := strings.Contains(file(resp, SnapshotName), "bytePairText: true\n"); has != (dialect == "sqlserver") {
			t.Errorf("%s: the snapshot records the width: %v", dialect, has)
		}
	}
}

// TestDifferTextWidth takes the text columns of an older generator to their
// width once, with the index over one of them out of the way, and says why.
func TestDifferTextWidth(t *testing.T) {
	if resp := Generate(widthRequest(t, widthSnapshot(t, false, nil), nil)); len(resp.Files) != 1 || messages(resp, "outside the basic plane") != 0 {
		t.Errorf("a second run writes no migration: %v %v", resp.Files, resp.Diagnostics)
	}
	older := widthSnapshot(t, true, nil)
	resp := Generate(widthRequest(t, older, nil))
	e := file(resp, "0002_expand.sql")
	if !inOrder(e, dropNickname, nicknameColumn+"NVARCHAR(80) NULL;", addNickname) || strings.Count(e, "members_nickname_once") != 2 {
		t.Errorf("the index is dropped, the column gets wider, the index comes back: %v\n%s", resp.Diagnostics, e)
	}
	if file(resp, "0003_contract.sql") != "" || messages(resp, "one byte-pair for each character") != 1 || messages(resp, "gives each such column two, except a column whose own warning says that it must be NVARCHAR(MAX)") != 1 {
		t.Errorf("one expand file and one warning: %v", resp.Diagnostics)
	}
	if next := Generate(widthRequest(t, file(resp, SnapshotName), nil)); len(next.Files) != 1 {
		t.Errorf("the run after it writes no migration: %v", next.Files)
	}

	// The older column of 40 is narrower than one of 30 now, so a shorter
	// maxLength is no contract step there. From one of now it is.
	shorter := func(_ *Request, member map[string]any) { setNickname(member, "maxLength", json.Number("30")) }
	resp = Generate(widthRequest(t, older, shorter))
	if e := file(resp, "0002_expand.sql"); !strings.Contains(e, nicknameColumn+"NVARCHAR(60) NULL;") {
		t.Errorf("30 characters are wider than the older 40: %v\n%s", resp.Diagnostics, e)
	}
	if resp = Generate(widthRequest(t, widthSnapshot(t, false, nil), shorter)); messages(resp, "narrow nickname of members to NVARCHAR(60)") != 1 {
		t.Errorf("a shorter maxLength narrows the column: %v", resp.Diagnostics)
	}
}

// TestDifferTextWidthRequired keeps the index over a column that becomes
// required in the form that it had: the column holds NULL until the contract
// file, and SQL Server takes only one NULL in a unique constraint.
func TestDifferTextWidthRequired(t *testing.T) {
	required := func(r *Request, member map[string]any) {
		r.Implementations[0].Settings = map[string]any{"destructive": true}
		setNickname(member, "maxLength", json.Number("50"))
		member["required"] = append(append([]any{}, list(member["required"])...), "nickname")
	}
	resp := Generate(widthRequest(t, widthSnapshot(t, false, nil), required))
	if e := file(resp, "0002_expand.sql"); !inOrder(e, dropNickname, nicknameColumn+"NVARCHAR(100) NULL;", addNickname) || strings.Contains(e, "UNIQUE (nickname)") {
		t.Errorf("the index keeps its form: %v\n%s", resp.Diagnostics, e)
	}
}

// TestDifferTextWidthOlderText keeps the condition of an index as an older
// generator wrote it until the contract file, since the condition with every
// letter can refuse a row (ADR-267).
func TestDifferTextWidthOlderText(t *testing.T) {
	atHall := func(r *Request, member map[string]any) {
		r.Implementations[0].Settings = map[string]any{"destructive": true}
		obj0(obj0(member["constraints"])["members_nickname_once"])["where"] = `nickname != "główna"`
	}
	older := strings.Replace(widthSnapshot(t, true, atHall), "unicodeText: true\n", "", 1)
	resp := Generate(widthRequest(t, older, atHall))
	e, c := file(resp, "0002_expand.sql"), file(resp, "0003_contract.sql")
	if !inOrder(e, dropNickname, nicknameColumn, "CREATE UNIQUE INDEX members_nickname_once", "<> 'główna'") || strings.Contains(e, "N'główna'") {
		t.Errorf("the expand file keeps the older condition: %v\n%s", resp.Diagnostics, e)
	}
	if !inOrder(c, dropNickname, "CREATE UNIQUE INDEX members_nickname_once", "<> N'główna'") {
		t.Errorf("the contract file corrects the condition:\n%s", c)
	}
}

// TestDifferTextWidthMax moves a column to and from NVARCHAR(MAX) in place, and
// leaves it with a warning where SQL Server refuses the change.
func TestDifferTextWidthMax(t *testing.T) {
	long := func(length string, more func(member map[string]any)) func(*Request, map[string]any) {
		return func(r *Request, member map[string]any) {
			r.Implementations[0].Settings = map[string]any{"destructive": true}
			setNickname(member, "maxLength", json.Number(length))
			if length == "" {
				delete(obj0(obj0(member["properties"])["nickname"]), "maxLength")
			}
			delete(obj0(member["constraints"]), "members_nickname_once")
			if more != nil {
				more(member)
			}
		}
	}
	withDefault := func(member map[string]any) { setNickname(member, "default", "none") }
	withCheck := func(member map[string]any) {
		obj0(member["constraints"])["members_nickname_set"] = map[string]any{"kind": "check", "expression": `nickname != "x"`}
	}
	for name, c := range map[string]struct {
		older          bool
		from, to       string
		more           func(map[string]any)
		file, step, at string
	}{
		"an older 3000":               {true, "3000", "3000", nil, "0002_expand.sql", "NVARCHAR(MAX) NULL;", ""},
		"an older 3000 with default":  {true, "3000", "3000", withDefault, "0002_expand.sql", "", "nickname is NVARCHAR(3000) and must be NVARCHAR(MAX) to hold each text of its maxLength, and sqlserver refuses that change while the column has a default"},
		"an older 3000 with a check":  {true, "3000", "3000", withCheck, "0002_expand.sql", "", "while the check members_nickname_set reads it"},
		"an older 5000":               {true, "5000", "5000", nil, "0002_expand.sql", "", ""},
		"1500 to 2500":                {false, "1500", "2500", nil, "0002_expand.sql", "NVARCHAR(MAX) NULL;", ""},
		"2500 to 1500":                {false, "2500", "1500", nil, "0002_contract.sql", "NVARCHAR(3000) NULL;", ""},
		"2500 to 3500 with a default": {false, "2500", "3500", withDefault, "0002_expand.sql", "", ""},
		"an older 3000 to 5000":       {true, "3000", "5000", nil, "0002_expand.sql", "NVARCHAR(MAX) NULL;", ""},
		"an older 3000 to no length":  {true, "3000", "", nil, "0002_expand.sql", "NVARCHAR(MAX) NULL;", ""},
		"to no length with a default": {true, "3000", "", withDefault, "0002_expand.sql", "", "while the column has a default"},
		"to no length with a check":   {true, "3000", "", withCheck, "0002_expand.sql", "", "while the check members_nickname_set reads it"},
		"1500 to no length":           {false, "1500", "", nil, "0002_expand.sql", "NVARCHAR(MAX) NULL;", ""},
		"no length to 1500":           {false, "", "1500", nil, "0002_contract.sql", "NVARCHAR(3000) NULL;", ""},
	} {
		resp := Generate(widthRequest(t, widthSnapshot(t, c.older, long(c.from, c.more)), long(c.to, c.more)))
		sql := file(resp, "0002_expand.sql") + file(resp, "0002_contract.sql") + file(resp, "0003_contract.sql")
		if c.step == "" && strings.Contains(sql, nicknameColumn) || c.step != "" && !strings.Contains(file(resp, c.file), nicknameColumn+c.step) {
			t.Errorf("%s: want %q in %s: %v\n%s", name, c.step, c.file, resp.Diagnostics, sql)
		}
		if n := messages(resp, "and sqlserver refuses that change while"); n != map[bool]int{true: 1}[c.at != ""] || messages(resp, c.at) == 0 && c.at != "" {
			t.Errorf("%s: want the warning %q: %v", name, c.at, resp.Diagnostics)
		}
	}
}

// TestDifferTextWidthFromMax gives a text without a maxLength one, in the
// contract file. SQL Server refuses that under a check, a default or an index
// (Msg 5074), and the expand file drops and adds the checks and the indexes
// before it, so those of the design now count. A change to NVARCHAR(MAX) comes
// before both, so there the checks of the last migration count.
func TestDifferTextWidthFromMax(t *testing.T) {
	type edit = func(member map[string]any)
	state := func(length string, edits ...edit) func(*Request, map[string]any) {
		return func(r *Request, member map[string]any) {
			r.Implementations[0].Settings = map[string]any{"destructive": true}
			setNickname(member, "maxLength", json.Number(length))
			if length == "" {
				delete(obj0(obj0(member["properties"])["nickname"]), "maxLength")
			}
			delete(obj0(member["constraints"]), "members_nickname_once")
			for _, e := range edits {
				e(member)
			}
		}
	}
	constraint := func(name string, con map[string]any) edit {
		return func(member map[string]any) { obj0(member["constraints"])[name] = con }
	}
	check := constraint("members_nickname_set", map[string]any{"kind": "check", "expression": `nickname != "x"`})
	otherCheck := constraint("members_nickname_set", map[string]any{"kind": "check", "expression": `fullName != "x"`})
	filter := constraint("members_name_once", map[string]any{"kind": "unique", "fields": []any{"fullName"}, "where": `nickname == "x"`})
	unique := constraint("members_nickname_once", map[string]any{"kind": "unique", "fields": []any{"nickname"}})
	withDefault := func(member map[string]any) { setNickname(member, "default", "none") }
	const (
		narrower = "NVARCHAR(200) NULL;"
		byCheck  = "while the check members_nickname_set reads it"
		byFilter = "while the unique constraint members_name_once reads it"
		byUnique = "while the unique constraint members_nickname_once reads it"
	)
	for name, c := range map[string]struct {
		from, to func(*Request, map[string]any)
		file     string // the file that changes the column
		step     string // the new type, or empty when nothing changes it
		what     string // what the problem at the field names
		refused  bool   // whether that problem is an error
	}{
		"nothing reads it":                 {state(""), state("100"), "0002_contract.sql", narrower, "", false},
		"a new check":                      {state(""), state("100", check), "", "", byCheck, false},
		"a check that stays":               {state("", check), state("100", check), "", "", byCheck, false},
		"a check that gets to read it":     {state("", otherCheck), state("100", check), "", "", byCheck, false},
		"a check that goes":                {state("", check), state("100"), "0003_contract.sql", narrower, "", false},
		"a check that reads it no more":    {state("", check), state("100", otherCheck), "0003_contract.sql", narrower, "", false},
		"a default":                        {state("", withDefault), state("100", withDefault), "", "", "while the column has a default", false},
		"a condition that stays":           {state("", filter), state("100", filter), "", "", byFilter, true},
		"a new condition":                  {state(""), state("100", filter), "", "", byFilter, true},
		"a condition that goes":            {state("", filter), state("100"), "0003_contract.sql", narrower, "", false},
		"a new unique constraint":          {state(""), state("100", unique), "", "", byUnique, true},
		"a check and a unique constraint":  {state("", check), state("100", check, unique), "", "", byUnique, true},
		"from 2500 with a condition":       {state("2500", filter), state("100", filter), "", "", byFilter, true},
		"to no length with a new check":    {state("100"), state("", check), "0002_expand.sql", "NVARCHAR(MAX) NULL;", "", false},
		"to no length, and the check goes": {state("100", check), state(""), "", "", byCheck, false},
		"to no length with a condition":    {state("100", filter), state("", filter), "0002_expand.sql", "NVARCHAR(MAX) NULL;", "", false},
	} {
		resp := Generate(widthRequest(t, widthSnapshot(t, false, c.from), c.to))
		sql := file(resp, "0002_expand.sql") + file(resp, "0002_contract.sql") + file(resp, "0003_contract.sql")
		if c.step == "" && strings.Contains(sql, nicknameColumn) || c.step != "" && !strings.Contains(file(resp, c.file), nicknameColumn+c.step) {
			t.Errorf("%s: want %q in %q: %v\n%s", name, c.step, c.file, resp.Diagnostics, sql)
		}
		if n := messages(resp, "and sqlserver refuses "); n != map[bool]int{true: 1}[c.what != ""] || c.what != "" && messages(resp, c.what) != 1 {
			t.Errorf("%s: want one problem that says %q: %v", name, c.what, resp.Diagnostics)
		}
		if n := len(errorsOf(resp)); n != map[bool]int{true: 1}[c.refused] {
			t.Errorf("%s: %d errors: %v", name, n, resp.Diagnostics)
		}
	}
}

// TestTextWidthOverride leaves the columns of a project alone whose own rows
// keep one byte-pair for each character, and makes them wider when the project
// takes its rows away.
func TestTextWidthOverride(t *testing.T) {
	override := func(r *Request, _ map[string]any) {
		overrideRows(t, r, "sqlserver", func(row map[string]any) {
			if row["render"] == "NVARCHAR({maxBytePairs})" {
				row["render"], row["maxLengthAtMost"] = "NVARCHAR({maxLength})", json.Number("4000")
			}
		})
	}
	own := widthSnapshot(t, false, override)
	if strings.Contains(own, "bytePairText") {
		t.Errorf("the project's rows do not count byte-pairs, and the snapshot says so:\n%s", own)
	}
	if resp := Generate(widthRequest(t, own, override)); len(resp.Files) != 1 {
		t.Errorf("nothing changed: %v", resp.Files)
	}
	resp := Generate(widthRequest(t, own, nil))
	if e := file(resp, "0002_expand.sql"); !strings.Contains(e, nicknameColumn+"NVARCHAR(80) NULL;") {
		t.Errorf("the shipped rows make the column wider: %v\n%s", resp.Diagnostics, e)
	}
}

// textKey gives Member a text key, which the loans name.
func textKey(length string) func(*Request, map[string]any) {
	return func(r *Request, member map[string]any) {
		r.Implementations[0].Settings = map[string]any{"destructive": true}
		entities := obj0(r.Specification["entities"])
		obj0(member["properties"])["id"] = map[string]any{"type": "string", "maxLength": json.Number(length)}
		for _, e := range entities {
			for _, rel := range obj0(obj0(e)["relations"]) {
				if text(obj0(rel)["target"]) != "Member" {
					continue
				}
				via := obj0(obj0(obj0(e)["properties"])[text(obj0(rel)["via"])])
				delete(via, "format")
				via["maxLength"] = json.Number(length)
			}
		}
	}
}

// TestDifferTextWidthForeignKey drops the foreign keys over a text key before
// the first of their columns gets wider, and adds each again once.
func TestDifferTextWidthForeignKey(t *testing.T) {
	const drop, add = "ALTER TABLE loans DROP CONSTRAINT fk_loans_member_id;", "ALTER TABLE loans ADD CONSTRAINT fk_loans_member_id FOREIGN KEY (member_id) REFERENCES members (id)"
	const loans, members = "ALTER TABLE loans ALTER COLUMN member_id NVARCHAR(", "ALTER TABLE members ALTER COLUMN id NVARCHAR("
	loanMember := func(r *Request) map[string]any {
		for _, rel := range obj0(obj0(obj0(r.Specification["entities"])["Loan"])["relations"]) {
			if text(obj0(rel)["target"]) == "Member" {
				return obj0(rel)
			}
		}
		t.Fatal("a loan has no member")
		return nil
	}
	for name, c := range map[string]struct {
		snapshot string
		edit     func(*Request, map[string]any)
		width    string
	}{
		"an older snapshot":  {widthSnapshot(t, true, textKey("36")), textKey("36"), "72)"},
		"a longer maxLength": {widthSnapshot(t, false, textKey("36")), textKey("50"), "100)"},
		"a relation that changed too": {widthSnapshot(t, true, textKey("36")), func(r *Request, member map[string]any) {
			textKey("36")(r, member)
			loanMember(r)["onDelete"] = "cascade"
		}, "72)"},
	} {
		resp := Generate(widthRequest(t, c.snapshot, c.edit))
		e := file(resp, "0002_expand.sql")
		if !inOrder(e, drop, loans+c.width, add) || !inOrder(e, drop, members+c.width, add) || strings.Count(e, "fk_loans_member_id") != 2 {
			t.Errorf("%s: the key is dropped first and added last, once: %v\n%s", name, resp.Diagnostics, e)
		}
	}

	// A table of another stakeholder keeps its key, so a person hears of it.
	for entity, other := range map[string]string{"Loan": "Member", "Member": "Loan"} {
		owned := func(r *Request, member map[string]any) {
			textKey("36")(r, member)
			own(r, entity)
		}
		resp := Generate(widthRequest(t, widthSnapshot(t, true, owned), owned))
		if messages(resp, "another stakeholder owns "+entity) == 0 {
			t.Errorf("%s is owned: no warning at %s: %v", entity, other, resp.Diagnostics)
		}
		if e := file(resp, "0002_expand.sql"); entity == "Loan" && strings.Contains(e, "ALTER TABLE loans ") {
			t.Errorf("a statement changes the owned table:\n%s", e)
		}
	}
}

// TestDifferTextWidthAudit makes the audit columns of an older table wider,
// and the views over it again.
func TestDifferTextWidthAudit(t *testing.T) {
	audited := func(r *Request, member map[string]any) {
		member["audited"] = true
		withViews(r)
	}
	resp := Generate(widthRequest(t, widthSnapshot(t, true, audited), audited))
	e := file(resp, "0002_expand.sql")
	if strings.Count(e, "NVARCHAR(510) NOT NULL;") < 4 || strings.Contains(e, "DATETIMEOFFSET") {
		t.Errorf("the four audit columns of text get wider: %v\n%s", resp.Diagnostics, e)
	}
	if !inOrder(e, "DROP VIEW ", nicknameColumn, "CREATE VIEW ") {
		t.Errorf("a view keeps the old width until it is made again:\n%s", e)
	}
}

// TestKeyBytes warns at a key that can take more bytes than SQL Server keeps.
func TestKeyBytes(t *testing.T) {
	unique := func(fields ...any) func(*Request, map[string]any) {
		return func(_ *Request, member map[string]any) {
			for _, f := range fields {
				obj0(member["properties"])[f.(string)] = map[string]any{"type": "string", "maxLength": json.Number("255")}
			}
			member["required"] = append(append([]any{}, list(member["required"])...), fields...)
			obj0(member["constraints"])["members_long_once"] = map[string]any{"kind": "unique", "fields": fields}
		}
	}
	for name, c := range map[string]struct {
		edit func(*Request, map[string]any)
		want string
	}{
		"a primary key of 225":  {textKey("225"), ""},
		"a primary key of 226":  {textKey("226"), "the primary key of members can take 904 bytes"},
		"a unique text of 255":  {unique("one"), ""},
		"two unique texts, 255": {unique("one", "two"), "the unique constraint members_long_once can take 2040 bytes"},
	} {
		resp := Generate(widthRequest(t, "", c.edit))
		if n := messages(resp, " bytes there; it refuses a row"); n != map[bool]int{true: 1}[c.want != ""] || c.want != "" && messages(resp, c.want) != 1 {
			t.Errorf("%s: want %q: %v", name, c.want, resp.Diagnostics)
		}
	}
}

// TestDifferTextToEnumInKey refuses to make a text column as narrow as the enum
// that it gets while an index or a key reads it: SQL Server refuses that step
// (Msg 5074), so a person writes it. The way back makes the column wider.
func TestDifferTextToEnumInKey(t *testing.T) {
	state := func(r *Request, member map[string]any) {
		r.Implementations[0].Settings = map[string]any{"destructive": true}
		setNickname(member, "enum", []any{"open", "closed"})
		delete(obj0(obj0(member["properties"])["nickname"]), "maxLength")
	}
	plain := func(edit func(*Request, map[string]any)) func(*Request, map[string]any) {
		return func(r *Request, member map[string]any) {
			r.Implementations[0].Settings = map[string]any{"destructive": true}
			delete(obj0(member["constraints"]), "members_nickname_once")
			if edit != nil {
				edit(r, member)
			}
		}
	}
	indexed := func(edit func(*Request, map[string]any)) func(*Request, map[string]any) {
		return plain(func(r *Request, member map[string]any) {
			mappings := obj0(r.Implementations[0].Content["mappings"])
			m := obj0(mappings["#/entities/Member"])
			m["indexes"] = []any{map[string]any{"fields": []any{"nickname"}}}
			mappings["#/entities/Member"] = m
			if edit != nil {
				edit(r, member)
			}
		})
	}
	for name, c := range map[string]struct {
		from, to func(*Request, map[string]any)
		what     string // what reads the column, in the error
	}{
		"a filtered index":           {nil, state, "the unique constraint members_nickname_once"},
		"a plain index":              {indexed(nil), indexed(state), "the index ix_members_nickname"},
		"no index":                   {plain(nil), plain(state), ""},
		"an index that goes with it": {nil, plain(state), ""},
	} {
		resp := Generate(widthRequest(t, widthSnapshot(t, false, c.from), c.to))
		sql := file(resp, "0002_expand.sql") + file(resp, "0002_contract.sql") + file(resp, "0003_contract.sql")
		if c.what == "" {
			if len(errorsOf(resp)) > 0 || !strings.Contains(sql, nicknameColumn+"NVARCHAR(6) NULL;") {
				t.Errorf("%s: the contract file makes the column narrower: %v\n%s", name, resp.Diagnostics, sql)
			}
			continue
		}
		if len(errorsOf(resp)) != 1 || messages(resp, c.what+" reads it") != 1 || strings.Contains(sql, nicknameColumn) {
			t.Errorf("%s: want one error that names %q and no statement: %v\n%s", name, c.what, resp.Diagnostics, sql)
		}
	}
	resp := Generate(widthRequest(t, widthSnapshot(t, false, state), nil))
	if e := file(resp, "0002_expand.sql"); len(errorsOf(resp)) > 0 || !inOrder(e, dropNickname, nicknameColumn+"NVARCHAR(80) NULL;", addNickname) {
		t.Errorf("the enum that becomes text gets wider between the two steps of the index: %v\n%s", resp.Diagnostics, e)
	}
}

// TestDifferTextWidthValueObject makes the columns of a value object wider too,
// and records the width when an entity has no other text.
func TestDifferTextWidthValueObject(t *testing.T) {
	address := func(r *Request, member map[string]any) {
		r.Specification["schemas"] = map[string]any{"Address": map[string]any{"type": "object", "required": []any{"street"}, "properties": map[string]any{
			"street": map[string]any{"type": "string", "maxLength": json.Number("200")},
		}}}
		obj0(member["properties"])["address"] = map[string]any{"$ref": "#/schemas/Address"}
	}
	resp := Generate(widthRequest(t, widthSnapshot(t, true, address), address))
	if e := file(resp, "0002_expand.sql"); !strings.Contains(e, "ALTER TABLE members ALTER COLUMN address_street NVARCHAR(400) NULL;") {
		t.Errorf("the street gets wider: %v\n%s", resp.Diagnostics, e)
	}
	if next := Generate(widthRequest(t, file(resp, SnapshotName), address)); len(next.Files) != 1 {
		t.Errorf("the run after it writes no migration: %v", next.Files)
	}
	alone := func(r *Request, member map[string]any) {
		address(r, member)
		r.Specification["entities"] = map[string]any{"Place": map[string]any{"primaryKey": []any{"id"}, "required": []any{"id", "address"}, "properties": map[string]any{
			"id": map[string]any{"type": "string", "format": "uuid"}, "address": map[string]any{"$ref": "#/schemas/Address"},
		}}}
		delete(r.Specification, "views")
		delete(r.Specification, "roles")
	}
	if snap := widthSnapshot(t, false, alone); !strings.Contains(snap, "bytePairText: true\n") {
		t.Errorf("the snapshot records the width of the only text:\n%s", snap)
	}
}
