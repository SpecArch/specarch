#!/usr/bin/env bash
# Asks a real database engine which of its keywords it refuses as a name, and
# applies the SQL that specarch-gen-sql writes for such names.
#
#   bash scripts/test-sql-names.sh postgresql|mariadb|sqlserver|oracle
#
# 1. Each keyword of the engine is tried bare as the name of a table, a column, a
#    view, an index, a constraint and a schema, in the statements that the
#    generator writes. A keyword that the engine refuses must be in refusedNames
#    of internal/gensql/names.go. Each is tried in quotes too. One that the
#    engine refuses also then must be in refusedInQuotes.
# 2. The migrations of the cases generate-sql-keyword-names-<engine> and of its
#    upgrade are applied, with a row in the tables between them.
#
# PODMAN names the container command (default podman). IMAGE names another image of
# the engine, such as another version. SQL Server and Oracle run only when
# ACCEPT_SQLSERVER_LICENCE=yes or ACCEPT_ORACLE_LICENCE=yes says that the person
# accepted the licence of the image.
if [ -z "${BASH_VERSION:-}" ]; then exec bash "$0" "$@"; fi
set -u
cd "$(dirname "$0")/.." || exit 1
read -r -a podman <<<"${PODMAN:-podman}"
engine=${1:-}
c=specarch-names-$engine-$$
work=$(mktemp -d) || exit 1
cleanup() {
	"${podman[@]}" rm -f "$c" >/dev/null 2>&1
	rm -rf "${work:?}"
}
trap cleanup EXIT
bad=0
fail() { echo "FAILED: $*"; bad=1; }
accepted() { [ "$2" = yes ] || { echo "set $1=yes to accept the licence of the image"; exit 2; }; }

# The keywords to try on SQL Server, which has no table of its own keywords.
tsql="
	add all alter and any as asc authorization backup begin between break browse bulk by
	cascade case check checkpoint close clustered coalesce collate column commit compute
	constraint contains containstable continue convert create cross current current_date
	current_time current_timestamp current_user cursor database dbcc deallocate declare
	default delete deny desc disk distinct distributed double drop dump else end errlvl
	escape except exec execute exists exit external fetch file fillfactor for foreign
	freetext freetexttable from full function goto grant group having holdlock identity
	identity_insert identitycol if in index inner insert intersect into is join key kill
	left like lineno load merge national nocheck nonclustered not null nullif of off
	offsets on open opendatasource openquery openrowset openxml option or order outer
	over percent pivot plan precision primary print proc procedure public raiserror read
	readtext reconfigure references replication restore restrict return revert revoke
	right rollback rowcount rowguidcol rule save schema securityaudit select
	semantickeyphrasetable semanticsimilaritydetailstable semanticsimilaritytable
	session_user set setuser shutdown some statistics system_user table tablesample
	textsize then to top tran transaction trigger truncate try_convert tsequal union
	unique unpivot update updatetext use user values varying view waitfor when where
	while with within writetext period system_time node edge connection hidden persisted
	sparse label dummy"

# run executes the SQL on standard input, and ping is a query that answers 1.
ping='SELECT 1;'
case $engine in
postgresql)
	"${podman[@]}" run -d --name "$c" -e POSTGRES_PASSWORD=test "${IMAGE:-docker.io/library/postgres:17.6-alpine}" >/dev/null || exit 1
	run() { "${podman[@]}" exec -i "$c" psql -h 127.0.0.1 -q -At -U postgres "$@"; }
	;;
mariadb)
	"${podman[@]}" run -d --name "$c" --tmpfs /var/lib/mysql -e MARIADB_ROOT_PASSWORD=test "${IMAGE:-docker.io/library/mariadb:11.4.5}" --innodb-flush-log-at-trx-commit=0 >/dev/null || exit 1
	run() { "${podman[@]}" exec -i "$c" mariadb -h127.0.0.1 -uroot -ptest -N -B "$@"; }
	;;
sqlserver)
	accepted ACCEPT_SQLSERVER_LICENCE "${ACCEPT_SQLSERVER_LICENCE:-}"
	"${podman[@]}" run -d --name "$c" -e ACCEPT_EULA=Y -e MSSQL_PID=Developer -e MSSQL_SA_PASSWORD='Specarch-test-1' "${IMAGE:-mcr.microsoft.com/mssql/server:2022-CU21-ubuntu-22.04}" >/dev/null || exit 1
	run() { "${podman[@]}" exec -i "$c" /opt/mssql-tools18/bin/sqlcmd -C -b -I -h -1 -W -w 4000 -S localhost -U sa -P 'Specarch-test-1' -i /dev/stdin "$@"; }
	;;
oracle)
	accepted ACCEPT_ORACLE_LICENCE "${ACCEPT_ORACLE_LICENCE:-}"
	"${podman[@]}" run -d --name "$c" -e ORACLE_PWD=test "${IMAGE:-container-registry.oracle.com/database/free:23.9.0.0-lite}" >/dev/null || exit 1
	run() { "${podman[@]}" exec -i "$c" sqlplus -s -L "${who:-system}/test@//localhost/FREEPDB1"; }
	ping='SELECT 1 FROM dual;'
	;;
*)
	echo "give one engine: postgresql, mariadb, sqlserver or oracle"
	exit 2
	;;
esac
ready=
for ((i = 0; i < 300; i++)); do
	echo "$ping" | run 2>/dev/null | grep -q '^[[:space:]]*1' && ready=yes && break
	sleep 2
done
[ -n "$ready" ] || { echo "$engine did not answer in 600 seconds"; "${podman[@]}" logs "$c" 2>&1 | tail -20; exit 1; }

# Part 1: the keywords.

# CK is a condition with each form of a check that the generator writes.
CK='((~ = 1) AND NOT (~ = 2) AND ((-~) < 5) AND ~ IN (1, 3) AND (~ IS NOT NULL) AND (1 <= ~) AND (ABS(~) = 1))'
# common are the statements to try, each after the place of the name in it. ~ is the
# name, and ! marks a statement that the check of the table must refuse.
# $1 adds a column, $2 changes it, and $3 ends DROP INDEX.
common() { cat <<X
table|CREATE TABLE ~ (zid INTEGER NOT NULL, CONSTRAINT pk_q PRIMARY KEY (zid))
table|ALTER TABLE ~ ADD zn INTEGER
table|CREATE INDEX ix_q ON ~ (zn)
table|CREATE TABLE q2 (zid INTEGER NOT NULL)
table|ALTER TABLE q2 ADD CONSTRAINT fk_q FOREIGN KEY (zid) REFERENCES ~ (zid)
table|CREATE VIEW v_q AS SELECT t0.zid FROM ~ t0
table|DROP VIEW v_q
table|DROP TABLE q2
table|DROP TABLE ~
column|CREATE TABLE q (zid INTEGER, ~ INTEGER DEFAULT 1 NOT NULL, CONSTRAINT pk_q PRIMARY KEY (~), CONSTRAINT ck_q CHECK ($CK))
column|INSERT INTO q (zid, ~) VALUES (1, 1)
column|!INSERT INTO q (zid, ~) VALUES (1, 2)
column|CREATE INDEX ix_q ON q (~, zid)
column|CREATE VIEW v_q AS SELECT t0.~, t0.zid AS x FROM q t0
column|DROP VIEW v_q
column|DROP TABLE q
change|CREATE TABLE q (zid INTEGER)
change|$1
change|$2
change|ALTER TABLE q DROP COLUMN ~
change|DROP TABLE q
alias|CREATE TABLE q (zid INTEGER)
alias|CREATE VIEW v_q AS SELECT t0.zid AS ~ FROM q t0
alias|DROP VIEW v_q
alias|DROP TABLE q
constraint|CREATE TABLE q (zid INTEGER NOT NULL, CONSTRAINT ~ CHECK ((zid = 1)))
constraint|ALTER TABLE q DROP CONSTRAINT ~
constraint|ALTER TABLE q ADD CONSTRAINT ~ UNIQUE (zid)
constraint|DROP TABLE q
index|CREATE TABLE q (zid INTEGER)
index|CREATE INDEX ~ ON q (zid)
index|DROP INDEX ~$3
index|DROP TABLE q
view|CREATE TABLE q (zid INTEGER)
view|CREATE VIEW ~ AS SELECT t0.zid FROM q t0
view|DROP VIEW ~
view|DROP TABLE q
X
}
# inserts puts the statements into the table zzprobes.
inserts() { sed "s/'/''/g" | awk -F'|' '{printf "INSERT INTO zzprobes VALUES (%d, '"'%s'"', '"'%s'"');\n", NR, $1, $2}'; }
# keywords tries each keyword of the engine. It prints BARE <word> <places> for one
# that is refused bare, and QUOTED <word> <place> <reason> for one refused in quotes.
keywords() {
case $engine in
postgresql)
{ echo 'CREATE TABLE zzprobes (n INTEGER, pos TEXT, s TEXT);'
{ common 'ALTER TABLE q ADD COLUMN ~ INTEGER' 'ALTER TABLE q ALTER COLUMN ~ TYPE BIGINT' ''; cat <<X
schema|CREATE SCHEMA ~
schema|CREATE TABLE ~.q (zid INTEGER)
role|CREATE TABLE q (zid INTEGER)
role|CREATE ROLE ~
role|CREATE POLICY p ON q FOR ALL TO ~ USING (true) WITH CHECK (true)
X
} | inserts
cat <<'X'
CREATE FUNCTION attempt(p TEXT, w TEXT) RETURNS TEXT LANGUAGE plpgsql AS $$
DECLARE r RECORD; refused BOOLEAN; st TEXT; BEGIN
 BEGIN
  FOR r IN SELECT s FROM zzprobes WHERE pos = p ORDER BY n LOOP
   st := replace(ltrim(r.s,'!'), '~', w);
   IF r.s LIKE '!%' THEN refused := false; BEGIN EXECUTE st; EXCEPTION WHEN check_violation THEN refused := true; END; IF NOT refused THEN RAISE EXCEPTION 'took %', st; END IF;
   ELSE EXECUTE st; END IF;
  END LOOP;
  RAISE EXCEPTION 'probe-ok';
 EXCEPTION WHEN OTHERS THEN IF SQLERRM = 'probe-ok' THEN RETURN NULL; END IF; RETURN SQLERRM || ' in ' || coalesce(st,''); END;
END $$;
SELECT 'KEYWORDS ' || string_agg(word, ' ' ORDER BY word) FROM pg_get_keywords();
SELECT 'BARE ' || word || ' ' || string_agg(pos, ',' ORDER BY pos) FROM pg_get_keywords(), (SELECT DISTINCT pos FROM zzprobes) p WHERE attempt(pos, word) IS NOT NULL GROUP BY word ORDER BY word;
SELECT 'QUOTED ' || word || ' ' || pos || ' ' || attempt(pos, '"' || word || '"') FROM pg_get_keywords(), (SELECT DISTINCT pos FROM zzprobes) p WHERE attempt(pos, '"' || word || '"') IS NOT NULL ORDER BY 1;
SELECT 'WHY ' || pos || ' ' || attempt(pos, 'order') FROM (SELECT DISTINCT pos FROM zzprobes) p;
X
} | run ;;
mariadb)
{ echo "CREATE DATABASE w; USE w; CREATE TABLE zzprobes (n INTEGER, pos VARCHAR(20), s TEXT); CREATE TABLE results (word VARCHAR(80), pos VARCHAR(20), form VARCHAR(10), why TEXT);"
{ common 'ALTER TABLE q ADD COLUMN ~ INTEGER' 'ALTER TABLE q MODIFY ~ BIGINT NOT NULL' ' ON q'; cat <<X
schema|CREATE SCHEMA ~
schema|CREATE TABLE ~.q (zid INTEGER)
schema|DROP SCHEMA ~
change|CREATE TABLE q (zid INTEGER, ~ INTEGER)
change|ALTER TABLE q ALTER COLUMN ~ SET DEFAULT 3
change|DROP TABLE q
column|CREATE TABLE q (~ VARCHAR(20), CONSTRAINT ck_q CHECK (BINARY ~ IN ('a', 'b') AND LENGTH(~) = 1))
column|INSERT INTO q (~) VALUES ('a')
column|!INSERT INTO q (~) VALUES ('c')
column|DROP TABLE q
X
} | inserts
cat <<'X'
DELIMITER //
CREATE PROCEDURE ignoring(st TEXT) BEGIN DECLARE CONTINUE HANDLER FOR SQLEXCEPTION BEGIN END; EXECUTE IMMEDIATE st; END//
CREATE PROCEDURE attempt(p VARCHAR(20), wd VARCHAR(80), f VARCHAR(10))
BEGIN
 DECLARE done, bad INT DEFAULT 0; DECLARE st, msg TEXT; DECLARE nm VARCHAR(90);
 DECLARE cur CURSOR FOR SELECT s FROM zzprobes WHERE pos = p ORDER BY n;
 DECLARE CONTINUE HANDLER FOR NOT FOUND SET done = 1;
 DECLARE CONTINUE HANDLER FOR SQLEXCEPTION BEGIN GET DIAGNOSTICS CONDITION 1 msg = MESSAGE_TEXT; SET bad = 1; END;
 SET nm = IF(f = 'bare', wd, CONCAT('`', wd, '`'));
 OPEN cur;
 l: LOOP
  FETCH cur INTO st; IF done THEN LEAVE l; END IF;
  SET bad = 0; EXECUTE IMMEDIATE REPLACE(TRIM(LEADING '!' FROM st), '~', nm);
  SET done = 0;
  IF bad <> (st LIKE '!%') THEN
   INSERT INTO results VALUES (wd, p, f, CONCAT(IFNULL(msg, 'took'), ' in ', st));
   CALL ignoring('DROP VIEW v_q'); CALL ignoring('DROP TABLE q2'); CALL ignoring('DROP TABLE q'); CALL ignoring(CONCAT('DROP VIEW `', wd, '`')); CALL ignoring(CONCAT('DROP TABLE `', wd, '`')); 
   IF p = 'schema' THEN CALL ignoring(CONCAT('DROP SCHEMA `', wd, '`')); END IF;
   LEAVE l;
  END IF;
 END LOOP;
 CLOSE cur;
END//
CREATE PROCEDURE every() BEGIN
 FOR k IN (SELECT DISTINCT LOWER(WORD) AS wd FROM information_schema.KEYWORDS WHERE WORD REGEXP '^[A-Za-z_][A-Za-z0-9_]*$' UNION SELECT DISTINCT LOWER(FUNCTION) FROM information_schema.SQL_FUNCTIONS WHERE FUNCTION REGEXP '^[A-Za-z_][A-Za-z0-9_]*$') DO
  FOR p IN (SELECT DISTINCT pos FROM zzprobes) DO IF p.pos <> 'schema' OR k.wd NOT IN (SELECT LOWER(SCHEMA_NAME) FROM information_schema.SCHEMATA) THEN CALL attempt(p.pos, k.wd, 'bare');
   IF EXISTS (SELECT 1 FROM results WHERE word = k.wd) THEN CALL attempt(p.pos, k.wd, 'quoted'); END IF; END IF; END FOR;
 END FOR;
END//
DELIMITER ;
SET SESSION group_concat_max_len = 1000000;
CALL every();
SELECT CONCAT('KEYWORDS ', GROUP_CONCAT(DISTINCT LOWER(WORD) ORDER BY WORD SEPARATOR ' ')) FROM information_schema.KEYWORDS;
SELECT CONCAT('FUNCTIONS ', GROUP_CONCAT(DISTINCT LOWER(FUNCTION) ORDER BY FUNCTION SEPARATOR ' ')) FROM information_schema.SQL_FUNCTIONS;
SELECT CONCAT('BARE ', word, ' ', GROUP_CONCAT(pos ORDER BY pos)) FROM results WHERE form = 'bare' GROUP BY word ORDER BY word;
SELECT CONCAT('QUOTED ', word, ' ', pos, ' ', why) FROM results WHERE form = 'quoted' ORDER BY word;
SELECT CONCAT('WHY ', pos, ' ', why) FROM results WHERE form = 'bare' AND word = 'order';
X
} | run 2>&1 ;;
sqlserver)
{ echo "CREATE DATABASE w;"; echo GO; echo "USE w;"; echo GO; echo "SET NOCOUNT ON; CREATE TABLE zzprobes (n INTEGER, pos VARCHAR(20), s NVARCHAR(1000)); CREATE TABLE cand (word VARCHAR(80) PRIMARY KEY);"
{ common 'ALTER TABLE q ADD ~ INTEGER' 'ALTER TABLE q ALTER COLUMN ~ BIGINT NOT NULL' ' ON q'; cat <<X
schema|CREATE SCHEMA ~
schema|CREATE TABLE ~.q (zid INTEGER)
column|CREATE TABLE q (zid INTEGER, ~ INTEGER)
column|CREATE UNIQUE INDEX ix_q ON q (~) WHERE ~ IS NOT NULL
X
} | inserts
for w in $tsql; do echo "$w"; done | sort -u | awk '{printf "INSERT INTO cand VALUES ('"'%s'"');\n", $1}'
echo GO
cat <<'X'
SET NOCOUNT ON;
DECLARE @r TABLE (word VARCHAR(80), pos VARCHAR(20), form VARCHAR(10), why NVARCHAR(2000));
DECLARE @w VARCHAR(80), @p VARCHAR(20), @f INT, @s NVARCHAR(1000), @st NVARCHAR(4000), @nm VARCHAR(90), @bad INT, @why NVARCHAR(2000), @must INT;
DECLARE c1 CURSOR LOCAL STATIC FOR SELECT word, pos, f FROM cand CROSS JOIN (SELECT DISTINCT pos FROM zzprobes) p CROSS JOIN (VALUES (0), (1)) x(f);
OPEN c1; FETCH NEXT FROM c1 INTO @w, @p, @f;
WHILE @@FETCH_STATUS = 0 BEGIN
 SET @nm = CASE @f WHEN 0 THEN @w ELSE '[' + @w + ']' END; SET @bad = 0;
 BEGIN TRANSACTION;
 DECLARE c2 CURSOR LOCAL STATIC FOR SELECT s FROM zzprobes WHERE pos = @p ORDER BY n;
 OPEN c2; FETCH NEXT FROM c2 INTO @s;
 WHILE @@FETCH_STATUS = 0 AND @bad = 0 BEGIN
  SET @must = CASE WHEN LEFT(@s, 1) = '!' THEN 1 ELSE 0 END;
  SET @st = REPLACE(CASE @must WHEN 1 THEN STUFF(@s, 1, 1, '') ELSE @s END, '~', @nm);
  BEGIN TRY EXEC (@st); IF @must = 1 BEGIN SET @bad = 1; SET @why = 'took ' + @st; END END TRY
  BEGIN CATCH IF NOT (@must = 1 AND ERROR_NUMBER() = 547) BEGIN SET @bad = 1; SET @why = ERROR_MESSAGE() + ' in ' + @st; END; IF XACT_STATE() = -1 BEGIN ROLLBACK; IF @must = 1 SET @bad = 2; BEGIN TRANSACTION; END END CATCH;
  FETCH NEXT FROM c2 INTO @s;
 END;
 CLOSE c2; DEALLOCATE c2;
 IF @@TRANCOUNT > 0 ROLLBACK;
 IF @bad > 0 INSERT INTO @r VALUES (@w, @p, CASE @f WHEN 0 THEN 'bare' ELSE 'quoted' END, @why);
 FETCH NEXT FROM c1 INTO @w, @p, @f;
END;
SELECT 'BARE ' + word + ' ' + STRING_AGG(pos, ',') WITHIN GROUP (ORDER BY pos) FROM @r WHERE form = 'bare' GROUP BY word ORDER BY word;
SELECT 'QUOTED ' + word + ' ' + pos + ' ' + why FROM @r WHERE form = 'quoted' ORDER BY word;
SELECT 'WHY ' + pos + ' ' + why FROM @r WHERE form = 'bare' AND word = 'order';
SELECT 'COUNT ' + CAST(COUNT(*) AS VARCHAR(10)) FROM cand;
GO
X
} | run 2>&1 ;;
oracle)
printf 'CREATE USER w IDENTIFIED BY test;\nGRANT CREATE SESSION, CREATE TABLE, CREATE VIEW, UNLIMITED TABLESPACE TO w;\nCREATE TABLE w.zzkw AS SELECT * FROM v$reserved_words;\n' | run
who=w
{ echo 'SET FEEDBACK OFF
SET HEADING OFF
SET LINESIZE 32000
SET PAGESIZE 0
SET LONG 1000000
SET DEFINE OFF
SET SERVEROUTPUT ON SIZE UNLIMITED FORMAT WRAPPED
ALTER SESSION SET recyclebin = OFF;
CREATE TABLE zzprobes (n INTEGER, pos VARCHAR2(20), s VARCHAR2(1000));'
{ cat <<X
all|CREATE TABLE ~ (~ INTEGER DEFAULT 1 NOT NULL, zid INTEGER, CONSTRAINT ~ CHECK ($CK))
all|INSERT INTO ~ (~, zid) VALUES (1, 1)
all|!INSERT INTO ~ (~, zid) VALUES (2, 1)
all|DROP TABLE ~ PURGE
schema|!CREATE TABLE ~.q (zid INTEGER)
X
common 'ALTER TABLE q ADD (~ INTEGER)' 'ALTER TABLE q MODIFY (~ NOT NULL)' '' | sed 's/^table|DROP TABLE.*/& PURGE/; s/|DROP TABLE q$/|DROP TABLE q PURGE/'; } | inserts
cat <<'X'
DECLARE
 TYPE names IS TABLE OF VARCHAR2(200); ps names := names('table','column','change','alias','constraint','index','view','schema');
 list VARCHAR2(400); why VARCHAR2(4000); n INTEGER := 0;
 PROCEDURE quietly(st VARCHAR2) IS BEGIN EXECUTE IMMEDIATE st; EXCEPTION WHEN OTHERS THEN NULL; END;
 FUNCTION attempt(p VARCHAR2, w VARCHAR2, nm VARCHAR2) RETURN VARCHAR2 IS st VARCHAR2(2000); must BOOLEAN; e VARCHAR2(4000); code INTEGER; BEGIN
  FOR r IN (SELECT s FROM zzprobes WHERE pos = p ORDER BY n) LOOP
   must := SUBSTR(r.s,1,1) = '!'; st := REPLACE(LTRIM(r.s,'!'),'~',nm); e := NULL; code := 0;
   BEGIN EXECUTE IMMEDIATE st; EXCEPTION WHEN OTHERS THEN e := SQLERRM; code := SQLCODE; END;
   IF must AND code IN (-2290, -1918, -1031) THEN e := NULL; ELSIF must THEN e := 'took or refused for another reason: ' || e; END IF;
   IF e IS NOT NULL THEN
    quietly('DROP VIEW v_q'); quietly('DROP TABLE q2 PURGE'); quietly('DROP TABLE q PURGE'); quietly('DROP VIEW "'||w||'"'); quietly('DROP TABLE "'||w||'" PURGE');
    RETURN REPLACE(e, CHR(10), ' ') || ' in ' || st;
   END IF;
  END LOOP; RETURN NULL; END;
BEGIN
 FOR k IN (SELECT keyword w, MAX(reserved) a, MAX(res_type) b, MAX(res_attr) c, MAX(res_semi) d FROM zzkw WHERE REGEXP_LIKE(keyword, '^[A-Z][A-Z0-9_$#]*$') GROUP BY keyword ORDER BY keyword) LOOP
  n := n + 1; list := NULL;
  IF k.a = 'Y' OR k.b = 'Y' OR k.c = 'Y' OR k.d = 'Y' OR attempt('all', k.w, k.w) IS NOT NULL OR attempt('schema', k.w, k.w) IS NOT NULL THEN
   FOR i IN 1..ps.COUNT LOOP why := attempt(ps(i), k.w, k.w); IF why IS NOT NULL THEN list := list || ',' || ps(i); IF k.w = 'ORDER' THEN DBMS_OUTPUT.PUT_LINE('WHY ' || ps(i) || ' ' || why); END IF; END IF; END LOOP;
   IF list IS NOT NULL THEN
    DBMS_OUTPUT.PUT_LINE('BARE ' || LOWER(k.w) || ' ' || SUBSTR(list, 2) || ' flags ' || k.a || k.b || k.c || k.d);
    FOR i IN 1..ps.COUNT LOOP why := attempt(ps(i), k.w, '"'||k.w||'"'); IF why IS NOT NULL THEN DBMS_OUTPUT.PUT_LINE('QUOTED ' || LOWER(k.w) || ' ' || ps(i) || ' ' || why); END IF; END LOOP;
   ELSE DBMS_OUTPUT.PUT_LINE('TAKEN ' || LOWER(k.w) || ' flags ' || k.a || k.b || k.c || k.d); END IF;
  END IF;
 END LOOP;
 DBMS_OUTPUT.PUT_LINE('COUNT ' || n);
END;
/
SELECT 'KW ' || LOWER(keyword) FROM zzkw WHERE REGEXP_LIKE(keyword, '^[A-Z][A-Z0-9_$#]*$') GROUP BY keyword ORDER BY 1;
X
} | run 2>&1 ;;
esac
}

keywords >"$work/out" 2>&1
grep -E '^(QUOTED|WHY|COUNT)' "$work/out"
# A keyword that quotes do not help in any of its places is not in refusedNames.
awk '$1 == "QUOTED" { never[$2, $3] = 1 }
	$1 == "BARE" { bare[$2] = $3 }
	END { for (w in bare) { n = split(bare[w], at, ","); for (i = 1; i <= n; i++) if (!((w, at[i]) in never)) { print w; break } } }' \
	"$work/out" | sort -u >"$work/refused"
grep '^QUOTED ' "$work/out" | cut -d' ' -f2 | sort -u >"$work/never"
sed -n '/^var refusedInQuotes/,/^}/p' internal/gensql/names.go | grep "\"$engine\":" | grep -o ': "[a-z]*"' | tr -d ': "' | sort -u >"$work/reported"
awk -v start="\"$engine\": wordSet(" 'index($0, start) { on = 1; next } on { end = /`\),?$/; gsub(/`\),?$/, ""); print; if (end) exit }' \
	internal/gensql/names.go | tr -s ' \t' '\n\n' | grep . | sort -u >"$work/known"
echo "$engine: refuses $(wc -l <"$work/refused" | tr -d ' ') keywords bare; names.go has $(wc -l <"$work/known" | tr -d ' ')"
[ -s "$work/refused" ] || fail "$engine: the keywords gave no answer: $(tail -20 "$work/out")"
missing=$(comm -23 "$work/refused" "$work/known" | tr '\n' ' ')
[ -z "$missing" ] || fail "$engine: refused bare and not in names.go: $missing"
more=$(comm -13 "$work/refused" "$work/known" | tr '\n' ' ')
[ -z "$more" ] || echo "$engine: in names.go for another version: $more"
never=$(comm -3 "$work/never" "$work/reported" | tr '\t\n' '  ')
[ -z "$never" ] || fail "$engine: refusedInQuotes of names.go differs from the engine in: $never"

# Part 2: the migrations of the cases, in a database of their own.
case $engine in
postgresql)
	echo 'CREATE DATABASE cases; CREATE ROLE "user";' | run || fail "no database"
	apply() { run -v ON_ERROR_STOP=1 -d cases; }
	;;
mariadb)
	apply() { run mysql; }
	;;
sqlserver)
	printf 'CREATE DATABASE cases;\nGO\n' | run || fail "no database"
	apply() { { cat; printf '\nGO\n'; } | run -d cases; }
	;;
oracle)
	# Each namespace is a user, which a person creates before the migration.
	who=system
	printf 'CREATE USER "%s" IDENTIFIED BY test;\nGRANT UNLIMITED TABLESPACE TO "%s";\n' USER USER GRANT GRANT | run
	printf 'CREATE USER cases IDENTIFIED BY test;\nGRANT DBA TO cases;\n' | run
	who=cases
	apply() { { echo 'WHENEVER SQLERROR EXIT FAILURE'; cat; echo 'COMMIT;'; } | run; }
	;;
esac
# try WHAT applies the SQL on standard input.
try() {
	local out
	if out=$(apply 2>&1); then echo "$engine: applied $1"; else fail "$engine: $1: $out"; fi
}
# quote is a name in the quotes of the engine.
quote() {
	case $engine in
	mariadb) echo "\`$1\`" ;;
	sqlserver) echo "[$1]" ;;
	oracle) echo "\"$(tr '[:lower:]' '[:upper:]' <<<"$1")\"" ;;
	*) echo "\"$1\"" ;;
	esac
}
# row TABLE COLUMNS VALUES inserts one row into a table of the namespace user.
row() {
	local cols='' n
	for n in $2; do cols="$cols${cols:+, }$(quote "$n")"; done
	try "a row of $1" <<<"INSERT INTO $(quote user).$(quote "$1") ($cols) VALUES ($3);"
}
day="DATE '2026-01-02'"
[ "$engine" != sqlserver ] || day="'2026-01-02'"
first=spec/tests/generate-sql-keyword-names-$engine/expected/migrations
next=spec/tests/generate-sql-keyword-names-$engine-upgrade/expected/migrations
try "0001_expand.sql" <"$first/0001_expand.sql"
row group "key limit" "'a', 1"
row order "id group from to table check like set" "'11111111-1111-1111-1111-111111111111', 'a', $day, $day, 'small', 1, $day, $day"
# The check of the upgrade wants the start before the end, not on one day.
try "a later end" <<<"UPDATE $(quote user).$(quote order) SET $(quote to) = NULL;"
# A foreign key to the table of another user needs this right on Oracle.
[ "$engine" != oracle ] || try "the right for a foreign key" <<<'GRANT REFERENCES ON "USER"."ORDER" TO "GRANT";'
try "0002_expand.sql" <"$next/0002_expand.sql"
try "0003_contract.sql" <"$next/0003_contract.sql"
row order "id desc group from to table check set" "'22222222-2222-2222-2222-222222222222', 'other', 'a', $day, NULL, 'medium', 3, $day"
if [ "$engine" = postgresql ]; then
	# specarch check compares this text with the generator's.
	def=$(run -d cases <<<"SELECT pg_get_constraintdef(oid) FROM pg_constraint WHERE conname = 'check';")
	[ "$def" = 'CHECK (("from" < "to"))' ] || fail "postgresql: the catalogue has the constraint check as $def"
fi
exit "$bad"
