# The life-cycle stages

What each stage of a specification holds, which standard says so, and why
SpecArch takes it from there. The stages are the technical processes of
ISO/IEC/IEEE 12207:2017 (clause 6.4), in the order a project meets them.
Nothing is mandatory except what a stage the specification keeps needs: a
project starts with requirements alone and adds a stage when it reaches it.

## Requirements

Sections: `stakeholders`, `needs`, `requirements`, `glossary`,
`assumptions`, `constraints`, `risks`. Standard: ISO/IEC/IEEE 29148:2018.

- A stakeholder is a role, never a person: who they are and what they need
  from the system or fear about it (29148, 5.2.2).
- A need is what a stakeholder says before anyone has shaped it into a
  requirement (29148, 5.2.3 and 6.3). It names its stakeholders and its
  sources, usually an interview or a document. The validator reports a need
  that no requirement refines, because that is the stage's unfinished work.
  It does not report a need with status rejected, since nobody will meet it.
- A requirement is one verifiable sentence: who or what shall do what, under
  which condition (29148, 5.2.4 and 5.2.5). It has the attributes that the
  standard asks for (5.2.8):
  - its kind (functional, quality, interface or constraint, a short form of
    the categories in 9.5)
  - its priority (must, should or could, the MoSCoW ranking from DSDM,
    because three levels are what a release decision needs)
  - its status (proposed, accepted, rejected, retired)
  - its acceptance criteria
  - the way to verify it (inspection, analysis, demonstration or test, the
    four methods of MIL-STD-961E and the INCOSE handbook)
  - the needs it refines

  The validator reports a requirement without acceptance criteria: nothing
  can show that the system meets it.
- The glossary (29148, 9.2.3) defines the domain's terms once.
- Assumptions (29148, 9.5.19) are what is taken to be true without proof
  and would change the design if it turned out false. Constraints (29148,
  9.6.16; arc42 section 2) are the limits on the solution: technical,
  organisational or legal.
- Risks (arc42 section 11) are what can go wrong. Each gives its effect,
  what is done against it, how it is watched, and the steps to take when it
  happens (`docs/conventions.md`, Risks).

Requirement IDs follow the usual form, an upper-case prefix and a number,
because that is how every tracker and every reviewer refers to them. A
requirement kept in an external tracker is reached the same way: the
tracker is declared under `sources` with kind `requirement-set` and its
prefix.

## Design

Sections: `principles`, `enums`, `entities`, `permissions`, `roles`,
`session`, `paths`, `commands`, `channels`, `dependencies`, `pages`, `algorithms`, `decisions`.
Standards: JSON Schema, OpenAPI, AsyncAPI, RFC 9110 for idempotency and the
OWASP Session Management Cheat Sheet. Also the common decision record of
Michael Nygard and the algorithm viewpoint of IEEE 1016, made testable with
worked examples.

Every design element names the requirements it satisfies. The word is the
satisfy relation of requirements engineering and SysML. So the two columns
of the traceability matrix, satisfied by and verified by, say themselves.
Once a design exists, the validator reports a requirement that nothing
satisfies.

Principles are the ideas that the design and the code follow. Each rule of one
says how the design follows it, what it means for the code and what checks it
(`docs/conventions.md`, Principles).

## Implementation

One file per stack under `implementation/<stack>/` holds these:

- the language and toolchain
- the libraries with their licences
- the layout
- how each design object maps onto the stack
- the document and code targets with their folders
- the build and test tasks with the unit and integration suites
- the real deployments with hosts and the values of non-secret settings
- the decisions that depend on the stack

Design never goes here, and the schema has no keyword for it. See "Design
and implementation" in `docs/conventions.md`.

## Tests

One folder per test under `tests/` holds `test.yaml` and the scenario's own
data files. Standard: ISO/IEC/IEEE 29119. A test is about one subject. It is
golden (the path that succeeds) or red (a path that is refused). It has a
level, system or acceptance (the levels of 29119-1). Unit and integration
levels belong to the implementation's suites. It says what happens in plain
given, when and then sentences. A test names the requirements it verifies.
The validator derives the cases that each subject needs, and reports every
one that no test covers. The validator never reads a test's data files. They
are the test's own, in whatever form the generated test code wants. The
folder is the test case specification of 29119-3 (8.3), kept beside its
data.

Golden and red stay a mark inside each test rather than two folders. A test
moved between folders could then disagree with its content, and tests group
by subject, not by outcome.

## Deployment

Sections: `environments`, `configuration`, `release`, `rollback`,
`migrations`, `handover`. Standard: the transition process of ISO/IEC/IEEE
12207:2017 (6.4.10).

- An environment says what it is for and which environment a release goes
  to next, so the promotion path is written once. Hosts, URLs and ports are
  implementation; they go in the implementation file's deployments, each of
  which names its environment.
- An environment also says who runs it (`runBy`). The vendor is the team
  that builds the system, which runs every environment without the key. The
  customer takes the source, builds it and runs the environment on hosts of
  their own, as regulated customers do. 12207 calls the parties acquirer and
  supplier. SpecArch writes customer and vendor, the words that the readers
  use (ADR-129).
- A handover (`handover`, one object) says what a customer who runs an
  environment receives, and who stays responsible for what. It names who
  receives it (a stakeholder), how the source of a release reaches them and
  the responsibilities of each side. The specification already holds
  everything else they receive. That is the settings, the migrations, the
  release, rollback, backup and restore steps. It is also the checks, the
  sign-off and the monitors. The implementation file says how to build a
  release (`build`: the task and the base images by digest). It also covers
  how to compare a build with the vendor's, and the software bill of
  materials. It also says how to install it
  (`method`) and what the hosts must provide (`infrastructure`). The
  validator refuses an environment that the customer runs without a
  handover, release and rollback. It also refuses an implementation
  deployment of it without build, method and infrastructure. It warns when
  no check or monitor is in that environment and when backup and restore are
  missing. `specarch document handover` writes the handover document for the
  customer's engineers.
- A setting is named once, with its type and whether it is a secret. A
  secret's value is never written in a specification, as a default or in a
  deployment; the setting's description says where the value comes from.
  The validator refuses a value for a secret, because a specification is
  read and copied by more people than a secret store.
- Release and rollback are ordered steps, each with what is done and how
  the person running it knows it worked. The exact commands are
  implementation.
- A migration is a data change a release carries, with its steps and how it
  is reversed; one that cannot be reversed says so.

## Commissioning

Sections: `checks`, `signoff`. Standards: the validation process of
ISO/IEC/IEEE 12207:2017 (6.4.11), and the site acceptance test of IEC
62381:2024. The latter is the industrial name for a run of the installed
system in its real environment before acceptance.

A check has a kind (smoke, end-to-end, performance, security or data), the
environment it runs in, its steps, and the requirements it verifies. The
sign-off states the acceptance criteria and the roles that sign.

The results of a commissioning run are records, not design. A result is a
fact about one run. A design file that changed on every run would be a
change log, which the Low IQ Tax principle forbids. So each run is one file
outside the specification. It sits under `records/commissioning/` beside the
specification's folder, as `docs/conventions.md` describes.
`specarch document commissioning` writes the commissioning procedure, which
is the form that a run fills in. The validator checks the filled-in records
as `docs/maintenance.md` describes.

## Operation

Sections: `monitors`, `backup`, `restore`. Standard: the operation process
of ISO/IEC/IEEE 12207:2017 (6.4.12).

Backup and restore are procedures with the steps of a release and a
rollback. They say how to save the data of the live system, and how to put
saved data back. They belong to the operation stage because they run through
the system's life, not once at a release. They serve the vendor's own
production as much as a customer's (ADR-129).

A monitor says what SpecArch measures on the live system, in which
environment, and the objective it must meet, as one verifiable sentence. It
also names the requirements it verifies. In `response` it gives the steps
that the operator takes when the system misses the objective, which the
operations guide writes under it. A monitor is a promise about the live
system, the way a requirement is, so it belongs in the specification. An
incident that breaks one is a record, as `docs/maintenance.md` designs. The
tool that measures, how it measures and where an alert goes are
implementation. Each deployment in the implementation file names them per
monitor. The validator refuses a deployment that watches a monitor that the
specification does not declare (`monitor`). A monitor counts as a
verification of the requirements it names, like a test or a check.

## Traceability

The links between the stages are plain lists of IDs: a requirement's
`needs`, an element's `satisfies`, a test's or check's `verifies`. The
validator checks that every one resolves. It reports, as warnings, these
things:

- a need that no requirement refines
- a requirement without acceptance criteria
- a requirement that nothing satisfies once there is a design
- a requirement that nothing verifies once there are tests, checks or
  monitors

The techspec's chapter 13 is the matrix. These are warnings rather than
errors, because people write a specification in order and the gaps are the
to-do list.

## Open questions and origin

A specification built from an old document or from code says what it does
not know instead of inventing it. Every stage folder may hold `questions`:
what the question is, who decides, what it blocks and how urgent it is.
ISO/IEC/IEEE 29148:2018 (5.2.6) and IEEE Std 830-1998 (4.3.3) ask for this
of a "to be defined" item. A `must` question is the one licence for an
element to be incomplete. It covers the required keys missing where it
points, until someone answers it. Every element may say how it is known with
`origin`: stated by a cited source, inferred with a reason, or decided in a
decision record. `specarch gaps` lists the open questions by stage and says
which documents and code targets are ready, drafts or waiting.
`specarch approve` records that the owner read current documents.
`specarch generate` runs only from an approved specification whose questions
have answers. `docs/refinement.md` is the design, and "Open questions" in
`docs/conventions.md` the rules.
