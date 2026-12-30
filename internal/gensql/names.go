package gensql

import (
	"fmt"
	"strings"
)

// Names that are keywords. An engine refuses some of its keywords as the bare
// name of a table, a column or another object. A statement writes such a name
// in the quotes of the dialect, and each other name without quotes. The engine
// folds a bare name, to lower case on PostgreSQL and to upper case on Oracle, so
// the quoted name has that case, and a query without quotes elsewhere finds the
// same object. The snapshot, the schema for another generator and each message
// keep the name as it is.

// refusedNames are the keywords that each engine refuses bare as the name of a
// table, a column, a view, an index, a constraint or a schema.
// scripts/test-sql-names.sh asks the engines for them: PostgreSQL 14, 17 and
// 18, MariaDB 10.6, 11.4 and 11.8, SQL Server 2022 and Oracle Database 23.9.
var refusedNames = map[string]map[string]bool{
	"postgresql": wordSet(`
		all analyse analyze and any array as asc asymmetric authorization binary both case
		cast check collate collation column concurrently constraint create cross
		current_catalog current_date current_role current_schema current_time
		current_timestamp current_user default deferrable desc distinct do else end except
		false fetch for foreign freeze from full grant group having ilike in initially inner
		intersect into is isnull join lateral leading left like limit localtime
		localtimestamp natural not notnull null offset on only or order outer overlaps
		placing primary references returning right select session_user similar some
		symmetric system_user table tablesample then to trailing true union unique user
		using variadic verbose when where window with`),
	"sqlserver": wordSet(`
		add all alter and any as asc authorization backup begin between break browse bulk by
		cascade case check checkpoint close clustered coalesce collate column commit compute
		connection constraint contains containstable continue convert create cross current
		current_date current_time current_timestamp current_user cursor database dbcc
		deallocate declare default delete deny desc distinct distributed double drop else
		end errlvl escape except exec execute exists exit external fetch file fillfactor for
		foreign freetext freetexttable from full function goto grant group having holdlock
		identity identity_insert identitycol if in index inner insert intersect into is join
		key kill left like lineno merge national nocheck nonclustered not null nullif of off
		offsets on open opendatasource openquery openrowset openxml option or order outer
		over percent pivot plan primary print proc procedure public raiserror read readtext
		reconfigure references replication restore restrict return revert revoke right
		rollback rowcount rowguidcol rule save schema select semantickeyphrasetable
		semanticsimilaritydetailstable semanticsimilaritytable session_user set setuser
		shutdown some statistics system_user table tablesample textsize then to top tran
		transaction trigger truncate try_convert tsequal union unique unpivot update
		updatetext use user values varying view waitfor when where while with writetext`),
	"oracle": wordSet(`
		access add all alter and any as asc audit between binary_double_infinity
		binary_double_nan binary_float_infinity binary_float_nan by char check cluster
		column comment compress connect connect_by_iscycle connect_by_isleaf connect_by_root
		create current current_date current_partset_key current_shard_key current_timestamp
		date dbtimezone decimal default delete desc distinct drop else except exclusive
		exists external file float for from grant graph_table graphql group having
		identified immediate in increment index initial insert integer intersect into is
		json_exists json_expand_array json_table jsonize lateral level like like2 like4
		likec localtimestamp lock long maxextents member minus mlslabel mode modify
		no_common_data no_containers no_cross_container no_object_link no_root_sw_for_local
		noaudit nocompress not nowait null number of offline on online option or
		ora_invoking_user ora_invoking_userid ora_invoking_xs_user ora_invoking_xs_user_guid
		order pctfree prior public raw regexp_like relational rename resource revoke row
		rowid rownum rows select session sessiontimezone set shards share shell size
		smallint some start submultiset successful synonym sys_edc_no_cache
		sys_op_enforce_not_null$ sys_uxt_no_updates sysdate systimestamp table then to
		trigger uid union unique update user validate values varchar varchar2 vector_chunks
		view whenever where with xmlcomment xmlelement xmlexists xmlpi xmltable xpathtable`),
	"mariadb": wordSet(`
		accessible add all alter analyze and as asc asensitive before between bigint binary
		blob both by call cascade case change char character check collate column condition
		constraint continue convert create cross current_date current_role current_time
		current_timestamp current_user cursor databases day_hour day_microsecond day_minute
		day_second dec decimal declare default delayed delete delete_domain_id desc describe
		deterministic distinct distinctrow div do_domain_ids double drop dual each else
		elseif enclosed escaped except exists exit explain false fetch float float4 float8
		for force foreign from fulltext grant group having high_priority hour_microsecond
		hour_minute hour_second if ignore ignore_domain_ids in index infile inner inout
		insensitive insert int int1 int2 int3 int4 int8 integer intersect interval into is
		iterate join key keys kill leading leave left like limit linear lines load localtime
		localtimestamp lock long longblob longtext loop low_priority
		master_demote_to_replica master_demote_to_slave master_ssl_verify_server_cert match
		maxvalue mediumblob mediumint mediumtext middleint minute_microsecond minute_second
		mod modifies natural no_write_to_binlog not null numeric offset on optimize
		optionally or order out outer outfile over page_checksum parse_vcol_expr partition
		portion precision primary procedure purge range read read_write reads real recursive
		ref_system_id references regexp release rename repeat replace require resignal
		restrict return returning revoke right rlike row_number rows schemas
		second_microsecond select sensitive separator set show signal smallint spatial
		specific sql sql_after_gtids sql_before_gtids sql_big_result sql_calc_found_rows
		sql_small_result sqlexception sqlstate sqlwarning ssl starting stats_auto_recalc
		stats_persistent stats_sample_pages straight_join table terminated then tinyblob
		tinyint tinytext to trailing trigger true undo union unique unlock unsigned update
		usage use using utc_date utc_time utc_timestamp values varbinary varchar
		varcharacter varying vector when where while with write xor year_month zerofill`),
}

func wordSet(words string) map[string]bool {
	out := map[string]bool{}
	for _, w := range strings.Fields(words) {
		out[w] = true
	}
	return out
}

// refusedInQuotes are the names that an engine refuses in quotes too, by what
// they name.
var refusedInQuotes = map[string]map[string]string{
	"postgresql": {"a database role": "none"},
	"sqlserver":  {"a namespace": "public"},
	"oracle":     {"a column": "rowid"},
	"mariadb":    {"an index": "primary", "a unique constraint": "primary"},
}

// refusedName reports a name that the engine refuses in quotes too, once at each
// element.
func (g *gen) refusedName(path, what, name string) {
	word := refusedInQuotes[g.dialect][what]
	if word == "" || !strings.EqualFold(name, word) {
		return
	}
	message := fmt.Sprintf("%s refuses the name %s for %s, also in quotes; give it another name", g.dialect, name, what)
	for _, d := range g.diags {
		if d.Path == path && d.Message == message {
			return // a role has a policy on each table with a rows rule
		}
	}
	g.problem(path, "%s", message)
}

// sqlName is a name as a statement of the dialect writes it: in quotes where the
// engine refuses it bare.
func sqlName(dialect, name string) string {
	if !refusedNames[dialect][strings.ToLower(name)] {
		return name
	}
	switch dialect {
	case "sqlserver":
		return "[" + name + "]"
	case "mariadb":
		return "`" + name + "`"
	case "oracle":
		return `"` + strings.ToUpper(name) + `"`
	}
	return `"` + strings.ToLower(name) + `"`
}

// bareName is a name that sqlName wrote, without its quotes.
func bareName(name string) string {
	return strings.NewReplacer(`"`, "", "`", "", "[", "", "]", "").Replace(name)
}

// name is sqlName in the dialect of the target. bareNames leaves the name as an
// older generator wrote it, for a comparison with the snapshot of one.
func (g *gen) name(name string) string {
	if g.bareNames {
		return name
	}
	return sqlName(g.dialect, name)
}

// names is name for each of a list, with commas between them.
func (g *gen) names(names []string) string {
	var out []string
	for _, n := range names {
		out = append(out, g.name(n))
	}
	return strings.Join(out, ", ")
}

// sql is the name of a table or a view in a statement.
func (t tableRef) sql(dialect string) string { return t.sqlIn(dialect, t.name) }

// sqlIn is the name of an index in the namespace of the table in a statement.
func (t tableRef) sqlIn(dialect, name string) string {
	return tableRef{sqlName(dialect, t.namespace), sqlName(dialect, name)}.full()
}
