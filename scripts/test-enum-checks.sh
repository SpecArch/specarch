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
#
# PODMAN names the container command (default podman). SPECARCH_BIN names a
# folder that holds specarch and specarch-gen-sql; without it they are built.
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

bin=${SPECARCH_BIN:-}
if [ -z "$bin" ]; then
	bin=$work/bin
	mkdir -p "$bin"
	go build -o "$bin/" ./cmd/specarch ./cmd/specarch-gen-sql || exit 1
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
generate() { (cd "$1" && PATH="$bin:$PATH" "$bin/specarch" generate sql --unapproved project); }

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

# loan accept|refuse WHAT COLUMNS VALUES inserts one loan on SQL Server. The
# values give each letter by its number, so no code page takes part.
loan() {
	local want=$1 what=$2 out got
	count=$((count + 1))
	out=$(printf "INSERT INTO loan (id, %s) VALUES ('33333333-3333-3333-3333-%012d', %s);\nGO\n" "$3" "$count" "$4" | sql sqlserver 2>&1) && got=accept || got=refuse
	echo "sqlserver: $what: $got: $(grep -iE 'constraint|unique|Msg ' <<<"$out" | tr '\n' ' ')"
	[ "$got" = "$want" ] || fail "sqlserver: $what: the design says $want: $out"
	[ "$got" = accept ] || grep -qiE 'constraint|unique index' <<<"$out" || fail "sqlserver refused $what for another reason: $out"
}

# holds WHAT CONDITION fails when SQL Server does not find the condition true,
# also when it is unknown because there is no such row.
holds() {
	local out
	if out=$(printf "IF %s PRINT 'so' ELSE THROW 50000, 'it is not so', 1;\nGO\n" "$2" | sql sqlserver 2>&1); then
		echo "sqlserver: $1: yes"
	else
		fail "sqlserver: $1: $out"
	fi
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

for engine in "${engines[@]}"; do
	# One database server at a time: the earlier one frees its memory.
	for c in ${containers[@]+"${containers[@]}"}; do "${podman[@]}" rm -f "$c" >/dev/null 2>&1; done
	containers=()
	if ! start "$engine"; then
		fail "$engine did not start"
		continue
	fi
	echo "== $engine: the first migration"
	project "$engine" "$work/$engine"
	generate "$work/$engine" || { fail "$engine: generate"; continue; }
	database "$engine" fresh || { fail "$engine: no database"; continue; }
	apply "$engine" "$work/$engine/migrations/0001_expand.sql" || continue
	words "$engine"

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
	[ "$engine" != sqlserver ] || sqlserver_letters
done
[ $bad -eq 0 ] && echo "every engine refused and accepted as the design says"
exit $bad
