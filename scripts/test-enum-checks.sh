#!/usr/bin/env bash
# Applies the SQL that specarch-gen-sql writes for an enum field to real
# database engines and tries words on it: the values of the enum, an unknown
# word, a value in another case and a value with a trailing space.
#
#   sh scripts/test-enum-checks.sh postgresql mariadb [sqlserver] [oracle]
#
# A first migration is generated for each engine from the project of the case
# generate-sql-enum-check-mariadb-upgrade. For mariadb and sqlserver the
# recorded first migration of the engine's upgrade case (an older generator's)
# is applied too, then the migrations that the generator writes after it.
# For sqlserver the projects of generate-sql-text-sqlserver and of its upgrade
# case are run the same way. They hold letters that the code page of the
# database does not have, in an enum, a default, a check and a filtered index.
# The projects of generate-sql-enum-width-sqlserver have an enum whose longest
# value is two emoji, each of them two byte-pairs in the width of the column.
# The projects of generate-sql-text-width-sqlserver have text columns, and each
# is tried with a text of maxLength emoji. A text of that project then gets a
# maxLength, and what stops such a change on the engine is tried too.
# For mariadb the projects of generate-sql-text-mariadb are run, which hold a
# backslash in an enum, a default, a check and the seed rows. They run in the
# server's mode, and in NO_BACKSLASH_ESCAPES too.
# The project of generate-sql-typed-enum-<engine> is run on each engine: an
# enum of integers, dates and each other type that has a row of its own. Its
# seed rows are applied, and its table is made by three upgrades too: from no
# enum, to another value and a wider decimal, and back to the narrow decimal.
# The table without the enums has a date-time with a default, which must be the
# instant of the design. For mariadb such a default of an older generator is
# set again by the next migration. For oracle a date, a time and base64 have a
# default too, with the enums and without them. The next migration sets the
# defaults of an older generator again: Oracle took a date in a session with its
# format, and base64 that is also hexadecimal digits as other bytes.
# For mariadb the project of generate-sql-default-mariadb-upgrade is run, whose
# next migrations write each column with a default again. A row that names no
# value takes each default after the expand file and after the contract file.
#
# PODMAN names the container command (default podman). SPECARCH_BIN names a
# folder that holds specarch, specarch-gen-sql and specarch-gen-seed; without
# it they are built.
# SQL Server and Oracle run only when ACCEPT_SQLSERVER_LICENCE=yes or
# ACCEPT_ORACLE_LICENCE=yes says that the person accepted the licence of the
# image.
if [ -z "${BASH_VERSION:-}" ]; then exec bash "$0" "$@"; fi
set -u
cd "$(dirname "$0")/.." || exit 1
read -r -a podman <<<"${PODMAN:-podman}"
engines=("$@")
[ ${#engines[@]} -gt 0 ] || engines=(postgresql mariadb)

work=$(mktemp -d) || exit 1
containers=()
cleanup() {
	for c in ${containers[@]+"${containers[@]}"}; do "${podman[@]}" rm -f "$c" >/dev/null 2>&1; done
	rm -rf "${work:?}"
}
trap cleanup EXIT

bin=${SPECARCH_BIN:-} build=
if [ -z "$bin" ]; then
	bin=$work/bin
	mkdir -p "$bin"
	go build -o "$bin/" ./cmd/specarch ./cmd/specarch-gen-sql ./cmd/specarch-gen-seed & # while the first server starts
	build=$!
fi

bad=0
fail() { echo "FAILED: $*"; bad=1; }

# project DIALECT DIR writes the case's project with the dialect into DIR.
project() {
	mkdir -p "$2"
	cp -R spec/tests/generate-sql-enum-check-mariadb-upgrade/project "$2/"
	sed "s/dialect: mariadb/dialect: $1/" spec/tests/generate-sql-enum-check-mariadb-upgrade/project/implementation/go/case.go.specarch-implementation.yaml \
		>"$2/project/implementation/go/case.go.specarch-implementation.yaml"
}
# generate DIR [TARGET] runs the generator of the target, sql when none is given.
generate() { (cd "$1" && PATH="$bin:$PATH" "$bin/specarch" generate "${2:-sql}" --unapproved project); }

name() { echo "specarch-enum-$1-$$"; }

# sql ENGINE runs the SQL on standard input; it fails when a statement does.
sql() {
	case $1 in
	postgresql) "${podman[@]}" exec -i "$(name "$1")" psql -v ON_ERROR_STOP=1 -q -U postgres -d "$db" ;;
	mariadb) "${podman[@]}" exec -i "$(name "$1")" mariadb -uroot -ptest "$db" ;;
	sqlserver) "${podman[@]}" exec -i "$(name "$1")" /opt/mssql-tools18/bin/sqlcmd -C -b -I -S localhost -U sa -P 'Specarch-test-1' -d "$db" -i /dev/stdin ;;
	oracle) { echo 'WHENEVER SQLERROR EXIT FAILURE'; cat; echo 'COMMIT;'; } | "${podman[@]}" exec -i "$(name "$1")" sqlplus -s -L "$db/test@//localhost/FREEPDB1" ;;
	esac
}

# database ENGINE NAME makes an empty database and sets db to it.
database() {
	case $1 in
	postgresql) db=postgres; echo "CREATE DATABASE $2;" | sql "$1" >/dev/null || return 1 ;;
	mariadb) db=mysql; echo "CREATE DATABASE $2;" | sql "$1" >/dev/null || return 1 ;;
	sqlserver) db=master; printf 'CREATE DATABASE %s;\nGO\n' "$2" | sql "$1" >/dev/null || return 1 ;;
	oracle)
		local out
		out=$(printf 'WHENEVER SQLERROR EXIT FAILURE\nCREATE USER %s IDENTIFIED BY test;\nGRANT CREATE SESSION, CREATE TABLE, UNLIMITED TABLESPACE TO %s;\n' "$2" "$2" |
			"${podman[@]}" exec -i "$(name oracle)" sqlplus -s -L system/test@//localhost/FREEPDB1 2>&1) || { echo "$out"; return 1; }
		;;
	esac
	db=$2
}

start() {
	local c i
	c=$(name "$1")
	containers+=("$c")
	case $1 in
	postgresql) "${podman[@]}" run -d --name "$c" -e POSTGRES_PASSWORD=test docker.io/library/postgres:17.6-alpine >/dev/null ;;
	mariadb) "${podman[@]}" run -d --name "$c" -e MARIADB_ROOT_PASSWORD=test docker.io/library/mariadb:11.4.5 >/dev/null ;;
	sqlserver)
		[ "${ACCEPT_SQLSERVER_LICENCE:-}" = yes ] || { echo "set ACCEPT_SQLSERVER_LICENCE=yes to accept the licence of SQL Server"; return 1; }
		"${podman[@]}" run -d --name "$c" -e ACCEPT_EULA=Y -e MSSQL_PID=Developer -e MSSQL_SA_PASSWORD='Specarch-test-1' mcr.microsoft.com/mssql/server:2022-CU21-ubuntu-22.04 >/dev/null
		;;
	oracle)
		[ "${ACCEPT_ORACLE_LICENCE:-}" = yes ] || { echo "set ACCEPT_ORACLE_LICENCE=yes to accept the licence of Oracle Database Free"; return 1; }
		"${podman[@]}" run -d --name "$c" -e ORACLE_PWD=test container-registry.oracle.com/database/free:23.9.0.0-lite >/dev/null
		;;
	esac || return 1
	for ((i = 0; i < 300; i++)); do
		case $1 in
		postgresql) "${podman[@]}" exec "$c" psql -h 127.0.0.1 -U postgres -c 'SELECT 1' >/dev/null 2>&1 && return 0 ;;
		mariadb) "${podman[@]}" exec "$c" mariadb -h127.0.0.1 -uroot -ptest -e 'SELECT 1' >/dev/null 2>&1 && return 0 ;;
		sqlserver) "${podman[@]}" exec "$c" /opt/mssql-tools18/bin/sqlcmd -C -b -S localhost -U sa -P 'Specarch-test-1' -Q 'SELECT 1' >/dev/null 2>&1 && return 0 ;;
		oracle) echo 'SELECT 1 FROM dual;' | "${podman[@]}" exec -i "$c" sqlplus -s -L system/test@//localhost/FREEPDB1 2>/dev/null | grep -q '^[[:space:]]*1' && return 0 ;;
		esac
		[ $((i % 15)) -ne 14 ] || echo "waiting for $1 to answer, try $((i + 1)) of 300"
		sleep 2
	done
	echo "$1 did not answer in 600 seconds"
	if [ "$1" = oracle ]; then echo 'SELECT 1 FROM dual;' | "${podman[@]}" exec -i "$c" sqlplus -s -L system/test@//localhost/FREEPDB1 2>&1 | head -20; fi
	"${podman[@]}" logs "$c" 2>&1 | tail -20
	return 1
}

# try ENGINE accept|refuse STATUS CHANNEL inserts one loan and compares what
# the engine does with what the design says.
count=0
try() {
	local engine=$1 want=$2 status=$3 channel=$4 out got
	count=$((count + 1))
	out=$(printf "INSERT INTO loan (id, status, channel) VALUES ('22222222-2222-2222-2222-%012d', %s, %s);\n%s" \
		"$count" "$status" "$channel" "$([ "$engine" = sqlserver ] && echo GO)" | sql "$engine" 2>&1) && got=accept || got=refuse
	if [ "$got" = accept ]; then
		echo "$engine: status $status, channel $channel: accepted"
	else
		echo "$engine: status $status, channel $channel: refused: $(grep -iE 'ORA-|violat|constraint|Msg |^error:' <<<"$out" | head -1)"
		# Oracle reads '' as NULL, so NOT NULL refuses it (ORA-01400), not the check.
		grep -qiE 'check|constraint|ORA-02290' <<<"$out" ||
			{ [ "$engine" = oracle ] && [ "$status" = "''" ] && grep -q 'ORA-01400' <<<"$out"; } ||
			{ [ "$engine" = oracle ] && [ "$status" = "'returned '" ] && grep -q 'ORA-12899' <<<"$out"; } ||
			fail "$engine refused $status, $channel for another reason: $out"
	fi
	[ "$got" = "$want" ] || fail "$engine: status $status, channel $channel: the design says $want"
}

words() {
	# The longest value plus a space is wider than the column. PostgreSQL,
	# MariaDB and SQL Server cut the space and store the value; Oracle refuses.
	try "$1" "$([ "$1" = oracle ] && echo refuse || echo accept)" "'returned '" "'web'"
	try "$1" accept "'open'" "'web'"
	try "$1" accept "'returned'" "'desk'"
	try "$1" accept "'open'" NULL
	try "$1" refuse "'lost'" "'web'"
	try "$1" refuse "'OPEN'" "'web'"
	try "$1" refuse "'open '" "'web'"
	try "$1" refuse "''" "'web'"
	try "$1" refuse "'open'" "'WEB'"
	try "$1" refuse "'open'" "'web '"
}

# apply ENGINE FILE applies a generated migration. SQL Server reads it in
# one batch.
apply() {
	local out
	if out=$({ cat "$2"; if [ "$1" = sqlserver ]; then printf '\nGO\n'; fi; } | sql "$1" 2>&1); then
		echo "$1: applied $(basename "$2")"
	else
		fail "$1: $(basename "$2"): $out"
		return 1
	fi
}

# loan accept|refuse WHAT COLUMNS VALUES inserts one loan on the engine of the
# run. The values give each special letter by its number, so no code page and no
# escape takes part.
loan() {
	local want=$1 what=$2 out got
	count=$((count + 1))
	out=$(printf "INSERT INTO loan (id, %s) VALUES ('33333333-3333-3333-3333-%012d', %s);\n%s\n" "$3" "$count" "$4" "$([ "$engine" = sqlserver ] && echo GO)" | sql "$engine" 2>&1) && got=accept || got=refuse
	echo "$engine: $what: $got: $(grep -iE 'constraint|unique|Msg |^error' <<<"$out" | tr '\n' ' ')"
	[ "$got" = "$want" ] || fail "$engine: $what: the design says $want: $out"
	[ "$got" = accept ] || grep -qiE 'constraint|unique index' <<<"$out" || fail "$engine refused $what for another reason: $out"
}

# holds WHAT CONDITION fails when the engine of the run does not find the
# condition true, also when it is unknown because there is no such row.
holds() {
	local out
	case $engine in
	mariadb)
		out=$(printf "SELECT IF(%s, 'it is so', 'it is not so') AS answer;\n" "$2" | sql mariadb 2>&1)
		[ "$out" = $'answer\nit is so' ]
		;;
	sqlserver) out=$(printf "IF %s PRINT 'so' ELSE THROW 50000, 'it is not so', 1;\nGO\n" "$2" | sql "$engine" 2>&1) ;;
	*)
		out=$(printf "SELECT CASE WHEN %s THEN 'it is so' ELSE 'it is not so' END AS answer%s;\n" "$2" "$([ "$engine" = oracle ] && echo ' FROM dual')" | sql "$engine" 2>&1)
		grep -q 'it is so' <<<"$out"
		;;
	esac && echo "$engine: $1: yes" || fail "$engine: $1: $out"
}

# letters tries the words of generate-sql-text-sqlserver: zwrócona and Ω of
# the enum, the default półka, the check that refuses żółty, and the unique
# index where the shelf is główna. Without its letters, Ω is read as O or ?.
letters() {
	local zolty="NCHAR(380) + NCHAR(243) + NCHAR(322) + N'ty'" glowna="N'g' + NCHAR(322) + NCHAR(243) + N'wna'"
	loan accept "status zwrócona" status "N'zwr' + NCHAR(243) + N'cona'"
	loan accept "status Ω" status "NCHAR(937)"
	loan accept "a loan with the default shelf" "status, place" "'open', 'letter'"
	loan refuse "status O" status "N'O'"
	loan refuse "status ?" status "N'?'"
	holds "the default is półka" "(SELECT UNICODE(SUBSTRING(shelf, 3, 1)) FROM loan WHERE place = 'letter') = 322"
	loan refuse "shelf żółty" "status, shelf" "'open', $zolty"
	loan accept "the first shelf główna of a place" "status, place, shelf" "'open', 'hall', $glowna"
	loan refuse "the second shelf główna of a place" "status, place, shelf" "'open', 'hall', $glowna"
}

# sqlserver_letters applies the migrations of both text cases and tries the
# words on the tables.
sqlserver_letters() {
	local file case=spec/tests/generate-sql-text-sqlserver
	echo "== sqlserver: letters outside the code page of the database"
	mkdir -p "$work/letters" "$work/letters-upgrade"
	cp -R "$case/project" "$work/letters/"
	cp -R "$case-upgrade/project" "$case-upgrade/migrations" "$work/letters-upgrade/"
	chmod -R u+w "$work/letters" "$work/letters-upgrade"
	generate "$work/letters" || { fail "sqlserver: generate the letters"; return; }
	generate "$work/letters-upgrade" || { fail "sqlserver: generate the next migration of the letters"; return; }

	database sqlserver letters || { fail "sqlserver: no database"; return; }
	holds "the client reads the file as UTF-8" "UNICODE(N'Ω') = 937"
	holds "the database has a code page without Ω" "UNICODE('Ω') <> 937"
	apply sqlserver "$work/letters/migrations/0001_expand.sql" || return
	letters

	echo "== sqlserver: the next migration on a table without its letters"
	database sqlserver letters_older || { fail "sqlserver: no database"; return; }
	for file in "$work/letters-upgrade"/migrations/0*.sql; do
		apply sqlserver "$file" || return
		case $file in *_expand.sql) ;; *) continue ;; esac
		case $file in */0001_*) continue ;; esac
		loan accept "status Ж after the expand file" status "NCHAR(1046)"
		loan accept "status Ω after the expand file" status "NCHAR(937)"
	done
	# The server named the default, so a person sets it again; the warning of
	# the generator says so.
	printf '%s\n' "DECLARE @name sysname = (SELECT d.name FROM sys.default_constraints d JOIN sys.columns c ON c.object_id = d.parent_object_id AND c.column_id = d.parent_column_id WHERE d.parent_object_id = OBJECT_ID('loan') AND c.name = 'shelf');" \
		"EXEC('ALTER TABLE loan DROP CONSTRAINT ' + @name);" "ALTER TABLE loan ADD DEFAULT N'półka' FOR shelf;" GO | sql sqlserver || fail "sqlserver: the default by hand"
	letters
	loan accept "status Ж" status "NCHAR(1046)"

	# Why ASCII text has no N prefix (ADR-267): the condition of a filtered
	# index refuses a VARCHAR column that is compared with an N literal.
	if printf "CREATE TABLE plain_text (period VARCHAR(32));\nCREATE UNIQUE INDEX one_week ON plain_text (period) WHERE period = N'P7D';\nGO\n" | sql sqlserver; then
		fail "sqlserver: a filtered index compares a VARCHAR column with an N literal"
	else
		echo "sqlserver: a filtered index refuses to compare a VARCHAR column with an N literal"
	fi
}

# wide says that the column and the view over it have four byte-pairs, which
# are eight bytes, and tries the words of generate-sql-enum-width-sqlserver.
wide() {
	local green="NCHAR(55357) + NCHAR(56535)" red="NCHAR(55357) + NCHAR(56533)" name
	for name in loan loan_row; do
		holds "$name.mark is four byte-pairs wide" "(SELECT max_length FROM sys.columns WHERE object_id = OBJECT_ID('$name') AND name = 'mark') = 8"
	done
	loan accept "mark of two emoji" mark "$green + $red"
	holds "the row holds both emoji" "(SELECT COUNT(*) FROM loan_row WHERE CAST(mark AS VARBINARY(20)) = CAST($green + $red AS VARBINARY(20))) = 1"
	loan accept "mark ok" mark "'ok'"
	loan accept "sign of one emoji" "mark, sign" "'ok', $green"
	loan refuse "mark of one emoji" mark "$green"
	loan refuse "sign of another emoji" "mark, sign" "'ok', $red"
}

# sqlserver_widths applies the migrations of both width cases and tries the
# words on the tables.
sqlserver_widths() {
	local case=spec/tests/generate-sql-enum-width-sqlserver file
	echo "== sqlserver: an enum whose longest value is two emoji"
	mkdir -p "$work/widths" "$work/widths-upgrade"
	cp -R "$case/project" "$work/widths/"
	cp -R "$case-upgrade/project" "$case-upgrade/migrations" "$work/widths-upgrade/"
	chmod -R u+w "$work/widths" "$work/widths-upgrade"
	generate "$work/widths" || { fail "sqlserver: generate the widths"; return; }
	generate "$work/widths-upgrade" || { fail "sqlserver: generate the next migration of the widths"; return; }
	database sqlserver widths || { fail "sqlserver: no database"; return; }
	apply sqlserver "$work/widths/migrations/0001_expand.sql" && wide

	echo "== sqlserver: the next migration on a column that is too narrow for two emoji"
	database sqlserver widths_older || { fail "sqlserver: no database"; return; }
	for file in "$work/widths-upgrade"/migrations/0*.sql; do
		apply sqlserver "$file" || return
		case $file in */0001_*) ;; *) continue ;; esac
		holds "the older column is two byte-pairs wide" "(SELECT max_length FROM sys.columns WHERE object_id = OBJECT_ID('loan') AND name = 'mark') = 4"
		loan accept "mark ok in the older table" mark "'ok'"
	done
	wide
}

# member accept|refuse WHAT COLUMN VALUE inserts one member with one column of
# its own value, or into another table when COLUMN is table.column.
member() {
	local want=$1 what=$2 column=$3 value=$4 table=member out got i columns=() values=()
	count=$((count + 1))
	case $column in
	branch.*) table=branch column=${column#*.} columns=(name) values=("'Hall'") ;;
	*.*) table=${column%%.*} column=${column#*.} ;;
	*)
		columns=(id name card place created_at created_by_user_id created_by_user_nameid last_modified_at last_modified_by_user_id last_modified_by_user_nameid)
		values=("'33333333-3333-3333-3333-$(printf %012d "$count")'" "'Ayu'" "'c$count'" "'desk'" "SYSDATETIMEOFFSET()" "'u'" "'Ayu'" "SYSDATETIMEOFFSET()" "'u'" "'Ayu'")
		;;
	esac
	for ((i = 0; i < ${#columns[@]}; i++)); do [ "${columns[i]}" != "$column" ] || break; done
	columns[i]=$column values[i]=$value # in place of its own value, or after the last
	out=$(printf 'INSERT INTO %s (%s) VALUES (%s);\nGO\n' "$table" "$(IFS=,; echo "${columns[*]}")" "$(IFS=,; echo "${values[*]}")" | sql sqlserver 2>&1) && got=accept || got=refuse
	echo "sqlserver: $what: $got: $(grep -iE 'constraint|unique|Msg ' <<<"$out" | tr '\n' ' ')"
	[ "$got" = "$want" ] || fail "sqlserver: $what: the design says $want: $out"
}

# emoji N is a text of N emoji, each by the numbers of its two byte-pairs.
emoji() { echo "REPLICATE(CAST(NCHAR(55357) + NCHAR(56535) AS NVARCHAR(MAX)), $1)"; }

# texts tries a text of maxLength emoji in each column of
# generate-sql-text-width-sqlserver, and each index over them.
texts() {
	member accept "name of 20 emoji" name "$(emoji 20)"
	holds "the row holds the 20 emoji" "(SELECT COUNT(*) FROM member_row WHERE CAST(name AS VARBINARY(100)) = CAST(CAST($(emoji 20) AS NVARCHAR(40)) AS VARBINARY(100))) = 1"
	holds "the view has the width of the column" "(SELECT max_length FROM sys.columns WHERE object_id = OBJECT_ID('member_row') AND name = 'name') = 80"
	member accept "place of 10 emoji" place "$(emoji 10)"
	member accept "story of 3000 emoji" story "$(emoji 3000)"
	member accept "created_by_user_nameid of 255 emoji" created_by_user_nameid "$(emoji 255)"
	member accept "a branch whose key is 20 emoji" branch.code "$(emoji 20)"
	member accept "a member of that branch" branch_code "$(emoji 20)"
	member refuse "a member of a branch that is not there" branch_code "'gone'"
	member accept "nickname of 20 emoji" nickname "$(emoji 20)"
	member refuse "the same nickname again" nickname "$(emoji 20)"
	member accept "card of 20 emoji at the desk" card "$(emoji 20)"
	member refuse "the same card at the desk again" card "$(emoji 20)"
	member accept "a shelf whose key is 225 emoji" shelf.label "$(emoji 225)"
	# The engine keeps 900 bytes in a primary key; the warning says so.
	member refuse "a shelf whose key is 226 emoji" shelf.label "$(emoji 226)"
}

# sqlserver_texts applies the migrations of both text width cases and tries
# the words on the tables.
sqlserver_texts() {
	local case=spec/tests/generate-sql-text-width-sqlserver file
	echo "== sqlserver: texts of maxLength emoji"
	mkdir -p "$work/texts" "$work/texts-upgrade"
	cp -R "$case/project" "$work/texts/"
	cp -R "$case-upgrade/project" "$case-upgrade/migrations" "$work/texts-upgrade/"
	chmod -R u+w "$work/texts" "$work/texts-upgrade"
	generate "$work/texts" || { fail "sqlserver: generate the texts"; return; }
	generate "$work/texts-upgrade" || { fail "sqlserver: generate the next migration of the texts"; return; }
	database sqlserver texts || { fail "sqlserver: no database"; return; }
	apply sqlserver "$work/texts/migrations/0001_expand.sql" && texts
	member accept "motto of 3000 emoji" motto "$(emoji 3000)"

	echo "== sqlserver: the next migration on text columns that are too narrow"
	database sqlserver texts_older || { fail "sqlserver: no database"; return; }
	for file in "$work/texts-upgrade"/migrations/0*.sql; do
		apply sqlserver "$file" || return
		case $file in */0001_*) ;; *) continue ;; esac
		member refuse "name of 20 emoji in the older table" name "$(emoji 20)"
		member accept "a branch in the older table" branch.code "'old'"
		member accept "a member of it" branch_code "'old'"
	done
	texts
	# The column has a default, so no migration changes it; the warning says so.
	member refuse "motto of 3000 emoji in the older column" motto "$(emoji 3000)"
	sqlserver_shorter
}

# story accept|refuse WHAT TYPE BEFORE makes a table with a text column and what
# BEFORE adds to it, and changes the column to TYPE.
story() {
	local want=$1 what=$2 type=$3 before=$4 out got
	count=$((count + 1))
	out=$(printf 'CREATE TABLE story%d (id INT NOT NULL, story %s NULL);\nGO\n%s\nGO\n' "$count" "$([ "$type" = "NVARCHAR(MAX)" ] && echo "NVARCHAR(200)" || echo "NVARCHAR(MAX)")" "${before//TABLE_NAME/story$count}" | sql sqlserver 2>&1) || { fail "sqlserver: $what: the table: $out"; return; }
	out=$(printf 'ALTER TABLE story%d ALTER COLUMN story %s NULL;\nGO\n' "$count" "$type" | sql sqlserver 2>&1) && got=accept || got=refuse
	echo "sqlserver: a story to $type with $what: $got: $(grep -E 'Msg |dependent' <<<"$out" | tr '\n' ' ')"
	[ "$got" = "$want" ] || fail "sqlserver: a story to $type with $what: the generator takes it as $want: $out"
}

# sqlserver_shorter tries what the generator says of a change to and from
# NVARCHAR(MAX), and applies the migrations of a text that gets a maxLength
# while the check over it goes.
sqlserver_shorter() {
	local type file project=$work/texts-shorter/project
	echo "== sqlserver: a text that gets a maxLength, or loses it"
	database sqlserver texts_shorter || { fail "sqlserver: no database"; return; }
	for type in "NVARCHAR(200)" "NVARCHAR(MAX)"; do
		story accept "nothing over it" "$type" ""
		story refuse "a check" "$type" "ALTER TABLE TABLE_NAME ADD CONSTRAINT TABLE_NAME_set CHECK (story <> 'x');"
		story refuse "a default" "$type" "ALTER TABLE TABLE_NAME ADD DEFAULT 'none' FOR story;"
		story refuse "a condition of an index" "$type" "CREATE UNIQUE INDEX TABLE_NAME_once ON TABLE_NAME (id) WHERE story = 'x';"
	done
	if printf 'CREATE TABLE story_key (story NVARCHAR(MAX) NULL);\nCREATE UNIQUE INDEX story_key_once ON story_key (story);\nGO\n' | sql sqlserver; then
		fail "sqlserver: an index takes a column of NVARCHAR(MAX)"
	else
		echo "sqlserver: no index takes a column of NVARCHAR(MAX)"
	fi

	mkdir -p "$work/texts-shorter"
	cp -R spec/tests/generate-sql-text-width-sqlserver/project "$work/texts-shorter/"
	chmod -R u+w "$work/texts-shorter"
	edited "$project/implementation/go/case.go.specarch-implementation.yaml" 's/dialect: sqlserver/&, settings: { destructive: true }/'
	edited "$project/specarch.yaml" "s/^( *)member_nickname_once: .*/&\\
\\1member_story_set: { kind: check, expression: 'story != \"x\"', message: A story is not x. }/"
	generate "$work/texts-shorter" || { fail "sqlserver: generate the long story"; return; }
	edited "$project/specarch.yaml" '/member_story_set:/d; s/(story: .*maxLength:) 3000/\1 100/'
	generate "$work/texts-shorter" || { fail "sqlserver: generate the shorter story"; return; }
	for file in "$work/texts-shorter"/migrations/0*.sql; do apply sqlserver "$file" || return; done
	holds "the contract file makes the story shorter" "(SELECT max_length FROM sys.columns WHERE object_id = OBJECT_ID('member') AND name = 'story') = 400"
	member accept "story of 100 emoji" story "$(emoji 100)"
}

# A backslash of MariaDB by its number, so that no escape takes part.
bs='CHAR(92 USING utf8mb4)'
# same VALUE VALUE compares two texts letter by letter, whatever the collation.
same() { echo "HEX($1) = HEX($2)"; }

# backslashes tries the words of generate-sql-text-mariadb: front\desk and
# back\new of the enum, both defaults, and the check that refuses old\new.
# With the backslash as an escape, they are frontdesk and a line feed.
backslashes() {
	local front="CONCAT('front', $bs, 'desk')" new="CONCAT('back', $bs, 'new')"
	loan accept 'status front\desk' "labels, status" "'[]', $front"
	loan accept 'status back\new' "labels, status" "'[]', $new"
	loan refuse "status frontdesk" "labels, status" "'[]', 'frontdesk'"
	loan refuse "status back, a line feed, ew" "labels, status" "'[]', CONCAT('back', CHAR(10 USING utf8mb4), 'ew')"
	loan accept "a loan with both defaults" "labels, place" "'[]', 'letter'"
	holds 'the default status is front\desk' "(SELECT $(same status "$front") FROM loan WHERE place = 'letter')"
	holds 'the default shelf is top\bay' "(SELECT $(same shelf "CONCAT('top', $bs, 'bay')") FROM loan WHERE place = 'letter')"
	loan refuse 'shelf old\new' "labels, shelf" "'[]', CONCAT('old', $bs, 'new')"
	loan accept "shelf old, a line feed, ew" "labels, shelf" "'[]', CONCAT('old', CHAR(10 USING utf8mb4), 'ew')"
}

# seeded applies the seed file of DIR and reads the examples back.
seeded() {
	local quote='CHAR(34 USING utf8mb4)'
	label() { echo "JSON_UNQUOTE(JSON_EXTRACT(labels, '\$[$1]'))"; }
	apply mariadb "$1/seed/seed.sql" || return
	holds 'a seed row has the note C:\temp' "(SELECT COUNT(*) FROM loan WHERE $(same note "CONCAT('C:', $bs, 'temp')")) = 1"
	holds 'a seed row has a note with a quote and two backslashes' "(SELECT COUNT(*) FROM loan WHERE $(same note "CONCAT('it', CHAR(39 USING utf8mb4), 's ', $bs, $quote, 'here', $bs, $quote)")) = 1"
	holds "each list of labels is JSON" "(SELECT MIN(JSON_VALID(labels)) FROM loan) = 1"
	holds 'a seed row has the labels say "hi" and a\b' "(SELECT COUNT(*) FROM loan WHERE $(same "$(label 0)" "CONCAT('say ', $quote, 'hi', $quote)") AND $(same "$(label 1)" "CONCAT('a', $bs, 'b')")) = 1"
	holds "a seed row has the label a<b" "(SELECT COUNT(*) FROM loan WHERE $(same "$(label 0)" "'a<b'")) = 1"
}

# restored FILE applies a file and says that its session has its mode back.
restored() {
	local out
	out=$({ cat "$1"; printf "\nSELECT IF(@@SESSION.sql_mode = @@GLOBAL.sql_mode AND @@SESSION.sql_mode LIKE '%%NO_BACKSLASH_ESCAPES%%', 'it is so', @@SESSION.sql_mode) AS answer;\n"; } | sql mariadb 2>&1)
	if [ "$out" = $'answer\nit is so' ]; then
		echo "mariadb: applied $(basename "$1"), and the session has its mode back"
	else
		fail "mariadb: $(basename "$1") in NO_BACKSLASH_ESCAPES: $out"
	fi
}

# edited FILE SCRIPT changes a file with sed, and says when nothing changed.
edited() {
	sed -E "$2" "$1" >"$1.new"
	cmp -s "$1" "$1.new" && fail "$2 changes nothing in $(basename "$1")"
	mv "$1.new" "$1"
}

# mariadb_backslashes applies the migrations of both text cases and the seed
# rows, and tries the words on the tables.
mariadb_backslashes() {
	local case=spec/tests/generate-sql-text-mariadb d file mode
	echo "== mariadb: a backslash in a text"
	for d in backslash backslash-last; do
		mkdir -p "$work/$d"
		cp -R "$case/project" "$work/$d/"
		chmod -R u+w "$work/$d"
		echo '  seed: { output: ../../../seed }' >>"$work/$d/project/implementation/go/case.go.specarch-implementation.yaml"
	done
	sed "s/'back\\\\new'/'back\\\\'/; s/'top\\\\bay'/'top\\\\'/" "$case/project/specarch.yaml" >"$work/backslash-last/project/specarch.yaml"
	grep -qF "'back\\'" "$work/backslash-last/project/specarch.yaml" || { fail "mariadb: the project has no text that ends in a backslash"; return; }
	mkdir -p "$work/backslash-upgrade"
	cp -R "$case-upgrade/project" "$case-upgrade/migrations" "$work/backslash-upgrade/"
	chmod -R u+w "$work/backslash-upgrade"
	for d in optional required narrower; do cp -R "$work/backslash-upgrade" "$work/backslash-$d"; done
	edited "$work/backslash-optional/project/specarch.yaml" 's/(required: .*) status, shelf,/\1/'
	edited "$work/backslash-required/migrations/0001_expand.sql" '/^    (shelf|status) /s/ NOT NULL,/,/'
	edited "$work/backslash-required/migrations/snapshot.yaml" '/^      - (shelf|status)$/d'
	edited "$work/backslash-narrower/project/specarch.yaml" 's/(shelf: .* maxLength:) 20/\1 10/'
	edited "$work/backslash-narrower/project/specarch.yaml" 's/(required: .*) shelf,/\1/'
	for d in backslash backslash-last backslash-upgrade backslash-optional backslash-required backslash-narrower; do
		generate "$work/$d" || { fail "mariadb: generate $d"; return; }
	done
	for d in backslash backslash-last; do
		generate "$work/$d" seed || { fail "mariadb: generate the seed of $d"; return; }
	done
	database mariadb backslash || { fail "mariadb: no database"; return; }
	apply mariadb "$work/backslash/migrations/0001_expand.sql" && backslashes && seeded "$work/backslash"

	echo "== mariadb: a text that ends in a backslash"
	database mariadb backslash_last || { fail "mariadb: no database"; return; }
	if apply mariadb "$work/backslash-last/migrations/0001_expand.sql"; then
		loan accept 'status back\' "labels, status, place" "'[]', CONCAT('back', $bs), 'letter'"
		loan refuse "status back" "labels, status" "'[]', 'back'"
		holds 'the default shelf is top\' "(SELECT $(same shelf "CONCAT('top', $bs)") FROM loan WHERE place = 'letter')"
		apply mariadb "$work/backslash-last/seed/seed.sql"
	fi

	echo "== mariadb: a server in NO_BACKSLASH_ESCAPES"
	mode=$(echo 'SELECT @@GLOBAL.sql_mode;' | sql mariadb | tail -1)
	echo "SET GLOBAL sql_mode = CONCAT(@@GLOBAL.sql_mode, ',NO_BACKSLASH_ESCAPES');" | sql mariadb || fail "mariadb: set the mode"
	database mariadb backslash_plain || { fail "mariadb: no database"; return; }
	restored "$work/backslash/migrations/0001_expand.sql"
	backslashes
	seeded "$work/backslash"
	echo "SET GLOBAL sql_mode = '$mode';" | sql mariadb || fail "mariadb: set the mode back"

	older_backslashes backslash-upgrade "a table without its backslashes"
	older_backslashes backslash-optional "such a table, whose columns become optional"
	older_backslashes backslash-required "such a table, whose columns become required"
	older_backslashes backslash-narrower "such a table, one column of which becomes narrower and optional"
}

# older_backslashes DIR WHAT applies the first migration of an older generator
# and the migrations after it, and tries the words on the table. MariaDB drops
# the default of a column when a MODIFY of it names none, so a row takes each
# default after the expand file too: the shelf has its backslash there, and the
# status keeps the older text until the contract file.
older_backslashes() {
	local file
	echo "== mariadb: the next migration on $2"
	database mariadb "${1//-/_}" || { fail "mariadb: no database"; return; }
	for file in "$work/$1"/migrations/0*.sql; do
		apply mariadb "$file" || return
		case $file in
		*/0001_*) loan accept "a loan of the older table" "labels, place" "'[]', 'older'" ;;
		*_expand.sql)
			loan accept "status frontdesk after the expand file" "labels, status" "'[]', 'frontdesk'"
			loan accept 'status front\desk after the expand file' "labels, status" "'[]', CONCAT('front', $bs, 'desk')"
			loan accept 'status new\top after the expand file' "labels, status" "'[]', CONCAT('new', $bs, 'top')"
			loan accept "the default shelf after the expand file" "labels, status, place" "'[]', 'open', 'between'"
			holds 'the default shelf is top\bay after the expand file' "(SELECT $(same shelf "CONCAT('top', $bs, 'bay')") FROM loan WHERE place = 'between')"
			loan accept "the default status after the expand file" "labels, place" "'[]', 'default'"
			holds 'the default status is the older frontdesk after the expand file' "(SELECT $(same status "'frontdesk'") FROM loan WHERE place = 'default')"
			# A person corrects the rows before the contract file, as the
			# warning of the generator says.
			echo "UPDATE loan SET status = CONCAT('front', $bs, 'desk') WHERE status = 'frontdesk';" | sql mariadb || fail "mariadb: correct the rows"
			;;
		esac
	done
	backslashes
	loan accept 'status new\top' "labels, status" "'[]', CONCAT('new', $bs, 'top')"
}

# offer ENGINE accept|refuse COLUMN VALUE inserts one offer with the value, or
# one with no value but its key when the column is "", and compares.
offer() {
	local engine=$1 want=$2 column=$3 value=$4 out got
	count=$((count + 1))
	out=$(printf "INSERT INTO offer (id%s) VALUES ('44444444-4444-4444-4444-%012d'%s);\n%s" \
		"${column:+, $column}" "$count" "${value:+, $value}" "$([ "$engine" = sqlserver ] && echo GO)" | sql "$engine" 2>&1) && got=accept || got=refuse
	echo "$engine: ${column:-the defaults} $value: $got: $(grep -iE 'ORA-|violat|constraint|Msg |^error [^a]|^error:' <<<"$out" | head -1)"
	[ "$got" = "$want" ] || fail "$engine: $column $value: the design says $want: $out"
	[ "$got" = accept ] || grep -qi "ck_offer_$column" <<<"$out" || fail "$engine refused $column $value for another reason: $out"
}

# offers ENGINE WEEKS NOT_WEEKS tries each column of the typed enums: a value
# of the enum, another value, and NULL. A value is written as a client may
# write it, not as the generator does: an instant with another offset, 36
# hours, a UUID in upper case where the column is no text.
offers() {
	local e=$1 column yes=true no=false
	case $e in sqlserver | oracle) yes=1 no=0 ;; esac
	offer "$e" accept "" ""
	for column in weeks points serial ratio price confirmed opens_on opens_at starts_at lasts branch seal; do
		offer "$e" accept "$column" NULL
	done
	offer "$e" accept weeks "$2"
	offer "$e" refuse weeks "$3"
	# 9007199254740993 and 9007199254740992 are one number to a double.
	offer "$e" accept points 9007199254740993
	offer "$e" refuse points 9007199254740992
	offer "$e" accept points -5
	offer "$e" accept serial 18446744073709551615
	offer "$e" refuse serial 18446744073709551614
	offer "$e" accept ratio 0.1
	offer "$e" refuse ratio 0.2
	offer "$e" accept price 1.50
	offer "$e" accept price 20
	offer "$e" refuse price 1.51
	offer "$e" accept confirmed $yes
	offer "$e" refuse confirmed $no
	case $e in
	sqlserver)
		offer "$e" accept opens_on "'20261231'"
		offer "$e" refuse opens_on "'20261230'"
		offer "$e" accept opens_at "'13:30'"
		offer "$e" refuse opens_at "'13:30:01'"
		offer "$e" accept starts_at "'2026-01-01T09:00:00+07:00'"
		offer "$e" refuse starts_at "'2026-01-01T09:00:00+00:00'"
		;;
	mariadb)
		offer "$e" accept opens_on "'2026-12-31'"
		offer "$e" refuse opens_on "'2026-12-30'"
		offer "$e" accept opens_at "'13:30'"
		offer "$e" refuse opens_at "'13:30:01'"
		offer "$e" accept starts_at "'2026-01-01T02:00:00.000000000Z'"
		offer "$e" refuse starts_at "'2026-01-01T09:00:00.000000000Z'"
		;;
	oracle)
		offer "$e" accept opens_on "TO_DATE('31/12/2026', 'DD/MM/YYYY')"
		offer "$e" refuse opens_on "DATE '2026-12-30'"
		offer "$e" accept opens_at "INTERVAL '13:30' HOUR TO MINUTE"
		offer "$e" refuse opens_at "INTERVAL '13:30:01' HOUR TO SECOND"
		offer "$e" accept starts_at "TIMESTAMP '2026-01-01 09:00:00 +07:00'"
		offer "$e" refuse starts_at "TIMESTAMP '2026-01-01 09:00:00 +00:00'"
		;;
	postgresql)
		offer "$e" accept opens_on "'2026-12-31'"
		offer "$e" refuse opens_on "'2026-12-30'"
		offer "$e" accept opens_at "'13:30'"
		offer "$e" refuse opens_at "'13:30:01'"
		offer "$e" accept starts_at "'2026-01-01 09:00:00+07'"
		offer "$e" refuse starts_at "'2026-01-01 09:00:00+00'"
		;;
	esac
	case $e in
	postgresql)
		offer "$e" accept lasts "INTERVAL '36 hours'"
		offer "$e" accept lasts "INTERVAL '1 week'"
		offer "$e" refuse lasts "INTERVAL '35 hours'"
		;;
	oracle)
		offer "$e" accept lasts "INTERVAL '36' HOUR"
		offer "$e" refuse lasts "INTERVAL '35' HOUR"
		;;
	*) # The column holds the text of the duration, so another writing of it is another value.
		offer "$e" accept lasts "'PT36H'"
		offer "$e" refuse lasts "'P1DT12H'"
		offer "$e" refuse lasts "'pt36h'"
		;;
	esac
	offer "$e" accept branch "'0b0e7f0a-1c1d-4e2f-8a3b-4c5d6e7f8a9b'"
	offer "$e" refuse branch "'0b0e7f0a-1c1d-4e2f-8a3b-4c5d6e7f8a9c'"
	case $e in
	postgresql | sqlserver) offer "$e" accept branch "'0B0E7F0A-1C1D-4E2F-8A3B-4C5D6E7F8A9B'" ;;
	*) offer "$e" refuse branch "'0B0E7F0A-1C1D-4E2F-8A3B-4C5D6E7F8A9B'" ;;
	esac
	case $e in
	postgresql) offer "$e" accept seal "'\\x0102'"; offer "$e" refuse seal "'\\x010200'" ;;
	mariadb) offer "$e" accept seal "X'0102'"; offer "$e" refuse seal "X'010200'" ;;
	sqlserver) offer "$e" accept seal 0x0102; offer "$e" refuse seal 0x010200 ;;
	oracle) offer "$e" accept seal "HEXTORAW('010200')" ;; # a BLOB has no check, and the generator warns
	esac
}

# default_instant CONDITION says that the one offer of the condition took the
# default of starts_at, the instant 2026-07-01T00:00:00Z, in the form that each
# other value of the column has.
default_instant() {
	local is
	case $engine in
	postgresql) is="= TIMESTAMP WITH TIME ZONE '2026-07-01 00:00:00+00'" ;;
	sqlserver) is="= CAST('2026-07-01T00:00:00Z' AS DATETIMEOFFSET)" ;;
	oracle) is="= TIMESTAMP '2026-07-01 00:00:00 +00:00'" ;;
	mariadb) is="= '2026-07-01T00:00:00.000000000Z'" ;;
	esac
	holds "the default instant where $1" "(SELECT starts_at FROM offer WHERE $1) $is"
}

# oracle_defaults CONDITION [SEAL] says that the one offer of the condition took
# the default date, time and bytes of the design.
oracle_defaults() {
	holds "the default date where $1" "(SELECT opens_on FROM offer WHERE $1) = DATE '2026-12-31'"
	holds "the default time where $1" "(SELECT opens_at FROM offer WHERE $1) = INTERVAL '9' HOUR"
	holds "the default bytes where $1" "(SELECT RAWTOHEX(DBMS_LOB.SUBSTR(seal, 20, 1)) FROM offer WHERE $1) = '${2:-0102}'"
}

# oracle_older_defaults applies the next migration to a table whose defaults an
# older generator wrote as the design does. No Oracle session takes the text of a
# time, so a person left that default out of the table.
oracle_older_defaults() {
	local d=$work/older-defaults out
	echo "== oracle: the next migration on a default date and default bytes in the text of the design"
	mkdir -p "$d"
	cp -R spec/tests/generate-sql-typed-enum-oracle/project "$d/"
	chmod -R u+w "$d"
	edited "$d/project/specarch.yaml" 's/, enum: \[[^]]*\]//; s/default: "AQI="/default: "ABCD"/'
	generate "$d" || { fail "oracle: generate the older defaults"; return; }
	edited "$d/migrations/0001_expand.sql" "s/DATE DEFAULT DATE '/DATE DEFAULT '/; s/ DEFAULT INTERVAL '0 09:00:00' DAY TO SECOND//; s/HEXTORAW\('001083'\)/'ABCD'/"
	edited "$d/migrations/snapshot.yaml" '/^literalDefaults: true$/d'
	database oracle older_defaults || { fail "oracle: no database"; return; }
	{ echo "ALTER SESSION SET NLS_DATE_FORMAT = 'YYYY-MM-DD';"; cat "$d/migrations/0001_expand.sql"; } >"$d/older.sql"
	apply oracle "$d/older.sql" || return
	if out=$(echo "INSERT INTO offer (id) VALUES ('older');" | sql oracle 2>&1) || ! grep -q ORA-01861 <<<"$out"; then
		fail "oracle: a session without that format reads the older default date: $out"
	else
		echo "oracle: a session without that format refuses each insert that takes the older default date: $(grep ORA- <<<"$out" | head -1)"
	fi
	offer oracle accept opens_on "DATE '2026-01-01'"
	holds "the older default stored the digits ABCD" "(SELECT RAWTOHEX(DBMS_LOB.SUBSTR(seal, 20, 1)) FROM offer WHERE opens_on = DATE '2026-01-01') = 'ABCD'"
	generate "$d" || { fail "oracle: generate the next migration of the older defaults"; return; }
	apply oracle "$d/migrations/0002_expand.sql" || return
	offer oracle accept weeks 2
	oracle_defaults "weeks = 2" 001083
}

# mariadb_instants applies the next migration to a table whose default instant
# an older generator wrote as the design does, and makes the column required in
# the same run. The contract file writes the column again, with its default.
mariadb_instants() {
	local d=$work/instants expand contract
	echo "== mariadb: the next migration on a default instant without its nine digits"
	mkdir -p "$d"
	cp -R spec/tests/generate-sql-typed-enum-mariadb/project "$d/"
	chmod -R u+w "$d"
	edited "$d/project/specarch.yaml" 's/, enum: \[[^]]*\]//'
	edited "$d/project/implementation/go/case.go.specarch-implementation.yaml" 's/dialect: mariadb/dialect: mariadb, settings: { destructive: true }/'
	generate "$d" || { fail "mariadb: generate the instants"; return; }
	edited "$d/migrations/0001_expand.sql" "s/(DEFAULT '2026-07-01T00:00:00)\.000000000Z'/\1Z'/"
	edited "$d/migrations/snapshot.yaml" '/^instantDefaults: true$/d'
	database mariadb instants || { fail "mariadb: no database"; return; }
	apply mariadb "$d/migrations/0001_expand.sql" || return
	offer mariadb accept weeks 1
	holds "the older default sorts after half a second later" "(SELECT starts_at FROM offer WHERE weeks = 1) > '2026-07-01T00:00:00.500000000Z'"
	next mariadb "$d" 's/required: \[id\]/required: [id, startsAt]/' || { fail "mariadb: generate the next migration of the instants"; return; }
	[ -n "$expand" ] || { fail "mariadb: no expand file sets the default instant"; return; }
	apply mariadb "$expand" || return
	offer mariadb accept weeks 2
	default_instant "weeks = 2"
	apply mariadb "$contract" || return
	offer mariadb accept weeks 3
	default_instant "weeks = 3"
}

# mariadb_defaults applies the migrations of a table whose columns change their
# type or their NULL rule, and takes each default after each file.
mariadb_defaults() {
	local d=$work/defaults case=spec/tests/generate-sql-default-mariadb-upgrade file at
	echo "== mariadb: the defaults of the columns that the next migration writes again"
	mkdir -p "$d"
	cp -R "$case/project" "$case/migrations" "$d/"
	chmod -R u+w "$d"
	generate "$d" || { fail "mariadb: generate the next migration of the defaults"; return; }
	[ "$(find "$d/migrations" -name '0*.sql' | wc -l)" -eq 3 ] || { fail "mariadb: the defaults have no expand and contract file"; return; }
	database mariadb defaults || { fail "mariadb: no database"; return; }
	for file in "$d"/migrations/0*.sql; do
		apply mariadb "$file" || return
		at=$(basename "$file" .sql)
		loan accept "a loan with each default after $at" note "'$at'"
		holds "each default is there after $at" "(SELECT status = 'open' AND place = 'desk' AND shelf = 'top' AND copies = 1 AND lent_at LIKE '____-__-__T__:__:__.%Z' FROM loan WHERE note = '$at')"
	done
}

# next ENGINE DIR SED writes the next migrations after an edit of the
# specification, and answers their files in expand and contract.
next() {
	local d=$2 before
	before=$(find "$d/migrations" -name '0*.sql' | wc -l)
	sed -E "$3" "$d/project/specarch.yaml" >"$d/edited" && mv "$d/edited" "$d/project/specarch.yaml"
	generate "$d" || return 1
	expand=$(printf '%s/migrations/%04d_expand.sql' "$d" $((before + 1)))
	contract=$(printf '%s/migrations/%04d_contract.sql' "$d" $((before + 2)))
	[ -f "$contract" ] || { contract=$expand; expand=; contract=${contract/_expand/_contract}; }
	[ -f "$contract" ] || { ls "$d/migrations"; return 1; }
}

typed_enums() {
	local e=$1 d=$work/typed-$1 case=spec/tests/generate-sql-typed-enum-$1 expand contract out
	echo "== $e: the enums of the other types"
	mkdir -p "$d"
	cp -R "$case/project" "$d/"
	chmod -R u+w "$d"
	echo '  seed: { output: ../../../seed }' >>"$d/project/implementation/go/case.go.specarch-implementation.yaml"
	generate "$d" || { fail "$e: generate the typed enums"; return; }
	generate "$d" seed || { fail "$e: generate the seed of the typed enums"; return; }
	database "$e" typed || { fail "$e: no database"; return; }
	apply "$e" "$d/migrations/0001_expand.sql" || return
	apply "$e" "$d/seed/seed.sql" || return
	offers "$e" 4 3
	[ "$e" != oracle ] || oracle_defaults "weeks = 4"

	echo "== $e: a table without the enums gets them, then another value"
	rm -rf "${d:?}/migrations"
	cp "$d/project/specarch.yaml" "$d/with-enums"
	sed -E 's/, enum: \[[^]]*\]//' "$d/with-enums" >"$d/project/specarch.yaml"
	generate "$d" || { fail "$e: generate without the enums"; return; }
	database "$e" typed_older || { fail "$e: no database"; return; }
	apply "$e" "$d/migrations/0001_expand.sql" || return
	offer "$e" accept weeks 3
	default_instant "weeks = 3" # a value of the enum, so only weeks stops the check
	[ "$e" != oracle ] || oracle_defaults "weeks = 3"
	sed "s/dialect: $e/dialect: $e, settings: { destructive: true }/" "$d/project/implementation/go/case.go.specarch-implementation.yaml" >"$d/edited" &&
		mv "$d/edited" "$d/project/implementation/go/case.go.specarch-implementation.yaml"
	cp "$d/with-enums" "$d/project/specarch.yaml"
	next "$e" "$d" '' || { fail "$e: generate with the enums"; return; }
	[ -z "$expand" ] || apply "$e" "$expand" || return
	if out=$({ cat "$contract"; [ "$e" != sqlserver ] || printf '\nGO\n'; } | sql "$e" 2>&1); then
		fail "$e: the check was added over a row that it refuses"
	elif ! grep -iE 'ORA-|^error|^the alter|violated' <<<"$out" | grep -qi ck_offer_weeks; then
		fail "$e: the contract file stops for another reason than weeks: $out"
	else
		echo "$e: the contract file stops while a row holds another value: $(grep -iE 'ORA-|^error [^a]|^error:|^the alter|violated' <<<"$out" | head -1)"
	fi
	# The statements before the failed one are applied on an engine that
	# commits each, so the run goes on in a new database.
	database "$e" typed_upgraded || { fail "$e: no database"; return; }
	apply "$e" "$d/migrations/0001_expand.sql" || return
	[ -z "$expand" ] || apply "$e" "$expand" || return
	apply "$e" "$contract" || return
	offers "$e" 4 3

	next "$e" "$d" 's/enum: \[1, 2, 4\]/enum: [1, 2, 8]/; s/precision: 5/precision: 9/' || { fail "$e: generate another value"; return; }
	apply "$e" "$expand" || return
	offer "$e" accept weeks 4
	offer "$e" accept weeks 8
	offer "$e" refuse weeks 3
	offer "$e" refuse price 1.51
	printf 'DELETE FROM offer WHERE weeks = 4;\n%s\n' "$([ "$e" = sqlserver ] && echo GO)" | sql "$e" || fail "$e: delete the rows of the value that goes away"
	apply "$e" "$contract" || return
	offers "$e" 8 4

	# Oracle narrows a number only in an empty column.
	[ "$e" != oracle ] || echo 'DELETE FROM offer;' | sql "$e" || fail "$e: empty the table"
	next "$e" "$d" 's/precision: 9/precision: 5/' || { fail "$e: generate the narrow decimal"; return; }
	[ -z "$expand" ] || apply "$e" "$expand" || return
	apply "$e" "$contract" || return
	offers "$e" 8 4
}

for engine in "${engines[@]}"; do
	# One database server at a time: the earlier one frees its memory.
	for c in ${containers[@]+"${containers[@]}"}; do "${podman[@]}" rm -f "$c" >/dev/null 2>&1; done
	containers=()
	if ! start "$engine"; then
		fail "$engine did not start"
		continue
	fi
	[ -z "$build" ] || wait "$build" || { echo "FAILED: go build"; exit 1; }
	build=
	echo "== $engine: the first migration"
	project "$engine" "$work/$engine"
	generate "$work/$engine" || { fail "$engine: generate"; continue; }
	database "$engine" fresh || { fail "$engine: no database"; continue; }
	apply "$engine" "$work/$engine/migrations/0001_expand.sql" || continue
	words "$engine"
	typed_enums "$engine"
	[ "$engine" != oracle ] || oracle_older_defaults

	case $engine in mariadb | sqlserver) ;; *) continue ;; esac
	echo "== $engine: the next migration on a table of an older generator"
	old=spec/tests/generate-sql-enum-check-$engine-upgrade
	mkdir -p "$work/$engine-upgrade"
	cp -R "$old/project" "$old/migrations" "$work/$engine-upgrade/"
	chmod -R u+w "$work/$engine-upgrade"
	generate "$work/$engine-upgrade" || { fail "$engine: generate the next migration"; continue; }
	database "$engine" older || { fail "$engine: no database"; continue; }
	for file in "$work/$engine-upgrade"/migrations/0*.sql; do
		apply "$engine" "$file" || break
		# Between an expand and a contract file the column still has a
		# check, which takes a value that the run added.
		case $file in
		*/0001_expand.sql) ;;
		*_expand.sql)
			try "$engine" refuse "'lost'" "'web'"
			try "$engine" accept "'closed'" "'web'"
			;;
		esac
	done
	words "$engine"
	case $engine in
	mariadb)
		mariadb_backslashes
		mariadb_instants
		mariadb_defaults
		;;
	sqlserver)
		sqlserver_letters
		sqlserver_widths
		sqlserver_texts
		;;
	esac
done
[ $bad -eq 0 ] && echo "every engine refused and accepted as the design says"
exit $bad
