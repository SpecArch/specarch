# The two delivery modes in the tool

SpecArch carries two delivery modes: simplified scrum for a product, and
simplified waterfall for a client project.
[`implementation-notes/delivery-modes.md`](implementation-notes/delivery-modes.md)
gives the method of each mode. This page gives the design of the mode in
the tool: the setting, the records, the checks and what is built. The
decisions are ADR-259 (the mode and its records) and ADR-260 (the scope
lock).

In short:

- A specification names its mode in `info.deliveryMode`: `scrum` or
  `waterfall`. There is no default. A specification with no mode gets the
  warning `delivery_mode_missing`, which names the key.
- Both modes use the same specification files and the same trace: need,
  requirement, design, code, test, deployment. Only the process records
  are different.
- Scrum adds one record kind, the cycle. Waterfall adds one record kind,
  the gate sign-off. Both extend records that exist: the work package
  and the change request.
- Every finding in an item of a mode is a warning at the record and in
  the problems file. A record of the other mode is a warning too
  (`mode_bleed`). So is a mode record that breaks its shape, such as a
  sign-off with a date that is not a date. No item of a mode is refused,
  and none stops a build.

## Which feature carries each part

The table shows which feature carries each part of a mode. A feature
shared with the rest of SpecArch is marked shared; a feature that only
the modes use is marked for the modes.

| Part of a mode | Carried by | Scope |
|---|---|---|
| The mode of a project | `info.deliveryMode` in `specarch.yaml` | Key for the modes |
| Inputs and outputs of an item | The design elements that satisfy the item's requirements (operations, pages, entities) | Shared |
| Acceptance criteria of an item | `acceptance` of the item's requirements | Shared |
| An item of the cycle queue | The work-package record (ADR-245) | Shared record |
| Data impacts, invariants and the file boundary of an item | `dataImpacts`, `invariants` and `boundary` on the work package | Keys for the modes |
| The cycle queue, its close check and the rules it codified | The cycle record, `records/cycles/` | Record kind for the modes |
| The tests that must pass before an item is done | `work_package_unverified` and the test-run records | Shared |
| A phase gate and its sign-off | The gate sign-off record, `records/gate-signoffs/` | Record kind for the modes |
| The scope lock | The digest of each locked file in the gate sign-off | For the modes |
| A change request with its effort and decision | The change record and its `effort` and `decision` | Shared |
| The risk, schedule impact and gate of a change request | `risk`, `scheduleImpactDays`, `waitsFor` and `lockedFiles` on the change record | Keys for the modes |
| The signer of a gate | `signoff.by`, a stakeholder role, the same shape as a commissioning run's sign-off | Shared shape |
| The approval of the design for code | `specarch approve` and the approval record | Shared |
| Commissioning and handover in the environment | The commissioning stage and its records | Shared |
| The text standard | `info.writingStandard`: `ste` by default, `bits` for Indonesian text | Shared |

## The mode setting

`info.deliveryMode` takes one of two values:

- `scrum`: the project is a product that the team owns. The scope changes
  between cycles.
- `waterfall`: the project is a client project. The scope is locked at
  each gate, and a change goes through a change request.

The key has no default. The tool does not choose a mode for a project.
A specification on meta-model 1.0.0 or later without the key gets one
warning, `delivery_mode_missing`, at `/info`. A file on an earlier
meta-model gets no warning, because its schema has no key to set.
A value that is not a mode gets the same warning at the value. So does a
value with a wrong type, such as a list of two modes.

The mode tells the validator which records belong to the project. It
does not change how the specification is read.

## The plain data of the modes

The two modes are one table of data, and one piece of code reads it. The
table is in `spec/design/enums/delivery.yaml`, and the Go and Swift
builds hold the same table. A test checks that the Go table and the
design agree.

| Mode | Its record kinds | Its keys on a change request |
|---|---|---|
| `scrum` | `cycle` | none |
| `waterfall` | `gate-signoff` | `waitsFor`, `lockedFiles` |

The four gates of the waterfall, in their order:

| Gate | The phase it ends | The stages it locks |
|---|---|---|
| `specification-and-scope` | 1. Specification and scope lock | `requirements` |
| `design-and-contract` | 2. Design and contract | `design`, `tests` |
| `build-and-quality` | 3. Build and gate QA | `implementation` |
| `acceptance-and-handover` | 4. UAT and handover | `deployment`, `commissioning`, `operation` |

A stage is a folder of the specification. A gate locks the YAML files in
the folders of its stages.

## A wrong item of a mode is a warning

A missing or wrong item of a mode never stops a build. The tool reads
the record whole, marks the place, and lists the finding in the problems
file as a warning. `specarch validate` exits 0 on it. The shape of each
key is still in the record schema, so an editor shows it.

| Where the finding is | What becomes a warning | The rule |
|---|---|---|
| A cycle record | Every finding of the schema, of the file name and of the YAML | `cycle_check` |
| A gate sign-off record | Every finding of the schema, of the file name and of the YAML | `gate_signoff` |
| `boundary`, `dataImpacts` or `invariants` of a work package | A schema finding at the key | `cycle_check` |
| `risk`, `scheduleImpactDays`, `waitsFor` or `lockedFiles` of a change request | A schema finding at the key | `change_request_check` |
| `effort` or `decision` of a change request, in a waterfall project | A schema finding at the key, and an approved request with no decision (`change_decision` in a scrum project) | `change_request_check` |
| `info.deliveryMode` | A schema finding at the key | `delivery_mode_missing` |

Examples of such a finding are:

- a wrong type
- a date that is not a date
- a signer that is not kebab-case
- a key that the record cannot have
- a missing `specarchRecord` line
- a file name that is not the ID
- an entry that is not well-formed YAML

The message and the place are the ones that the same finding has in another
record. A file in `records/cycles/` or `records/gate-signoffs/` whose `kind`
cannot be read is a record of the kind of its folder.

A rule that reads a value with a wrong shape does not use the value. It does
not warn a second time at the same place. A queue that is not a list holds
no item. The rule reads a sign-off date that is not a date as no date.

The other keys of a work package and of a change request are shared with
every project. They keep the rule and the severity that they have there.

## Simplified scrum: the cycle

A cycle is one record, `records/cycles/<id>.yaml`:

```yaml
specarchRecord: "1.0.0"
kind: cycle
id: CY-1
title: A member renews a loan once
start: "2026-12-01"
end: "2026-12-05"
status: closed
workPackages: [WP-1, WP-2, WP-3]
rulesCodified:
  - from: WP-2
    finding: The draft test wrote the due date without its offset.
    rule: Every instant in a test fixture carries its offset.
    where: tests/renew-loan/test.yaml
```

- `workPackages` is the cycle's specification queue. Each item is a
  work-package record.
- A work package of a cycle states three things. Its `boundary` is the
  files, folders or modules that the work stays inside. Its `dataImpacts` is
  the data it changes. Its `invariants` are the rules that must still hold.
  An empty list says "none" on purpose.
- `rulesCodified` lists each repeated mistake and each gap in a
  specification that the cycle turned into a rule or a check. An empty
  list says that the cycle codified nothing.
- `status` is `planned`, `open` or `closed`.

The rule `cycle_check` gives a warning at the cycle when:

1. The queue holds fewer than 3 or more than 7 items.
2. An item is not a work-package record.
3. An item states no `boundary`, `dataImpacts` or `invariants`, or one of
   its requirements has no acceptance criteria.
4. `rulesCodified` names a work package that is not in the queue.
5. The cycle is `closed` and at least one of these is true. An item is not
   `done` or `withdrawn`. A done item has a test with no passed result. The
   cycle has no `rulesCodified` key. These are the checks that run before a
   cycle closes.

## Simplified waterfall: gates, the scope lock and change requests

A gate sign-off is one record, `records/gate-signoffs/<id>.yaml`. Write
it with `specarch log signoff`, so that no person types a digest:

    specarch log signoff spec --gate specification-and-scope --by client-sponsor --date 2026-11-02

The command writes:

```yaml
specarchRecord: "1.0.0"
kind: gate-signoff
id: GS-1
gate: specification-and-scope
signoff:
  by: client-sponsor
  date: "2026-11-02"
locked:
  stages: [requirements]
  files:
    - path: requirements/requirements/loans.yaml
      digest: sha256:...
```

- `signoff.by` is a stakeholder role: the owner, or the client's named
  person as a role. A sign-off holds no person's name.
- `locked.files` holds one digest for each file. The digest is the
  SHA-256 of the file without its problem marks and its ticks, as the
  approval digest is. The path is relative to the specification's folder.

The rule `gate_signoff` gives a warning at a sign-off when:

1. It names no gate, or a name that is not a gate.
2. It has no `signoff` with `by` and `date`.
3. Its `signoff.by` is not a stakeholder of the specification.
4. The gate in front of its gate has no sign-off on or before its date.
5. It has no `locked` key, so the scope lock has nothing to compare.

The rule `scope_lock` compares the latest sign-off of each gate with the
files on disk. It warns at the sign-off for each locked file that was
changed, removed or added after it, unless an approved change request covers
that file. A change request covers a file when:

1. its `lockedFiles` names the file, and
2. its `decision.outcome` is `approved`, and
3. the gate that its `waitsFor` names, when it names one, is signed off,
   and
4. its `decision.date` is on or after the date of the sign-off that locks
   the file. A change request decided before the lock is not a request
   for a change after it. A request with no decision date, or with a
   decision date that is not a date, covers no file.

A date has no time of day. A change request decided on the day of the
sign-off covers the file, also when the decision came before the sign-off
on that day. The tool cannot tell the two apart.

A sign-off with no date, or with a date that is not a date, still locks
its files. No change request can be placed after it, so none covers its
files, and the warning says so. Such a sign-off also does not count as
the sign-off of the gate in front of the next gate.

A path outside the specification's folder also gets the warning, because
a lock holds only the specification's own files. The warning says
"removed" only for a file that does not exist. A locked file or a stage
folder that cannot be read gets the warning with the error text.
`specarch log signoff` writes nothing for such a stage and exits 2.

A change request in a waterfall project states its impact:

```yaml
kind: change
id: CR-4
title: Show the fine on the loan page
effort: { estimatedHours: 6 }
risk: low
scheduleImpactDays: 1
waitsFor: design-and-contract
lockedFiles: [requirements/requirements/loans.yaml]
decision: { by: client-sponsor, date: "2026-11-09", outcome: approved, why: The fine is part of the contract. }
```

## The mode check (mode bleed)

The rule `mode_bleed` gives a warning when a record does not belong to
the mode:

- A `waterfall` project has a cycle record. A locked client contract is
  run as a backlog.
- A `scrum` project has a gate sign-off, or a change request with
  `waitsFor` or `lockedFiles`. A product build carries a client's gate
  ceremony.

A specification with no mode gets no `mode_bleed` warning. Its
`delivery_mode_missing` warning comes first.

## What the tool carries, and what it does not carry

The tool carries the mode setting, the cycle and its close check, the gate
sign-off with the scope lock and the change request keys. It also carries
`specarch log signoff` and the mode check. It does not carry these parts:

1. The mode in an estate file, which each module takes when it names no
   mode of its own.
2. `specarch document uat`: a checklist of the acceptance criteria of
   the requirements that the latest `specification-and-scope` sign-off
   locks.
3. `specarch document handover` for waterfall: the list of deployment
   artifacts, runbooks and gate sign-off records.
4. The cycles in the progress document, and the new change request keys
   in the change register.

## A worked example of each mode

The cases in `spec/tests/` run each mode with made-up data:

- `validate-delivery-scrum-cycle` is a product with a closed cycle of three
  work packages. One package is still in progress, so the close check warns.
  Other cycles show these cases:
  - a short queue
  - a closed cycle with no codified rules
  - a requirement with no acceptance criteria
  - a test with no passed result
  - a status that is not a cycle status
- `validate-delivery-waterfall-scope-lock` is a client project with a
  signed `specification-and-scope` gate. Three things happen after the
  sign-off:
  - `loans.yaml` changed, and an approved change request (CR-4) covers
    it. The scope lock gives no warning.
  - `members.yaml` changed, and an approved change request (CR-5) names
    it. CR-5 waits for `design-and-contract`, which has no sign-off, so
    the scope lock warns.
  - `fines.yaml` was added to a locked stage, so the scope lock warns.
  A second sign-off skips a gate and names a signer that is not a
  stakeholder, so `gate_signoff` warns.
- `validate-delivery-scope-lock-errors` is a client project whose lock names
  these files:
  - a removed file
  - a path that is now a folder
  - a path outside the specification's folder
  - a file changed under a change request decided before the sign-off

  Each gets a `scope_lock` warning. A gate with a typing mistake and a
  sign-off with no gate get `gate_signoff`.
- `validate-delivery-scope-lock-stage-not-folder` is a client project
  where `tests`, a stage of a signed gate, is a plain file. The scope
  lock warns with the error text `not a directory`, at the stage and at
  the locked file under it.
- `validate-delivery-mode-bleed` is a waterfall project with a cycle
  record. `validate-delivery-mode-bleed-scrum` is a scrum project with a
  gate sign-off and a change request that waits for a gate.
- `validate-delivery-mode-missing` is a specification with no mode, one
  with a value that is not a mode, and one whose mode is a list.
- `validate-delivery-signoff-shapes` is a client project whose sign-offs
  break their shape:
  - a date written `2 November 2026`
  - a signer that is not kebab-case
  - a gate that is a list
  - a key that a sign-off cannot have
  - a file name that is not the ID
  - an entry that is not well-formed YAML

  Each is a `gate_signoff` warning. The scope lock still warns of the locked
  file that changed. A change request with four wrong types gets
  `change_request_check`. So do a change request whose effort is a text and
  an approved change request with no decision. So does one whose decision
  date is not a date. The scope lock says that it cannot place the last one
  after the sign-off. validate exits 0.
- `validate-delivery-cycle-shapes` is a product whose cycles and a work
  package break their shape. The mistakes are a date in words and a queue written as one
  text. They also include a status that is a number and a `boundary` that is a
  text. Each is a `cycle_check` warning, and validate exits 0.
- `log-signoff-writes-record` writes a sign-off with the digests.
  `log-signoff-refuses-gate`, `log-signoff-refuses-by` and
  `log-signoff-refuses-date` refuse a wrong option.
  `log-signoff-stage-not-folder` writes nothing and exits 2, because a
  stage of the gate is a plain file.
  `log-signoff-warns-scrum`, `log-signoff-warns-no-mode` and
  `log-signoff-warns-unknown-mode` write the record and print a warning on
  standard error.

`examples/fines-contract/` is the waterfall mode as a project. The client
sponsor signed off its first gate with `specarch log signoff`, and a
change request to the locked fines file waits for the next gate.
SpecArch's own specification and the other examples use the scrum mode.
