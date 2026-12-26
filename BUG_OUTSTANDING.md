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

## BUG-089 — Some places still read a file with CR LF line ends in another way, most on Linux only

- Reported: 2026-12-27, found on Linux by the case of BUG-088, against 1.9.0

The Swift build reads the lines of a file in five more places: for the column
of a problem, for a flow collection (two places), for a repeated key and for
the sentences of a text. On Linux, each of them reads a file with CR LF line
ends as one line. So a problem is at column 1 and not at its own column. For
the file of the case `validate-yaml-crlf`, the errors of lines 3, 4 and 8 are
at column 1.

In both builds and on each system, the carriage return stays on the line in
the reader of a flow collection. So a key's `?` that is alone on its line is
an error in a file with CR LF line ends, and the file is correct.

Expected: the same problems at the same places as for the same file with a
line feed only.

To repeat: run the case `validate-yaml-crlf` with the Swift build on Linux,
and the unit tests `TestFlowOfCRLF` (Go) and `flowOfCRLF` (Swift).
