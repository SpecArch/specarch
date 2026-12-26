# Outstanding bugs

Open bugs, one entry per bug, each as `BUG-NNN — <title>` with what was
seen, what was expected and how to repeat it. The next free number is
BUG-087. When the fix is on `main`, with `Fixes BUG-NNN` in its commit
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

## BUG-084 — The Go build and the Swift build give an empty value after `? a` another place

- Reported: 2026-12-26, found during the work on BUG-082, against 1.9.0

A key can be written with a `?` and no colon after it:

    enums:
      ? Kind # a note

`specarch validate` reports that `/enums/Kind` is empty. The Go build gives
line 2, column 16, the end of the comment. The Swift build gives line 3,
column 1, after the end of the file. Neither is the place of the key.

Expected: both builds give the place of the key, line 2, column 5.

To repeat: run the case `validate-yaml-empty-value-of-question-key`.

## BUG-085 — The Go build and the Swift build give another line for a second YAML document

- Reported: 2026-12-26, found during the work on BUG-082, against 1.9.0

A file that parses can hold a second document after a line `---`. For "a file
holds one YAML document; found a second", the Go build gives the line of the
`---`. The Swift build gives the first line of content after it. With a
`%YAML` directive before the `---`, the Go build gives the line of the
directive.

Expected: both builds give the line of the `---`, or the first line of
content when there is no `---` (ADR-080).

To repeat: run the case `validate-yaml-second-document-line`.

## BUG-086 — The Go build refuses a file that starts with `%YAML 1.2`

- Reported: 2026-12-26, found during the work on BUG-082, against 1.9.0

The Go build reports "a % directive is not one YAML reads (%YAML 1.1 or 1.2,
...)" for a file that starts with `%YAML 1.2`, although 1.2 is in that list.
The Swift build reads the file.

Expected: both builds read the file.

To repeat: run the case `validate-yaml-version-directive`.
