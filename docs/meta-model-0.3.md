# Meta-model 0.3

Meta-model 0.3 adds the caller: who is making a call, as a record that an
expression can name. Three things that an identity service and a lending
library both need rest on it. This file designs them together:

- the rows that a role reaches (a member sees only their own loans)
- machine clients, and the gates on a route that are not a permission
- the formats of the tokens that a service issues and accepts

`docs/roadmap.md`, section 5, keeps the list of candidates. This file is the
plan for the ones taken, each step with what done looks like. ADR-094 to
ADR-097 record the decisions.

## What makes it 0.3

0.2 moved the version with the one rule that made a valid 0.1 file invalid,
and put that rule last (ADR-052). 0.3 has one such change too. It comes
first, because everything else rests on it: `caller` is a reserved name
wherever an expression's names come from. A file that says `specarch: "0.3"`
refuses an entity field, a value object's property, a page field or an
algorithm input named `caller`. An expression that names it could mean the
field or the caller. An ambiguity is an error, never a guess. Nothing in
this repository has such a name, and a real one is unlikely. But the rule
breaks what it breaks, so the version moves with it (ADR-094). Every other
keyword in the steps below is an addition.

Step 1 moves the version and the trees in this repository together. That
covers the root files, the examples, the trees that `specarch extract` and
`merge` write, and the hints they carry. A file that stays on
`specarch: "0.2"` keeps validating as it does today, with one
`meta_model_version` warning, until 1.0. A 0.1 file does the same (ADR-055).
A test fixture's `caller` keeps its string form, a role or `public`. An
object form with the caller's properties is an addition beside it.

## The caller

Every operation, command, page and job names the one permission that its
caller must hold. Roles say who holds it, fail-closed. The meta-model cannot
say anything about the caller beyond the roles:

- which member they are
- which organisation they belong to
- through which client they come
- with which claims

Each of the three concepts below needs that. Designing it three times would
give three ways to name the caller, so it is one concept (ADR-095):

```yaml
caller:
  description: Who is making the call, as the service knows it once the session or token has been checked.
  properties:
    memberId: { type: [string, "null"], format: uuid, description: The member signed in; null for staff and for a client. }
    organisationId: { type: string, format: uuid, description: The organisation every caller belongs to. }
```

`caller` is an object of the design stage with the properties of a value
object (JSON Schema keywords, as `schemas` has them). In an expression,
`caller.<property>` names one of them. That is the only place a `.` may
appear. The validator checks the name against the declared properties and
checks the type as it checks a field. It still refuses lists, macros and `.`
elsewhere (`docs/conventions.md`, Expressions). CEL has field access because
its values are messages. SpecArch left it out, so that every name in an
expression is a column of the one record a rule is about. A generator then
renders it without a join. The caller is one more record with declared
properties. So `caller.<property>` keeps both: still no join, and still
every name declared. It is CEL's own form, not a second naming idiom such as
a prefix on flat names.

A property that the caller may lack allows null (a librarian has no member
identifier). It is written `type: [string, "null"]`, as a field does. A
comparison with it is typed as a bool and is false when it is null, as with
a field that allows null today. So a rule written
`memberId == caller.memberId` reaches no row for a caller with no member
identifier. That is the fail-closed answer, without a null test in every
rule.

Where the values come from is partly design and partly implementation. A
token's claims fill the properties of their names (Tokens below), and a
session fills them at sign-in. The implementation file says how a running
service carries them from the request to the query. Examples are a context
value and a connection setting such as PostgreSQL's `current_setting`.

The roles that a caller holds and the client they come through are not
properties. No rule needs them in an expression, because the rows rule is
written per role and a gate names its clients. Keeping them out keeps sets
and lists out of the expression language.

## Taken in 0.3

### The rows a role reaches

A role may limit the rows it reaches in an entity:

```yaml
roles:
  member:
    description: A card holder.
    permissions: [catalogue.read, loans.read]
    rows:
      Loan: memberId == caller.memberId
```

`rows` maps an entity to one expression over that entity's fields and
`caller`, giving a bool, in the subset of `docs/conventions.md`. A holder of
the role reads and changes only the records that the expression holds for.
An entity with no rule under a role is reached whole, as today. A caller who
holds several roles reaches the union of their rows. The model is
PostgreSQL's permissive row security policies
(`CREATE POLICY ... TO role USING (...)`): one rule per role and table,
combined with OR. The rule holds for every operation, view, list, page and
job that reads or writes the entity. The validator checks that the entity
exists. It checks that the expression names only the entity's fields and the
caller's properties. It checks that a rows rule grants nothing: the
permission a holder needs is still a role's.

What a caller sees outside their rows is settled once, for every entity. A
list shows only the rows. A read of one record by its key answers "not
found", never "forbidden". So an identifier does not reveal whether a record
exists. The source is the OWASP Authorization Cheat Sheet. It is also the
object-level authorisation failure of the OWASP API Security Top 10. A
change that would
leave the rows is refused, as PostgreSQL's `WITH CHECK` refuses it. An
example is a member who lends a copy to another member. A job that acts as a
role with a rule reads and writes those rows only. These are derived cases.
For every role with a rule and every operation over the entity, they are
`shows only the caller's rows`, `a record outside the rows is not found`
and, for a write, `a change outside the rows is refused`.

`generate sql` writes the rule as a row security policy on PostgreSQL. The
implementation file maps how the caller's properties are read from the
connection. On an engine with no row security it writes nothing and marks
the entry. So the service's own filter is seen to be the only one, and the
generator never drops the rule. `generate openapi` says nothing, since the
wire is unchanged. The techspec's permissions matrix gains the rows that
each role reaches. The library example's `member` role, whose `why` says the
rule in words today, gets it as a rule.

A tenant scope is every record of an organisation, reached only by its
members. It is said once, as `tenant` (ADR-179). `tenant` holds the caller's
property and the key that every tenant-owned entity carries. It also lists
the entities that every tenant reads whole. The document as read holds the
rule
`<key> == caller.<property>` under every role's `rows`. It holds it for
every entity that carries the key and is not shared, unless the role writes
its own rule for it. The validator refuses an entity left out of this, so an
entity is never reached whole by mistake. That is an entity that carries no
key, is not shared and has no rule of its own on every role.
`docs/conventions.md` holds the details.

### Machine clients and the gates that are not a permission

A caller that is a program, not a person, is a client (ADR-096):

```yaml
clients:
  nightly-reconciliation:
    description: The finance system's batch, which reads the day's returns.
    roles: [auditor]
    proof:
      kind: signedRequest
      algorithm: hmac-sha256
      covers: ["@method", "@path", content-digest, date]
```

A client holds roles, as a person does. So what it may do is said once,
through permissions, and the fail-closed rule stays one rule. A role grants
a permission or the permission is public, and people, clients or both hold a
role. `proof` says how the client proves its identity on each request. It is
one of these:

- `signedRequest`: a signature over named parts of the request after RFC
  9421, HTTP Message Signatures, with the algorithm that the two sides agree
  on. The names here are RFC 9421's covered components (`@method`, `@path`,
  a header by its name). The algorithms are the ones RFC 9421 registers
  (`hmac-sha256`, `ed25519`, `ecdsa-p256-sha256` and the rest).
- `mutualTls`: the client certificate of RFC 8705.
- `token`: a format declared under `tokens`.

The algorithm is design and not stack, because the client cannot sign
without knowing it. That is the interface boundary's test
(`docs/conventions.md`). The key itself is a secret and is never in a
specification.

An operation says who may call it:

```yaml
    post:
      operationId: importReturns
      permission: returns.import
      callers: clients
```

`callers: clients` means only a declared client that holds a role which
grants the permission. A person's session is refused, whatever roles they
hold. That is the default-deny caller list of a machine route. Left out,
`callers` means people, signed in through the session or a token, as every
operation means today. A client is refused there. A route open to both is
not written: no system asked for one. A route that serves both is two
operations with one handler in the implementation file. The validator checks
that some client holds a role that grants the permission of a
`callers: clients` operation. Otherwise nothing can call it, and that is an
error at the operation, not a silent dead route. The validator derives
`refused for a signed-in person` for it. It derives
`refused with a bad signature` for every operation that a `signedRequest`
client may call.

A service's own front end may add a signature to a person's request. That
front end is then a client with its proof. It calls on the person's behalf
with the person's token (a delegated token, under Tokens). The step's item
settles how the two are written together on the first real system that has
both.

### A route closed on purpose

A route that exists and is open to nobody is written with the reserved
permission `nobody`, beside `public` (ADR-096):

```yaml
      permission: nobody
```

The validator does not ask that a role grant it, as it does not for
`public`. Every other permission that no role grants stays the fail-closed
error it is today. So the word tells apart a route closed by intent and a
permission forgotten in the roles. The derived case is
`refused for every caller`. The route stays in the OpenAPI document and the
techspec, marked closed. A client that still calls it then gets the problem
document that the specification declares, not a 404 that looks like a wrong
path. An operation that is `nobody` and `enabledBy` a setting is an error:
the setting would switch on nothing.

### Tokens

A service that issues tokens declares each format (ADR-097):

```yaml
tokens:
  access:
    description: What a signed-in person presents on every call.
    format: jwt
    lifetime: PT15M
    signature: ES256
    claims:
      sub: { description: The person's identifier. }
      memberId: { type: [string, "null"], format: uuid, description: The member signed in; null for staff. }
    default: true
  delegated:
    description: An access token a client holds on behalf of a person.
    format: jwt
    lifetime: PT5M
    signature: ES256
    claims:
      sub: { description: The person acted for. }
      actor: { type: string, description: The client acting. }
      memberId: { type: [string, "null"], format: uuid, description: The member acted for. }
    checks:
      actor-is-not-subject: { expression: actor != sub, message: A client may not act for itself. }
```

`format` is `jwt` (RFC 7519, with the access-token profile of RFC 9068) or
`opaque`, a reference that the service looks up. `lifetime` is how long one
is valid. `signature` names an algorithm of RFC 7518 (`ES256`, `RS256`,
`EdDSA`, `HS256`). The validator refuses `none`, as RFC 8725 says a verifier
must refuse it. The algorithm is design because the verifier is often
another service. `claims` are JSON Schema properties, camelCase like every
property. They go on the wire as `info.wireNames` says, as every other
property does: one rule for the whole contract, not a name per claim. The
registered claims of RFC 7519 (`iss`, `sub`, `aud`, `exp`, `nbf`, `iat`,
`jti`) are single lower-case words. So they are written as the RFC names
them and carry its types without being retyped. `checks` are expressions
over the claims. The service checks them wherever it accepts the token, and
each is a derived red case there.

A claim fills the caller property of the same name. So `caller.memberId` is
the `memberId` claim of whichever token the call carried, and null when that
token has no such claim. A claim and a caller property of one name and
different types are an error at the claim. Every operation accepts the one
token marked `default`, unless it names another with `token`. A
specification with a session and no tokens, such as the library, writes none
of this. The session fills the caller's properties at sign-in. An operation
that accepts a token gets `denied with expired <token>`, as a session gives
`denied with expired session`. An operation that names a token which no
`tokens` entry declares is an error.

Refresh tokens (RFC 6749, section 1.5), step-up tokens (RFC 9470) and
machine tokens are formats like any other. What makes each is its lifetime,
its claims and which operations accept it. A token exchange that issues the
delegated token (RFC 8693) is an operation whose response schema is the
token. The actor rule is checked where the delegated token is accepted. That
is where a requirement such as "the actor claim never equals the subject" is
held against the binding.

`docs/caller-context.md` designs what a service needs beyond this when
others call it on a person's behalf. It was decided on 2026-10-14 (ADR-106
to ADR-111). It gives:

- clients keyed by their `software_id` with a `kind`, a version and a
  statement, in an identity module that the other modules reference
- the application the person signed in through as a condition on a grant,
  `through`, checked at every hop
- `callers` as an explicit subset, with `people` reserved
- one Transaction Token across the trust domain, in place of the `actor`
  string above. `via` on each operation names its immediate callers. Every
  service in a chain has a workload-identity proof
- `aud` fixed per token kind
- a security event for every refusal

Its build items 1 to 3 are steps 3 and 4 as amended, and are built with
them.

## Left out of 0.3

| Candidate | Why it waits |
|---|---|
| seed data per profile | The permissions reader is built and reads one seed set into roles and permissions. Two profiles whose permission codes differ are two role models, not one with settings: each is extracted on its own, and `specarch merge` asks about every difference, which is where the two are compared. A value that differs by environment (a session limit of three in production) is a setting's value per deployment in the implementation file; a check that a requirement's number agrees with a deployment's value is a small item of its own, not a meta-model keyword. |
| data held in a cache with an expiry, and tables kept but unused | Where data is held is the implementation file's; a record that expires is `validity`; an unused table is a mapping marked `ownedBy` or a question. |
| more than one deliverable per specification | An implementation file is one stack's, and a second deliverable is a second implementation file of the same specification, naming what it builds in its mappings and targets. A design keyword waits for a second front end to be specified. |
| the roles or the client in an expression | No rule needs them: rows are written per role, and a gate names its clients. Taking them would need sets in the expression language. `docs/caller-context.md` keeps the row: the application, the calling service, the chain and the audience are each a condition declared by name. |
| a route both people and clients call | Written as `callers: [people, <client>]`, the explicit subset of `docs/caller-context.md` (ADR-110), which an estate whose reporting service reads the list people read asked for; `callers: all` is declined as fail-open. |
| rows rules on a view's or a page's own fields | A rule is over the entity, and a view or page shows the entity's rows; a rule over a view's derived fields would be a second place to say it. |

## Building 0.3

Each step is one item, built spec first. It is built in both validator
builds where the validator changes, with conformance cases, the techspec
regenerated and a history entry.

1. The caller and the rows a role reaches. Add `caller` and
   `roles.<role>.rows` to the design schema. Add `caller.<property>` to the
   expression parser of both builds, with `caller` reserved. Add three
   rules: `caller_property` (an undeclared property, or `.` anywhere else),
   `rows` and `reserved_name`. The `rows` rule covers an unknown entity and
   a non-bool expression. It also covers a name that neither the entity nor
   the caller has. Add the derived cases. Move the version to 0.3 with the
   trees and
   hints of this repository. Read 0.2 with the warning. Make the library
   example declare its caller and the member's rule. Done when all of these
   hold:

- Each refusal has a red case with the same output in both builds.
- The library validates with its rule (golden).
- `specarch derive` writes the cases.
- The techspec's permissions matrix shows the rows.
- A field named `caller` is refused in a file that says 0.3 and read with
  the version warning in one that says 0.2.
2. Row security in `generate sql`. Write a policy per rule on PostgreSQL,
   with the caller's properties through the implementation file's mapping.
   On an engine without row security write nothing and mark the entry. Done
   when the library's migration carries the member policy and
   `generate sql --check` passes.
3. Clients, `callers` and `nobody`. Add `clients` with `roles` and `proof`,
   `callers` on operations and commands, and `nobody` as a reserved
   permission. Add the rules in both builds, the derived cases and the
   techspec's matrix with clients beside roles. Give the library the fee
   ledger's reconciliation client. Done when the example validates and both
   builds refuse each of these with the same output:

- a `callers: clients` operation that no client can reach
- a proof with an unregistered algorithm
- a covered component that is not a request part
- a `nobody` operation with `enabledBy`
- a client that names an undeclared role
4. Tokens. Add `tokens` with `format`, `lifetime`, `signature`, `claims`,
   `checks` and `default`, and `token` on operations. Add the rules and the
   derived cases, and make `generate openapi` write the bearer scheme that
   the default token gives. The example stays on its session, and the
   conformance suite carries a token case. Done when a valid tree with two
   tokens derives `denied with expired access` on each operation, and both
   builds refuse each of these:

- `none`
- an unregistered algorithm
- a claim whose type differs from the caller property of its name
- a check over an undeclared claim
- two defaults
- an operation that names an undeclared token
5. The readers. `extract go` asks for the callers of some operations. These
   are the ones that a check under `bindings.http.clientChecks` guards. It
   asks because `callers` names its clients one by one (ADR-110). A check
   named under
   `bindings.http.signatureChecks` is a question that names the proof. The
   claims found where golang-jwt mints a token become a question that lists
   them (ADR-154). `extract router` reads a route table that carries no
   middleware. The seeds reader reads dxlib_module's tables, which hold no
   client. So neither has a gate or a client to find. The step is done when
   both runs extract each question (`spec/tests/extract-go-client-gates`).
   The test module has a client check, a signature check and a minted token.

## How 0.3 meets the extract readers

A gate may be neither a permission nor named in the implementation file.
Such a gate is a must question at the operation, which names the middleware.
The
operation is written with the permission that the question asks for. A gate
that the file does name is the question of step 5. A client record in a seed
is read as a row of a table. The readers never write `callers`, a client, a
`rows` rule or a token on their own. Each is design, and the code shows only
that a check, a filter or a verifier exists.
