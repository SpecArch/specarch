# Outstanding bugs

Open bugs, one entry per bug, each as `BUG-NNN — <title>` with what was
seen, what was expected and how to repeat it. The next free number is
BUG-089. When the fix is on `main`, with `Fixes BUG-NNN` in its commit
message, the entry moves to `BUG_HISTORY.md` with the fixing commit.

## BUG-072 — Open Dependabot alert for minimatch in the library lending example's web lock

- Reported: 2026-11-03 by the owner, from the repository's security tab (alert 100), against 1.5.0
- Waiting on: eslint-plugin-react, eslint-plugin-import and eslint-plugin-jsx-a11y taking minimatch 11

Dependabot alert 124 (medium, GHSA-g3hv-75wg-m249, denial of service through
globparts amplification) is open for `minimatch` in
`examples/library-lending/web-nextjs/pnpm-lock.yaml`. The advisory covers
every version below 11.0.1. So both copies in the lock are in it: 10.2.6 and
3.1.5. `@typescript-eslint/typescript-estree` holds 10.2.6. `eslint`,
`@eslint/eslintrc`, `@eslint/config-array`, `eslint-plugin-import`,
`eslint-plugin-react` and `eslint-plugin-jsx-a11y` hold 3.1.5. Every one is
a lint-time tool of the example. None is in the built screens.

Expected: no open alert.

To repeat: `gh api 'repos/SpecArch/specarch/dependabot/alerts?state=open'`. GitHub withdrew alert 100 (`HTTP 410`) and shows the same advisory as alert 124.

Why it stays open: no released version of three plug-ins takes minimatch 11.
These are `eslint-plugin-react` (7.37.5), `eslint-plugin-import` (2.32.0)
and `eslint-plugin-jsx-a11y` (6.10.2). Each asks for `^3.1.2`. minimatch 11
has no default export, and those plug-ins call the package itself as a
function. So a pnpm override to 11.0.4 breaks any of their rules that has a
glob option. `react/no-danger` with `customComponentNames` failed with
`TypeError: minimatch is not a function`
(`eslint-plugin-react/lib/rules/no-danger.js:83`). On 2026-11-04, the owner
chose to leave minimatch as it is until those three plug-ins take minimatch 11.
Then move the lock to it and close this entry.

## BUG-087 — A source file with CR LF line ends always differs from its handler record

- Reported: 2026-12-26, found in a review of the Swift build, against 1.9.0

A handler record holds the source of a function. `specarch validate` compares
it with the lines of the source file and warns `handler_source` when they
differ (ADR-144). When the lines of the source file end with a carriage return
and a line feed, as a checkout on Windows can write them, each record differs,
also when no code changed. A source that has only moved is reported as
changed. For a changed source, the warning names the first line of the
function and not the line that differs.

Expected: the same warnings as for the same file with a line feed only.

To repeat: run the case `validate-handler-source-crlf`. Both builds fail it.

## BUG-088 — A file with CR LF line ends that does not parse is not read entry by entry

- Reported: 2026-12-27, found during the work on BUG-087, against 1.9.0

A file that does not parse is read entry by entry, so one broken line costs
one entry (ADR-080). When the lines of the file end with a carriage return and
a line feed, `specarch validate` reports one error for the whole file. It
reads none of the entries, so each reference to one of them is an error too.
The two builds can also name another line and another error. For the file of
the case, the Go build names line 8 and the Swift build names line 2.

Expected: the same errors as for the same file with a line feed only.

To repeat: run the case `validate-yaml-crlf`. Both builds fail it.
