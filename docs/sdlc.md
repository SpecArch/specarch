# The delivery flow: from the business requirements to the deployment

Every sprint of a project follows one flow in SpecArch (ADR-257). It has six
phases: the business requirements, the requirements, the technical
specification, the code, the tests and the deployment. Each phase writes its part of
one specification. Each phase hands the next phase what that phase reads. A
sprint runs the flow over the part of the system that it changes. It does
not write the whole specification again.

A product runs the flow in short cycles (simplified scrum). A client
project runs it as phases with gates (simplified waterfall).
`docs/implementation-notes/delivery-modes.md` gives the two modes.

This page gives the order of the flow. `docs/stages.md` gives what each
stage holds and the standard it comes from. `docs/acceptance.md` gives the
way back from a result to the specification.

## The flow in one table

| Phase | The specification files that hold it | The records beside it | What people read | What it hands to the next phase |
|---|---|---|---|---|
| 1. Business requirements (BRD) | `requirements/intent/` (problem, goals, out of scope, quality goals), `requirements/stakeholders/`, `requirements/needs/`, `requirements/glossary/`, `requirements/constraints/`, `requirements/assumptions/`, `requirements/risks/` | `records/communications/`, `records/sessions/` | `specarch document brd`, `specarch document intent` | The goals, the needs of each stakeholder, and who decides |
| 2. Requirements | `requirements/requirements/`, the open questions of the stage | `records/communications/`, the decision records | `specarch document requirements`, `specarch document questions` | Requirements with acceptance criteria, each one tracing to its needs |
| 3. Technical specification | `design/` (principles, entities, commands, pages, scenarios, algorithms and the other sections), `design/decisions/` | `records/approvals/` | `specarch document techspec`, `specarch document traceability` | An approved design, each element naming the requirements it satisfies |
| 4. Code | `implementation/<stack>/<name>.<stack>.specarch-implementation.yaml` | | The generated code, and the code written by hand | Built code that follows the design, checked with `specarch check` |
| 5. Tests | `tests/<test>/test.yaml` | `records/test-runs/`, `records/test-sessions/`, `records/defects/` | `specarch document testplan`, `specarch document testruns` | Test results, each test naming the requirements it verifies |
| 6. Deployment | `deployment/` (environments, configuration, release, rollback, migrations, handover), `commissioning/` (checks, sign-off), `operation/` (monitors, backup, restore) | `records/releases/`, `records/deploys/`, `records/commissioning/`, `records/incidents/` | `specarch document deployment`, `specarch document commissioning`, `specarch document handover`, `specarch document operations` | A system in its environment, signed off, and the remarks of its users for the next sprint |

The folders are the stage folders of a specification's root, beside
`specarch.yaml`. The records are under `records/`, beside the
specification's folder, as `docs/conventions.md` describes.

## 1. Business requirements

The phase says why the system exists and who it is for. Write the problem,
the goals with their measures, what is out of scope and the quality goals.
List the stakeholders and the needs that each one states. Record each
conversation with `specarch log`, so every need names where it comes from.
Write each thing that can go wrong as a risk, with the steps to take when it
happens. Read `specarch document risks` again at each release.

The phase is done for a sprint when the needs that the sprint serves are
written and their stakeholders are known. The next phase reads the needs.

## 2. Requirements

The phase turns each need into requirements. A requirement is one
verifiable sentence with its kind, priority, status, acceptance criteria
and the needs it refines. What nobody knows yet is an open question, not a
guess. Run `specarch gaps --next` for the next question to ask, and record
the answer with `specarch decide`.

The phase is done for a sprint when its requirements are accepted and have
acceptance criteria. The next phase reads the requirements.

## 3. Technical specification

The phase writes the design: the entities, the operations, the pages, the
scenarios, the algorithms and the other sections the system needs. Each
element names the requirements it satisfies. Each choice between options
is a decision record with its context, its reasons and the alternatives
that it rejects. Nothing specific to one stack goes here.

The phase ends when the owner reads the documents and runs `specarch
approve`. A draft can go to the next phase earlier: `specarch generate
--unapproved` writes marked code to show a result early.

## 4. Code

The implementation file of each stack says how the design maps onto the
stack. It gives the language, the libraries, the layout, the bindings, the
build and test tasks, and the real deployments. `specarch generate` writes
the code that a target covers. People write the rest by hand, in files that
no target writes. `specarch check` compares the code with the specification.

The phase hands built code to the tests.

## 5. Tests

A test is about one subject, says what happens in given, when and then
sentences, and names the requirements it verifies. `specarch derive` writes
a draft test for each case that no test covers yet. `specarch generate
tests` writes a test package, and `specarch run` runs it. Record each run
with `specarch log test-run`.

The phase hands the test results, and the defects found, to the
deployment.

## 6. Deployment, commissioning and operation

The deployment stage says where a release goes, with which settings, and
how to release it and roll it back. The commissioning stage says which
checks run in the real environment and who signs off. The operation stage
says what the monitors measure and how to back up and restore the data.

The phase hands a running, signed-off system to its users. Their remarks at
the user acceptance test are change requests. `docs/acceptance.md` gives the
way each remark goes back into the specification. A change request starts
the next sprint at the phase it concerns. A new need starts at phase 1, a
wrong requirement at phase 2 and a wrong design at phase 3.

## The rules that hold in every phase

- Change the specification first, then the code made from it.
- Run `specarch validate` after each edit. An incomplete specification is
  still read: each gap is a problem or an open question, not a refusal.
- Write the text in Simplified Technical English, the default writing
  standard, or Indonesian text in Bahasa Indonesia Teknik Sederhana
  (`bits`) ("The writing standard" in `docs/conventions.md`).
- Every element names what it rests on. A requirement names its needs, a
  design element its requirements and a test its requirements. A decision
  names the decisions it rests on.
