# The two delivery modes: simplified scrum for a product, simplified waterfall for a client project

There are two delivery modes: simplified scrum and simplified waterfall.
For a product, use simplified scrum. For a client project, use simplified
waterfall.

One person can hold all the roles of the project: project manager, system
analyst, senior engineer and QA. AI agents and deterministic checks help
this person. The two modes give two different risk profiles:

- **Simplified scrum (own products).** The cycles are short and driven by
  the specification. The scope changes with telemetry, usability and what
  the team learns about the architecture.
- **Simplified waterfall (client projects).** The phases follow one after
  the other, and each has a gate. The scope, the contracts, the security
  and compliance requirements and the acceptance criteria are locked before
  the heavy implementation starts. The expectations of the client and the
  sign-offs of the delivery stay predictable.

`docs/sdlc.md` gives the delivery flow of a sprint. Both modes use that
flow. A product runs it in short cycles. A client project runs it as phases
with gates.

[`../delivery-modes.md`](../delivery-modes.md) gives how the tool carries
each mode. A specification names its mode in `info.deliveryMode`. Scrum
records each cycle in `records/cycles/`. Waterfall records each gate
sign-off in `records/gate-signoffs/`, with the digests of the locked
files.

## The two modes at a glance

| Dimension | Simplified scrum (product) | Simplified waterfall (client project) |
|---|---|---|
| Primary goal | Fast iteration, learning and continuous product evolution | Predictable delivery, clear scope boundaries and formal sign-off |
| Scope stability | Flexible between short cycles; locked for each item of a cycle | Frozen in each phase by an explicit specification and a change-control gate |
| Cadence | Short cycles of 3 to 7 days with continuous shipping | Phases one after the other, with milestone gates and client checkpoints |
| QA and verification | Automated checks, and a check of the diff and the behavior of each item | Verification at the exit of each gate, and a formal user acceptance test with a checklist |
| Change handling | Set the priority of the backlog again for the next cycle | Log a scoped change request (CR) with its impact, and get a sign-off |

## Mode 1: simplified scrum, for your own products

Use this mode when you control the roadmap, the release time and the
trade-offs of the architecture.

1. **Cycle specification queue (3 to 7 items).** Write exact specifications
   with their inputs and outputs, their effect on data, their invariants
   and their acceptance criteria.
2. **Bounded AI execution.** Run a focused AI coding session on one
   specification at a time. Keep the session inside the declared files and
   modules.
3. **Deterministic gate and self-audit.** Run the static checks, the
   linters and the tests first. Then read the diff for logic faults, edge
   cases and invariants that moved.
4. **Ship and codify the rules.** Merge each working increment. Turn each
   mistake that an agent repeats, and each gap in a specification, into a
   permanent rule or check.

## Mode 2: simplified waterfall, for client projects

Use this mode when the work is governed by external stakeholders, fixed
deliverables, schedules or compliance constraints.

```
[1. Spec & Scope Lock] --> [2. Design & Contract] --> [3. Build & Gate QA] --> [4. UAT & Handover]
          |                         |                         |                        |
      (Sign-off)                (Sign-off)                (Sign-off)             (Final sign-off)
```

1. **Phase 1, Spec and scope lock.** Gather the requirements. Define the
   functional and non-functional boundaries. List each item that is out of
   scope. Lock the acceptance criteria before coding starts.
2. **Phase 2, Design and contract.** Lock the system architecture, the API
   and data contracts, the security controls and the test plans. AI agents
   help to draft the schemas, the sequence flows and the test matrices.
   You review them.
3. **Phase 3, Build and gate QA.** Implement the modules one after the
   other, against the locked contracts. AI agents do the work under strict
   static, AST and test gates. Each module must pass its verification
   before the next one starts.
4. **Phase 4, UAT and handover.** Run the end-to-end acceptance tests
   against the signed specification. Resolve the defects that belong to the
   agreed scope. Deliver the deployment artifacts, the runbooks and the
   sign-off records.

### The client change rule

A scope addition in the middle of a phase must not grow the current step
without notice. Record it as a change request (CR). The CR states the
effect on effort, risk and schedule. Then do one of two things: schedule
the CR after the current gate, or get explicit approval before it starts.

## Switching between the modes

- **Keep the authority of each role the same.** In both modes you own the
  system invariants, the security boundaries, the architecture decisions
  and the final QA sign-off. AI agents draft the work and make it faster.
  They never own it.
- **Match the rigor of the verification to the stakes.** A client
  deliverable needs acceptance criteria that you can trace, and a sign-off
  artifact at each phase gate. A product item needs a fast close of the
  cycle and guardrails that the next cycle can use again.
- **Do not let the modes mix.** Do not treat a locked client contract as a
  product backlog that changes. Do not slow a fast internal product build
  with the heavy sign-off ceremony of a client project.
