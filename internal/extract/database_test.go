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
