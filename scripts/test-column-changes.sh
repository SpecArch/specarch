#!/usr/bin/env bash
# Asks SQL Server which changes of a column it refuses while something reads the
# column, and applies the migrations that specarch-gen-sql writes for them.
#
#   ACCEPT_SQLSERVER_LICENCE=yes bash scripts/test-column-changes.sh
#
# 1. Each fact of ADR-275: a change of a column under an index, a key, a check or
#    a default, and whether the server takes it.
# 2. The migrations of the case generate-sql-read-column-sqlserver-upgrade, with
#    rows between them. The table must then have the columns, constraints and
#    indexes of the first migration of generate-sql-read-column-sqlserver.
#
# PODMAN names the container command (default podman). IMAGE names another image,
# such as another version.
if [ -z "${BASH_VERSION:-}" ]; then exec bash "$0" "$@"; fi
set -u
cd "$(dirname "$0")/.." || exit 1
[ "${ACCEPT_SQLSERVER_LICENCE:-}" = yes ] || { echo "set ACCEPT_SQLSERVER_LICENCE=yes to accept the licence of the image"; exit 2; }
read -r -a podman <<<"${PODMAN:-podman}"
c=specarch-columns-$$
work=$(mktemp -d) || exit 1
cleanup() {
	"${podman[@]}" rm -f "$c" >/dev/null 2>&1
	rm -rf "${work:?}"
}
trap cleanup EXIT
bad=0
fail() { echo "FAILED: $*"; bad=1; }
"${podman[@]}" run -d --name "$c" -e ACCEPT_EULA=Y -e MSSQL_PID=Developer -e MSSQL_SA_PASSWORD='Specarch-test-1' "${IMAGE:-mcr.microsoft.com/mssql/server:2022-CU21-ubuntu-22.04}" >/dev/null || exit 1
run() { "${podman[@]}" exec -i "$c" /opt/mssql-tools18/bin/sqlcmd -C -b -I -h -1 -W -w 4000 -S localhost -U sa -P 'Specarch-test-1' -i /dev/stdin "$@"; }
ready=
for ((i = 0; i < 120; i++)); do
	echo 'SELECT 1;' | run 2>/dev/null | grep -q '^1' && ready=yes && break
	sleep 1
done
[ -n "$ready" ] || { echo "sqlserver did not answer in 120 tries"; "${podman[@]}" logs "$c" 2>&1 | tail -20; exit 1; }

# Part 1: the facts. Each line has the answer that the server must give, the type
# of the column c of a new table, what reads it, and the change. TT is the table,
# and TTp is a table with the key code.
facts() { cat <<'X'
refuse|NVARCHAR(40) NULL|CREATE INDEX i_TT ON TT (c)|ALTER TABLE TT ALTER COLUMN c NVARCHAR(40) NOT NULL
refuse|INT NULL|CREATE INDEX i_TT ON TT (id, c)|ALTER TABLE TT ALTER COLUMN c INT NOT NULL
refuse|NVARCHAR(40) NULL|CREATE UNIQUE INDEX i_TT ON TT (c) WHERE c IS NOT NULL|ALTER TABLE TT ALTER COLUMN c NVARCHAR(40) NOT NULL
refuse|NVARCHAR(40) NULL|CREATE UNIQUE INDEX i_TT ON TT (id) WHERE c = 'x'|ALTER TABLE TT ALTER COLUMN c NVARCHAR(40) NOT NULL
refuse|NVARCHAR(40) NULL|ALTER TABLE TT ADD CONSTRAINT u_TT UNIQUE (c)|ALTER TABLE TT ALTER COLUMN c NVARCHAR(40) NOT NULL
accept|NVARCHAR(40) NULL|ALTER TABLE TT ADD CONSTRAINT k_TT CHECK (c <> 'x')|ALTER TABLE TT ALTER COLUMN c NVARCHAR(40) NOT NULL
accept|NVARCHAR(40) NULL|ALTER TABLE TT ADD DEFAULT 'x' FOR c|ALTER TABLE TT ALTER COLUMN c NVARCHAR(40) NOT NULL
accept|NVARCHAR(40) NULL|ALTER TABLE TT ADD CONSTRAINT f_TT FOREIGN KEY (c) REFERENCES TTp (code)|ALTER TABLE TT ALTER COLUMN c NVARCHAR(40) NOT NULL
refuse|NVARCHAR(40) NOT NULL|CREATE INDEX i_TT ON TT (c)|ALTER TABLE TT ALTER COLUMN c NVARCHAR(30) NOT NULL
refuse|NVARCHAR(40) NOT NULL|CREATE UNIQUE INDEX i_TT ON TT (id) WHERE c = 'x'|ALTER TABLE TT ALTER COLUMN c NVARCHAR(30) NOT NULL
refuse|NVARCHAR(40) NOT NULL|ALTER TABLE TT ADD CONSTRAINT u_TT UNIQUE (c)|ALTER TABLE TT ALTER COLUMN c NVARCHAR(30) NOT NULL
refuse|DECIMAL(9,2) NOT NULL|CREATE INDEX i_TT ON TT (c)|ALTER TABLE TT ALTER COLUMN c DECIMAL(5,2) NOT NULL
refuse|NVARCHAR(40) NOT NULL|ALTER TABLE TT ADD CONSTRAINT k_TT PRIMARY KEY (c)|ALTER TABLE TT ALTER COLUMN c NVARCHAR(30) NOT NULL
refuse|NVARCHAR(40) NOT NULL|ALTER TABLE TT ADD CONSTRAINT f_TT FOREIGN KEY (c) REFERENCES TTp (code)|ALTER TABLE TT ALTER COLUMN c NVARCHAR(30) NOT NULL
accept|NVARCHAR(40) NOT NULL|ALTER TABLE TT ADD CONSTRAINT k_TT CHECK (c <> 'x')|ALTER TABLE TT ALTER COLUMN c NVARCHAR(30) NOT NULL
accept|NVARCHAR(40) NOT NULL|ALTER TABLE TT ADD DEFAULT 'x' FOR c|ALTER TABLE TT ALTER COLUMN c NVARCHAR(30) NOT NULL
accept|NVARCHAR(40) NOT NULL|CREATE INDEX i_TT ON TT (c)|ALTER TABLE TT ALTER COLUMN c NVARCHAR(40) NULL
accept|NVARCHAR(40) NOT NULL|ALTER TABLE TT ADD CONSTRAINT u_TT UNIQUE (c)|ALTER TABLE TT ALTER COLUMN c NVARCHAR(40) NULL
refuse|NVARCHAR(40) NOT NULL|CREATE UNIQUE INDEX i_TT ON TT (id) WHERE c = 'x'|ALTER TABLE TT ALTER COLUMN c NVARCHAR(40) NULL
refuse|NVARCHAR(40) NULL|ALTER TABLE TT ADD CONSTRAINT u_TT UNIQUE (c)|INSERT INTO TT (id, c) VALUES (1, NULL), (2, NULL)
accept|NVARCHAR(40) NULL|CREATE UNIQUE INDEX i_TT ON TT (c) WHERE c IS NOT NULL|INSERT INTO TT (id, c) VALUES (1, NULL), (2, NULL)
refuse|NVARCHAR(40) NULL|ALTER TABLE TT ADD CONSTRAINT u_TT UNIQUE (c)|DROP INDEX u_TT ON TT
X
}
n=0
facts | while IFS='|' read -r want type reader change; do
	n=$((n + 1))
	q() { sed "s/TT/t$n/g; s/'/''/g" <<<"$1"; }
	cat <<X
BEGIN TRY
EXEC('$(q "CREATE TABLE TTp (code NVARCHAR(40) NOT NULL PRIMARY KEY); CREATE TABLE TT (id INT NOT NULL, c $type);")');
EXEC('$(q "$reader")');
END TRY BEGIN CATCH PRINT 'the fact $n has no table: ' + ERROR_MESSAGE(); END CATCH;
BEGIN TRY EXEC('$(q "$change")'); PRINT '$n accept'; END TRY
BEGIN CATCH PRINT '$n refuse Msg ' + CAST(ERROR_NUMBER() AS VARCHAR(10)); END CATCH;
X
done >"$work/facts.sql"
run <"$work/facts.sql" >"$work/answers" 2>&1 || fail "the facts did not run"
grep -E 'has no table|^Msg|^Sqlcmd' "$work/answers" && fail "a fact did not run"
n=0
while IFS='|' read -r want type reader change; do
	n=$((n + 1))
	got=$(grep "^$n " "$work/answers" | cut -d' ' -f2-)
	case $got in
	"$want"*) echo "$got: $change ($type; $reader)" ;;
	*) fail "want $want, got '$got': $change ($type; $reader)" ;;
	esac
done < <(facts)

# Part 2: the migrations of the cases.
new=spec/tests/generate-sql-read-column-sqlserver
printf 'CREATE DATABASE fresh;\nGO\nCREATE DATABASE upgraded;\nGO\n' | run || fail "no database"
# try DATABASE WHAT applies the SQL on standard input, which must succeed.
try() {
	local out
	if out=$({ cat; printf '\nGO\n'; } | run -d "$1" 2>&1); then echo "$1: applied $2"; else fail "$1: $2: $out"; fi
}
# refused WHAT runs the SQL on standard input, whose row a unique constraint or
# index must refuse.
refused() {
	local out
	out=$(run -d upgraded 2>&1)
	if grep -qE 'Msg (2601|2627),' <<<"$out"; then echo "upgraded: refused $1"; else fail "upgraded: took $1: $out"; fi
}
# part NUMBER COLUMNS VALUES is a row with a code of its own.
part() {
	echo "INSERT INTO part (id, code, bin, place, state, size, tag${2:+, $2}) VALUES ('00000000-0000-0000-0000-00000000000$1', 'c$1', 'b$1', 'desk', 'open', 1.5, 't$1'${3:+, $3});"
}
try fresh "0001_expand.sql" <"$new/expected/migrations/0001_expand.sql"
try upgraded "0001_expand.sql of the older design" <"$new-upgrade/migrations/0001_expand.sql"
try upgraded "a row of the older design" <<<"INSERT INTO branch VALUES ('main'); $(part 1 'batch, crate, lot' "'x1', 'x1', 'a'")"
try upgraded "0002_expand.sql" <"$new-upgrade/expected/migrations/0002_expand.sql"
try upgraded "two rows with NULL in each field that is or was optional" <<<"$(part 2 '' '') $(part 3 '' '')"
refused "a second batch between the two files" <<<"$(part 4 batch "'x1'")"
try upgraded "a value in each field that becomes required" <<<"UPDATE part SET serial = code, maker = code, grade = code, ticket = code, branch_code = 'main';"
try upgraded "0003_contract.sql" <"$new-upgrade/expected/migrations/0003_contract.sql"
all='serial, maker, grade, ticket, branch_code'
try upgraded "two more rows with NULL in each optional field" <<<"$(part 5 "$all" "'s5', 'm', 'g5', 'k5', 'main'") $(part 6 "$all" "'s6', 'm', 'g6', 'k6', 'main'")"
refused "a second serial" <<<"$(part 7 "$all" "'s6', 'm', 'g7', 'k7', 'main'")"
refused "a second batch" <<<"$(part 8 "$all, batch" "'s8', 'm', 'g8', 'k8', 'main', 'x1'")"

# schema lists the columns, the constraints and the indexes of a database.
schema() { run -d "$1" <<'X'
SET NOCOUNT ON;
SELECT 'column', t.name, c.name, y.name, c.max_length, c.precision, c.scale, c.is_nullable
FROM sys.columns c JOIN sys.tables t ON t.object_id = c.object_id JOIN sys.types y ON y.user_type_id = c.user_type_id
ORDER BY t.name, c.name;
SELECT 'index', t.name, i.name, i.type_desc, i.is_unique, i.is_unique_constraint, i.is_primary_key, STRING_AGG(c.name, ',') WITHIN GROUP (ORDER BY k.key_ordinal), i.filter_definition
FROM sys.indexes i JOIN sys.tables t ON t.object_id = i.object_id JOIN sys.index_columns k ON k.object_id = i.object_id AND k.index_id = i.index_id
JOIN sys.columns c ON c.object_id = k.object_id AND c.column_id = k.column_id
GROUP BY t.name, i.name, i.type_desc, i.is_unique, i.is_unique_constraint, i.is_primary_key, i.filter_definition ORDER BY t.name, i.name;
SELECT 'check', name, definition FROM sys.check_constraints ORDER BY name;
SELECT 'foreign key', name, OBJECT_NAME(referenced_object_id), delete_referential_action_desc FROM sys.foreign_keys ORDER BY name;
GO
X
}
schema fresh >"$work/fresh" || fail "no schema of fresh"
schema upgraded >"$work/upgraded" || fail "no schema of upgraded"
grep -q '^index part part_code_once' "$work/fresh" || fail "the schema lists no index: $(cat "$work/fresh")"
if diff "$work/fresh" "$work/upgraded"; then
	echo "the $(wc -l <"$work/fresh" | tr -d ' ') columns, indexes, checks and keys of the two tables are the same"
else
	fail "the upgraded table differs from a first migration (<)"
fi
[ "$bad" = 0 ] && echo "all passed"
exit "$bad"
