package extract

import (
	"slices"
	"testing"
)

// TestPlainIndexColumns reads the definitions that PostgreSQL prints: a name
// in double quotes is the same name without them, and only a btree of plain
// columns of the table is plain (BUG-107).
func TestPlainIndexColumns(t *testing.T) {
	for _, c := range []struct {
		def, table string
		want       []string
	}{
		{`CREATE INDEX ix_loans_due_on ON public.loans USING btree (due_on)`, "public.loans", []string{"due_on"}},
		{`CREATE INDEX ix_loans_due_on ON ONLY public.loans USING btree (due_on, id)`, "public.loans", []string{"due_on", "id"}},
		{`CREATE INDEX ix_orders_placed_on ON "Sales".orders USING btree (placed_on)`, "Sales.orders", []string{"placed_on"}},
		{`CREATE INDEX ix_order_placed_on ON ONLY "user"."order" USING btree (placed_on)`, "user.order", []string{"placed_on"}},
		{`CREATE INDEX "IX (Label)" ON public.orders USING btree ("DueOn", label)`, "public.orders", []string{"DueOn", "label"}},
		{`CREATE INDEX a ON public."a""b" USING btree ("x, y", "f(z)", "q""r")`, `public.a"b`, []string{"x, y", "f(z)", `q"r`}},
		{`CREATE INDEX a ON "Sales".orders USING btree (placed_on)`, "sales.orders", nil},
		{`CREATE INDEX a ON "Sales".orders USING btree (placed_on DESC)`, "Sales.orders", nil},
		{`CREATE INDEX a ON "Sales".orders USING btree ("DueOn" NULLS FIRST)`, "Sales.orders", nil},
		{`CREATE INDEX a ON "Sales".orders USING btree (label COLLATE "C")`, "Sales.orders", nil},
		{`CREATE INDEX a ON "Sales".orders USING btree (label text_pattern_ops)`, "Sales.orders", nil},
		{`CREATE INDEX a ON "Sales".orders USING btree (lower((label)::text))`, "Sales.orders", nil},
		{`CREATE INDEX a ON "Sales".orders USING btree (label) INCLUDE ("DueOn")`, "Sales.orders", nil},
		{`CREATE INDEX a ON "Sales".orders USING btree (label) WHERE (placed_on IS NOT NULL)`, "Sales.orders", nil},
		{`CREATE INDEX a ON "Sales".orders USING hash (label)`, "Sales.orders", nil},
		{`CREATE UNIQUE INDEX a ON "Sales".orders USING btree (label)`, "Sales.orders", nil},
	} {
		got, plain := plainIndexColumns(c.def, c.table)
		if plain != (c.want != nil) || !slices.Equal(got, c.want) {
			t.Errorf("plainIndexColumns(%s, %s) = %q, %v; want %q, %v", c.def, c.table, got, plain, c.want, c.want != nil)
		}
	}
}

// TestNotPlainReason reads definitions as PostgreSQL 18 prints them: the
// reason names each thing that the index has and no other, also when a name
// or a string holds the words of another part (BUG-124). A definition of
// another form or of another table gets that as its reason.
func TestNotPlainReason(t *testing.T) {
	const notes, odd = "public.notes", "odd.T"
	const unread = "the reader cannot read this definition as an index of "
	for _, c := range []struct{ def, table, want string }{
		{`CREATE INDEX notes_collation ON public.notes USING btree (label COLLATE "C")`, notes, "this one has a collation"},
		{`CREATE INDEX notes_operator_class ON public.notes USING btree (label text_pattern_ops)`, notes, "this one has an operator class"},
		{`CREATE INDEX notes_parameter ON public.notes USING btree (label) WITH (fillfactor='70')`, notes, "this one has a storage parameter"},
		{`CREATE INDEX notes_condition ON public.notes USING btree (label) WHERE (shelf <> ''::text)`, notes, "this one has a condition"},
		{`CREATE INDEX notes_expression ON public.notes USING btree (lower(label))`, notes, "this one has an expression"},
		{`CREATE INDEX notes_included ON public.notes USING btree (label) INCLUDE (shelf)`, notes, "this one has included columns"},
		{`CREATE INDEX notes_method ON public.notes USING gin (tags)`, notes, "this one has a method other than btree"},
		{`CREATE INDEX notes_nulls ON public.notes USING btree (label) NULLS NOT DISTINCT`, notes, "this one has NULLS NOT DISTINCT"},
		{`CREATE INDEX notes_order ON ONLY public.notes USING btree (written_on DESC)`, notes, "this one has an order"},
		{`CREATE INDEX notes_all ON public.notes USING btree (lower(label) COLLATE "C" text_pattern_ops DESC, shelf) INCLUDE (written_on) WITH (fillfactor='70') WHERE (shelf <> 'a) WITH (b'::text)`, notes,
			"this one has an expression, a collation, an operator class, an order, included columns, a storage parameter and a condition"},
		{`CREATE INDEX i01 ON odd."T" USING btree ("a() DESC" COLLATE odd."My Coll" odd.my_ops NULLS FIRST)`, odd, "this one has a collation, an operator class and an order"},
		{`CREATE INDEX i02 ON odd."T" USING gist (b gist_trgm_ops (siglen='32'))`, odd, "this one has a method other than btree and an operator class"},
		{`CREATE INDEX i03 ON odd."T" USING btree (EXTRACT(year FROM d))`, odd, "this one has an expression"},
		{`CREATE INDEX i04 ON odd."T" USING btree (((b || '\ '')" ('::text)))`, odd, "this one has an expression"},
		{`CREATE INDEX i05 ON odd."T" USING btree (COALESCE(b, 'x)'::text) DESC NULLS LAST)`, odd, "this one has an expression and an order"},
		{`CREATE INDEX i06 ON odd."T" USING btree (odd."F x"(b))`, odd, "this one has an expression"},
		{`CREATE INDEX i07 ON odd."T" USING btree (b) WHERE ok`, odd, "this one has a condition"},
		{`CREATE INDEX i11 ON odd."T" USING brin (d) WITH (pages_per_range='4')`, odd, "this one has a method other than btree and a storage parameter"},
		{`CREATE INDEX i13 ON odd."T" USING btree (TRIM(BOTH 'x'::text FROM b), GREATEST(b, 'c'::text), NULLIF(b, ''::text))`, odd, "this one has an expression"},
		{`CREATE INDEX i15 ON odd."T" USING btree (b) NULLS NOT DISTINCT WITH (deduplicate_items=off) WHERE (b ~~ 'x%'::text)`, odd, "this one has NULLS NOT DISTINCT, a storage parameter and a condition"},
		{"CREATE INDEX i17 ON odd.\"T\" USING btree (((id)::bigint), (ARRAY[b]), (\nCASE\n    WHEN ok THEN 1\n    ELSE 2\nEND))", odd, "this one has an expression"},
		{`CREATE INDEX i18 ON odd."T" USING btree (b DESC NULLS LAST, id NULLS FIRST)`, odd, "this one has an order"},
		{`CREATE INDEX a ON odd."T" USING btree (id, b COLLATE "C")`, odd, "this one has a collation"},
		{`CREATE INDEX a ON odd."T" USING btree (b)`, notes, unread + notes},
		{`CREATE INDEX a ON odd."T" USING btree (b DESC)`, notes, unread + notes},
		{`CREATE INDEX a ON odd."T" USING btree (b DESC)`, "odd.t", unread + "odd.t"},
		{`CREATE INDEX "a ON odd.x" ON ONLY "o ""d"."T" USING btree (b DESC)`, `o "d.T`, "this one has an order"},
		{`CREATE INDEX a ON odd."T" USING btree (b) TABLESPACE fast`, odd, unread + odd},
		{`CREATE INDEX a ON odd."T" USING btree (b + 1)`, odd, unread + odd},
		{`CREATE INDEX a ON odd."T" USING btree (lower(b)`, odd, unread + odd},
		{`CREATE INDEX a ON odd."T" USING btree ("b)`, odd, unread + odd},
		{``, odd, unread + odd},
	} {
		if got := notPlainReason(c.def, c.table); got != c.want {
			t.Errorf("notPlainReason(%s, %s) = %q; want %q", c.def, c.table, got, c.want)
		}
		if _, plain := plainIndexColumns(c.def, c.table); plain {
			t.Errorf("plainIndexColumns(%s, %s) reads a plain index, so its reason is never given", c.def, c.table)
		}
	}
}
