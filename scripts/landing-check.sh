#!/bin/sh
# Every check a change must pass before it lands on main, run from the
# repository root:
#
#	sh scripts/landing-check.sh          the Go build, its tests and every
#	                                     generated file current
#	sh scripts/landing-check.sh go       the same
#
# CI runs it in its check job, so this script and CI run the same checks.
# It stops at the first failure and names the step. The specarch-gen-*
# plug-ins are built into .bin, which is not tracked.
#
# Where heavy-lock is on the PATH, the checks run as one heavy-lock job, so
# run the script bare, not under heavy-lock. heavy-lock sends it to a Linux
# runner when one is healthy, as a job of kind go_build_test (the script
# names the kind in HEAVY_LOCK_KIND, since heavy-lock reads it from the
# command, and sh is not one it knows). A runner gets the committed files
# with the staged changes, no .git, and runs every step there. The checks
# run on the Mac instead, with the reason printed, when no runner can take
# them (heavy-lock names why), when files have changes that are not staged
# or are untracked (the runner would check another tree than this one),
# when the script itself runs inside a heavy-lock job (a heavy-lock inside
# a job runs its command in place), and where there is no heavy-lock (CI).
set -u

parts=${1:-all}
case $parts in
all | go | _go) ;;
*)
	echo "landing-check: unknown part $parts; give go or nothing" >&2
	exit 2
	;;
esac

if [ ! -f go.mod ] || [ ! -d spec ]; then
	echo "landing-check: run it from the repository root, not $(pwd)" >&2
	exit 2
fi

bin=$(pwd)/.bin

# step runs a command and stops the script when it fails, naming the step and
# the host it ran on.
step() {
	name=$1
	shift
	echo "landing-check: $name"
	if ! "$@"; then
		echo "landing-check: FAILED at: $name (on $(uname -n))" >&2
		exit 1
	fi
}

build_tools() {
	mkdir -p "$bin" || return 1
	go build -o "$bin/specarch" ./cmd/specarch || return 1
	for generator in sql seed sqlc openapi ui ui-typescript ui-vue-htm ui-swiftui bpmn register tests-go deploy; do
		go build -o "$bin/specarch-gen-$generator" ./cmd/specarch-gen-$generator || return 1
	done
}

# documents_current checks every generated document. The first loop is the
# one CONTRIBUTING.md gives, over every specification at once;
# examples/lending-desk configures only the documents an owner reads while
# questions are open, so that loop warns for it at testplan, deployment and
# commissioning and goes on (ADR-073); examples/release-watcher adds its
# operations guide to the techspec the first loop writes.
documents_current() {
	for target in intent techspec requirements testplan traceability deployment commissioning handover brd; do
		"$bin/specarch" document $target --check spec examples || return 1
	done
	for target in techspec requirements testplan traceability deployment commissioning handover manual operations brd risks questions problems changes releases communications timeline testruns progress html; do
		"$bin/specarch" document $target --check spec examples/library-lending || return 1
	done
	for target in techspec requirements traceability questions problems html; do
		"$bin/specarch" document $target --check examples/lending-desk || return 1
	done
	"$bin/specarch" document operations --check examples/release-watcher || return 1
}

# generated_current checks the library lending example's generated code and
# data, and the reading room's screens and tests, generated across the
# estate since its picker reads the catalogue service's list and its
# requestBook calls the catalogue's getBook. Neither is approved, hence
# --unapproved.
generated_current() {
	for target in sql seed sqlc openapi ui bpmn deploy; do
		PATH="$bin:$PATH" "$bin/specarch" generate $target --check --unapproved examples/library-lending || return 1
	done
	PATH="$bin:$PATH" "$bin/specarch" generate ui --check --unapproved --estate examples/estate/specarch-estate.yaml examples/estate/reading-room || return 1
	PATH="$bin:$PATH" "$bin/specarch" generate tests --check --unapproved --estate examples/estate/specarch-estate.yaml examples/estate/reading-room || return 1
}

# go_steps is the work itself, on whichever host runs it. go test stops a
# package after 10 minutes unless -timeout says otherwise. The tests of
# cmd/specarch take 4 minutes on a quiet runner and 9 minutes on a runner
# that has other jobs, so the limit is 30 minutes. A test that fails still
# stops the script.
go_steps() {
	echo "landing-check: the checks run on $(uname -n) ($(uname -s) $(uname -m))"
	step "go build" go build ./...
	step "go vet" go vet ./...
	step "go test, including the conformance suite" go test -timeout 30m ./...
	step "the fragment schemas and hint lines are current (go run ./tools/fragment-schemas -check)" go run ./tools/fragment-schemas -check
	step "build specarch and the specarch-gen-* plug-ins into .bin" build_tools
	step "validate SpecArch's own specification and every example" "$bin/specarch" validate spec examples
	step "generated documents are current (scripts/regenerate.sh writes them)" documents_current
	step "generated code and data are current (scripts/regenerate.sh writes them)" generated_current
}

# not_to_runner prints why the checks cannot go to a runner, or nothing
# when it can.
not_to_runner() {
	if [ -n "${HEAVY_LOCK_HELD:-}" ]; then
		echo "the script runs inside the heavy-lock job ${HEAVY_LOCK_HELD}, and a heavy-lock inside a job runs its command in place; run sh scripts/landing-check.sh bare to use a runner"
		return
	fi
	if ! command -v heavy-lock >/dev/null 2>&1; then
		echo "there is no heavy-lock on the PATH"
		return
	fi
	if ! git rev-parse --git-dir >/dev/null 2>&1; then
		echo "$(pwd) is not a git checkout, so there is no snapshot to send"
		return
	fi
	unstaged=$(git diff --name-only | wc -l | tr -d ' ')
	untracked=$(git ls-files --others --exclude-standard | wc -l | tr -d ' ')
	if [ "$unstaged" != 0 ] || [ "$untracked" != 0 ]; then
		echo "a runner gets the committed files with the staged changes only, and $unstaged tracked files have changes not staged and $untracked files are untracked (git add them, or commit, to send them)"
	fi
}

if [ "$parts" = _go ]; then
	go_steps
	exit 0
fi

label=specarch:landing-go
why=$(not_to_runner)
if [ -z "$why" ]; then
	HEAVY_LOCK_KIND=go_build_test heavy-lock "$label" -- sh scripts/landing-check.sh _go
elif [ -n "${HEAVY_LOCK_HELD:-}" ] || ! command -v heavy-lock >/dev/null 2>&1; then
	echo "landing-check: $label runs here, on $(uname -n): $why"
	sh scripts/landing-check.sh _go
else
	echo "landing-check: $label runs on this Mac ($(uname -n)): $why"
	heavy-lock --host local "$label" -- sh scripts/landing-check.sh _go
fi
status=$?
if [ $status != 0 ]; then
	echo "landing-check: FAILED: $label exited $status; the lines above name the host it ran on and the step" >&2
	exit 1
fi

echo "landing-check: all passed"
