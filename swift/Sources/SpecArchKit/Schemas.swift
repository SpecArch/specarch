// Written by embed-schemas.sh from ../schema, ../idioms and ../standards. Do not edit; run the script.

let designSchemaJSON = #"""
{
  "$schema": "https://json-schema.org/draft/2020-12/schema",
  "$id": "https://raw.githubusercontent.com/SpecArch/specarch/main/schema/specarch-design-1.0.schema.json",
  "title": "SpecArch specification, meta-model 1.0",
  "description": "A SpecArch specification describes one system through its whole life cycle: the sources it rests on, the requirements (problem, goals, outOfScope, qualityGoals, stakeholders, needs, requirements, glossary, assumptions, constraints), the design (enums, entities, permissions, roles, caller, tenant, clients, tokens, securityEvents, session, signIn, endpoints, commands, channels, dependencies, jobs, processes, pages, algorithms, decisions), the tests, the deployment (environments, configuration, release, rollback, migrations) and the commissioning (checks, sign-off). On disk it is a folder whose root file is specarch.yaml; each stage listed under 'stages' lives in a folder of that name, and a stage not listed may be written inside specarch.yaml itself. The validator merges the tree into one document that this schema describes. Field keywords come from JSON Schema, endpoint keywords from OpenAPI 3, event keywords from AsyncAPI. Keywords with no standard origin are marked 'SpecArch keyword' in their description. Every object rejects unknown keys; keys starting with 'x-' are allowed everywhere as extensions.",
  "type": "object",
  "properties": {
    "specarch": {
      "description": "Meta-model version this file is written against, in three parts, major.minor.patch: 1.0.0, or a later 1.0 patch, which is read as 1.0 since no patch changes what is valid or what a file means. A file valid on 1.0.0 stays valid and means the same on every 1.x. The name caller is reserved for the caller record wherever an expression's names come from, and a derived case no test covers is an error, unless info.profile is lean, where it is a warning. A file on 0.1, 0.2 or 0.3 is checked against specarch-design-0.3.schema.json and read beside 1.0 with one warning; specarch upgrade moves it to 1.0.0.",
      "type": "string",
      "pattern": "^1\\.0\\.(0|[1-9][0-9]*)$"
    },
    "info": {
      "$ref": "#/$defs/info"
    },
    "trustDomain": {
      "description": "SpecArch keyword, in the identity module's root file. The URI that names the trust domain: the aud of every transaction token, and the base of every security event's identifier, <trustDomain>/events/<rule> (ADR-107, ADR-109).",
      "type": "string",
      "minLength": 1
    },
    "timeZone": {
      "description": "SpecArch keyword. The specification's one time zone, a name of the IANA Time Zone Database such as Asia/Jakarta or UTC: where a date or a wall-clock reading meets the clock, this is the clock, never the implementation's. date() of an instant in an expression gives the instant's calendar date in it, and in UTC when none is declared, which the validator warns of at the call; a name the database does not hold is an error at this key (ADR-193).",
      "type": "string",
      "minLength": 1
    },
    "stages": {
      "description": "SpecArch keyword. The life-cycle stages this specification keeps in folders of their own, in life-cycle order. A listed stage has a folder of that name beside specarch.yaml and its sections live there; a stage that is not listed has no folder, and its sections, if any, are written in specarch.yaml. Only in specarch.yaml.",
      "type": "array",
      "items": {
        "type": "string",
        "enum": [
          "requirements",
          "design",
          "implementation",
          "tests",
          "deployment",
          "commissioning",
          "operation"
        ]
      },
      "uniqueItems": true
    },
    "sources": {
      "description": "SpecArch keyword. The external sources this specification rests on and cites: standards, regulations, documents, interviews, existing systems and external requirement sets, keyed by kebab-case name. A citation anywhere in the specification ('cites') names one of these, so a source's title, edition and URL are written once. Only in specarch.yaml.",
      "type": "object",
      "propertyNames": {
        "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
      },
      "additionalProperties": {
        "$ref": "#/$defs/source"
      }
    },
    "problem": {
      "description": "SpecArch keyword. The problem the system solves, one per specification (ISO/IEC/IEEE 29148:2018, 9.3). A specification with requirements and no problem is the warning problem_missing on the full profile, and the first question specarch gaps --next asks on the lean profile.",
      "$ref": "#/$defs/problem"
    },
    "goals": {
      "description": "SpecArch keyword. The outcomes the owner of the system wants, each with how it is measured, keyed by ID such as GOAL-1.",
      "type": "object",
      "propertyNames": {
        "pattern": "^[A-Z][A-Z0-9]{1,15}-[A-Za-z0-9._]+$"
      },
      "additionalProperties": {
        "$ref": "#/$defs/goal"
      }
    },
    "outOfScope": {
      "description": "SpecArch keyword. What the system will not do, decided on purpose, keyed by ID such as OUT-1.",
      "type": "object",
      "propertyNames": {
        "pattern": "^[A-Z][A-Z0-9]{1,15}-[A-Za-z0-9._]+$"
      },
      "additionalProperties": {
        "$ref": "#/$defs/outOfScope"
      }
    },
    "qualityGoals": {
      "description": "SpecArch keyword. The three to five qualities that matter most, in rank order (arc42 section 1.2), keyed by ID such as QG-1.",
      "type": "object",
      "propertyNames": {
        "pattern": "^[A-Z][A-Z0-9]{1,15}-[A-Za-z0-9._]+$"
      },
      "additionalProperties": {
        "$ref": "#/$defs/qualityGoal"
      }
    },
    "stakeholders": {
      "description": "SpecArch keyword. Who has an interest in the system (ISO/IEC/IEEE 29148:2018, 5.2.2), keyed by kebab-case role name, never a person's name.",
      "type": "object",
      "propertyNames": {
        "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
      },
      "additionalProperties": {
        "$ref": "#/$defs/stakeholder"
      }
    },
    "stakeholdersComplete": {
      "description": "SpecArch keyword. The confirmation that the stakeholder list is complete, set once by a stakeholder role when nobody with an interest in the system is missing from 'stakeholders'. Until it is set, validate warns stakeholders_unconfirmed at the list, every generated document carries a banner, and approve warns; writing order stays free, so the rest of the specification may be written first.",
      "$ref": "#/$defs/stakeholdersComplete"
    },
    "needs": {
      "description": "SpecArch keyword. Raw stakeholder needs as gathered, before they are turned into requirements (ISO/IEC/IEEE 29148:2018, 5.2.3 and 6.3), keyed by ID such as NEED-1.",
      "type": "object",
      "propertyNames": {
        "pattern": "^[A-Z][A-Z0-9]{1,15}-[A-Za-z0-9._]+$"
      },
      "additionalProperties": {
        "$ref": "#/$defs/need"
      }
    },
    "requirements": {
      "description": "SpecArch keyword. The requirements of the system (ISO/IEC/IEEE 29148:2018, 6.4), keyed by ID such as SA-1. Design elements name the requirements they satisfy under 'satisfies'; tests and commissioning checks name the ones they verify under 'verifies'.",
      "type": "object",
      "propertyNames": {
        "pattern": "^[A-Z][A-Z0-9]{1,15}-[A-Za-z0-9._]+$"
      },
      "additionalProperties": {
        "$ref": "#/$defs/requirement"
      }
    },
    "glossary": {
      "description": "SpecArch keyword. Terms of the domain and their meaning (ISO/IEC/IEEE 29148:2018, 9.2.3), keyed by the term as written.",
      "type": "object",
      "propertyNames": {
        "pattern": "^[A-Za-z][A-Za-z0-9 ./'-]*$"
      },
      "additionalProperties": {
        "$ref": "#/$defs/term"
      }
    },
    "assumptions": {
      "description": "SpecArch keyword. What is taken to be true without proof, and would change the design if it turned out false (ISO/IEC/IEEE 29148:2018, 9.5.19), keyed by ID such as ASSUME-1.",
      "type": "object",
      "propertyNames": {
        "pattern": "^[A-Z][A-Z0-9]{1,15}-[A-Za-z0-9._]+$"
      },
      "additionalProperties": {
        "$ref": "#/$defs/assumption"
      }
    },
    "constraints": {
      "description": "SpecArch keyword. Limits on the solution that are not negotiable: technical, organisational, legal (ISO/IEC/IEEE 29148:2018, 9.6.16; arc42 section 2), keyed by ID such as CON-1. Not to be confused with an entity's data constraints.",
      "type": "object",
      "propertyNames": {
        "pattern": "^[A-Z][A-Z0-9]{1,15}-[A-Za-z0-9._]+$"
      },
      "additionalProperties": {
        "$ref": "#/$defs/projectConstraint"
      }
    },
    "risks": {
      "description": "SpecArch keyword. What can go wrong with the project or the design, keyed by ID such as RISK-1: what can happen, what is done against it, how it is watched, the steps to take when it happens, and where it stands (ADR-263). The requirements document, the technical specification and the document target risks show every risk in one place, so that people read them again at each release. validate warns at a risk with a gap.",
      "type": "object",
      "propertyNames": {
        "pattern": "^RISK-[0-9]+$"
      },
      "additionalProperties": {
        "$ref": "#/$defs/risk"
      }
    },
    "principles": {
      "description": "SpecArch keyword. The working principles that the design and the code follow, keyed by kebab-case name: the idea of each and its rules in order, with how this design follows each rule, what it means for the code and what checks it (ADR-264). The technical specification shows them near its start as one table; the brief of a work package and the handover document show what they mean for the code.",
      "type": "object",
      "propertyNames": {
        "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
      },
      "additionalProperties": {
        "$ref": "#/$defs/principle"
      }
    },
    "enums": {
      "description": "Named value sets, keyed by PascalCase name.",
      "type": "object",
      "propertyNames": {
        "$ref": "#/$defs/typeName"
      },
      "additionalProperties": {
        "$ref": "#/$defs/enum"
      }
    },
    "entities": {
      "description": "Persistent things with identity, keyed by PascalCase name. Each entity becomes a table (or collection) and a schema component.",
      "type": "object",
      "propertyNames": {
        "$ref": "#/$defs/typeName"
      },
      "additionalProperties": {
        "$ref": "#/$defs/entity"
      }
    },
    "views": {
      "description": "SpecArch keyword, after the SQL view. Read models keyed by PascalCase name: one row per record of an entity, carrying every field of it and the properties the view adds, fields read through its relations and counts of its related records. A view is never written.",
      "type": "object",
      "propertyNames": {
        "$ref": "#/$defs/typeName"
      },
      "additionalProperties": {
        "$ref": "#/$defs/view"
      }
    },
    "schemas": {
      "description": "OpenAPI's components.schemas. Value objects keyed by PascalCase name: data passed around but not stored, with no identity, such as a diagnostic, a summary or a token's claims. A schema has no key and no table; a request body, a response, a message or another schema may refer to it, and an entity may not.",
      "type": "object",
      "propertyNames": {
        "$ref": "#/$defs/typeName"
      },
      "additionalProperties": {
        "$ref": "#/$defs/valueObject"
      }
    },
    "permissions": {
      "description": "SpecArch keyword. Named rights, keyed by dotted lower-case name such as 'loans.create'. Three names are reserved and declared here like any other, so that each says why: 'public', which an operation or page grants to everyone, including unauthenticated callers, 'signedIn', which every caller holds once signed in, for what every person has, such as their own profile, and 'nobody', which closes a route on purpose, so that it stays in the contract and refuses every caller; no role grants any of them (ADR-096, ADR-197).",
      "type": "object",
      "propertyNames": {
        "$ref": "#/$defs/permissionName"
      },
      "additionalProperties": {
        "$ref": "#/$defs/permission"
      }
    },
    "roles": {
      "description": "SpecArch keyword. Roles a caller can hold, each listing the permissions it grants. A role grants nothing it does not list.",
      "type": "object",
      "propertyNames": {
        "$ref": "#/$defs/roleName"
      },
      "additionalProperties": {
        "$ref": "#/$defs/role"
      }
    },
    "caller": {
      "description": "SpecArch keyword. Who is making the call, as the service knows it once the session or token has been checked: one record with the properties of a value object, which a role's rows rule names as caller.<property>. A token's claims fill the properties of their names, and a session fills them at sign-in; how a running service carries them from the request to the query is the implementation file's (ADR-095).",
      "$ref": "#/$defs/caller"
    },
    "tenant": {
      "description": "SpecArch keyword. The tenant scope, said once: every role reaches only the rows of an entity carrying key whose key equals the caller's property, as if each role wrote the rows rule <key> == caller.<property> for it, unless the role writes its own rule for that entity; the entities listed under shared are read whole by every tenant. An entity that carries no key, is not shared and is not limited by a rule of its own on every role is an error, so that an entity left out is never reached whole (ADR-179).",
      "$ref": "#/$defs/tenant"
    },
    "clients": {
      "description": "SpecArch keyword. The programs that call the system, keyed by the software_id of RFC 7591, the publisher's name for the software across its versions, in kebab-case: an application, where a person signs in, or a service, which calls on its own account with the roles it holds and a proof of its identity on each request, or carries a person's call. A client holds roles as a person does, so what it may do is said once, through permissions (ADR-096, ADR-106, ADR-110).",
      "type": "object",
      "propertyNames": {
        "$ref": "#/$defs/clientName"
      },
      "additionalProperties": {
        "$ref": "#/$defs/client"
      }
    },
    "tokens": {
      "description": "SpecArch keyword. The token formats the service issues and accepts, keyed by camelCase name: a JWT (RFC 7519, with the access-token profile of RFC 9068) or an opaque reference, with its lifetime, its signature algorithm, its claims as properties, checks over the claims, and whether it is the default every operation accepts. A claim fills the caller's property of the same name; a transaction token (the OAuth Transaction Tokens draft) rides in the Txn-Token header across a trust domain (ADR-097, ADR-108, ADR-109, ADR-111).",
      "type": "object",
      "propertyNames": {
        "$ref": "#/$defs/memberName"
      },
      "additionalProperties": {
        "$ref": "#/$defs/token"
      }
    },
    "securityEvents": {
      "description": "SpecArch keyword. Where the security event every refusal of a caller derives is written: store, the dependency that is the append-only store, and alarm, the dependency that is the alarm channel an event of severity high, or a repeat for one client, goes to as well. An event is a Security Event Token (RFC 8417) holding the rule, the severity, the operation, the client, the subject and the hash of the refused token, never the token; a specification with tokens and clients declares it (ADR-109).",
      "$ref": "#/$defs/securityEvents"
    },
    "separationOfDuties": {
      "description": "SpecArch keyword. Sets of permissions one holder must never have together, after the static separation of duty of ANSI INCITS 359, keyed by kebab-case name. No role may grant cardinality or more of a set's permissions; the techspec lists the combinations of roles that together reach a set, as roles never to be given to one person.",
      "type": "object",
      "propertyNames": {
        "$ref": "#/$defs/separationName"
      },
      "additionalProperties": {
        "$ref": "#/$defs/separationOfDuties"
      }
    },
    "session": {
      "description": "SpecArch keyword. How a caller's signed-in session ends: 'idleTimeout', the time without a request after which it expires, and 'absoluteTimeout', the time after signing in after which it expires whatever the caller does; at least one of the two (OWASP Session Management Cheat Sheet). Once a session is declared, every operation, command and page whose permission is not 'public' gets the derived red case 'denied with expired session'.",
      "$ref": "#/$defs/session"
    },
    "signIn": {
      "description": "SpecArch keyword. How a person signs in at an identity provider: OpenID Connect's authorisation code flow with PKCE, the provider a dependency of kind identityProvider, the application client the person signs in through, the callback operation of this system that takes the code and the state and calls the provider, the identity token it receives, and the operation the provider's back-channel logout calls. A page event navigate: signIn leaves the application for the provider. The provider's issuer, its discovery document and its keys, and the client's client_id, are the deployment's, in the implementation file (ADR-182).",
      "$ref": "#/$defs/signIn"
    },
    "middlewares": {
      "description": "SpecArch keyword. The steps a request passes before an operation's handler runs, such as checking a session, a permission, a tenant or a rate, or writing an audit line, keyed by kebab-case name and declared once. An operation lists the ones it runs, in order, under middlewares. Which function of the code each one is belongs to the implementation file (bindings.http.middlewares).",
      "type": "object",
      "propertyNames": {
        "type": "string",
        "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
      },
      "additionalProperties": {
        "$ref": "#/$defs/middleware"
      }
    },
    "handshakes": {
      "description": "SpecArch keyword. The key exchanges a client performs before it may call the operations that travel in an encrypted envelope, keyed by camelCase name and declared once: the key agreement, the signature and the cipher the envelope uses, the operation that establishes one, how long one lives and how many envelopes it carries. An operation names the one it travels in under handshake. The bytes of the envelope on the wire belong to the implementation file's stack.",
      "type": "object",
      "propertyNames": {
        "$ref": "#/$defs/memberName"
      },
      "additionalProperties": {
        "$ref": "#/$defs/handshake"
      }
    },
    "paths": {
      "description": "OpenAPI keyword. HTTP endpoints keyed by path template.",
      "type": "object",
      "propertyNames": {
        "pattern": "^/"
      },
      "additionalProperties": {
        "$ref": "#/$defs/pathItem"
      }
    },
    "routes": {
      "description": "SpecArch keyword. The fixed routes a server answers beside its operations, keyed by kebab-case name: GET and HEAD alone, each answering a document, a file or a status rather than a response a client program reads, so none is an operation. An application route serves the browser application's document at its path and at every path under it that no other route or operation answers, with its content security policy and a nonce made for each response; a files route serves the files under a folder at every path under its prefix, never a listing; a health route answers 200 while the service is healthy and 503 with the reason while it is not. Each names its permission, fail-closed as an operation, and whether a cache may store what it answers (ADR-216).",
      "type": "object",
      "propertyNames": {
        "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
      },
      "additionalProperties": {
        "$ref": "#/$defs/route"
      }
    },
    "commands": {
      "description": "SpecArch keyword. Command-line commands, keyed by the words a user types after the program name, such as 'validate' or 'generate techspec'. A command is an interface like an HTTP operation: it names a permission (fail-closed) and lists its arguments, options, files and exit codes.",
      "type": "object",
      "propertyNames": {
        "$ref": "#/$defs/commandName"
      },
      "additionalProperties": {
        "$ref": "#/$defs/command"
      }
    },
    "channels": {
      "description": "AsyncAPI keyword. Event channels keyed by channel name (dotted lower-case). Each channel carries one or more messages; a message is an event.",
      "type": "object",
      "propertyNames": {
        "pattern": "^[a-z][a-z0-9]*(\\.[a-z][a-z0-9]*)*$"
      },
      "additionalProperties": {
        "$ref": "#/$defs/channel"
      }
    },
    "dependencies": {
      "description": "SpecArch keyword. External systems the operations call, keyed by camelCase name: a payment gateway, a directory, a ledger. Each has a time limit per call. An operation names the ones it calls under 'calls'; the validator derives the cases where one fails and where one does not answer in time.",
      "type": "object",
      "propertyNames": {
        "$ref": "#/$defs/memberName"
      },
      "additionalProperties": {
        "$ref": "#/$defs/dependency"
      }
    },
    "jobs": {
      "description": "SpecArch keyword. The work the system does on its own, keyed by camelCase name.",
      "type": "object",
      "propertyNames": {
        "$ref": "#/$defs/memberName"
      },
      "additionalProperties": {
        "$ref": "#/$defs/job"
      }
    },
    "processes": {
      "description": "SpecArch keyword. The long-running processes a service manager starts and watches, keyed by camelCase name: a daemon kept running, a loop started on a schedule, a program started on demand. Each says how it runs, the jobs it runs, the settings it reads, the signals and exit statuses it honours, when it is restarted and when it is given up, its health and the monitors that watch it. A process names no permission: nobody calls it, and the jobs it runs act as their roles (ADR-211).",
      "type": "object",
      "propertyNames": {
        "$ref": "#/$defs/memberName"
      },
      "additionalProperties": {
        "$ref": "#/$defs/process"
      }
    },
    "gateways": {
      "description": "SpecArch keyword, after RFC 9110's gateway (section 3.7). The intermediaries that forward every request no operation under paths answers, whatever its method and path, as received, to the service a claim of the verified bearer token names, keyed by camelCase name: the token verified, the claim read, the dependency each value of it selects, the dependencies called besides, the middlewares run and the refusals the gateway answers itself. A gateway names no permission: it decides nothing, and the service it forwards to checks the permission of every path it serves (ADR-141).",
      "type": "object",
      "propertyNames": {
        "$ref": "#/$defs/memberName"
      },
      "additionalProperties": {
        "$ref": "#/$defs/gateway"
      }
    },
    "workflows": {
      "description": "SpecArch keyword, a subset of BPMN 2.0 with no loops and no parallel paths. Requests that finish later, after people approve them or work on them, keyed by kebab-case name: the operation that starts each, answering 202, the entity that holds the request while it waits, and its steps in order: approvals, operations, decisions, tasks and waits. The person who made a request never approves it. A workflow is a test subject.",
      "type": "object",
      "propertyNames": {
        "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
      },
      "additionalProperties": {
        "$ref": "#/$defs/workflow"
      }
    },
    "errors": {
      "description": "SpecArch keyword. The catalogue of problem types the operations answer with, keyed by kebab-case name. Every 4xx and 5xx response is an RFC 9457 problem document and names its type under problem.",
      "type": "object",
      "propertyNames": {
        "type": "string",
        "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
      },
      "additionalProperties": {
        "$ref": "#/$defs/problemType"
      }
    },
    "pages": {
      "description": "SpecArch keyword. Screens, keyed by kebab-case name.",
      "type": "object",
      "propertyNames": {
        "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
      },
      "additionalProperties": {
        "$ref": "#/$defs/page"
      }
    },
    "menus": {
      "description": "SpecArch keyword. The navigation: a tree of entries whose leaves name pages, keyed by camelCase name. A leaf is shown to who has the page's permission.",
      "type": "object",
      "propertyNames": {
        "$ref": "#/$defs/memberName"
      },
      "additionalProperties": {
        "$ref": "#/$defs/menuItem"
      }
    },
    "flows": {
      "description": "SpecArch keyword, after the navigation flows of OMG's IFML. Tasks a person does across pages, keyed by kebab-case name: who does it and each step, a page and the event on it that leads to the next step's page. A flow is a test subject.",
      "type": "object",
      "propertyNames": {
        "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
      },
      "additionalProperties": {
        "$ref": "#/$defs/flow"
      }
    },
    "scenarios": {
      "description": "SpecArch keyword. Cases told as a sequence across operations, requirements, entity changes and tests, keyed by ID such as SC-1: who the case is for, the topic it is grouped under, and its steps in order, a step that runs only under a condition naming it in when (ADR-251). A scenario is design, not a stakeholder's want: the needs say what is wanted, a scenario shows how one case runs through what the design defines, and validate checks every name it gives. The requirements and technical specification documents show each scenario with its steps and a sequence diagram, grouped by topic, and the traceability matrix traces requirements to scenarios and back.",
      "type": "object",
      "propertyNames": {
        "pattern": "^SC-[0-9]+$"
      },
      "additionalProperties": {
        "$ref": "#/$defs/scenario"
      }
    },
    "accessibility": {
      "description": "SpecArch keyword. The accessibility the user interface conforms to, by the standard and its level. With it, the validator checks what the design decides: a title for every field a page shows and a distinct label for every action of a page.",
      "type": "object",
      "properties": {
        "standard": {
          "description": "WCAG 2.2, the W3C Recommendation of October 2023.",
          "type": "string",
          "enum": [
            "WCAG 2.2"
          ]
        },
        "level": {
          "description": "The conformance level; AA is what most laws ask for.",
          "type": "string",
          "enum": [
            "A",
            "AA",
            "AAA"
          ]
        },
        "verified": {
          "$ref": "#/$defs/verified"
        }
      },
      "required": [
        "standard",
        "level"
      ],
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "theme": {
      "description": "SpecArch keyword. The visual design as design tokens in the format of the W3C Design Tokens Community Group, the modes that give a token another value, and the pairs of colours shown as text or controls on a background, whose contrast the validator checks against WCAG 2.2. How a token becomes code is the stack's.",
      "type": "object",
      "properties": {
        "tokens": {
          "$ref": "#/$defs/tokenGroup"
        },
        "modes": {
          "description": "Other modes, such as dark, keyed by camelCase name: each gives tokens, by path, another value. The tokens' own values are the default mode.",
          "type": "object",
          "propertyNames": {
            "$ref": "#/$defs/memberName"
          },
          "additionalProperties": {
            "type": "object",
            "minProperties": 1
          }
        },
        "pairs": {
          "type": "array",
          "items": {
            "$ref": "#/$defs/colorPair"
          }
        },
        "verified": {
          "$ref": "#/$defs/verified"
        }
      },
      "required": [
        "tokens"
      ],
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "algorithms": {
      "description": "SpecArch keyword. Computations that must be specified before they are written by hand, keyed by camelCase name.",
      "type": "object",
      "propertyNames": {
        "$ref": "#/$defs/memberName"
      },
      "additionalProperties": {
        "$ref": "#/$defs/algorithm"
      }
    },
    "tests": {
      "description": "SpecArch keyword. Design tests: what must hold whatever the stack, in plain given, when and then sentences. Each test is about one subject (an operation, a command, a page, or an entity's constraint or transition), has a level (system or acceptance) and is marked golden (the path that succeeds) or red (a path that fails). In a folder tree each test is a folder tests/<name>/ holding test.yaml and the scenario's own input and expected-output files. The validator derives the cases each subject needs from the rest of the specification and reports every one no test covers; see 'Tests' in docs/conventions.md.",
      "type": "object",
      "propertyNames": {
        "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
      },
      "additionalProperties": {
        "$ref": "#/$defs/test"
      }
    },
    "decisions": {
      "description": "SpecArch keyword. Architecture decision records, keyed by ID such as 'ADR-001'.",
      "type": "object",
      "propertyNames": {
        "pattern": "^ADR-[0-9]{3,}$"
      },
      "additionalProperties": {
        "$ref": "#/$defs/decision"
      }
    },
    "environments": {
      "description": "SpecArch keyword. Where the system is installed, keyed by kebab-case name such as development, staging, production: what each is for and which one a release goes to next. Hosts, URLs and ports belong to an implementation file's deployments.",
      "type": "object",
      "propertyNames": {
        "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
      },
      "additionalProperties": {
        "$ref": "#/$defs/environment"
      }
    },
    "configuration": {
      "description": "SpecArch keyword. The settings the system reads at run time, keyed by camelCase name: what each is, its type, and whether it is a secret. A secret's value is never written in a specification; the implementation file says where it comes from.",
      "type": "object",
      "propertyNames": {
        "$ref": "#/$defs/memberName"
      },
      "additionalProperties": {
        "$ref": "#/$defs/setting"
      }
    },
    "release": {
      "$ref": "#/$defs/procedure",
      "description": "SpecArch keyword. How a new version is put into an environment, as ordered steps with a check for each (ISO/IEC/IEEE 12207:2017, 6.4.10 Transition process)."
    },
    "rollback": {
      "$ref": "#/$defs/procedure",
      "description": "SpecArch keyword. How the previous version is restored when a release fails, as ordered steps with a check for each."
    },
    "migrations": {
      "description": "SpecArch keyword. Changes to stored data that a release carries, keyed by kebab-case name, each with its steps and how it is reversed. A migration that cannot be reversed says so in its description.",
      "type": "object",
      "propertyNames": {
        "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
      },
      "additionalProperties": {
        "$ref": "#/$defs/migration"
      }
    },
    "handover": {
      "$ref": "#/$defs/handover",
      "description": "SpecArch keyword. What the customer who runs an environment (runBy customer) receives to build, install and run it, and what stays whose responsibility. What another section already says, the settings, migrations, release, rollback, backup, restore, checks, sign-off and monitors, is read from there, never repeated here (ADR-129)."
    },
    "checks": {
      "description": "SpecArch keyword. The checks run on the real installed system before it is handed over (the site acceptance test of IEC 62381:2024; ISO/IEC/IEEE 12207:2017, 6.4.11 Validation process), keyed by kebab-case name. Each names its kind, the environment it runs in and its steps. The results of each run are records, kept outside the specification; see 'Commissioning records' in docs/conventions.md.",
      "type": "object",
      "propertyNames": {
        "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
      },
      "additionalProperties": {
        "$ref": "#/$defs/check"
      }
    },
    "signoff": {
      "$ref": "#/$defs/signoff",
      "description": "SpecArch keyword. What must be true for the installed system to be accepted, and which roles sign."
    },
    "monitors": {
      "description": "SpecArch keyword. What is watched on the live system (ISO/IEC/IEEE 12207:2017, 6.4.12 Operation process), keyed by kebab-case name: each says what is measured, the objective it must meet, the environment it runs in and the requirements it verifies. The tool, the query and where an alert goes are implementation; the implementation file's deployments name them per monitor. Lives in the operation stage.",
      "type": "object",
      "propertyNames": {
        "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
      },
      "additionalProperties": {
        "$ref": "#/$defs/monitor"
      }
    },
    "backup": {
      "$ref": "#/$defs/procedure",
      "description": "SpecArch keyword. How the data of the live system is saved, as ordered steps with a check for each (ISO/IEC/IEEE 12207:2017, 6.4.12 Operation process)."
    },
    "restore": {
      "$ref": "#/$defs/procedure",
      "description": "SpecArch keyword. How saved data is put back on the live system, as ordered steps with a check for each (ISO/IEC/IEEE 12207:2017, 6.4.12 Operation process)."
    },
    "questions": {
      "description": "SpecArch keyword. The open questions: what the sources do not say and a stakeholder must decide or provide, keyed by ID such as Q-12. A question is written in the folder of the stage it is about, so every stage folder may hold questions; the validator merges them into one section and checks each sits in the stage of what it blocks. A question leaves the specification when it is answered; the decision that answered it names it under answers.",
      "type": "object",
      "propertyNames": {
        "pattern": "^[A-Z][A-Z0-9]{0,15}-[A-Za-z0-9._]+$"
      },
      "additionalProperties": {
        "$ref": "#/$defs/question"
      }
    }
  },
  "required": [
    "specarch",
    "info"
  ],
  "propertyNames": {
    "not": {
      "$ref": "#/$defs/stackSpecificKey"
    }
  },
  "patternProperties": {
    "^x-": {}
  },
  "additionalProperties": false,
  "$defs": {
    "typeName": {
      "description": "PascalCase identifier for an entity or enum.",
      "type": "string",
      "pattern": "^[A-Z][A-Za-z0-9]*$"
    },
    "memberName": {
      "description": "camelCase identifier for a field, relation, algorithm or input.",
      "type": "string",
      "pattern": "^[a-z][A-Za-z0-9]*$"
    },
    "permissionName": {
      "type": "string",
      "pattern": "^([a-z][a-z0-9]*(\\.[a-z][a-z0-9]*)*|signedIn)$"
    },
    "roleName": {
      "type": "string",
      "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
    },
    "separationName": {
      "type": "string",
      "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
    },
    "idKey": {
      "description": "SpecArch keyword. The ID of a requirement, need, goal, out-of-scope entry, quality goal, assumption or constraint: an upper-case prefix of 2 to 16 letters or digits, a dash, and an ID, such as SA-1 or NEED-12.",
      "type": "string",
      "pattern": "^[A-Z][A-Z0-9]{1,15}-[A-Za-z0-9._]+$"
    },
    "duration": {
      "description": "SpecArch keyword. A length of time as ISO 8601 writes it, in days, hours, minutes and seconds only and never zero: PT5S, PT30M, P1DT12H. Weeks, months and years are not allowed, because their length depends on the calendar, and a limit must mean the same every day.",
      "type": "string",
      "pattern": "^P(?:[0-9]+D|(?:[0-9]+D)?T(?:[0-9]+H(?:[0-9]+M)?(?:[0-9]+S)?|[0-9]+M(?:[0-9]+S)?|[0-9]+S))$"
    },
    "questionId": {
      "description": "SpecArch keyword. The ID of an open question: an upper-case prefix of 1 to 16 letters or digits, a dash, and an ID, such as Q-12 or OPEN-3.",
      "type": "string",
      "pattern": "^[A-Z][A-Z0-9]{0,15}-[A-Za-z0-9._]+$"
    },
    "requirementLink": {
      "description": "SpecArch keyword. The ID of a requirement: one defined under 'requirements' in this specification, or one in an external requirement set declared under 'sources' with kind requirement-set, whose prefix is the set's prefix.",
      "type": "string",
      "pattern": "^[A-Z][A-Z0-9]{1,15}-[A-Za-z0-9._]+$"
    },
    "satisfies": {
      "description": "SpecArch keyword. The requirements this element satisfies, by ID (the satisfy relation of ISO/IEC/IEEE 29148:2018, 6.5.1, and SysML). Every named design and deployment element carries it; fields, parameters, responses, actions and worked examples trace through the object that holds them. A requirement no element satisfies is reported by the validator.",
      "type": "array",
      "items": {
        "$ref": "#/$defs/requirementLink"
      },
      "uniqueItems": true
    },
    "verifies": {
      "description": "SpecArch keyword. The requirements this test, commissioning check or monitor verifies, by ID (the verify relation of ISO/IEC/IEEE 29148:2018, 6.5.2). A requirement no test verifies is reported by the validator.",
      "type": "array",
      "items": {
        "$ref": "#/$defs/requirementLink"
      },
      "uniqueItems": true
    },
    "why": {
      "description": "SpecArch keyword. The rationale in plain words: why this element is the way it is, what was concluded. Optional on every element; a document renders it as an Insight next to the element.",
      "type": "string",
      "minLength": 1
    },
    "citation": {
      "description": "SpecArch keyword. One citation: which source, where in it, and what it says here; or which communication record beside the specification, for a decision that rests on what a stakeholder said. A document renders it as a Note under the element's Insight.",
      "type": "object",
      "properties": {
        "source": {
          "description": "The key of a source declared under 'sources' in specarch.yaml.",
          "type": "string",
          "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
        },
        "record": {
          "description": "The ID of a communication record beside the specification, such as COM-12, whose type is answer or information: what a stakeholder said, cited instead of a declared source. A citation names a source or a record, not both; the validator checks the record exists and its type fits what cites it (record_cited).",
          "type": "string",
          "pattern": "^[A-Z][A-Z0-9]{1,15}-[A-Za-z0-9._]+$"
        },
        "clause": {
          "description": "The clause, section, page or question cited, as the source numbers it, such as '5.2.5' or 'Annex A'.",
          "type": "string",
          "minLength": 1
        },
        "says": {
          "description": "What the source says that applies here, in plain words: what it requires, recommends or reports.",
          "type": "string",
          "minLength": 1
        }
      },
      "required": [
        "says"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false,
      "allOf": [
        {
          "if": {
            "not": {
              "required": [
                "record"
              ]
            }
          },
          "then": {
            "required": [
              "source"
            ]
          }
        },
        {
          "if": {
            "required": [
              "record"
            ]
          },
          "then": {
            "properties": {
              "source": false,
              "clause": false
            }
          }
        }
      ]
    },
    "citations": {
      "description": "SpecArch keyword. The sources this element rests on, one citation each. Optional on every element.",
      "type": "array",
      "items": {
        "$ref": "#/$defs/citation"
      },
      "minItems": 1
    },
    "origin": {
      "description": "SpecArch keyword. How the element is known. stated: a source says it, and cites names the source and where in it. inferred: it was concluded from evidence (code, data, the source's silence), and why says from what. decided: a stakeholder settled it, answering a question or correcting the source, and decidedIn names the decision. An element without origin was written spec-first. What is not known at all is not an element with an origin but an open question under questions.",
      "type": "string",
      "enum": [
        "stated",
        "inferred",
        "decided"
      ]
    },
    "decidedIn": {
      "description": "SpecArch keyword. With origin decided: the decision record that settled this element, such as ADR-021.",
      "type": "string",
      "pattern": "^ADR-[0-9]{3,}$"
    },
    "audience": {
      "description": "SpecArch keyword. Who the element is for. internal: only the people who build and run the system, such as a note from inside the team or a requirement written as a proposal below the promises; specarch document --audience external leaves the element out and counts it, and every other document marks it. Left out, the element is for everyone. An element for everyone may not name an internal one through a $ref, a relation's target, a page's entity or a requirement's needs, since a document for everyone would then name what it may not show.",
      "type": "string",
      "enum": [
        "internal"
      ]
    },
    "markdown": {
      "description": "Prose in Markdown.",
      "type": "string"
    },
    "schemaRef": {
      "description": "A JSON pointer into the specification, such as '#/entities/Member', '#/enums/LoanStatus', '#/views/LoanRow' or '#/schemas/Diagnostic', or into another specification through a dependency that names it, the dependency's name before the #, such as 'customerRegistry#/schemas/Address'. The pointer names the object wherever its file is in the tree.",
      "type": "string",
      "pattern": "^([a-z][A-Za-z0-9]*)?#/(entities|enums|views|schemas)/[A-Z][A-Za-z0-9]*$"
    },
    "entityTarget": {
      "description": "SpecArch keyword. An entity of the specification by its name, such as Loan, or an entity of another specification through a dependency that names it, such as customerRegistry#/entities/Customer.",
      "type": "string",
      "pattern": "^([a-z][A-Za-z0-9]*#/entities/)?[A-Z][A-Za-z0-9]*$"
    },
    "operationRef": {
      "description": "SpecArch keyword. A name of the specification, such as listMembers, or an operation of another specification through a dependency that names it: the dependency's name, #/paths/, the path with each / written ~1 and each ~ written ~0, and the method, such as customerRegistry#/paths/~1customers/get.",
      "type": "string",
      "pattern": "^[a-z][A-Za-z0-9]*(#/paths/~1[^/]*/(get|post|put|patch|delete))?$"
    },
    "callRef": {
      "description": "SpecArch keyword. What a calls entry names: a dependency by its name under 'dependencies'; one operation of a dependency that is another specification, as customerRegistry#/paths/~1customers/get; or one operation a dependency with no specification declares under its operations, as feeLedger#/operations/postCharge.",
      "type": "string",
      "pattern": "^[a-z][A-Za-z0-9]*(#/paths/~1[^/]*/(get|post|put|patch|delete)|#/operations/[a-z][A-Za-z0-9]*)?$"
    },
    "call": {
      "description": "SpecArch keyword. One call with its contract: the dependency or its operation called, how our values map to theirs and back, the idempotency key sent, the retries, which of their answers become which of ours, and whether the call waits for the answer (ADR-200).",
      "type": "object",
      "properties": {
        "call": {
          "$ref": "#/$defs/callRef"
        },
        "mapping": {
          "description": "How the call is made from our values and what of the answer is kept. send: each field of their request, by its name, from an expression over the operation's parameters, its request body's fields and the fields of the record its guard names. receive: each field of that record, by its name, from an expression over the fields of their answer that succeeds. examples: worked examples of the mapping, each checked by the validator and turned into a test (ADR-207).",
          "type": "object",
          "properties": {
            "send": {
              "type": "object",
              "propertyNames": {
                "$ref": "#/$defs/memberName"
              },
              "additionalProperties": {
                "$ref": "#/$defs/expression"
              },
              "minProperties": 1
            },
            "receive": {
              "type": "object",
              "propertyNames": {
                "$ref": "#/$defs/memberName"
              },
              "additionalProperties": {
                "$ref": "#/$defs/expression"
              },
              "minProperties": 1
            },
            "examples": {
              "type": "array",
              "items": {
                "$ref": "#/$defs/mappingExample"
              },
              "minItems": 1
            }
          },
          "minProperties": 1,
          "additionalProperties": false
        },
        "idempotencyKey": {
          "description": "The key sent with the call by which the dependency tells a repeated call from a new one: header, the header it is sent in, and value, an expression over our values that gives the same key whenever the same call is made again.",
          "type": "object",
          "properties": {
            "header": {
              "type": "string",
              "pattern": "^[A-Za-z0-9-]+$"
            },
            "value": {
              "$ref": "#/$defs/expression"
            }
          },
          "required": [
            "header",
            "value"
          ],
          "additionalProperties": false
        },
        "retries": {
          "description": "How often a call is tried again: limit, the tries after the first; delay, the wait before the first of them; backoff, fixed for the same wait each time or exponential for twice the last; on, the answers that are tried again, by their status or timeout.",
          "type": "object",
          "properties": {
            "limit": {
              "type": "integer",
              "minimum": 1,
              "maximum": 100
            },
            "delay": {
              "$ref": "#/$defs/duration"
            },
            "backoff": {
              "type": "string",
              "enum": [
                "fixed",
                "exponential"
              ]
            },
            "on": {
              "type": "array",
              "items": {
                "type": "string",
                "pattern": "^(timeout|[1-5][0-9][0-9])$"
              },
              "minItems": 1,
              "uniqueItems": true
            }
          },
          "required": [
            "limit",
            "delay",
            "backoff",
            "on"
          ],
          "additionalProperties": false
        },
        "errors": {
          "description": "Which of their answers that fail becomes which of ours: keyed by their status, or timeout for no answer in time, each the status of a response the operation declares.",
          "type": "object",
          "propertyNames": {
            "pattern": "^(timeout|[1-5][0-9][0-9])$"
          },
          "additionalProperties": {
            "type": "string",
            "pattern": "^[1-5][0-9][0-9]$"
          },
          "minProperties": 1
        },
        "mode": {
          "description": "Whether the operation waits for the answer: sync, it waits, the plain call; async, the dependency takes the call and answers later with the callback message; fireAndForget, it neither waits nor hears back.",
          "type": "string",
          "enum": [
            "sync",
            "async",
            "fireAndForget"
          ]
        },
        "callback": {
          "description": "With mode async: the channel message, as 'channel/Message', by which the dependency answers later.",
          "type": "string",
          "pattern": "^[a-z][a-z0-9]*(\\.[a-z][a-z0-9]*)*/[A-Z][A-Za-z0-9]*$"
        }
      },
      "required": [
        "call"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "expression": {
      "description": "An expression in SpecArch's subset of CEL, as a formula is written.",
      "type": "string",
      "minLength": 1
    },
    "info": {
      "description": "OpenAPI keyword. What the system is. Only in specarch.yaml.",
      "type": "object",
      "properties": {
        "title": {
          "type": "string",
          "minLength": 1
        },
        "version": {
          "description": "Version of the specification, semantic versioning.",
          "type": "string",
          "pattern": "^[0-9]+\\.[0-9]+\\.[0-9]+(-[0-9A-Za-z.-]+)?$"
        },
        "name": {
          "description": "SpecArch keyword. The specification's name in kebab case, such as customer-registry: what another specification's dependency gives as its specification, and the key an estate lists it under. Left out, no other specification can name it.",
          "type": "string",
          "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
        },
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "owners": {
          "description": "SpecArch keyword. Teams or components accountable for the system, not people.",
          "type": "array",
          "items": {
            "type": "string"
          }
        },
        "tracksOrigin": {
          "description": "SpecArch keyword. true when the specification was built from sources and every element says how it is known: the validator then reports each element of a section that carries no origin (origin_missing, a warning).",
          "type": "boolean"
        },
        "roleNames": {
          "description": "SpecArch keyword. How a role's name goes on the wire, in a token's roles claim and in the tables a permission check reads, when not as the specification names it. upper_snake: every role goes on the wire as its kebab-case name in upper case with each hyphen an underscore (desk-supervisor is DESK_SUPERVISOR); the validator refuses two roles that map to one wire name (wire_name). Left out, every role goes on the wire as written.",
          "type": "string",
          "enum": [
            "upper_snake"
          ]
        },
        "program": {
          "description": "SpecArch keyword. The name a person types to run the system's command-line interface, such as specarch: the word before every command's words, which the user manual writes in each command's usage line. Left out, the manual writes each command by its words alone and says that this key names the program (ADR-165).",
          "type": "string",
          "pattern": "^[a-z][a-z0-9]*([-_.][a-z0-9]+)*$"
        },
        "wireNames": {
          "description": "SpecArch keyword. How the interface writes a property's name on the wire, when not as the specification names it. snake_case: every property of every entity, view, body, parameter schema and message payload goes on the wire in snake_case (loanedOn is loaned_on, userId and userID are user_id), and so do the property names an idiom gives, such as a list's paging; the validator refuses two properties of one object that map to one wire name (wire_name). A parameter's own name is written as it is on the wire and is not mapped. Left out, every name goes on the wire as written.",
          "type": "string",
          "enum": [
            "snake_case"
          ]
        },
        "profile": {
          "description": "SpecArch keyword. How much the validator demands of a first draft. full: every demand is an error. lean, for a small tool or an internal daemon: a test specarch derive would write and nobody has is a warning, not an error (test_golden_missing, test_case_missing), and a specification with requirements and no problem is asked for it as the first question of specarch gaps --next, not warned (problem_missing); the validator says so in one warning at this key (profile); every other rule is as on full, a permission on every operation and command included. Tighten by writing full, or by removing the key. Left out, the profile is full (ADR-210).",
          "type": "string",
          "enum": [
            "lean",
            "full"
          ]
        },
        "scenarioCoverage": {
          "description": "SpecArch keyword. How the validator treats a requirement of priority must that no step of any scenario names (scenario_uncovered). warning: it is warned of, once the specification has a scenario; error: it is an error, scenarios or none, for a project that wants every must requirement shown in a case. Left out, warning (ADR-251).",
          "type": "string",
          "enum": [
            "warning",
            "error"
          ]
        },
        "refusesOpenHighRisks": {
          "description": "SpecArch keyword. true: specarch approve refuses the specification while a risk with the status open has the impact high, and names each one. false: approve goes on. Left out, false (ADR-263).",
          "type": "boolean"
        },
        "writingStandard": {
          "description": "SpecArch keyword. The writing standard the text of the specification follows: its statements, descriptions, acceptance criteria, decision text and steps. ste: Simplified Technical English, in the style of ASD-STE100; the validator warns once at each text that breaks a rule it can measure (writing_standard): a sentence of more than 25 words in a description or 20 in a step's action or check, a passive that names its agent with by, and an idiom from a short list. bits: Bahasa Indonesia Teknik Sederhana, for Indonesian text, in standards/bahasa-indonesia-teknik-sederhana; the same word limits, a passive with oleh, the phrases of its lists, more than two yang in a sentence and a long chain of nouns, with the findings in Indonesian (ADR-258). A list of ste and bits, for a specification in two languages: each text is checked by the standard of its language, found by counting the marker words of each; on a tie, the first in the list. The warning never makes the specification invalid. none: no check. Left out, ste. See 'The writing standard' in docs/conventions.md (ADR-256).",
          "oneOf": [
            {
              "type": "string",
              "enum": [
                "ste",
                "bits",
                "none"
              ]
            },
            {
              "type": "array",
              "items": {
                "type": "string",
                "enum": [
                  "ste",
                  "bits"
                ]
              },
              "minItems": 1,
              "uniqueItems": true
            }
          ]
        },
        "deliveryMode": {
          "description": "SpecArch keyword. The delivery mode of the project. scrum: simplified scrum, for a product the team owns; its process record is the cycle. waterfall: simplified waterfall, for a client project; its process records are the gate sign-offs, and a change to a locked file goes through a change request. The key has no default: left out, or another value, the validator warns delivery_mode_missing at /info and reads the specification the same way; a value with a wrong type gets the same warning, never an error. See docs/delivery-modes.md (ADR-259).",
          "type": "string",
          "minLength": 1
        },
        "verified": {
          "$ref": "#/$defs/verified"
        }
      },
      "required": [
        "title",
        "version"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "source": {
      "description": "SpecArch keyword. One external source: where a requirement, a decision or any other element comes from, or what it cites.",
      "type": "object",
      "properties": {
        "kind": {
          "description": "What the source is: a published standard; a law or regulation; a document (a book, a manual, a report, an internal document); an interview with a stakeholder; an existing system that was observed running; the source code of an existing system, read at one commit (the edition), whose citations name a file and line or a package and function as the clause; or an external tracker that links point into: a requirement set for requirement links, a change set for the change requests and a defect set for the defects that records name.",
          "type": "string",
          "enum": [
            "standard",
            "regulation",
            "document",
            "interview",
            "system",
            "code",
            "requirement-set",
            "change-set",
            "defect-set"
          ]
        },
        "title": {
          "description": "The title as the source itself gives it, such as 'ISO/IEC/IEEE 29148:2018 Systems and software engineering, Life cycle processes, Requirements engineering'.",
          "type": "string",
          "minLength": 1
        },
        "edition": {
          "description": "The edition, version or year, as the source gives it.",
          "type": "string",
          "minLength": 1
        },
        "author": {
          "description": "Who wrote or published it: a body, an organisation or a role, not a private person's name.",
          "type": "string",
          "minLength": 1
        },
        "date": {
          "description": "When an interview was held or a document was issued, as a quoted date.",
          "type": "string",
          "format": "date"
        },
        "at": {
          "description": "SpecArch keyword. For kind interview: when it was held, an instant as RFC 3339 writes it with its offset, \"2026-10-31T10:15:00+07:00\", when the time matters and not only the date.",
          "type": "string",
          "format": "date-time"
        },
        "participants": {
          "description": "SpecArch keyword. For kind interview: the roles that took part, each a stakeholder of the specification.",
          "type": "array",
          "items": {
            "type": "string",
            "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
          },
          "minItems": 1,
          "uniqueItems": true
        },
        "url": {
          "description": "Where the source can be read. For a requirement-set, change-set or defect-set, a URL template with {id} for one item.",
          "type": "string",
          "minLength": 1
        },
        "givenOutside": {
          "description": "SpecArch keyword. True when the system's owners gave this source to parties outside, such as a published interface, a manual handed to customers or a contract, so that a promise in it is not the project's alone to change. specarch merge asks a must question about an element only this source or only the code has.",
          "type": "boolean"
        },
        "language": {
          "description": "SpecArch keyword. The language the source is written in, as a BCP 47 tag such as en or pt-BR: the language subtag and the subtags after it. specarch extract documents writes it when a vocabulary was named, so a reader of the tree knows which words were applied, and specarch merge reads a number of days in a requirement by that language's vocabulary. A source without it is read as English.",
          "type": "string",
          "pattern": "^[A-Za-z]{2,3}(-[A-Za-z0-9]{1,8})*$"
        },
        "reading": {
          "description": "SpecArch keyword. For kind code: how the code was read. printed when the running system printed what was read, such as a route table, a permission table or a catalogue dump; parsed when a parser read the source itself. specarch merge tells the two apart: an operation only the parsed reading declares is asked whether the running system has it, and one only the printed reading has is asked about as code the parser does not follow. A source merged from trees that read it both ways leaves it out.",
          "type": "string",
          "enum": [
            "printed",
            "parsed"
          ]
        },
        "prefix": {
          "description": "For kind requirement-set, change-set or defect-set: the prefix of the IDs in that set, such as JIRA, so that a link JIRA-12 resolves to it. One tracker that holds several kinds is declared once per kind, and the prefixes may be the same.",
          "type": "string",
          "pattern": "^[A-Z][A-Z0-9]{1,15}$"
        },
        "clauses": {
          "description": "SpecArch keyword. The outline of a document or of code: every section a document numbers or heads, or every package, folder or file of code, each once, so that specarch gaps can show which of them the specification cites and which produced nothing. A citation's clause falls under the longest listed clause it equals or starts with, followed by a dot, a colon, a slash or a space.",
          "type": "array",
          "items": {
            "type": "object",
            "properties": {
              "clause": {
                "description": "The clause as citations name it: a section number or heading, or a path in the code.",
                "type": "string",
                "minLength": 1
              },
              "title": {
                "description": "The heading of the section, or what the code there does.",
                "type": "string",
                "minLength": 1
              }
            },
            "required": [
              "clause",
              "title"
            ],
            "additionalProperties": false
          },
          "minItems": 1
        },
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "verified": {
          "$ref": "#/$defs/verified"
        }
      },
      "required": [
        "kind",
        "title"
      ],
      "allOf": [
        {
          "if": {
            "properties": {
              "kind": {
                "enum": [
                  "requirement-set",
                  "change-set",
                  "defect-set"
                ]
              }
            },
            "required": [
              "kind"
            ]
          },
          "then": {
            "required": [
              "prefix"
            ]
          }
        },
        {
          "if": {
            "not": {
              "properties": {
                "kind": {
                  "const": "code"
                }
              }
            }
          },
          "then": {
            "properties": {
              "reading": false
            }
          }
        },
        {
          "if": {
            "not": {
              "properties": {
                "kind": {
                  "const": "interview"
                }
              }
            }
          },
          "then": {
            "properties": {
              "at": false,
              "participants": false
            }
          }
        }
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "stakeholder": {
      "description": "SpecArch keyword. One role with an interest in the system (ISO/IEC/IEEE 29148:2018, 5.2.2).",
      "type": "object",
      "properties": {
        "description": {
          "description": "Who they are and what they do with the system.",
          "type": "string",
          "minLength": 1
        },
        "concerns": {
          "description": "What they need from the system or fear about it, one plain sentence each.",
          "type": "array",
          "items": {
            "type": "string",
            "minLength": 1
          },
          "minItems": 1
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        },
        "verified": {
          "$ref": "#/$defs/verified"
        }
      },
      "required": [
        "description"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "stakeholdersComplete": {
      "description": "SpecArch keyword. Who confirmed that the stakeholder list is complete, when, and, where a declared source records it, on what: the facts that make the confirmation traceable, as a decision names who decided, when and what it cites.",
      "type": "object",
      "properties": {
        "by": {
          "description": "The stakeholder who confirms the list is complete, by key; a role, never a person. It must be one of 'stakeholders' (the rule stakeholder).",
          "type": "string",
          "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
        },
        "date": {
          "description": "The day the list was confirmed, as YYYY-MM-DD.",
          "type": "string",
          "format": "date"
        },
        "source": {
          "description": "The key of a source declared under 'sources' in specarch.yaml where the list was confirmed, such as an interview or a kickoff meeting; checked by the rule source. Left out when the confirmation was taken where no declared source records it.",
          "type": "string",
          "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
        },
        "verified": {
          "$ref": "#/$defs/verified"
        }
      },
      "required": [
        "by",
        "date"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "verified": {
      "description": "SpecArch keyword. Who read this element and found it right, and when: one tick, or a list with one tick per role. specarch verify writes it and --undo removes it. An element with no tick is not verified yet, and that is no problem. A tick is not content: an approval's digest leaves it out.",
      "if": {
        "type": "array"
      },
      "then": {
        "type": "array",
        "items": {
          "$ref": "#/$defs/tick"
        },
        "minItems": 1
      },
      "else": {
        "$ref": "#/$defs/tick"
      }
    },
    "tick": {
      "description": "One role's statement that a person read the element and found it right.",
      "type": "object",
      "properties": {
        "by": {
          "description": "The role that verified, a stakeholder by key. A role that is not one of 'stakeholders' is a warning (the rule verified_by).",
          "type": "string",
          "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
        },
        "name": {
          "description": "The name of the person who verified.",
          "type": "string",
          "minLength": 1
        },
        "at": {
          "description": "The date and time of the verification, with its time zone.",
          "type": "string",
          "format": "date-time"
        },
        "text": {
          "description": "What the person read: the first 12 hexadecimal digits of the SHA-256 of the element without verified and x-verified, in the canonical JSON of RFC 8785, from the model specarch model prints. The rule verified_changed warns when the element is no longer that text.",
          "type": "string",
          "pattern": "^[0-9a-f]{12}$"
        }
      },
      "required": [
        "by",
        "name",
        "at",
        "text"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "problem": {
      "description": "SpecArch keyword. The problem the system solves, one per specification (ISO/IEC/IEEE 29148:2018, 9.3; arc42 section 1): read before anything else, since whether the system is worth building, and whether each goal answers the problem, is judged against it.",
      "type": "object",
      "properties": {
        "statement": {
          "description": "The problem in plain words: who it hurts and what it costs them.",
          "type": "string",
          "minLength": 1
        },
        "stakeholders": {
          "description": "The stakeholders the problem hurts, by key; each must be one of 'stakeholders' (the rule stakeholder).",
          "type": "array",
          "items": {
            "type": "string",
            "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
          },
          "minItems": 1,
          "uniqueItems": true
        },
        "today": {
          "description": "How things stand today, with a number and its unit where one is counted.",
          "type": "string",
          "minLength": 1
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        },
        "verified": {
          "$ref": "#/$defs/verified"
        }
      },
      "required": [
        "statement"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "goal": {
      "description": "SpecArch keyword. One goal: an outcome the owner of the system wants for the whole system, with how it is measured (Planguage, Tom Gilb, Competitive Engineering, 2005: the scale counted, the value today and the value wanted). A goal is not a need: a need is one stakeholder's wish in their own words; needs name the goals they serve under 'goals'.",
      "type": "object",
      "properties": {
        "statement": {
          "description": "The outcome, in plain words.",
          "type": "string",
          "minLength": 1
        },
        "measure": {
          "description": "What is counted, as a plain sentence; the scale of Planguage.",
          "type": "string",
          "minLength": 1
        },
        "baseline": {
          "description": "The value today, a number with its unit, and when it was read.",
          "type": "string",
          "minLength": 1
        },
        "target": {
          "description": "The value wanted, a number with its unit.",
          "type": "string",
          "minLength": 1
        },
        "by": {
          "description": "The release the goal is meant to be met by, by version, as 'release' on a requirement: records/releases/ must hold a release of that version, planned or released.",
          "type": "string",
          "pattern": "^[0-9]+\\.[0-9]+\\.[0-9]+$"
        },
        "priority": {
          "description": "must: the system has failed without it; should: expected, but a release without it can be accepted; could: wanted when it costs little (MoSCoW, as on a requirement).",
          "type": "string",
          "enum": [
            "must",
            "should",
            "could"
          ]
        },
        "status": {
          "description": "proposed until the owner of the system agrees to it, accepted when they do, met once the target is reached, dropped when it is no longer wanted. A goal is the owner's own outcome, so it is dropped, never rejected by a stakeholder, and a met goal stays to show what was reached.",
          "type": "string",
          "enum": [
            "proposed",
            "accepted",
            "met",
            "dropped"
          ]
        },
        "measuredBy": {
          "description": "The monitors (operation stage) that read the measure on the live system, by name; each must be one of 'monitors' (the rule monitor). Left out for a goal measured by hand.",
          "type": "array",
          "items": {
            "type": "string",
            "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
          },
          "minItems": 1,
          "uniqueItems": true
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        },
        "verified": {
          "$ref": "#/$defs/verified"
        }
      },
      "required": [
        "statement"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "outOfScope": {
      "description": "SpecArch keyword. One thing the system will not do, decided before anyone asks, so a question or a change request that asks for it is answered by pointing here. A rejected need says asked and declined; an out-of-scope entry says the boundary was decided.",
      "type": "object",
      "properties": {
        "statement": {
          "description": "What the system will not do, in plain words.",
          "type": "string",
          "minLength": 1
        },
        "until": {
          "description": "The release it may come back in, by version, as 'release' on a requirement; left out, it is not planned.",
          "type": "string",
          "pattern": "^[0-9]+\\.[0-9]+\\.[0-9]+$"
        },
        "needs": {
          "description": "The needs it rules out, by ID, when they were asked; each must be one of 'needs' (the rule need). A need ruled out keeps its own status; an accepted requirement that refines one is the warning scope_conflict.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/idKey"
          },
          "minItems": 1,
          "uniqueItems": true
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        },
        "verified": {
          "$ref": "#/$defs/verified"
        }
      },
      "required": [
        "statement"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "qualityGoal": {
      "description": "SpecArch keyword. One of the three to five qualities that matter most, after arc42 section 1.2 and the quality characteristics of ISO/IEC 25010:2023. The rank decides a trade-off: a decision names the quality goals it weighed under 'weighs'.",
      "type": "object",
      "properties": {
        "rank": {
          "description": "The order, 1 first; no two quality goals share a rank (the warning quality_goal_rank).",
          "type": "integer",
          "minimum": 1,
          "maximum": 99
        },
        "quality": {
          "description": "The quality characteristic of ISO/IEC 25010:2023: functional-suitability, performance-efficiency, compatibility, interaction-capability, reliability, security, maintainability, flexibility, safety.",
          "type": "string",
          "enum": [
            "functional-suitability",
            "performance-efficiency",
            "compatibility",
            "interaction-capability",
            "reliability",
            "security",
            "maintainability",
            "flexibility",
            "safety"
          ]
        },
        "statement": {
          "description": "What the quality means for this system, in one verifiable sentence.",
          "type": "string",
          "minLength": 1
        },
        "requirements": {
          "description": "The quality requirements that make it concrete, by ID, so the goal names them rather than restating one; each must be one of 'requirements' (the rule requirement).",
          "type": "array",
          "items": {
            "$ref": "#/$defs/idKey"
          },
          "minItems": 1,
          "uniqueItems": true
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        },
        "verified": {
          "$ref": "#/$defs/verified"
        }
      },
      "required": [
        "rank",
        "quality",
        "statement"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "need": {
      "description": "SpecArch keyword. One raw stakeholder need (ISO/IEC/IEEE 29148:2018, 6.3). A need is refined into one or more requirements, which name it under 'needs'.",
      "type": "object",
      "properties": {
        "statement": {
          "description": "The need as the stakeholder would say it, in plain words.",
          "type": "string",
          "minLength": 1
        },
        "stakeholders": {
          "description": "The stakeholders who have this need, by key.",
          "type": "array",
          "items": {
            "type": "string",
            "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
          },
          "minItems": 1,
          "uniqueItems": true
        },
        "status": {
          "description": "Where the need stands: proposed until the stakeholders confirm it, accepted when they do, rejected when it will not be met.",
          "type": "string",
          "enum": [
            "proposed",
            "accepted",
            "rejected"
          ]
        },
        "goals": {
          "description": "The goals the need serves, by ID; each must be one of 'goals' (the rule goal). Once the specification has a goal, an accepted need that names none is the warning need_without_goal.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/idKey"
          },
          "minItems": 1,
          "uniqueItems": true
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        },
        "verified": {
          "$ref": "#/$defs/verified"
        }
      },
      "required": [
        "statement",
        "stakeholders"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "requirement": {
      "description": "SpecArch keyword. One requirement with its attributes (ISO/IEC/IEEE 29148:2018, 5.2.8): what it asks, what kind it is, how important, where it stands, how it is accepted and verified, and which needs it comes from.",
      "type": "object",
      "properties": {
        "statement": {
          "description": "The requirement as one verifiable sentence: who or what shall do what, under which condition (ISO/IEC/IEEE 29148:2018, 5.2.4 and 5.2.5).",
          "type": "string",
          "minLength": 1
        },
        "kind": {
          "description": "functional: what the system does; quality: how well (performance, usability, security, reliability); interface: how it connects to people and other systems; constraint: a limit on how it is built.",
          "type": "string",
          "enum": [
            "functional",
            "quality",
            "interface",
            "constraint"
          ]
        },
        "priority": {
          "description": "must: the system is not acceptable without it; should: expected, but a release without it can be accepted; could: wanted when it costs little (MoSCoW, as used in DSDM).",
          "type": "string",
          "enum": [
            "must",
            "should",
            "could"
          ]
        },
        "status": {
          "description": "proposed until the stakeholders agree to it, accepted when they do, rejected when it will not be met, retired when it no longer applies.",
          "type": "string",
          "enum": [
            "proposed",
            "accepted",
            "rejected",
            "retired"
          ]
        },
        "acceptance": {
          "description": "The conditions under which the requirement counts as met, one verifiable sentence each; they are what the tests and commissioning checks show.",
          "type": "array",
          "items": {
            "type": "string",
            "minLength": 1
          },
          "minItems": 1
        },
        "verification": {
          "description": "How the requirement is shown to be met: inspection (looking at the item), analysis (calculation or model), demonstration (operating it), test (measuring it against defined criteria); the four methods of MIL-STD-961E and the INCOSE handbook.",
          "type": "string",
          "enum": [
            "inspection",
            "analysis",
            "demonstration",
            "test"
          ]
        },
        "needs": {
          "description": "The needs this requirement refines, by ID.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/idKey"
          },
          "minItems": 1,
          "uniqueItems": true
        },
        "harm": {
          "description": "SpecArch keyword. What is at stake when the requirement is not met. A requirement with any harm is critical, and so is every derived test case of the elements that satisfy it; priority says whether a release may go without the requirement, not what a failure costs.",
          "type": "array",
          "items": {
            "type": "string",
            "enum": [
              "data-loss",
              "money",
              "security",
              "safety",
              "privacy",
              "availability"
            ]
          },
          "minItems": 1,
          "uniqueItems": true
        },
        "controls": {
          "description": "SpecArch keyword. The security controls the requirement asks for, which the validator then looks for in the design (ADR-247). separationOfDuties: no one person holds the permissions a set separates, so a set under separationOfDuties satisfies the requirement, and names every permission that satisfies it. auditTrail: a record of what was done that nobody changes or deletes, so an entity that satisfies the requirement is appendOnly, or securityEvents satisfies it. A control the design does not show is the warning duties_unseparated or audit_not_append_only at the requirement.",
          "type": "array",
          "minItems": 1,
          "uniqueItems": true,
          "items": {
            "type": "string",
            "enum": [
              "separationOfDuties",
              "auditTrail"
            ]
          }
        },
        "release": {
          "description": "SpecArch keyword. The release the requirement is meant for, by version: records/releases/ must hold a release of that version, planned or released. The test plan groups the requirements by it.",
          "type": "string",
          "pattern": "^[0-9]+\\.[0-9]+\\.[0-9]+$"
        },
        "ownedBy": {
          "description": "SpecArch keyword. The stakeholder whose component fulfils the requirement, when it is not this system: the requirement stays in the specification as a promise, and the validator asks no element to satisfy it and no test, check or monitor to verify it. The same word names the owner of a mapping in an implementation file.",
          "type": "string",
          "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
        },
        "fulfilledBy": {
          "description": "SpecArch keyword. With ownedBy: the requirement of another specification that fulfils this one, through a dependency that names that specification: the dependency's name, #/requirements/ and the ID, such as cardIssuer#/requirements/CI-4. It is resolved when that specification is given in the same run, and counted as unresolved otherwise.",
          "type": "string",
          "pattern": "^[a-z][A-Za-z0-9]*#/requirements/[A-Z][A-Z0-9]{1,15}-[A-Za-z0-9._]+$"
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        },
        "verified": {
          "$ref": "#/$defs/verified"
        }
      },
      "required": [
        "statement",
        "kind",
        "priority",
        "status"
      ],
      "dependentRequired": {
        "fulfilledBy": [
          "ownedBy"
        ]
      },
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "term": {
      "description": "SpecArch keyword. One glossary term.",
      "type": "object",
      "properties": {
        "definition": {
          "description": "What the term means in this system, in plain words.",
          "type": "string",
          "minLength": 1
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        },
        "verified": {
          "$ref": "#/$defs/verified"
        }
      },
      "required": [
        "definition"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "assumption": {
      "description": "SpecArch keyword. One assumption.",
      "type": "object",
      "properties": {
        "statement": {
          "type": "string",
          "minLength": 1
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        },
        "verified": {
          "$ref": "#/$defs/verified"
        }
      },
      "required": [
        "statement"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "projectConstraint": {
      "description": "SpecArch keyword. One constraint on the solution.",
      "type": "object",
      "properties": {
        "statement": {
          "type": "string",
          "minLength": 1
        },
        "kind": {
          "description": "technical: a platform, language or interface that is given; organisational: a team, process, budget or deadline; legal: a law, regulation or licence.",
          "type": "string",
          "enum": [
            "technical",
            "organisational",
            "legal"
          ]
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        },
        "verified": {
          "$ref": "#/$defs/verified"
        }
      },
      "required": [
        "statement",
        "kind"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "risk": {
      "description": "SpecArch keyword. One risk of the project or of the design (ADR-263).",
      "type": "object",
      "properties": {
        "statement": {
          "description": "The risk, in one plain sentence: what can go wrong.",
          "type": "string",
          "minLength": 1
        },
        "effect": {
          "description": "What can happen when the risk becomes real, in plain words.",
          "type": "string",
          "minLength": 1
        },
        "mitigations": {
          "description": "What is done against the risk. An open risk with none is warned of (risk_unmitigated).",
          "type": "array",
          "items": {
            "$ref": "#/$defs/riskMitigation"
          }
        },
        "watch": {
          "description": "How the risk is watched, and how often.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/riskWatch"
          }
        },
        "scenario": {
          "description": "The steps to take when the risk happens, in order, each one plain sentence. A risk with none is warned of (risk_scenario).",
          "type": "array",
          "items": {
            "type": "string",
            "minLength": 1
          }
        },
        "status": {
          "description": "Where the risk stands. open: nothing works against it yet. reduced: the mitigations work, and the risk is smaller. accepted: a stakeholder takes the risk as it is, named in acceptedBy. closed: it can no longer happen. happened: it became real, and defects or changes names the record.",
          "type": "string",
          "enum": [
            "open",
            "reduced",
            "accepted",
            "closed",
            "happened"
          ]
        },
        "acceptedBy": {
          "description": "The stakeholder who accepts the risk, by key; a role, never a person. An accepted risk without it is warned of (risk_accepted_by).",
          "type": "string",
          "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
        },
        "from": {
          "description": "The decisions, assumptions, constraints and requirements the risk comes from, by ID. One that does not exist is warned of (risk_reference), and so is a superseded or deprecated decision, or a rejected or retired requirement (risk_from).",
          "type": "array",
          "items": {
            "$ref": "#/$defs/idKey"
          },
          "minItems": 1,
          "uniqueItems": true
        },
        "likelihood": {
          "description": "How likely the risk is, as the team judges it.",
          "type": "string",
          "enum": [
            "low",
            "medium",
            "high"
          ]
        },
        "impact": {
          "description": "How bad the effect is, as the team judges it. With info.refusesOpenHighRisks, approve refuses an open risk whose impact is high.",
          "type": "string",
          "enum": [
            "low",
            "medium",
            "high"
          ]
        },
        "defects": {
          "description": "For a risk that happened: the defect records it became, by ID.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/idKey"
          },
          "minItems": 1,
          "uniqueItems": true
        },
        "changes": {
          "description": "For a risk that happened: the change requests it led to, by ID.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/idKey"
          },
          "minItems": 1,
          "uniqueItems": true
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        },
        "verified": {
          "$ref": "#/$defs/verified"
        }
      },
      "required": [
        "statement",
        "effect",
        "status"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "riskMitigation": {
      "description": "SpecArch keyword. One thing done against a risk, and the element that does it (ADR-263).",
      "type": "object",
      "properties": {
        "statement": {
          "description": "What is done, in one plain sentence.",
          "type": "string",
          "minLength": 1
        },
        "decision": {
          "description": "The decision that does it, by ID.",
          "type": "string",
          "pattern": "^ADR-[0-9]{3,}$"
        },
        "requirement": {
          "description": "The requirement that does it, by ID.",
          "$ref": "#/$defs/requirementLink"
        },
        "test": {
          "description": "The design test that shows it, by name.",
          "type": "string",
          "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
        },
        "monitor": {
          "description": "The monitor that does it, by name.",
          "type": "string",
          "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
        },
        "job": {
          "description": "The job that does it, by name.",
          "$ref": "#/$defs/memberName"
        }
      },
      "required": [
        "statement"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "riskWatch": {
      "description": "SpecArch keyword. One way a risk is watched, and how often (ADR-263).",
      "type": "object",
      "properties": {
        "statement": {
          "description": "What is watched, and how often, in one plain sentence.",
          "type": "string",
          "minLength": 1
        },
        "job": {
          "description": "The job that runs the check, by name.",
          "$ref": "#/$defs/memberName"
        },
        "monitor": {
          "description": "The monitor that watches it, by name.",
          "type": "string",
          "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
        }
      },
      "required": [
        "statement"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "principle": {
      "description": "SpecArch keyword. One working principle: its idea and the rules that put it to work (ADR-264).",
      "type": "object",
      "properties": {
        "name": {
          "description": "The name people use for the principle, such as One way to do one thing.",
          "type": "string",
          "minLength": 1
        },
        "statement": {
          "description": "The idea, in one plain sentence.",
          "type": "string",
          "minLength": 1
        },
        "rules": {
          "description": "The rules of the principle, in the order they are read and applied.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/principleRule"
          },
          "minItems": 1
        },
        "restsOn": {
          "description": "SpecArch keyword. The decisions it rests on, by ID: each must be a decision of the specification, and a superseded one is a warning naming the successor.",
          "type": "array",
          "items": {
            "type": "string",
            "pattern": "^ADR-[0-9]{3,}$"
          },
          "minItems": 1,
          "uniqueItems": true
        },
        "satisfies": {
          "$ref": "#/$defs/satisfies"
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        },
        "verified": {
          "$ref": "#/$defs/verified"
        }
      },
      "required": [
        "name",
        "statement",
        "rules"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "principleRule": {
      "description": "SpecArch keyword. One rule of a principle, with its use in this design, its meaning for the code and its check; each is required (ADR-264).",
      "type": "object",
      "properties": {
        "statement": {
          "description": "The rule, in one plain sentence.",
          "type": "string",
          "minLength": 1
        },
        "design": {
          "description": "How this design follows the rule, in plain words.",
          "type": "string",
          "minLength": 1
        },
        "code": {
          "description": "What the rule means for the code, in plain words.",
          "type": "string",
          "minLength": 1
        },
        "check": {
          "$ref": "#/$defs/principleCheck"
        },
        "restsOn": {
          "description": "SpecArch keyword. The decisions it rests on, by ID: each must be a decision of the specification, and a superseded one is a warning naming the successor.",
          "type": "array",
          "items": {
            "type": "string",
            "pattern": "^ADR-[0-9]{3,}$"
          },
          "minItems": 1,
          "uniqueItems": true
        }
      },
      "required": [
        "statement",
        "design",
        "code",
        "check"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "principleCheck": {
      "description": "SpecArch keyword. What finds a break of the rule: exactly one of program, test and review (ADR-264).",
      "type": "object",
      "properties": {
        "program": {
          "description": "The program that checks the rule, by name, such as specarch validate.",
          "type": "string",
          "minLength": 1
        },
        "test": {
          "description": "The design test that checks the rule, by name; one that is not under tests is an error (principle_check).",
          "type": "string",
          "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
        },
        "review": {
          "description": "The review that reads for the rule, such as the code review of each change.",
          "type": "string",
          "minLength": 1
        }
      },
      "minProperties": 1,
      "maxProperties": 1,
      "additionalProperties": false
    },
    "enum": {
      "description": "JSON Schema keywords. A closed set of string values.",
      "type": "object",
      "properties": {
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "type": {
          "type": "string",
          "const": "string"
        },
        "enum": {
          "type": "array",
          "items": {
            "type": "string",
            "pattern": "^[a-z][a-z0-9]*(_[a-z0-9]+)*$"
          },
          "minItems": 1,
          "uniqueItems": true
        },
        "valueDescriptions": {
          "description": "SpecArch keyword. Meaning of each value, keyed by value; JSON Schema has no per-value description.",
          "type": "object",
          "additionalProperties": {
            "type": "string"
          }
        },
        "satisfies": {
          "$ref": "#/$defs/satisfies"
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        },
        "verified": {
          "$ref": "#/$defs/verified"
        }
      },
      "required": [
        "type",
        "enum"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "field": {
      "description": "JSON Schema keywords, a bounded subset. A field is either a scalar with a type, an array, a nested object, or a reference to an enum or entity.",
      "type": "object",
      "properties": {
        "$ref": {
          "$ref": "#/$defs/schemaRef"
        },
        "type": {
          "oneOf": [
            {
              "type": "string",
              "enum": [
                "string",
                "integer",
                "number",
                "boolean",
                "array",
                "object"
              ]
            },
            {
              "description": "A type that also allows null, written as JSON Schema does: [string, 'null'].",
              "type": "array",
              "items": {
                "type": "string",
                "enum": [
                  "string",
                  "integer",
                  "number",
                  "boolean",
                  "array",
                  "object",
                  "null"
                ]
              },
              "minItems": 2,
              "maxItems": 2,
              "uniqueItems": true,
              "contains": {
                "const": "null"
              }
            }
          ]
        },
        "title": {
          "description": "JSON Schema's title: the label a person reads for the field, on a page and in a document.",
          "type": "string",
          "minLength": 1
        },
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "format": {
          "description": "The concrete type of the value, where the JSON type alone would leave it open. type says how the value is carried in JSON; format says what it is. An integer needs int32, int64 or uint64; a number needs double; a decimal is a string with format decimal, precision and scale; an int64 or uint64 that can exceed 2^53 is carried as a string with format int64 or uint64. See 'Types' in docs/conventions.md.",
          "type": "string",
          "enum": [
            "int32",
            "int64",
            "uint64",
            "double",
            "decimal",
            "date",
            "date-time",
            "time",
            "duration",
            "email",
            "uuid",
            "uri",
            "hostname",
            "ipv4",
            "ipv6",
            "byte",
            "binary",
            "password"
          ]
        },
        "enum": {
          "type": "array",
          "items": {
            "type": [
              "string",
              "integer",
              "number",
              "boolean"
            ]
          },
          "minItems": 1,
          "uniqueItems": true
        },
        "const": {
          "type": [
            "string",
            "integer",
            "number",
            "boolean"
          ]
        },
        "default": {},
        "generatedDefault": {
          "description": "SpecArch keyword. A default the database computes for each new record, from a closed set every stack shares: identifier, a new random UUID, on a field of format uuid; currentTime, the instant the record is written, on a field of format date-time. The type-rendering idiom's defaults part names the expression of each dialect. A field has default or generatedDefault, not both.",
          "type": "string",
          "enum": [
            "identifier",
            "currentTime"
          ]
        },
        "examples": {
          "type": "array",
          "minItems": 1
        },
        "minimum": {
          "type": "number"
        },
        "maximum": {
          "type": "number"
        },
        "exclusiveMinimum": {
          "type": "number"
        },
        "exclusiveMaximum": {
          "type": "number"
        },
        "multipleOf": {
          "type": "number",
          "exclusiveMinimum": 0
        },
        "minLength": {
          "type": "integer",
          "minimum": 0
        },
        "maxLength": {
          "type": "integer",
          "minimum": 0
        },
        "pattern": {
          "type": "string",
          "format": "regex"
        },
        "items": {
          "$ref": "#/$defs/field"
        },
        "minItems": {
          "type": "integer",
          "minimum": 0
        },
        "maxItems": {
          "type": "integer",
          "minimum": 0
        },
        "uniqueItems": {
          "type": "boolean"
        },
        "properties": {
          "type": "object",
          "propertyNames": {
            "$ref": "#/$defs/memberName"
          },
          "additionalProperties": {
            "$ref": "#/$defs/field"
          }
        },
        "additionalProperties": {
          "description": "JSON Schema keyword, on an object only. The members an object may have beyond the ones properties names, and the type of their values: a field, a map whose keys are any text and whose values are all of that type; true, any members of any value; false, no members beyond properties. Left out, the object says nothing of other members. An object with additionalProperties and no properties is a map; with both, the named members are fixed and the rest follow additionalProperties. Open is written true, never {}.",
          "oneOf": [
            {
              "type": "boolean"
            },
            {
              "$ref": "#/$defs/field"
            }
          ]
        },
        "required": {
          "type": "array",
          "items": {
            "$ref": "#/$defs/memberName"
          },
          "uniqueItems": true
        },
        "readOnly": {
          "description": "Set by the system, never by a client (an ID, a timestamp).",
          "type": "boolean"
        },
        "writeOnly": {
          "type": "boolean"
        },
        "deprecated": {
          "type": "boolean"
        },
        "precision": {
          "description": "SpecArch keyword. Total digits of a decimal; required with format: decimal.",
          "type": "integer",
          "minimum": 1
        },
        "scale": {
          "description": "SpecArch keyword. Digits after the decimal point; required with format: decimal.",
          "type": "integer",
          "minimum": 0
        },
        "mistakes": {
          "description": "SpecArch keyword. How often users get this field wrong: frequent or rare. It replaces the default frequency of every derived test case about the field, which decides with the harm of the subject whether the case is written or left out.",
          "type": "string",
          "enum": [
            "frequent",
            "rare"
          ]
        },
        "sensitivity": {
          "description": "SpecArch keyword. How sensitive the value is: public; internal, for staff only; personal, data about a person, masked in logs and shown only to who may see it; credential, a secret such as a password or a token, which no response carries unless the field is writeOnly. The masking per sensitivity is the pii-in-logs idiom.",
          "type": "string",
          "enum": [
            "public",
            "internal",
            "personal",
            "credential"
          ]
        },
        "storage": {
          "description": "SpecArch keyword. On an entity's field that holds a schema: how the value is kept in the entity's row. columns: one column per part, named after the field and the part (address_street), the default for one value; json: one JSON column, the only way for a list of schemas.",
          "type": "string",
          "enum": [
            "columns",
            "json"
          ]
        },
        "atRest": {
          "description": "SpecArch keyword. encrypted: the value is stored encrypted, so it cannot be searched, sorted or compared in storage unless lookup gives a way; the engine function and the key are the encrypted-column idiom. hashed: only a salted one-way hash of the value is stored, as for a password the system compares with what a caller sends and never reads back, so it cannot be searched, sorted, filtered or part of a key (ADR-247).",
          "type": "string",
          "enum": [
            "encrypted",
            "hashed"
          ]
        },
        "lookup": {
          "description": "SpecArch keyword. With atRest encrypted: hash, a salted hash kept beside the value, so the field can be a key, unique or filtered by equality.",
          "type": "string",
          "enum": [
            "hash"
          ]
        }
      },
      "oneOf": [
        {
          "required": [
            "$ref"
          ]
        },
        {
          "required": [
            "type"
          ]
        }
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false,
      "allOf": [
        {
          "if": {
            "anyOf": [
              {
                "properties": {
                  "type": {
                    "const": "integer"
                  }
                },
                "required": [
                  "type"
                ]
              },
              {
                "properties": {
                  "type": {
                    "type": "array",
                    "contains": {
                      "const": "integer"
                    }
                  }
                },
                "required": [
                  "type"
                ]
              }
            ]
          },
          "then": {
            "required": [
              "format"
            ],
            "properties": {
              "format": {
                "enum": [
                  "int32",
                  "int64",
                  "uint64"
                ]
              }
            }
          }
        },
        {
          "if": {
            "anyOf": [
              {
                "properties": {
                  "type": {
                    "const": "number"
                  }
                },
                "required": [
                  "type"
                ]
              },
              {
                "properties": {
                  "type": {
                    "type": "array",
                    "contains": {
                      "const": "number"
                    }
                  }
                },
                "required": [
                  "type"
                ]
              }
            ]
          },
          "then": {
            "required": [
              "format"
            ],
            "properties": {
              "format": {
                "enum": [
                  "double"
                ]
              }
            }
          }
        },
        {
          "if": {
            "anyOf": [
              {
                "properties": {
                  "type": {
                    "const": "string"
                  }
                },
                "required": [
                  "type"
                ]
              },
              {
                "properties": {
                  "type": {
                    "type": "array",
                    "contains": {
                      "const": "string"
                    }
                  }
                },
                "required": [
                  "type"
                ]
              }
            ]
          },
          "then": {
            "properties": {
              "format": {
                "not": {
                  "enum": [
                    "int32",
                    "double"
                  ]
                }
              }
            }
          }
        },
        {
          "if": {
            "properties": {
              "format": {
                "const": "decimal"
              }
            },
            "required": [
              "format"
            ]
          },
          "then": {
            "required": [
              "precision",
              "scale"
            ]
          }
        },
        {
          "if": {
            "required": [
              "generatedDefault"
            ]
          },
          "then": {
            "properties": {
              "default": false
            }
          }
        },
        {
          "if": {
            "properties": {
              "generatedDefault": {
                "const": "identifier"
              }
            },
            "required": [
              "generatedDefault"
            ]
          },
          "then": {
            "required": [
              "format"
            ],
            "properties": {
              "format": {
                "enum": [
                  "uuid"
                ]
              }
            }
          }
        },
        {
          "if": {
            "properties": {
              "generatedDefault": {
                "const": "currentTime"
              }
            },
            "required": [
              "generatedDefault"
            ]
          },
          "then": {
            "required": [
              "format"
            ],
            "properties": {
              "format": {
                "enum": [
                  "date-time"
                ]
              }
            }
          }
        },
        {
          "if": {
            "required": [
              "additionalProperties"
            ]
          },
          "then": {
            "required": [
              "type"
            ],
            "properties": {
              "type": {
                "enum": [
                  "object",
                  [
                    "object",
                    "null"
                  ],
                  [
                    "null",
                    "object"
                  ]
                ]
              }
            }
          }
        }
      ]
    },
    "entity": {
      "type": "object",
      "properties": {
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "type": {
          "type": "string",
          "const": "object"
        },
        "properties": {
          "description": "JSON Schema keyword. The entity's fields.",
          "type": "object",
          "propertyNames": {
            "$ref": "#/$defs/memberName"
          },
          "additionalProperties": {
            "$ref": "#/$defs/field"
          },
          "minProperties": 1
        },
        "required": {
          "type": "array",
          "items": {
            "$ref": "#/$defs/memberName"
          },
          "uniqueItems": true
        },
        "primaryKey": {
          "description": "SpecArch keyword. Field or fields that identify a row.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/memberName"
          },
          "minItems": 1,
          "uniqueItems": true
        },
        "relations": {
          "description": "SpecArch keyword. Links to other entities, keyed by camelCase name.",
          "type": "object",
          "propertyNames": {
            "$ref": "#/$defs/memberName"
          },
          "additionalProperties": {
            "$ref": "#/$defs/relation"
          }
        },
        "constraints": {
          "description": "SpecArch keyword. Rules the data must satisfy beyond a single field's own keywords, keyed by snake_case name (it becomes the database constraint name).",
          "type": "object",
          "propertyNames": {
            "pattern": "^[a-z][a-z0-9]*(_[a-z0-9]+)*$"
          },
          "additionalProperties": {
            "$ref": "#/$defs/constraint"
          }
        },
        "namespace": {
          "description": "SpecArch keyword. The namespace in which the entity's table stands, in snake_case, such as lending: the schema of the database on an engine that has one. The generated SQL, the entity diagram and the documents name the table with it, as lending.loans. An entity without one names its table alone.",
          "type": "string",
          "pattern": "^[a-z][a-z0-9]*(_[a-z0-9]+)*$",
          "examples": [
            "lending"
          ]
        },
        "stateField": {
          "description": "SpecArch keyword. The field whose enum values form this entity's state machine; transitions lists the allowed moves. Generators draw the state diagram from it.",
          "$ref": "#/$defs/memberName"
        },
        "transitions": {
          "description": "SpecArch keyword. Allowed state changes of stateField.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/transition"
          },
          "minItems": 1
        },
        "validity": {
          "$ref": "#/$defs/validity"
        },
        "audited": {
          "description": "SpecArch keyword. true: every record carries who created and last changed it and when, set by the system and never by a caller: createdAt, createdBy, lastModifiedAt and lastModifiedBy, which the entity does not declare itself. The columns are the audit-fields idiom.",
          "const": true
        },
        "deletion": {
          "description": "SpecArch keyword. soft: a delete marks the record deleted and keeps it; a deleted record is not listed and reads as not found. The flag, deleted, is not declared by the entity. The column is the soft-delete idiom.",
          "type": "string",
          "enum": [
            "soft"
          ]
        },
        "appendOnly": {
          "description": "SpecArch keyword. true: a record is written once and never changed or deleted, as an audit trail is kept, so no operation changes or deletes one and the entity has no soft deletion; an operation that would is the warning audit_not_append_only (ADR-247).",
          "const": true
        },
        "satisfies": {
          "$ref": "#/$defs/satisfies"
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        },
        "verified": {
          "$ref": "#/$defs/verified"
        }
      },
      "required": [
        "type",
        "properties",
        "primaryKey"
      ],
      "dependentRequired": {
        "transitions": [
          "stateField"
        ],
        "stateField": [
          "transitions"
        ]
      },
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "relation": {
      "type": "object",
      "properties": {
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "target": {
          "description": "The entity this relation points at, of this specification or, for many-to-one and one-to-one, of another through a dependency.",
          "$ref": "#/$defs/entityTarget"
        },
        "kind": {
          "type": "string",
          "enum": [
            "one-to-one",
            "one-to-many",
            "many-to-one",
            "many-to-many"
          ]
        },
        "via": {
          "description": "For many-to-one and one-to-one: the field on this entity that holds the foreign key. For one-to-many: the field on the target that points back. For many-to-many: the join entity.",
          "type": "string",
          "pattern": "^[A-Za-z][A-Za-z0-9]*$"
        },
        "onDelete": {
          "description": "What happens to this side when the target row is deleted. Default restrict.",
          "type": "string",
          "enum": [
            "restrict",
            "cascade",
            "set_null"
          ],
          "default": "restrict"
        },
        "satisfies": {
          "$ref": "#/$defs/satisfies"
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        }
      },
      "required": [
        "target",
        "kind",
        "via"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "constraint": {
      "type": "object",
      "properties": {
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "kind": {
          "type": "string",
          "enum": [
            "unique",
            "check"
          ]
        },
        "fields": {
          "description": "For unique: the fields that together must be unique.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/memberName"
          },
          "minItems": 1,
          "uniqueItems": true
        },
        "expression": {
          "description": "For check: one expression in SpecArch's subset of CEL (docs/conventions.md) over the entity's fields, giving true or false.",
          "type": "string",
          "minLength": 1
        },
        "where": {
          "description": "For unique: one expression in SpecArch's subset of CEL over the entity's fields, giving true or false; the fields must be unique only among the records where it holds, as a partial unique index. generate sql writes it on the engines that have one and refuses on the others.",
          "type": "string",
          "minLength": 1
        },
        "message": {
          "description": "What a user is told when the constraint fails.",
          "type": "string"
        },
        "satisfies": {
          "$ref": "#/$defs/satisfies"
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        }
      },
      "required": [
        "kind",
        "message"
      ],
      "allOf": [
        {
          "if": {
            "properties": {
              "kind": {
                "const": "unique"
              }
            },
            "required": [
              "kind"
            ]
          },
          "then": {
            "required": [
              "fields"
            ]
          }
        },
        {
          "if": {
            "properties": {
              "kind": {
                "const": "check"
              }
            },
            "required": [
              "kind"
            ]
          },
          "then": {
            "required": [
              "expression"
            ],
            "properties": {
              "where": false
            }
          }
        }
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "transition": {
      "type": "object",
      "properties": {
        "from": {
          "type": "string"
        },
        "to": {
          "type": "string"
        },
        "trigger": {
          "description": "The operationId, command, channel message ('channel/Message') or algorithm that causes the move.",
          "type": "string"
        },
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "satisfies": {
          "$ref": "#/$defs/satisfies"
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        }
      },
      "required": [
        "from",
        "to"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "validity": {
      "description": "SpecArch keyword. The fields that bound when a record is current: 'from', the date or instant from which it is valid, which may be left out, and 'until', the date or instant after which it is expired. Both name fields of this entity with the same format, date or date-time. A record used outside its validity is refused; the validator derives that case for every operation that takes one.",
      "type": "object",
      "properties": {
        "from": {
          "description": "The field holding the date or instant from which the record is valid.",
          "$ref": "#/$defs/memberName"
        },
        "until": {
          "description": "The field holding the date or instant after which the record is expired.",
          "$ref": "#/$defs/memberName"
        }
      },
      "required": [
        "until"
      ],
      "additionalProperties": false
    },
    "permission": {
      "type": "object",
      "properties": {
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "implies": {
          "description": "SpecArch keyword. Permissions this one implies: a holder of it holds each of them too, and what they imply, transitively. A client depends on it, since a holder calls what an implied permission guards without being told of it. Every name is declared, none is public, and no permission implies itself through the list (the implies rule).",
          "type": "array",
          "items": {
            "$ref": "#/$defs/permissionName"
          },
          "minItems": 1,
          "uniqueItems": true
        },
        "satisfies": {
          "$ref": "#/$defs/satisfies"
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        },
        "verified": {
          "$ref": "#/$defs/verified"
        }
      },
      "required": [
        "description"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "role": {
      "type": "object",
      "properties": {
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "permissions": {
          "description": "Permissions this role grants. Fail-closed: an empty list is not allowed; a role that grants nothing is left out.",
          "type": "array",
          "items": {
            "anyOf": [
              {
                "$ref": "#/$defs/permissionName"
              },
              {
                "$ref": "#/$defs/permissionReference"
              }
            ]
          },
          "minItems": 1,
          "uniqueItems": true
        },
        "rowPolicies": {
          "description": "SpecArch keyword. The row policies of the role, keyed by entity: one expression over the entity's fields and the caller's properties (caller.<property>), giving true or false, in the subset of docs/conventions.md, after PostgreSQL's row security policies. A holder reads and changes only the records its policy holds for; an entity not listed is reached whole; a caller holding several roles reaches the union of what their policies hold for, after PostgreSQL's permissive policies. A row policy grants nothing: the permission a holder needs is still the role's (ADR-095).",
          "type": "object",
          "propertyNames": {
            "$ref": "#/$defs/typeName"
          },
          "additionalProperties": {
            "type": "string",
            "minLength": 1
          },
          "minProperties": 1
        },
        "rows": {
          "description": "Deprecated: the spelling of rowPolicies before meta-model 1.0.0, read as rowPolicies with a meta_model_deprecated warning until 2.0.0; specarch upgrade renames it. A role gives one of the two, never both.",
          "type": "object",
          "propertyNames": {
            "$ref": "#/$defs/typeName"
          },
          "additionalProperties": {
            "type": "string",
            "minLength": 1
          },
          "minProperties": 1,
          "deprecated": true
        },
        "through": {
          "description": "SpecArch keyword. The clients a grant holds through, keyed by a permission the role grants, directly or by implies: the application the caller signed in through, or the client calling on its own account, must be one listed, checked at every hop against the token's client_id or tctx.application. A permission not listed holds through every client. Listing nobody is not written: to close the grant, drop the permission (ADR-106, ADR-108).",
          "type": "object",
          "propertyNames": {
            "anyOf": [
              {
                "$ref": "#/$defs/permissionName"
              },
              {
                "$ref": "#/$defs/permissionReference"
              }
            ]
          },
          "additionalProperties": {
            "type": "array",
            "items": {
              "$ref": "#/$defs/clientName"
            },
            "uniqueItems": true
          },
          "minProperties": 1
        },
        "home": {
          "description": "SpecArch keyword. The page a holder of this role is shown after signing in and when opening the application: a page without route parameters the role can open. A person holding several roles is shown the home of the first of them, in the order the session answers them, that has one (ADR-197).",
          "type": "string",
          "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
        },
        "satisfies": {
          "$ref": "#/$defs/satisfies"
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        },
        "verified": {
          "$ref": "#/$defs/verified"
        }
      },
      "required": [
        "description",
        "permissions"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "separationOfDuties": {
      "type": "object",
      "properties": {
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "permissions": {
          "description": "The permissions of the set, each declared and none of them public.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/permissionName"
          },
          "minItems": 2,
          "uniqueItems": true
        },
        "cardinality": {
          "description": "How many of the set's permissions one holder may not reach: at least 2, at most the number the set names, and 2 when left out.",
          "type": "integer",
          "minimum": 2
        },
        "satisfies": {
          "$ref": "#/$defs/satisfies"
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        },
        "verified": {
          "$ref": "#/$defs/verified"
        }
      },
      "required": [
        "description",
        "permissions"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "session": {
      "description": "SpecArch keyword. The one session object of a specification.",
      "type": "object",
      "properties": {
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "idleTimeout": {
          "description": "The time without a request after which the session expires.",
          "$ref": "#/$defs/duration"
        },
        "absoluteTimeout": {
          "description": "The time after signing in after which the session expires, whatever the caller does.",
          "$ref": "#/$defs/duration"
        },
        "satisfies": {
          "$ref": "#/$defs/satisfies"
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        },
        "verified": {
          "$ref": "#/$defs/verified"
        }
      },
      "anyOf": [
        {
          "required": [
            "idleTimeout"
          ]
        },
        {
          "required": [
            "absoluteTimeout"
          ]
        }
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "signIn": {
      "description": "SpecArch keyword. The one sign-in flow through an identity provider of a specification (ADR-182).",
      "type": "object",
      "properties": {
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "kind": {
          "description": "The protocol: oidc, OpenID Connect Core 1.0.",
          "type": "string",
          "enum": [
            "oidc"
          ]
        },
        "provider": {
          "description": "The dependency, of kind identityProvider, the person signs in at and the callback calls to exchange the code.",
          "$ref": "#/$defs/memberName"
        },
        "client": {
          "description": "The client, of kind application, the person signs in through: the identity token's aud is its client_id, which the deployment gives (deployments.<environment>.clients.<name>.clientId).",
          "type": "string",
          "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
        },
        "flow": {
          "description": "The grant: authorizationCode, the authorisation code flow of RFC 6749, section 4.1, and OpenID Connect Core, section 3.1.",
          "type": "string",
          "enum": [
            "authorizationCode"
          ]
        },
        "pkce": {
          "description": "Proof Key for Code Exchange (RFC 7636) with the S256 method, which RFC 9700, section 2.1.1, asks of every client.",
          "const": true
        },
        "callback": {
          "description": "operationId of the operation of this system the provider sends the person back to: a GET taking code and state as required query parameters, naming the provider under calls.",
          "$ref": "#/$defs/memberName"
        },
        "identityToken": {
          "description": "The token, under tokens, the provider returns from the exchange: a JWT declaring iss, aud and nonce, with no const or enum on iss or aud, since the issuer and the client_id are the deployment's.",
          "$ref": "#/$defs/memberName"
        },
        "logout": {
          "description": "What ends a session from the provider's side.",
          "type": "object",
          "properties": {
            "backChannel": {
              "description": "operationId of the operation the provider calls when the person signs out there (OpenID Connect Back-Channel Logout 1.0), which only declared service clients may call.",
              "$ref": "#/$defs/memberName"
            }
          },
          "required": [
            "backChannel"
          ],
          "patternProperties": {
            "^x-": {}
          },
          "additionalProperties": false
        },
        "satisfies": {
          "$ref": "#/$defs/satisfies"
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        },
        "verified": {
          "$ref": "#/$defs/verified"
        }
      },
      "required": [
        "kind",
        "provider",
        "client",
        "flow",
        "pkce",
        "callback",
        "identityToken"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "pathItem": {
      "description": "OpenAPI keyword. The operations on one path.",
      "type": "object",
      "properties": {
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "parameters": {
          "$ref": "#/$defs/parameters"
        },
        "get": {
          "$ref": "#/$defs/operation"
        },
        "post": {
          "$ref": "#/$defs/operation"
        },
        "put": {
          "$ref": "#/$defs/operation"
        },
        "patch": {
          "$ref": "#/$defs/operation"
        },
        "delete": {
          "$ref": "#/$defs/operation"
        }
      },
      "anyOf": [
        {
          "required": [
            "get"
          ]
        },
        {
          "required": [
            "post"
          ]
        },
        {
          "required": [
            "put"
          ]
        },
        {
          "required": [
            "patch"
          ]
        },
        {
          "required": [
            "delete"
          ]
        }
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "parameters": {
      "type": "array",
      "items": {
        "$ref": "#/$defs/parameter"
      }
    },
    "parameter": {
      "description": "OpenAPI keyword.",
      "type": "object",
      "properties": {
        "name": {
          "type": "string",
          "minLength": 1
        },
        "in": {
          "type": "string",
          "enum": [
            "path",
            "query",
            "header"
          ]
        },
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "required": {
          "type": "boolean"
        },
        "schema": {
          "$ref": "#/$defs/field"
        }
      },
      "required": [
        "name",
        "in",
        "schema"
      ],
      "if": {
        "properties": {
          "in": {
            "const": "path"
          }
        },
        "required": [
          "in"
        ]
      },
      "then": {
        "properties": {
          "required": {
            "const": true
          }
        },
        "required": [
          "required"
        ]
      },
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "operation": {
      "description": "OpenAPI keywords plus the SpecArch 'permission'. An operation without a permission is invalid: access is fail-closed.",
      "type": "object",
      "properties": {
        "operationId": {
          "$ref": "#/$defs/memberName"
        },
        "summary": {
          "type": "string",
          "minLength": 1
        },
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "permission": {
          "description": "SpecArch keyword. The one permission a caller must hold. Use 'public' for an endpoint open to everyone, 'signedIn' for one open to every caller who is signed in, whatever their roles, and 'nobody' for a route that exists and is closed to everyone on purpose, which stays in the contract and refuses every caller (ADR-096, ADR-197).",
          "$ref": "#/$defs/permissionName"
        },
        "callers": {
          "description": "SpecArch keyword. Who may call: the explicit subset, people (anyone signed in; which people is the roles' business) and clients by name, in any order. Left out, it is [people]: a client is refused. A client listed must hold a role that grants the permission, and a service with no roles cannot be listed (ADR-110). There is no all: a client added later is admitted only once someone writes it here.",
          "type": "array",
          "items": {
            "anyOf": [
              {
                "type": "string",
                "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
              },
              {
                "$ref": "#/$defs/clientReference"
              }
            ]
          }
        },
        "token": {
          "description": "SpecArch keyword. The token this operation accepts, when it is not the default: a name under tokens (ADR-097).",
          "$ref": "#/$defs/memberName"
        },
        "via": {
          "description": "SpecArch keyword. The immediate callers of this operation on a person's behalf: the services that call it with the transaction token, each with a workload-identity proof. Required on an operation accepting a transaction token or a token declaring act, refused elsewhere; every caller is written out, since a wildcard would admit a hop added later without anyone writing it (ADR-111).",
          "type": "array",
          "items": {
            "anyOf": [
              {
                "$ref": "#/$defs/clientName"
              },
              {
                "$ref": "#/$defs/clientReference"
              }
            ]
          }
        },
        "middlewares": {
          "description": "SpecArch keyword. The middlewares the operation runs before its handler, in the order they run, by their names under middlewares, one that runs twice named twice; an empty list says it runs none.",
          "type": "array",
          "items": {
            "type": "string",
            "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
          }
        },
        "parameters": {
          "$ref": "#/$defs/parameters"
        },
        "requestBody": {
          "$ref": "#/$defs/requestBody"
        },
        "responses": {
          "type": "object",
          "propertyNames": {
            "pattern": "^([1-5][0-9][0-9]|default)$"
          },
          "additionalProperties": {
            "$ref": "#/$defs/response"
          },
          "minProperties": 1
        },
        "emits": {
          "description": "SpecArch keyword. Channel messages this operation publishes, as 'channel/Message'.",
          "type": "array",
          "items": {
            "type": "string",
            "pattern": "^[a-z][a-z0-9]*(\\.[a-z][a-z0-9]*)*/[A-Z][A-Za-z0-9]*$"
          },
          "uniqueItems": true
        },
        "calls": {
          "description": "SpecArch keyword. The dependencies this operation calls, by their names under 'dependencies'. An entry may name one operation of a dependency that is another specification, as customerRegistry#/paths/~1customers/get, or one a dependency declares under its operations, as feeLedger#/operations/postCharge; an entry that says how the call is made is an object with call and its contract (ADR-200).",
          "type": "array",
          "items": {
            "anyOf": [
              {
                "$ref": "#/$defs/callRef"
              },
              {
                "$ref": "#/$defs/call"
              }
            ]
          },
          "uniqueItems": true
        },
        "idempotencyKey": {
          "description": "SpecArch keyword. The name of a header parameter of this operation by which a repeated request is told from a new one: a request repeated with the same key is answered as the first was and has no second effect, and a different request with a key already used is refused. Only on a method that is not idempotent by itself (RFC 9110, 9.2.2): post or patch.",
          "type": "string",
          "minLength": 1
        },
        "handshake": {
          "description": "SpecArch keyword. The handshake, by its name under handshakes, whose envelope this operation's request travels in, and its response too unless the operation streams a download, which leaves the envelope. A client establishes the handshake first, through the operation the handshake names under establishedBy.",
          "$ref": "#/$defs/memberName"
        },
        "stream": {
          "description": "SpecArch keyword. The operation carries a file as a stream rather than a body read whole: an upload reads the request body from its first byte to its last as it arrives, a download writes the response body the same way. The media type and that it is binary stay where OpenAPI puts them, in the request body of an upload and the success response of a download, as a string of format binary. An upload's parameters, which cannot travel in a body that is the file, go under parameters. The largest upload is limits.maxRequestBytes, the largest download limits.maxResponseBytes.",
          "type": "object",
          "properties": {
            "direction": {
              "description": "upload: the request body is the file. download: the success response's body is the file.",
              "type": "string",
              "enum": [
                "upload",
                "download"
              ]
            },
            "parameters": {
              "description": "SpecArch keyword. An upload's parameters, sent together as one JSON object in one header of the request beside the file: a schema of type object with its properties, or a $ref to a schema or an entity, as a request body's. Allowed beside direction upload only. Which header carries them is the stack's (ADR-162).",
              "$ref": "#/$defs/field"
            }
          },
          "required": [
            "direction"
          ],
          "propertyNames": {
            "not": {
              "$ref": "#/$defs/stackSpecificKey"
            }
          },
          "patternProperties": {
            "^x-": {}
          },
          "additionalProperties": false
        },
        "guard": {
          "$ref": "#/$defs/guard"
        },
        "listOf": {
          "$ref": "#/$defs/listOf"
        },
        "limits": {
          "$ref": "#/$defs/limits"
        },
        "algorithm": {
          "description": "SpecArch keyword. The algorithm this operation runs, if any.",
          "$ref": "#/$defs/memberName"
        },
        "deprecated": {
          "type": "boolean"
        },
        "enabledBy": {
          "description": "SpecArch keyword. The boolean setting of configuration that switches this on: while the setting is false it is refused as not available. The derived case 'disabled by <setting>' checks it.",
          "$ref": "#/$defs/memberName"
        },
        "satisfies": {
          "$ref": "#/$defs/satisfies"
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        },
        "verified": {
          "$ref": "#/$defs/verified"
        }
      },
      "required": [
        "operationId",
        "summary",
        "permission",
        "responses"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "route": {
      "description": "SpecArch keyword. One fixed route (ADR-216): GET and HEAD at one path or under one prefix, answering the application's document, a file or the health of the service.",
      "type": "object",
      "properties": {
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "path": {
          "description": "The path the route answers, as a request writes it, with no parameter. An application route and a files route are a prefix and end with a slash: every path under it is answered, the application's at every page route of the specification, the files' at every file of the folder. A health route is one path and does not end with a slash.",
          "type": "string",
          "pattern": "^/"
        },
        "serves": {
          "description": "What the route answers. application: the browser application's document, HTML built for each response with the nonce its content security policy names on every script and style element; which screens the application shows is the pages section. files: the files under one folder of the implementation, each with its content type, no listing. health: 200 while the service is healthy and 503 with the reason while it is not, for the service manager or the load balancer that probes it.",
          "type": "string",
          "enum": [
            "application",
            "files",
            "health"
          ]
        },
        "permission": {
          "description": "Fail-closed, like an operation. public for a route every browser may load, such as the application's document before sign-in and the health check a load balancer probes.",
          "$ref": "#/$defs/permissionName"
        },
        "contentSecurityPolicy": {
          "$ref": "#/$defs/contentSecurityPolicy"
        },
        "caching": {
          "$ref": "#/$defs/caching"
        },
        "satisfies": {
          "$ref": "#/$defs/satisfies"
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        },
        "verified": {
          "$ref": "#/$defs/verified"
        }
      },
      "required": [
        "path",
        "serves",
        "permission",
        "caching"
      ],
      "additionalProperties": false,
      "patternProperties": {
        "^x-": {}
      }
    },
    "contentSecurityPolicy": {
      "description": "SpecArch keyword, after Content Security Policy Level 3. The Content-Security-Policy header an application route answers with: each directive by its name, with its source expressions as the standard writes them, keywords such as 'self' and 'none' in single quotes. The word nonce, unquoted, stands for the nonce the server makes for each response, sent as 'nonce-<value>' in the header and set on every script and style element of the document; it is read in script-src, script-src-elem, style-src, style-src-elem and default-src. A directive that takes no value, such as upgrade-insecure-requests, is an empty list.",
      "type": "object",
      "propertyNames": {
        "pattern": "^[a-z]+(-[a-z]+)*$"
      },
      "additionalProperties": {
        "type": "array",
        "items": {
          "type": "string",
          "minLength": 1
        }
      }
    },
    "caching": {
      "description": "SpecArch keyword, after HTTP Caching (RFC 9111). Whether a cache may store what the route answers, sent as Cache-Control. store false is no-store, for a document whose nonce is made per response and for a health check. store true is max-age=maxAgeSeconds, public on a public route and private on any other, and immutable (RFC 8246) when the file never changes while it is fresh, as one named by a hash of its content.",
      "type": "object",
      "properties": {
        "store": {
          "description": "Whether a cache may store the response at all.",
          "type": "boolean"
        },
        "maxAgeSeconds": {
          "description": "How long a stored response is fresh, in seconds; with store true.",
          "type": "integer",
          "minimum": 0
        },
        "immutable": {
          "description": "The response never changes while it is fresh, so a cache need not revalidate it; with store true and maxAgeSeconds above 0.",
          "type": "boolean"
        }
      },
      "required": [
        "store"
      ],
      "additionalProperties": false
    },
    "requestBody": {
      "type": "object",
      "properties": {
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "required": {
          "type": "boolean"
        },
        "content": {
          "$ref": "#/$defs/content"
        }
      },
      "required": [
        "content"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "response": {
      "type": "object",
      "properties": {
        "description": {
          "type": "string",
          "minLength": 1
        },
        "content": {
          "$ref": "#/$defs/content"
        },
        "problem": {
          "type": "string",
          "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$",
          "description": "SpecArch keyword. The problem type this response answers with, by its name under errors. Once the specification declares errors, every 4xx and 5xx response names one."
        }
      },
      "required": [
        "description"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "content": {
      "description": "OpenAPI keyword. Media type to schema.",
      "type": "object",
      "propertyNames": {
        "pattern": "^[a-z]+/[a-z0-9.+-]+$"
      },
      "additionalProperties": {
        "type": "object",
        "properties": {
          "schema": {
            "$ref": "#/$defs/field"
          }
        },
        "required": [
          "schema"
        ],
        "propertyNames": {
          "not": {
            "$ref": "#/$defs/stackSpecificKey"
          }
        },
        "patternProperties": {
          "^x-": {}
        },
        "additionalProperties": false
      },
      "minProperties": 1
    },
    "guard": {
      "description": "SpecArch keyword. What is checked together with a data change: the entity it writes, a precondition over that entity's fields that must hold on the records as they are at the moment of the change, and the exact number of records it changes. The checks run with the change itself, so a writer who read a record before another writer changed it is refused rather than overwriting the other's change, and a change that would touch more records than expected is refused as a whole. The validator derives the cases 'guard precondition fails' and 'concurrent write'.",
      "type": "object",
      "properties": {
        "entity": {
          "description": "The entity whose records the change writes.",
          "$ref": "#/$defs/typeName"
        },
        "precondition": {
          "description": "One expression in SpecArch's subset of CEL (docs/conventions.md) over the entity's fields, giving true or false, that must hold on each record as it is when the change is made.",
          "type": "string",
          "minLength": 1
        },
        "recordsChanged": {
          "description": "The exact number of records of the entity the change writes.",
          "type": "integer",
          "minimum": 0
        },
        "writes": {
          "description": "SpecArch keyword. What the change writes, when no keyword of the entry says it: set, the fields it sets, or delete, that it deletes the records (sets the soft-delete flag of an entity deleted softly). A transition the entry triggers still moves the state field, and set adds to it; a PUT of the entity by one path parameter and a DELETE by one path parameter already say what they write, so writes on one is an error. specarch-gen-scripts writes the guarded script from it (ADR-168).",
          "type": "object",
          "properties": {
            "set": {
              "description": "The fields the change sets, each with its value: one expression in SpecArch's subset of CEL (docs/conventions.md) that is a literal of the field's type (a string in double quotes, a number, true, false, or null for a field that is not required or whose type allows null) or given, the value the operator gives when running the change. Neither the key nor the state field is set here: a key names the record, and a state is moved by a transition.",
              "type": "object",
              "propertyNames": {
                "$ref": "#/$defs/memberName"
              },
              "additionalProperties": {
                "type": "string",
                "minLength": 1
              },
              "minProperties": 1
            },
            "delete": {
              "description": "The change deletes the records, or sets their soft-delete flag when the entity is deleted softly.",
              "const": true
            }
          },
          "minProperties": 1,
          "maxProperties": 1,
          "additionalProperties": false
        }
      },
      "required": [
        "entity",
        "recordsChanged"
      ],
      "additionalProperties": false
    },
    "channel": {
      "description": "AsyncAPI keywords.",
      "type": "object",
      "properties": {
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "carriedBy": {
          "description": "SpecArch keyword. The dependencies, by their keys under dependencies, that carry the channel: the broker it lives on, or the system that receives its messages directly. Left out, the channel is this system's own (ADR-134).",
          "type": "array",
          "items": {
            "type": "string",
            "minLength": 1
          },
          "minItems": 1,
          "uniqueItems": true
        },
        "messages": {
          "type": "object",
          "propertyNames": {
            "$ref": "#/$defs/typeName"
          },
          "additionalProperties": {
            "$ref": "#/$defs/message"
          },
          "minProperties": 1
        },
        "satisfies": {
          "$ref": "#/$defs/satisfies"
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        },
        "verified": {
          "$ref": "#/$defs/verified"
        }
      },
      "required": [
        "messages"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "message": {
      "description": "AsyncAPI keywords. One event.",
      "type": "object",
      "properties": {
        "summary": {
          "type": "string",
          "minLength": 1
        },
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "payload": {
          "$ref": "#/$defs/field"
        },
        "satisfies": {
          "$ref": "#/$defs/satisfies"
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        }
      },
      "required": [
        "summary",
        "payload"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "dependency": {
      "description": "SpecArch keyword. One external system an operation calls.",
      "type": "object",
      "properties": {
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "timeout": {
          "description": "The time limit of one call: after it, the call is given up and the operation answers as it does when the dependency fails.",
          "$ref": "#/$defs/duration"
        },
        "kind": {
          "description": "SpecArch keyword. What the dependency is: system, a software system with an interface this one calls; database, a data store another party keeps that this system reads or writes directly; messageBroker, a broker that carries channels; fileStore, a file exchange or object store; identityProvider, the issuer of the tokens this system accepts. Left out, it is system. It sets the dependency's shape in the context diagram (ADR-134).",
          "enum": [
            "system",
            "database",
            "messageBroker",
            "fileStore",
            "identityProvider"
          ]
        },
        "protocol": {
          "description": "AsyncAPI keyword, from its server object: how the dependency is reached, as a lowercase URI scheme name (RFC 3986, 3.1), such as https, grpc, amqp, kafka, mqtt, postgresql, sftp or smtp. Kept open, as AsyncAPI keeps it (ADR-134).",
          "type": "string",
          "pattern": "^[a-z][a-z0-9+.-]*$"
        },
        "specification": {
          "description": "SpecArch keyword. When the dependency is a system specified on its own: that specification's name, its info.name. Its elements are then named from this specification as <dependency>#/<pointer>, in a $ref, a relation's target, a picker's or a list page's source, and calls.",
          "type": "string",
          "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
        },
        "version": {
          "description": "SpecArch keyword. The info.version of the other specification that the references were written against; the validator compares it when that specification is given.",
          "type": "string",
          "pattern": "^[0-9]+\\.[0-9]+\\.[0-9]+(-[0-9A-Za-z.-]+)?$"
        },
        "auth": {
          "description": "SpecArch keyword. How this system proves itself to the dependency: none; apiKey, a key sent with each call; basic, a user and password (RFC 7617); bearer, a token (RFC 6750); oauth2ClientCredentials, a token got with the client credentials grant (RFC 6749, 4.4); mutualTls, a client certificate (RFC 8705); signedRequest, each call signed with a key. Any but none names its credential (ADR-200).",
          "type": "string",
          "enum": [
            "none",
            "apiKey",
            "basic",
            "bearer",
            "oauth2ClientCredentials",
            "mutualTls",
            "signedRequest"
          ]
        },
        "credential": {
          "description": "SpecArch keyword. The name of the setting under configuration, marked secret, that holds what auth sends; the value itself is never in a specification.",
          "type": "string",
          "pattern": "^[a-z][A-Za-z0-9]*$"
        },
        "rate": {
          "description": "SpecArch keyword. How many calls this system may make to the dependency in a time, and how many at once above that: the dependency's limit, which the calls keep to.",
          "$ref": "#/$defs/rate"
        },
        "operations": {
          "description": "SpecArch keyword. The operations of a dependency that has no specification, keyed by camelCase name; a calls entry names one as <dependency>#/operations/<name>.",
          "type": "object",
          "propertyNames": {
            "$ref": "#/$defs/memberName"
          },
          "additionalProperties": {
            "$ref": "#/$defs/dependencyOperation"
          }
        },
        "satisfies": {
          "$ref": "#/$defs/satisfies"
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        },
        "verified": {
          "$ref": "#/$defs/verified"
        }
      },
      "required": [
        "description",
        "timeout"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false,
      "dependentRequired": {
        "specification": [
          "version"
        ],
        "version": [
          "specification"
        ],
        "credential": [
          "auth"
        ]
      }
    },
    "dependencyOperation": {
      "description": "SpecArch keyword. One operation of a dependency that has no specification of its own, one level deep, in OpenAPI's and AsyncAPI's words: method and path for a request, or channel and message for a message sent; request, the fields sent; responses, its answers by status (ADR-200).",
      "type": "object",
      "properties": {
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "method": {
          "type": "string",
          "enum": [
            "get",
            "post",
            "put",
            "patch",
            "delete"
          ]
        },
        "path": {
          "type": "string",
          "pattern": "^/"
        },
        "channel": {
          "type": "string",
          "pattern": "^[a-z][a-z0-9]*(\\.[a-z][a-z0-9]*)*$"
        },
        "message": {
          "type": "string",
          "pattern": "^[A-Z][A-Za-z0-9]*$"
        },
        "request": {
          "description": "The fields sent, as an object schema one level deep.",
          "type": "object",
          "properties": {
            "properties": {
              "type": "object",
              "propertyNames": {
                "$ref": "#/$defs/memberName"
              },
              "additionalProperties": {
                "$ref": "#/$defs/field"
              }
            },
            "required": {
              "type": "array",
              "items": {
                "type": "string"
              },
              "uniqueItems": true
            }
          },
          "required": [
            "properties"
          ],
          "additionalProperties": false
        },
        "responses": {
          "description": "Its answers, keyed by status: a description, and for an answer that succeeds the fields it carries, one level deep.",
          "type": "object",
          "propertyNames": {
            "pattern": "^[1-5][0-9][0-9]$"
          },
          "additionalProperties": {
            "type": "object",
            "properties": {
              "description": {
                "$ref": "#/$defs/markdown"
              },
              "properties": {
                "type": "object",
                "propertyNames": {
                  "$ref": "#/$defs/memberName"
                },
                "additionalProperties": {
                  "$ref": "#/$defs/field"
                }
              }
            },
            "required": [
              "description"
            ],
            "additionalProperties": false
          }
        }
      },
      "required": [
        "description"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false,
      "dependentRequired": {
        "method": [
          "path"
        ],
        "path": [
          "method"
        ],
        "channel": [
          "message"
        ],
        "message": [
          "channel"
        ]
      }
    },
    "page": {
      "description": "SpecArch keyword. A screen of one of six kinds: a list, a form or a view of an entity's records, a task that submits to an operation without loading a record, a content page of headings, text, images and links that loads and submits nothing, or a custom page, a screen the project builds by hand, for which the generators write the route, the guard and the menu entry. Generators map it onto the target project's component library.",
      "type": "object",
      "properties": {
        "kind": {
          "type": "string",
          "enum": [
            "list",
            "form",
            "view",
            "task",
            "content",
            "custom"
          ]
        },
        "title": {
          "type": "string",
          "minLength": 1
        },
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "route": {
          "description": "Client-side route; {param} marks a path parameter.",
          "type": "string",
          "pattern": "^/"
        },
        "entity": {
          "description": "The entity whose records a list, form or view shows. A task page and a content page show none and leave it out; a custom page may name the entity whose records its screen works on. A list page whose source is a list of another specification names that list's entity the same way, as customerRegistry#/entities/Customer.",
          "$ref": "#/$defs/entityTarget"
        },
        "permission": {
          "description": "Fail-closed, like an operation.",
          "$ref": "#/$defs/permissionName"
        },
        "source": {
          "description": "operationId that loads the page's data. Required for list and view; a form that creates a new row has nothing to load and leaves it out, a form that edits an existing row names the operation that loads it. A list page may name a list of another specification through a dependency, as customerRegistry#/paths/~1customers/get, with its entity named the same way.",
          "$ref": "#/$defs/operationRef"
        },
        "submit": {
          "description": "For a form or a task: operationId that receives it. A task's fields are properties of its request body.",
          "$ref": "#/$defs/memberName"
        },
        "columns": {
          "description": "For a list: fields shown, in order.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/memberName"
          },
          "minItems": 1,
          "uniqueItems": true
        },
        "compactColumns": {
          "description": "For a list: the columns a compact screen keeps, in order. What compact means in points or pixels, and how the row is laid out, is the stack's.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/memberName"
          },
          "minItems": 1,
          "uniqueItems": true
        },
        "fields": {
          "description": "For a form or view: fields of its entity shown, in order. For a task: properties of the submit operation's request body, every required one among them.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/memberName"
          },
          "minItems": 1,
          "uniqueItems": true
        },
        "sections": {
          "description": "For a form or a view, in place of fields: its fields in groups, each with a title, in the order a person reads them, which is the focus order (WCAG 2.2, 2.4.3). How groups sit on a screen is the stack's.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/pageSection"
          },
          "minItems": 1
        },
        "blocks": {
          "description": "For a content page: what it shows under its title, in the order a person reads them, which is the reading and focus order (WCAG 2.2, 1.3.2 and 2.4.3). Every text of a block is a string key of the page, translated as its title is. How blocks sit on a screen is the stack's.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/contentBlock"
          },
          "minItems": 1
        },
        "childRows": {
          "description": "For a form: the records of a one-to-many relation of its entity, edited as rows under it, one entry per relation, in the order a person reads them.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/childRows"
          },
          "minItems": 1
        },
        "filters": {
          "description": "For a list: fields the user can filter on.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/memberName"
          },
          "uniqueItems": true
        },
        "actions": {
          "type": "array",
          "items": {
            "$ref": "#/$defs/action"
          }
        },
        "onSubmitted": {
          "description": "For a form: where a successful submission leads. For a task: what each success the submit operation answers leads to, keyed by its response status. A page that submits to a workflow's trigger acts on the 202 answer, a form with its one event and a task under 202, with the message that says the request waits for approval: the page's pending state.",
          "type": "object"
        },
        "onSelect": {
          "description": "For a list: where selecting a row leads.",
          "$ref": "#/$defs/pageEvent"
        },
        "inbox": {
          "$ref": "#/$defs/inbox"
        },
        "pickers": {
          "description": "For a form: the fields that hold the key of another entity's record, keyed by field, each picked from a list of that record. The field is the via of a many-to-one relation of the page's entity, which names the record's entity.",
          "type": "object",
          "additionalProperties": {
            "$ref": "#/$defs/picker"
          },
          "minProperties": 1
        },
        "fieldConditions": {
          "description": "For a form or a view: when a field it shows is read-only or hidden, keyed by field. Which mode a page is in, create, edit or view, is the page itself: a form without source creates, a form with one edits, and a view shows.",
          "type": "object",
          "additionalProperties": {
            "$ref": "#/$defs/fieldCondition"
          },
          "minProperties": 1
        },
        "checks": {
          "description": "For a form or a task: rules across the fields it shows, checked before it is sent, keyed in kebab case. On a task the fields are properties of the request body it sends.",
          "type": "object",
          "propertyNames": {
            "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
          },
          "additionalProperties": {
            "$ref": "#/$defs/formCheck"
          },
          "minProperties": 1
        },
        "enteredTwice": {
          "description": "For a form or a task: fields a person types twice, so a mistake shows before it is sent. The second entry is compared and never sent.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/memberName"
          },
          "minItems": 1,
          "uniqueItems": true
        },
        "states": {
          "$ref": "#/$defs/pageStates"
        },
        "enabledBy": {
          "description": "SpecArch keyword. The boolean setting of configuration that switches this on: while the setting is false it is refused as not available. The derived case 'disabled by <setting>' checks it.",
          "$ref": "#/$defs/memberName"
        },
        "satisfies": {
          "$ref": "#/$defs/satisfies"
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        },
        "verified": {
          "$ref": "#/$defs/verified"
        }
      },
      "required": [
        "kind",
        "title",
        "route",
        "permission"
      ],
      "allOf": [
        {
          "if": {
            "properties": {
              "kind": {
                "const": "list"
              }
            },
            "required": [
              "kind"
            ]
          },
          "then": {
            "required": [
              "columns",
              "source",
              "entity"
            ],
            "properties": {
              "onSubmitted": {
                "$ref": "#/$defs/pageEvent"
              }
            }
          }
        },
        {
          "if": {
            "properties": {
              "kind": {
                "const": "form"
              }
            },
            "required": [
              "kind"
            ]
          },
          "then": {
            "required": [
              "submit",
              "entity"
            ],
            "properties": {
              "onSubmitted": {
                "$ref": "#/$defs/pageEvent"
              }
            }
          }
        },
        {
          "if": {
            "properties": {
              "kind": {
                "const": "view"
              }
            },
            "required": [
              "kind"
            ]
          },
          "then": {
            "required": [
              "source",
              "entity"
            ],
            "properties": {
              "onSubmitted": {
                "$ref": "#/$defs/pageEvent"
              }
            }
          }
        },
        {
          "if": {
            "properties": {
              "kind": {
                "const": "task"
              }
            },
            "required": [
              "kind"
            ]
          },
          "then": {
            "required": [
              "submit"
            ],
            "properties": {
              "onSubmitted": {
                "$ref": "#/$defs/statusEvents"
              }
            }
          }
        },
        {
          "if": {
            "properties": {
              "kind": {
                "const": "content"
              }
            },
            "required": [
              "kind"
            ]
          },
          "then": {
            "required": [
              "blocks"
            ]
          }
        }
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "action": {
      "type": "object",
      "properties": {
        "label": {
          "type": "string",
          "minLength": 1
        },
        "kind": {
          "type": "string",
          "enum": [
            "navigate",
            "operation"
          ]
        },
        "target": {
          "description": "A page name for navigate, an operationId for operation.",
          "type": "string",
          "minLength": 1
        },
        "permission": {
          "description": "Shown only to callers holding it; defaults to the page's permission.",
          "$ref": "#/$defs/permissionName"
        },
        "confirm": {
          "description": "Question asked before an operation runs.",
          "type": "string"
        },
        "reason": {
          "description": "For an operation with confirm: the property of its request body that carries the reason the person gives in the confirmation, a string the body requires.",
          "$ref": "#/$defs/memberName"
        },
        "when": {
          "description": "An expression over the fields of the record the action is on, a row of a list or the record a view or an edit form shows, in the expression subset; the action is offered only while it is true.",
          "type": "string",
          "minLength": 1
        },
        "then": {
          "description": "For an operation: where it leads once it succeeds.",
          "$ref": "#/$defs/pageEvent"
        },
        "with": {
          "description": "For navigate on a list: the route parameters of the page it opens, each from a field of the row it is on, exactly the parameters that page's route takes. A list's action that opens a page whose route takes a parameter is offered on each row, while its when holds; one whose page takes none is a button of the list's toolbar.",
          "type": "object",
          "additionalProperties": {
            "$ref": "#/$defs/memberName"
          },
          "minProperties": 1
        }
      },
      "required": [
        "label",
        "kind",
        "target"
      ],
      "dependentRequired": {
        "reason": [
          "confirm"
        ]
      },
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "pageEvent": {
      "description": "SpecArch keyword, after the navigation flow of OMG's IFML. Where an event of a page leads: to another page with the route parameters it needs, and with a message announced to the person (WCAG 2.2, 4.1.3). Geometry and animation are a stack's.",
      "type": "object",
      "properties": {
        "navigate": {
          "description": "The page the event leads to; or signIn, the reserved word for the identity provider's sign-in (ADR-182): the one event that leaves the application, on a task page's answer or an action's then, with no with and no message; or callerHome, the reserved word for the caller's home (ADR-206): the home of the first of the session's roles that has one, on a task page's answer, with no with, and the application's start when none of them has one.",
          "type": "string",
          "minLength": 1
        },
        "with": {
          "description": "The route parameters of the page navigated to, each from a field of this page's entity: the record submitted, selected or acted on. On a task page, each from a property of the body of the response the event follows.",
          "type": "object",
          "additionalProperties": {
            "$ref": "#/$defs/memberName"
          },
          "minProperties": 1
        },
        "message": {
          "description": "A status message, a full sentence, announced without moving focus.",
          "type": "string",
          "minLength": 1
        }
      },
      "minProperties": 1,
      "dependentRequired": {
        "with": [
          "navigate"
        ]
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "inbox": {
      "description": "SpecArch keyword. For a list: the workflow and approval step it is the inbox of, listing the requests that wait there. The list shows the workflow's subject and checks the step's permission.",
      "type": "object",
      "properties": {
        "workflow": {
          "description": "The workflow, by its name under workflows.",
          "type": "string",
          "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
        },
        "step": {
          "description": "The approval step of that workflow whose requests the list shows.",
          "$ref": "#/$defs/memberName"
        }
      },
      "required": [
        "workflow",
        "step"
      ],
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "statusEvents": {
      "description": "SpecArch keyword. What a task page does on each success its submit operation answers, keyed by the response status, each one the operation declares. A problem the operation answers is shown under the page's failed states, not here.",
      "type": "object",
      "propertyNames": {
        "pattern": "^2[0-9][0-9]$"
      },
      "additionalProperties": {
        "$ref": "#/$defs/pageEvent"
      },
      "minProperties": 1
    },
    "flow": {
      "type": "object",
      "properties": {
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "actor": {
          "description": "The role that does the task; it must be allowed to open every page on the way.",
          "$ref": "#/$defs/roleName"
        },
        "steps": {
          "description": "The pages in order, each with the event that leads to the next one's page.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/flowStep"
          },
          "minItems": 2
        },
        "satisfies": {
          "$ref": "#/$defs/satisfies"
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        },
        "verified": {
          "$ref": "#/$defs/verified"
        }
      },
      "required": [
        "description",
        "actor",
        "steps"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "flowStep": {
      "type": "object",
      "properties": {
        "page": {
          "description": "The page of the step.",
          "type": "string",
          "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
        },
        "event": {
          "description": "What the person does on it: selects a row of a list, submits a form, or takes an action.",
          "type": "string",
          "enum": [
            "select",
            "submitted",
            "action"
          ]
        },
        "action": {
          "description": "For event action: the label of the action.",
          "type": "string",
          "minLength": 1
        }
      },
      "required": [
        "page",
        "event"
      ],
      "if": {
        "properties": {
          "event": {
            "const": "action"
          }
        },
        "required": [
          "event"
        ]
      },
      "then": {
        "required": [
          "action"
        ]
      },
      "else": {
        "if": {
          "required": [
            "event"
          ]
        },
        "then": {
          "not": {
            "required": [
              "action"
            ]
          }
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "scenario": {
      "description": "SpecArch keyword. One case in sequence: the stakeholder it is for, its topic and its steps.",
      "type": "object",
      "properties": {
        "title": {
          "description": "What happens in the case, in a few words, such as 'A member returns a book late and the fee is charged'.",
          "type": "string",
          "minLength": 1
        },
        "topic": {
          "description": "The topic the documents group the scenario under, in a few words, such as 'Returns'; scenarios with the same topic stand together.",
          "type": "string",
          "minLength": 1
        },
        "stakeholder": {
          "description": "The stakeholder the case is for, by key: one of stakeholders. A step names another stakeholder that takes part in it as its actor (ADR-252).",
          "type": "string",
          "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
        },
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "steps": {
          "description": "The steps in order. Each names at least one of operation, requirements, entity or tests, what the step exercises; a step with when runs only under that condition, as an alternative or failure branch of the steps before it. A scenario with no step, or a step that names nothing, is an error at the entry (scenario).",
          "type": "array",
          "items": {
            "$ref": "#/$defs/scenarioStep"
          }
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        },
        "verified": {
          "$ref": "#/$defs/verified"
        }
      },
      "required": [
        "title",
        "topic",
        "stakeholder"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "scenarioStep": {
      "description": "SpecArch keyword. One step of a scenario: what happens, who does it, under which condition, what it exercises in the design and the result expected.",
      "type": "object",
      "properties": {
        "description": {
          "description": "What happens in the step, in one plain sentence.",
          "type": "string",
          "minLength": 1
        },
        "actor": {
          "description": "The stakeholder that does the step, by key; left out, the scenario's stakeholder.",
          "type": "string",
          "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
        },
        "when": {
          "description": "The condition, in one plain sentence, under which this step runs instead of going on as the steps before it lead: an alternative or failure branch, such as 'the loan is overdue'. A step without when is on the scenario's main path.",
          "type": "string",
          "minLength": 1
        },
        "precondition": {
          "description": "What holds before the step, in one plain sentence.",
          "type": "string",
          "minLength": 1
        },
        "operation": {
          "description": "The operation the step calls, by operationId.",
          "$ref": "#/$defs/memberName"
        },
        "requirements": {
          "description": "The requirements the step exercises, by ID. A requirement of priority must that no step of any scenario names is warned of (scenario_uncovered).",
          "type": "array",
          "items": {
            "$ref": "#/$defs/requirementLink"
          },
          "uniqueItems": true
        },
        "entity": {
          "description": "The entity the step changes.",
          "$ref": "#/$defs/typeName"
        },
        "change": {
          "description": "For a step with entity: how the entity changes, in one plain sentence, such as 'the loan's status becomes returned'.",
          "type": "string",
          "minLength": 1
        },
        "tests": {
          "description": "The design tests that check the step, by name.",
          "type": "array",
          "items": {
            "type": "string",
            "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
          },
          "uniqueItems": true
        },
        "result": {
          "description": "What is expected once the step is done, in one plain sentence.",
          "type": "string",
          "minLength": 1
        }
      },
      "dependentRequired": {
        "change": [
          "entity"
        ]
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "workflow": {
      "type": "object",
      "properties": {
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "trigger": {
          "description": "The operationId that starts the workflow. Its request body is the workflow's form, and it answers 202: the request is accepted and waits.",
          "$ref": "#/$defs/memberName"
        },
        "subject": {
          "description": "The entity that holds the request while it waits.",
          "$ref": "#/$defs/typeName"
        },
        "steps": {
          "description": "The steps in order, after BPMN 2.0: an approval or a task is a user task with its potential owners and a timer, an operation a service task, a decision an exclusive gateway, a wait an intermediate catch event. A refusal at an approval ends the request; a decision's branch or a failure goes on at a later step, never an earlier one.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/workflowStep"
          },
          "minItems": 1
        },
        "emits": {
          "description": "The channel messages the workflow publishes when it ends, approved or refused, as channel/Message, so a page waiting on it knows how the end is announced.",
          "type": "array",
          "items": {
            "type": "string",
            "pattern": "^[a-z][a-z0-9]*(\\.[a-z][a-z0-9]*)*/[A-Z][A-Za-z0-9]*$"
          },
          "minItems": 1,
          "uniqueItems": true
        },
        "asIs": {
          "description": "The workflow as the business runs it today, while it moves to this one: the as-is, kept beside the to-be until the change is done, then removed. It has the to-be's shape without asIs, and names operations, roles, permissions, messages and its subject in the same specification. The validator checks it as it checks the to-be, and derives no test cases from it; the generators write the to-be, or the as-is with specarch generate --as-is; the changes document and specarch diff list what moving from it to the to-be adds, changes and removes.",
          "$ref": "#/$defs/workflowAsIs"
        },
        "satisfies": {
          "$ref": "#/$defs/satisfies"
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        },
        "verified": {
          "$ref": "#/$defs/verified"
        }
      },
      "required": [
        "description",
        "trigger",
        "subject",
        "steps"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "workflowAsIs": {
      "description": "A workflow as the business runs it before a change: the shape of a workflow without asIs, so an as-is never holds another.",
      "type": "object",
      "properties": {
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "trigger": {
          "description": "The operationId that starts the workflow. Its request body is the workflow's form, and it answers 202: the request is accepted and waits.",
          "$ref": "#/$defs/memberName"
        },
        "subject": {
          "description": "The entity that holds the request while it waits.",
          "$ref": "#/$defs/typeName"
        },
        "steps": {
          "description": "The steps in order, after BPMN 2.0: an approval or a task is a user task with its potential owners and a timer, an operation a service task, a decision an exclusive gateway, a wait an intermediate catch event. A refusal at an approval ends the request; a decision's branch or a failure goes on at a later step, never an earlier one.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/workflowStep"
          },
          "minItems": 1
        },
        "emits": {
          "description": "The channel messages the workflow publishes when it ends, approved or refused, as channel/Message, so a page waiting on it knows how the end is announced.",
          "type": "array",
          "items": {
            "type": "string",
            "pattern": "^[a-z][a-z0-9]*(\\.[a-z][a-z0-9]*)*/[A-Z][A-Za-z0-9]*$"
          },
          "minItems": 1,
          "uniqueItems": true
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        }
      },
      "required": [
        "description",
        "trigger",
        "subject",
        "steps"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "workflowStep": {
      "type": "object",
      "properties": {
        "name": {
          "description": "The step's name, unique in the workflow.",
          "$ref": "#/$defs/memberName"
        },
        "kind": {
          "description": "approval: people with the permission approve or refuse the request; operation: the system calls an operation; decision: the request goes on at the step or the end of the first branch whose condition holds; task: people with the permission do a piece of work on the request, which a refusal does not end; wait: the request waits for a message, a duration or a moment. The steps run in order, and a branch or a failure goes on only at a later step.",
          "type": "string",
          "enum": [
            "approval",
            "operation",
            "decision",
            "task",
            "wait"
          ]
        },
        "approvers": {
          "description": "For an approval: the roles that may approve, each granting the permission.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/roleName"
          },
          "minItems": 1,
          "uniqueItems": true
        },
        "performers": {
          "description": "For a task: the roles whose people may do it, each granting the permission.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/roleName"
          },
          "minItems": 1,
          "uniqueItems": true
        },
        "permission": {
          "description": "For an approval: the permission the approval checks; never the trigger's. For a task: the permission the task checks.",
          "$ref": "#/$defs/permissionName"
        },
        "deadline": {
          "description": "For an approval: how long the request waits for an answer. For a task: how long it waits for the work, when it is bounded. For a wait for a message: how long it waits for the message.",
          "$ref": "#/$defs/duration"
        },
        "onDeadline": {
          "description": "What the deadline does when it passes. refuse ends the request refused; escalate, for an approval or a task, moves it to the later step of the same kind named under escalateTo.",
          "type": "string",
          "enum": [
            "refuse",
            "escalate"
          ]
        },
        "escalateTo": {
          "description": "With onDeadline escalate: the later step of the same kind the request moves to.",
          "$ref": "#/$defs/memberName"
        },
        "operation": {
          "description": "For an operation step: the operationId the system calls.",
          "$ref": "#/$defs/memberName"
        },
        "onFailure": {
          "description": "For an operation step: what the workflow does when the operation fails, after BPMN 2.0's error boundary event. Without it a failure ends the request failed.",
          "$ref": "#/$defs/workflowFailure"
        },
        "compensatedBy": {
          "description": "For an operation step: the operationId that undoes it, after BPMN 2.0's compensation. A request that ends refused or failed after the step was done calls it, the latest done step first.",
          "$ref": "#/$defs/memberName"
        },
        "branches": {
          "description": "For a decision: the branches in order, after BPMN 2.0's exclusive gateway. The first whose when holds is taken; the last has otherwise in place of when and is taken when none holds.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/workflowBranch"
          },
          "minItems": 2
        },
        "after": {
          "description": "For a wait: how long the request waits once it reaches the step, after BPMN 2.0's timer event.",
          "$ref": "#/$defs/duration"
        },
        "at": {
          "description": "For a wait: one expression in SpecArch's subset of CEL over the subject's fields giving the moment the request goes on, an instant, or a date read as the first instant of that day in the specification's timeZone.",
          "type": "string",
          "minLength": 1
        },
        "message": {
          "description": "For a wait: the channel message the request waits for, as channel/Message, after BPMN 2.0's message event.",
          "type": "string",
          "pattern": "^[a-z][a-z0-9]*(\\.[a-z][a-z0-9]*)*/[A-Z][A-Za-z0-9]*$"
        }
      },
      "required": [
        "name",
        "kind"
      ],
      "allOf": [
        {
          "if": {
            "properties": {
              "kind": {
                "const": "approval"
              }
            },
            "required": [
              "kind"
            ]
          },
          "then": {
            "required": [
              "approvers",
              "permission",
              "deadline",
              "onDeadline"
            ],
            "allOf": [
              {
                "not": {
                  "required": [
                    "performers"
                  ]
                }
              },
              {
                "not": {
                  "required": [
                    "operation"
                  ]
                }
              },
              {
                "not": {
                  "required": [
                    "onFailure"
                  ]
                }
              },
              {
                "not": {
                  "required": [
                    "compensatedBy"
                  ]
                }
              },
              {
                "not": {
                  "required": [
                    "branches"
                  ]
                }
              },
              {
                "not": {
                  "required": [
                    "after"
                  ]
                }
              },
              {
                "not": {
                  "required": [
                    "at"
                  ]
                }
              },
              {
                "not": {
                  "required": [
                    "message"
                  ]
                }
              }
            ],
            "if": {
              "properties": {
                "onDeadline": {
                  "const": "escalate"
                }
              },
              "required": [
                "onDeadline"
              ]
            },
            "then": {
              "required": [
                "escalateTo"
              ]
            },
            "else": {
              "if": {
                "required": [
                  "onDeadline"
                ]
              },
              "then": {
                "not": {
                  "required": [
                    "escalateTo"
                  ]
                }
              }
            }
          }
        },
        {
          "if": {
            "properties": {
              "kind": {
                "const": "operation"
              }
            },
            "required": [
              "kind"
            ]
          },
          "then": {
            "required": [
              "operation"
            ],
            "allOf": [
              {
                "not": {
                  "required": [
                    "approvers"
                  ]
                }
              },
              {
                "not": {
                  "required": [
                    "performers"
                  ]
                }
              },
              {
                "not": {
                  "required": [
                    "permission"
                  ]
                }
              },
              {
                "not": {
                  "required": [
                    "deadline"
                  ]
                }
              },
              {
                "not": {
                  "required": [
                    "onDeadline"
                  ]
                }
              },
              {
                "not": {
                  "required": [
                    "escalateTo"
                  ]
                }
              },
              {
                "not": {
                  "required": [
                    "branches"
                  ]
                }
              },
              {
                "not": {
                  "required": [
                    "after"
                  ]
                }
              },
              {
                "not": {
                  "required": [
                    "at"
                  ]
                }
              },
              {
                "not": {
                  "required": [
                    "message"
                  ]
                }
              }
            ]
          }
        },
        {
          "if": {
            "properties": {
              "kind": {
                "const": "decision"
              }
            },
            "required": [
              "kind"
            ]
          },
          "then": {
            "required": [
              "branches"
            ],
            "allOf": [
              {
                "not": {
                  "required": [
                    "approvers"
                  ]
                }
              },
              {
                "not": {
                  "required": [
                    "performers"
                  ]
                }
              },
              {
                "not": {
                  "required": [
                    "permission"
                  ]
                }
              },
              {
                "not": {
                  "required": [
                    "deadline"
                  ]
                }
              },
              {
                "not": {
                  "required": [
                    "onDeadline"
                  ]
                }
              },
              {
                "not": {
                  "required": [
                    "escalateTo"
                  ]
                }
              },
              {
                "not": {
                  "required": [
                    "operation"
                  ]
                }
              },
              {
                "not": {
                  "required": [
                    "onFailure"
                  ]
                }
              },
              {
                "not": {
                  "required": [
                    "compensatedBy"
                  ]
                }
              },
              {
                "not": {
                  "required": [
                    "after"
                  ]
                }
              },
              {
                "not": {
                  "required": [
                    "at"
                  ]
                }
              },
              {
                "not": {
                  "required": [
                    "message"
                  ]
                }
              }
            ]
          }
        },
        {
          "if": {
            "properties": {
              "kind": {
                "const": "task"
              }
            },
            "required": [
              "kind"
            ]
          },
          "then": {
            "required": [
              "performers",
              "permission"
            ],
            "dependentRequired": {
              "deadline": [
                "onDeadline"
              ],
              "onDeadline": [
                "deadline"
              ]
            },
            "allOf": [
              {
                "not": {
                  "required": [
                    "approvers"
                  ]
                }
              },
              {
                "not": {
                  "required": [
                    "operation"
                  ]
                }
              },
              {
                "not": {
                  "required": [
                    "onFailure"
                  ]
                }
              },
              {
                "not": {
                  "required": [
                    "compensatedBy"
                  ]
                }
              },
              {
                "not": {
                  "required": [
                    "branches"
                  ]
                }
              },
              {
                "not": {
                  "required": [
                    "after"
                  ]
                }
              },
              {
                "not": {
                  "required": [
                    "at"
                  ]
                }
              },
              {
                "not": {
                  "required": [
                    "message"
                  ]
                }
              }
            ],
            "if": {
              "properties": {
                "onDeadline": {
                  "const": "escalate"
                }
              },
              "required": [
                "onDeadline"
              ]
            },
            "then": {
              "required": [
                "escalateTo"
              ]
            },
            "else": {
              "if": {
                "required": [
                  "onDeadline"
                ]
              },
              "then": {
                "not": {
                  "required": [
                    "escalateTo"
                  ]
                }
              }
            }
          }
        },
        {
          "if": {
            "properties": {
              "kind": {
                "const": "wait"
              }
            },
            "required": [
              "kind"
            ]
          },
          "then": {
            "dependentRequired": {
              "deadline": [
                "message",
                "onDeadline"
              ],
              "onDeadline": [
                "deadline"
              ]
            },
            "properties": {
              "onDeadline": {
                "const": "refuse"
              }
            },
            "allOf": [
              {
                "if": {
                  "not": {
                    "anyOf": [
                      {
                        "required": [
                          "after"
                        ]
                      },
                      {
                        "required": [
                          "at"
                        ]
                      }
                    ]
                  }
                },
                "then": {
                  "required": [
                    "message"
                  ]
                }
              },
              {
                "not": {
                  "required": [
                    "approvers"
                  ]
                }
              },
              {
                "not": {
                  "required": [
                    "performers"
                  ]
                }
              },
              {
                "not": {
                  "required": [
                    "permission"
                  ]
                }
              },
              {
                "not": {
                  "required": [
                    "escalateTo"
                  ]
                }
              },
              {
                "not": {
                  "required": [
                    "operation"
                  ]
                }
              },
              {
                "not": {
                  "required": [
                    "onFailure"
                  ]
                }
              },
              {
                "not": {
                  "required": [
                    "compensatedBy"
                  ]
                }
              },
              {
                "not": {
                  "required": [
                    "branches"
                  ]
                }
              }
            ]
          }
        }
      ],
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "workflowBranch": {
      "description": "One branch of a decision: a condition, or otherwise on the last, and where the request goes on.",
      "type": "object",
      "properties": {
        "when": {
          "description": "One expression in SpecArch's subset of CEL over the subject's fields, giving true or false.",
          "type": "string",
          "minLength": 1
        },
        "otherwise": {
          "description": "true on the last branch: it is taken when no earlier branch's when holds, BPMN 2.0's default flow.",
          "const": true
        },
        "to": {
          "description": "The later step the request goes on at.",
          "$ref": "#/$defs/memberName"
        },
        "end": {
          "description": "How the request ends here: approved, refused or failed.",
          "type": "string",
          "enum": [
            "approved",
            "refused",
            "failed"
          ]
        }
      },
      "allOf": [
        {
          "if": {
            "not": {
              "anyOf": [
                {
                  "required": [
                    "otherwise"
                  ]
                }
              ]
            }
          },
          "then": {
            "required": [
              "when"
            ]
          }
        },
        {
          "if": {
            "not": {
              "anyOf": [
                {
                  "required": [
                    "end"
                  ]
                }
              ]
            }
          },
          "then": {
            "required": [
              "to"
            ]
          }
        }
      ],
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "workflowFailure": {
      "description": "What a workflow does when an operation step fails: how often the operation is tried again, then the later step the request goes on at, or failed to end it.",
      "type": "object",
      "properties": {
        "retries": {
          "description": "How often the operation is tried again before the failure goes on to to or end.",
          "type": "object",
          "properties": {
            "limit": {
              "type": "integer",
              "minimum": 1,
              "maximum": 1000
            }
          },
          "required": [
            "limit"
          ],
          "additionalProperties": false
        },
        "to": {
          "description": "The later step the request goes on at after the last try.",
          "$ref": "#/$defs/memberName"
        },
        "end": {
          "description": "failed: the request ends failed after the last try.",
          "type": "string",
          "enum": [
            "failed"
          ]
        }
      },
      "allOf": [
        {
          "if": {
            "not": {
              "anyOf": [
                {
                  "required": [
                    "end"
                  ]
                }
              ]
            }
          },
          "then": {
            "required": [
              "to"
            ]
          }
        }
      ],
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "pageStates": {
      "description": "SpecArch keyword. What a page shows in each state but its content: empty and filtered empty for a list, and failed per problem type it can meet. Loading and submitting have no text of their own, and a stack draws them its way. Without states, a stack shows its own.",
      "type": "object",
      "properties": {
        "empty": {
          "description": "For a list: what it shows when there are no records.",
          "$ref": "#/$defs/pageState"
        },
        "filteredEmpty": {
          "description": "For a list with filters: what it shows when no record matches them.",
          "$ref": "#/$defs/pageState"
        },
        "failed": {
          "description": "What the page shows when an operation it calls fails, keyed by problem type, or default for every problem type not named.",
          "type": "object",
          "propertyNames": {
            "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
          },
          "additionalProperties": {
            "$ref": "#/$defs/pageState"
          },
          "minProperties": 1
        }
      },
      "minProperties": 1,
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "pageState": {
      "type": "object",
      "properties": {
        "message": {
          "description": "A full sentence the person reads, and a screen reader announces (WCAG 2.2, 3.3.1 and 4.1.3).",
          "type": "string",
          "minLength": 1
        },
        "field": {
          "description": "For a failed state of a form: the field the problem is about, so the message shows beside it.",
          "$ref": "#/$defs/memberName"
        }
      },
      "required": [
        "message"
      ],
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "picker": {
      "description": "SpecArch keyword. A field picked from a list of the records it may hold the key of.",
      "type": "object",
      "properties": {
        "source": {
          "description": "operationId of the list the record is picked from, an operation whose listOf names the relation's target; or such an operation of another specification through a dependency, as customerRegistry#/paths/~1customers/get.",
          "$ref": "#/$defs/operationRef"
        },
        "shows": {
          "description": "The fields of the picked record a person reads to choose it, in order.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/memberName"
          },
          "minItems": 1,
          "uniqueItems": true
        },
        "fills": {
          "description": "Other fields of the form set from the picked record: the form's field, then the record's field of the same type.",
          "type": "object",
          "additionalProperties": {
            "$ref": "#/$defs/memberName"
          },
          "minProperties": 1
        }
      },
      "required": [
        "source",
        "shows"
      ],
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "fieldCondition": {
      "description": "SpecArch keyword. When a field a page shows is read-only or hidden: by an expression over the fields of the record, in the expression subset, or by a permission the caller holds.",
      "type": "object",
      "properties": {
        "readOnly": {
          "description": "For a form: the field is shown and never changed on this page.",
          "const": true
        },
        "readOnlyWhen": {
          "description": "For a form: the field is shown and not changed while this is true.",
          "type": "string",
          "minLength": 1
        },
        "hiddenWhen": {
          "description": "The field is not shown while this is true.",
          "type": "string",
          "minLength": 1
        },
        "readOnlyUnless": {
          "description": "For a form: the field is shown and not changed unless the caller holds this permission, so its mode differs by role without naming a role (ADR-197).",
          "$ref": "#/$defs/permissionName"
        },
        "hiddenUnless": {
          "description": "The field is not shown unless the caller holds this permission. It hides the field on the page only: the operation the page reads still answers it, so what a role must never receive is left out of the operation's response instead (ADR-197).",
          "$ref": "#/$defs/permissionName"
        }
      },
      "minProperties": 1,
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "formCheck": {
      "description": "SpecArch keyword. A rule across a form's fields, an expression over the fields it shows that must be true before it is sent.",
      "type": "object",
      "properties": {
        "expression": {
          "type": "string",
          "minLength": 1
        },
        "message": {
          "description": "A full sentence the person reads when the rule does not hold.",
          "type": "string",
          "minLength": 1
        },
        "field": {
          "description": "The field the message shows beside.",
          "$ref": "#/$defs/memberName"
        }
      },
      "required": [
        "expression",
        "message"
      ],
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "pageSection": {
      "type": "object",
      "properties": {
        "title": {
          "description": "The heading of the group.",
          "type": "string",
          "minLength": 1
        },
        "fields": {
          "type": "array",
          "items": {
            "$ref": "#/$defs/memberName"
          },
          "minItems": 1,
          "uniqueItems": true
        }
      },
      "required": [
        "title",
        "fields"
      ],
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "contentBlock": {
      "description": "SpecArch keyword. One block of a content page: a heading, a paragraph of text, an image or a link, exactly one of them.",
      "type": "object",
      "properties": {
        "heading": {
          "description": "A heading over the blocks after it. The page's title is the heading of level 1.",
          "type": "object",
          "properties": {
            "level": {
              "description": "Its level, 1 to 6, as HTML's h1 to h6; a level is at most one below the heading before it (WCAG 2.2, 1.3.1).",
              "type": "integer",
              "minimum": 1,
              "maximum": 6
            },
            "text": {
              "type": "string",
              "minLength": 1
            }
          },
          "required": [
            "level",
            "text"
          ],
          "additionalProperties": false
        },
        "text": {
          "description": "A paragraph.",
          "type": "string",
          "minLength": 1
        },
        "image": {
          "description": "An image the project serves at path, beside the screens; the generator copies nothing and checks no file.",
          "type": "object",
          "properties": {
            "path": {
              "description": "Where the image is served, relative to the site's root, as images/studio.jpg: no scheme, no leading / or \\, no . or .. folder and no ?, #, % or space, so it stays on the site.",
              "type": "string",
              "minLength": 1,
              "pattern": "^([^/\\\\:?#%\\s.][^/\\\\:?#%\\s]*|\\.[^/\\\\:?#%\\s.][^/\\\\:?#%\\s]*)(/([^/\\\\:?#%\\s.][^/\\\\:?#%\\s]*|\\.[^/\\\\:?#%\\s.][^/\\\\:?#%\\s]*))*$"
            },
            "alternativeText": {
              "description": "What the image shows, for who cannot see it (WCAG 2.2, 1.1.1). Required once the specification names its accessibility target.",
              "type": "string",
              "minLength": 1
            }
          },
          "required": [
            "path"
          ],
          "additionalProperties": false
        },
        "link": {
          "description": "A link to a page of the specification, whose route takes no parameter, or to an address outside it.",
          "type": "object",
          "properties": {
            "page": {
              "description": "The page it opens.",
              "type": "string",
              "minLength": 1
            },
            "href": {
              "description": "An address outside the specification: https, http or mailto only, so that no link runs script (javascript:) or carries a document (data:).",
              "type": "string",
              "pattern": "^(https?://[^\\s]+|mailto:[^\\s]+)$"
            },
            "label": {
              "description": "The link's text, which says where it leads (WCAG 2.2, 2.4.4). Required once the specification names its accessibility target.",
              "type": "string",
              "minLength": 1
            }
          },
          "oneOf": [
            {
              "required": [
                "page"
              ]
            },
            {
              "required": [
                "href"
              ]
            }
          ],
          "additionalProperties": false
        }
      },
      "oneOf": [
        {
          "required": [
            "heading"
          ]
        },
        {
          "required": [
            "text"
          ]
        },
        {
          "required": [
            "image"
          ]
        },
        {
          "required": [
            "link"
          ]
        }
      ],
      "additionalProperties": false
    },
    "childRows": {
      "description": "SpecArch keyword. The records of one relation of a form's entity, edited as rows under the form: added, changed and removed with it. Each row is validated by the target entity's own schema.",
      "type": "object",
      "properties": {
        "relation": {
          "description": "A one-to-many relation of the form's entity; its target is the entity of each row.",
          "$ref": "#/$defs/memberName"
        },
        "title": {
          "description": "The heading of the rows.",
          "type": "string",
          "minLength": 1
        },
        "fields": {
          "description": "The fields of the relation's target shown in each row, in order.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/memberName"
          },
          "minItems": 1,
          "uniqueItems": true
        },
        "maximum": {
          "description": "The most rows the form holds, loaded and new together; a row past it is refused.",
          "type": "integer",
          "minimum": 1,
          "maximum": 2147483647
        },
        "lockLoadedRows": {
          "description": "true: the rows loaded with the record are shown and cannot be changed or removed; only rows added on the form change.",
          "const": true
        }
      },
      "required": [
        "relation",
        "title",
        "fields"
      ],
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "tokenGroup": {
      "description": "A group of design tokens, after the W3C Design Tokens Community Group's Format Module 2025.10: $type gives the type of every token it holds that does not give its own, and every other key is a token, which has a $value, or a group.",
      "type": "object",
      "properties": {
        "$type": {
          "type": "string",
          "minLength": 1
        },
        "$description": {
          "type": "string"
        },
        "$extensions": {
          "description": "The format's extensions, keyed by the reverse domain of the tool that writes them; SpecArch keeps them and reads none.",
          "type": "object"
        },
        "$deprecated": {
          "description": "The format's deprecation: true, or a sentence saying what to use instead.",
          "type": [
            "boolean",
            "string"
          ]
        }
      },
      "patternProperties": {
        "^[^${}.][^{}.]*$": {
          "if": {
            "type": "object",
            "required": [
              "$value"
            ]
          },
          "then": {
            "$ref": "#/$defs/designToken"
          },
          "else": {
            "$ref": "#/$defs/tokenGroup"
          }
        }
      },
      "additionalProperties": false
    },
    "designToken": {
      "description": "A design token: its $value, of its type or an alias of another token written {group.token}, its $type when no group gives it and it is not an alias, a $description, and the format's $extensions and $deprecated.",
      "type": "object",
      "properties": {
        "$value": {},
        "$type": {
          "type": "string",
          "minLength": 1
        },
        "$description": {
          "type": "string"
        },
        "$extensions": {
          "description": "The format's extensions, keyed by the reverse domain of the tool that writes them; SpecArch keeps them and reads none.",
          "type": "object"
        },
        "$deprecated": {
          "description": "The format's deprecation: true, or a sentence saying what to use instead.",
          "type": [
            "boolean",
            "string"
          ]
        }
      },
      "required": [
        "$value"
      ],
      "additionalProperties": false
    },
    "colorPair": {
      "type": "object",
      "properties": {
        "text": {
          "description": "The colour token used as text or as the part of a control, by its path.",
          "type": "string",
          "minLength": 1
        },
        "background": {
          "description": "The colour token it is shown on.",
          "type": "string",
          "minLength": 1
        },
        "use": {
          "description": "text asks 4.5:1 at AA (1.4.3) and 7:1 at AAA (1.4.6); largeText, 18 point or 14 point bold, asks 3:1 and 4.5:1; control, the parts of a control and graphics, asks 3:1 (1.4.11).",
          "type": "string",
          "enum": [
            "text",
            "largeText",
            "control"
          ]
        }
      },
      "required": [
        "text",
        "background",
        "use"
      ],
      "additionalProperties": false
    },
    "algorithm": {
      "description": "SpecArch keyword. The computation is a formula or a decision table. A formula needs worked examples; a table's rules are its examples, and further worked examples are checked against it. The pseudocode is required either way; the examples become test cases.",
      "type": "object",
      "properties": {
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "inputs": {
          "type": "object",
          "propertyNames": {
            "$ref": "#/$defs/memberName"
          },
          "additionalProperties": {
            "$ref": "#/$defs/field"
          },
          "minProperties": 1
        },
        "output": {
          "$ref": "#/$defs/field"
        },
        "formula": {
          "description": "The computation as one expression in SpecArch's subset of CEL (docs/conventions.md). It is type-checked against the inputs' declared types, with no implicit conversion, and its result must have the output's type. The validator evaluates it on every worked example. Not with table.",
          "type": "string",
          "minLength": 1
        },
        "table": {
          "$ref": "#/$defs/decisionTable"
        },
        "examples": {
          "type": "array",
          "items": {
            "$ref": "#/$defs/workedExample"
          },
          "minItems": 1
        },
        "pseudocode": {
          "type": "string",
          "minLength": 1
        },
        "satisfies": {
          "$ref": "#/$defs/satisfies"
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        },
        "verified": {
          "$ref": "#/$defs/verified"
        }
      },
      "required": [
        "inputs",
        "output",
        "pseudocode"
      ],
      "allOf": [
        {
          "if": {
            "required": [
              "table"
            ]
          },
          "then": {
            "properties": {
              "formula": false
            }
          },
          "else": {
            "required": [
              "formula",
              "examples"
            ]
          }
        }
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "mappingExample": {
      "description": "SpecArch keyword. A worked example of a call's mapping: inputs, our values the send expressions read; sent, each field of their request as send gives it from them; answer, the fields of their answer that succeeds; kept, each field of our record as receive gives it from that answer. The validator evaluates send on inputs and receive on answer and reports an example that does not hold (ADR-207).",
      "type": "object",
      "properties": {
        "name": {
          "type": "string",
          "minLength": 1
        },
        "inputs": {
          "type": "object",
          "propertyNames": {
            "$ref": "#/$defs/memberName"
          },
          "minProperties": 1
        },
        "sent": {
          "type": "object",
          "propertyNames": {
            "$ref": "#/$defs/memberName"
          },
          "minProperties": 1
        },
        "answer": {
          "type": "object",
          "propertyNames": {
            "$ref": "#/$defs/memberName"
          },
          "minProperties": 1
        },
        "kept": {
          "type": "object",
          "propertyNames": {
            "$ref": "#/$defs/memberName"
          },
          "minProperties": 1
        },
        "note": {
          "description": "Why this case matters or how the values were reached.",
          "type": "string"
        }
      },
      "required": [
        "name"
      ],
      "anyOf": [
        {
          "required": [
            "sent"
          ]
        },
        {
          "required": [
            "kept"
          ]
        }
      ],
      "dependentRequired": {
        "sent": [
          "inputs"
        ],
        "kept": [
          "answer"
        ]
      },
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "workedExample": {
      "type": "object",
      "properties": {
        "name": {
          "type": "string",
          "minLength": 1
        },
        "inputs": {
          "type": "object",
          "propertyNames": {
            "$ref": "#/$defs/memberName"
          },
          "minProperties": 1
        },
        "expected": {},
        "note": {
          "description": "Why this case matters or how the number was reached.",
          "type": "string"
        }
      },
      "required": [
        "name",
        "inputs",
        "expected"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "decisionTable": {
      "description": "SpecArch keyword, after DMN 1.5's decision table: the inputs are its columns, each rule a row of conditions on them and the output it gives, and the hit policy says which rule gives the output when more than one matches. The validator checks the rules for overlap and gaps by the hit policy, and each rule is a worked example.",
      "type": "object",
      "properties": {
        "hitPolicy": {
          "description": "unique: at most one rule matches any inputs, and rules that overlap are an error; first: the first rule that matches, in order, gives the output, and a rule an earlier one always matches first is never reached.",
          "type": "string",
          "enum": [
            "unique",
            "first"
          ]
        },
        "rules": {
          "type": "array",
          "items": {
            "$ref": "#/$defs/decisionRule"
          },
          "minItems": 1
        }
      },
      "required": [
        "hitPolicy",
        "rules"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "decisionRule": {
      "type": "object",
      "properties": {
        "when": {
          "description": "The condition on each input this rule tests, by the input's name; an input not named matches any value. A condition is a value, written as a worked example writes it, which the input equals; a comparison, an operator <, <=, >, >= or != and a value, such as \"< 6\" or '>= \"12.50\"'; comparisons joined by and, such as \">= 3 and < 6\"; null, for an input that is null; or a list of these, any of which may hold.",
          "type": "object",
          "propertyNames": {
            "$ref": "#/$defs/memberName"
          },
          "additionalProperties": {
            "$ref": "#/$defs/decisionCondition"
          }
        },
        "then": {
          "description": "The output this rule gives, written as a worked example's expected value."
        },
        "note": {
          "description": "Why this rule is there.",
          "type": "string"
        }
      },
      "required": [
        "then"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "decisionCondition": {
      "anyOf": [
        {
          "type": [
            "string",
            "number",
            "boolean",
            "null"
          ]
        },
        {
          "type": "array",
          "items": {
            "type": [
              "string",
              "number",
              "boolean",
              "null"
            ]
          },
          "minItems": 2
        }
      ]
    },
    "decision": {
      "description": "SpecArch keyword. A short architecture decision record: the context (what was true and at stake), the decision, its consequences, under 'why' the reasoning that led from the one to the other, and under 'restsOn' the earlier decisions it rests on.",
      "type": "object",
      "properties": {
        "title": {
          "type": "string",
          "minLength": 1
        },
        "status": {
          "type": "string",
          "enum": [
            "proposed",
            "accepted",
            "deprecated",
            "superseded"
          ]
        },
        "date": {
          "type": "string",
          "format": "date"
        },
        "context": {
          "$ref": "#/$defs/markdown"
        },
        "decision": {
          "$ref": "#/$defs/markdown"
        },
        "consequences": {
          "$ref": "#/$defs/markdown"
        },
        "supersededBy": {
          "type": "string",
          "pattern": "^ADR-[0-9]{3,}$"
        },
        "restsOn": {
          "description": "SpecArch keyword. The earlier decisions this one rests on, by ID, oldest first: each must be a decision of the specification, and the chain may not come back to this decision. A decision resting on a superseded one is a warning naming the successor. A decision is never edited into a different one; a change is a new decision that supersedes the old.",
          "type": "array",
          "items": {
            "type": "string",
            "pattern": "^ADR-[0-9]{3,}$"
          },
          "minItems": 1,
          "uniqueItems": true
        },
        "alternatives": {
          "description": "SpecArch keyword. The simpler options considered and not taken, each with why it was not: what breaks, what is lost or what rule it would break. A decision that justifies a technology the design does not need names at least one (technology_unjustified).",
          "type": "array",
          "items": {
            "type": "object",
            "properties": {
              "option": {
                "description": "The option, in plain words: the simpler thing that would have done.",
                "type": "string",
                "minLength": 1
              },
              "why": {
                "description": "Why it was not taken.",
                "type": "string",
                "minLength": 1
              }
            },
            "required": [
              "option",
              "why"
            ],
            "additionalProperties": false
          },
          "minItems": 1
        },
        "answers": {
          "description": "SpecArch keyword. The open questions this decision answers, by ID. The questions themselves are removed from the specification once answered, so these IDs are text, not references; the validator refuses an accepted decision that answers a question still present.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/questionId"
          },
          "minItems": 1,
          "uniqueItems": true
        },
        "opens": {
          "description": "SpecArch keyword. The open questions this decision raised, by ID: what it answered only in part, or what it made necessary to ask. Each is a question of the specification while it is open, and is named under answers by a later decision once it is answered; a decision does not open a question it answers. specarch gaps shows each such question under the decision that opened it and the questions that decision answered.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/questionId"
          },
          "minItems": 1,
          "uniqueItems": true
        },
        "decidedBy": {
          "description": "SpecArch keyword. The stakeholder who decided, by key; a role, never a person. Required when the decision answers questions.",
          "type": "string",
          "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
        },
        "weighs": {
          "description": "The quality goals the decision weighed, by ID, so the techspec shows which side of a trade-off won; each must be one of 'qualityGoals' (the rule quality_goal).",
          "type": "array",
          "items": {
            "$ref": "#/$defs/idKey"
          },
          "minItems": 1,
          "uniqueItems": true
        },
        "risks": {
          "description": "SpecArch keyword. The risks the decision brings or answers, by ID, so that its consequences need not repeat them; one that is not under risks is warned of (risk_reference, ADR-263).",
          "type": "array",
          "items": {
            "type": "string",
            "pattern": "^RISK-[0-9]+$"
          },
          "minItems": 1,
          "uniqueItems": true
        },
        "satisfies": {
          "$ref": "#/$defs/satisfies"
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        },
        "verified": {
          "$ref": "#/$defs/verified"
        }
      },
      "required": [
        "title",
        "status",
        "date",
        "context",
        "decision",
        "consequences"
      ],
      "if": {
        "properties": {
          "status": {
            "const": "superseded"
          }
        },
        "required": [
          "status"
        ]
      },
      "then": {
        "required": [
          "supersededBy"
        ]
      },
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false,
      "dependentRequired": {
        "answers": [
          "decidedBy"
        ]
      }
    },
    "question": {
      "description": "SpecArch keyword. One open question: something the sources do not say and a stakeholder must decide or provide. ISO/IEC/IEEE 29148:2018 (5.2.6) says a complete set of requirements holds no 'to be defined' clause and that resolving them is iterative within a time set by risk; IEEE Std 830-1998 (4.3.3) says such an item carries why it is open, what must be done, who is responsible and by when. A question is the one licence for an element to be incomplete: a required key may be missing exactly where a must question says it is unknown.",
      "type": "object",
      "properties": {
        "question": {
          "description": "What is asked, as one plain question.",
          "type": "string",
          "minLength": 1
        },
        "kind": {
          "description": "decision: the stakeholder decides; material: the stakeholder provides something to read, such as a document, a file, a screenshot or a record.",
          "type": "string",
          "enum": [
            "decision",
            "material"
          ]
        },
        "priority": {
          "description": "must: what it blocks is not defined, and nothing that reads it can be generated; should: what it blocks is written as inferred and the stakeholder should confirm it before it is built on; could: the answer would improve the specification, but nothing waits for it.",
          "type": "string",
          "enum": [
            "must",
            "should",
            "could"
          ]
        },
        "certainty": {
          "description": "SpecArch keyword. On a question a reader asks about code it checked against the specification: certain when the code, as written, cannot work or disagrees with the specification; suspected when the reader sees the shape of a fault that a run or a person must confirm. Left out on every other question.",
          "type": "string",
          "enum": [
            "certain",
            "suspected"
          ]
        },
        "blocks": {
          "description": "What cannot be final until the question is answered: a stage name, a section name, a pointer to an element (#/entities/Loan, #/paths/~1loans/post) or to a key of it (#/requirements/BR-3/priority, #/entities/Loan/x-form/defaults/amount), every key on the way there present and at most the last one missing, or a pointer into a root extension block, #/x-<block>/<key>, which is about no stage (ADR-217). A must question covers the required keys missing at or under an element pointer, and the one key of a key pointer.",
          "type": "array",
          "items": {
            "type": "string",
            "minLength": 1
          },
          "minItems": 1,
          "uniqueItems": true
        },
        "decidedBy": {
          "description": "The stakeholder who decides or provides, by key; a role, never a person.",
          "type": "string",
          "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
        },
        "options": {
          "description": "For a decision with a known set of answers: the answers, two or more, so that the question can be put as a choice.",
          "type": "array",
          "items": {
            "type": "string",
            "minLength": 1
          },
          "minItems": 2,
          "uniqueItems": true
        },
        "consequences": {
          "description": "SpecArch keyword. What follows from each option, keyed by the option's text exactly as options gives it: what changes, what it costs, what it makes easier or harder later, what is hard to undo, and who is affected, in plain words. Written once beside the question, so that whoever puts it explains every option from the same text (ADR-255). validate warns at an option of a must or should decision question that has no entry here, and an entry that names no option is an error at the entry (question_consequences).",
          "type": "object",
          "minProperties": 1,
          "additionalProperties": {
            "type": "string",
            "minLength": 1
          }
        },
        "names": {
          "description": "For a question that blocks one key a reader left out: the name the source gives there, which only another surface declares, such as the operation a workflow's trigger names. The key is left out until the name resolves; specarch merge writes it at the key and removes the question once the merged specification declares an element of that name.",
          "$ref": "#/$defs/memberName"
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "verified": {
          "$ref": "#/$defs/verified"
        }
      },
      "required": [
        "question",
        "kind",
        "priority",
        "blocks",
        "decidedBy"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "commandName": {
      "description": "SpecArch keyword. One or more kebab-case words separated by single spaces, as typed after the program name.",
      "type": "string",
      "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*( [a-z][a-z0-9]*(-[a-z0-9]+)*)*$"
    },
    "command": {
      "description": "SpecArch keyword. One command of a command-line interface. Design only: how the arguments are parsed and which library does it belong in an implementation file.",
      "type": "object",
      "properties": {
        "summary": {
          "type": "string",
          "minLength": 1
        },
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "permission": {
          "description": "SpecArch keyword. The one permission a caller must hold. Use 'public' for an endpoint open to everyone, 'signedIn' for one open to every caller who is signed in, whatever their roles, and 'nobody' for a route that exists and is closed to everyone on purpose, which stays in the contract and refuses every caller (ADR-096, ADR-197).",
          "$ref": "#/$defs/permissionName"
        },
        "callers": {
          "description": "SpecArch keyword. Who may call: the explicit subset, people (anyone signed in; which people is the roles' business) and clients by name, in any order. Left out, it is [people]: a client is refused. A client listed must hold a role that grants the permission, and a service with no roles cannot be listed (ADR-110). There is no all: a client added later is admitted only once someone writes it here.",
          "type": "array",
          "items": {
            "anyOf": [
              {
                "type": "string",
                "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
              },
              {
                "$ref": "#/$defs/clientReference"
              }
            ]
          }
        },
        "arguments": {
          "description": "Positional arguments, in order.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/commandArgument"
          }
        },
        "options": {
          "description": "Named options, keyed by the long name without its leading dashes.",
          "type": "object",
          "propertyNames": {
            "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
          },
          "additionalProperties": {
            "$ref": "#/$defs/commandOption"
          }
        },
        "reads": {
          "description": "Files and folders the command reads.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/fileUse"
          }
        },
        "writes": {
          "description": "Files and folders the command writes. A command that writes nothing leaves this out.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/fileUse"
          }
        },
        "standardOutput": {
          "description": "What the command prints on standard output.",
          "$ref": "#/$defs/markdown"
        },
        "standardError": {
          "description": "What the command prints on standard error.",
          "$ref": "#/$defs/markdown"
        },
        "exitCodes": {
          "description": "Every exit status the command can return, keyed by number. Status 0 is required.",
          "type": "object",
          "propertyNames": {
            "pattern": "^(0|[1-9][0-9]?|1[0-9][0-9]|2[0-4][0-9]|25[0-5])$"
          },
          "additionalProperties": {
            "type": "string",
            "minLength": 1
          },
          "required": [
            "0"
          ]
        },
        "remedies": {
          "description": "SpecArch keyword. What the person who ran the command does next after it exits with a status, in their words, keyed by a status exitCodes lists other than 0; the user manual writes it beside that status. Plain text with no reference in it (ADR-165).",
          "type": "object",
          "propertyNames": {
            "pattern": "^(0|[1-9][0-9]?|1[0-9][0-9]|2[0-4][0-9]|25[0-5])$"
          },
          "additionalProperties": {
            "type": "string",
            "minLength": 1
          }
        },
        "guard": {
          "$ref": "#/$defs/guard"
        },
        "algorithm": {
          "description": "SpecArch keyword. The algorithm this command runs, if any.",
          "$ref": "#/$defs/memberName"
        },
        "deprecated": {
          "type": "boolean"
        },
        "enabledBy": {
          "description": "SpecArch keyword. The boolean setting of configuration that switches this on: while the setting is false it is refused as not available. The derived case 'disabled by <setting>' checks it.",
          "$ref": "#/$defs/memberName"
        },
        "satisfies": {
          "$ref": "#/$defs/satisfies"
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        },
        "verified": {
          "$ref": "#/$defs/verified"
        }
      },
      "required": [
        "summary",
        "permission",
        "exitCodes"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "commandArgument": {
      "type": "object",
      "properties": {
        "name": {
          "type": "string",
          "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
        },
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "required": {
          "type": "boolean"
        },
        "repeatable": {
          "description": "The argument takes one or more values; only the last argument may.",
          "type": "boolean"
        },
        "schema": {
          "$ref": "#/$defs/field"
        }
      },
      "required": [
        "name",
        "schema"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "commandOption": {
      "type": "object",
      "properties": {
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "schema": {
          "$ref": "#/$defs/field"
        },
        "required": {
          "type": "boolean"
        }
      },
      "required": [
        "description",
        "schema"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "fileUse": {
      "type": "object",
      "properties": {
        "path": {
          "description": "A path or a pattern; {name} marks a part taken from an argument or option.",
          "type": "string",
          "minLength": 1
        },
        "description": {
          "$ref": "#/$defs/markdown"
        }
      },
      "required": [
        "path",
        "description"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "stackSpecificKey": {
      "description": "Extension keys that belong to one implementation, not to the design: code-generator settings, a language or framework binding, servers, hosts, ports and deployments. They go in a SpecArch Implementation File (*.specarch-implementation.yaml), never in a design file. See 'Design and implementation' in docs/conventions.md.",
      "type": "string",
      "pattern": "^x-(oapi-codegen|ogen|openapi-generator|codegen|protoc|grpc|go|java|kotlin|python|typescript|javascript|rust|swift|dotnet|csharp|php|ruby|framework|router|middleware|cli-library|server|servers|host|port|deploy|deployment|environment)(-|$)"
    },
    "test": {
      "description": "SpecArch keyword. One test scenario. Exactly one subject: operation, command, page, job, process, route, flow, workflow, requirement, or entity, alone for its state machine or with one constraint or transition. In a folder tree it is the content of tests/<name>/test.yaml.",
      "type": "object",
      "properties": {
        "operation": {
          "description": "The operationId under test.",
          "$ref": "#/$defs/memberName"
        },
        "command": {
          "description": "The command under test.",
          "$ref": "#/$defs/commandName"
        },
        "page": {
          "description": "The page under test.",
          "type": "string",
          "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
        },
        "job": {
          "description": "The job the test is about.",
          "$ref": "#/$defs/memberName"
        },
        "process": {
          "description": "The process the test is about (ADR-211).",
          "$ref": "#/$defs/memberName"
        },
        "route": {
          "description": "The fixed route the test is about (ADR-216).",
          "type": "string",
          "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
        },
        "gateway": {
          "description": "The gateway the test is about (ADR-141).",
          "$ref": "#/$defs/memberName"
        },
        "workflow": {
          "description": "The workflow the test is about.",
          "type": "string",
          "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
        },
        "flow": {
          "description": "The flow the test walks.",
          "type": "string",
          "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
        },
        "requirement": {
          "description": "The requirement whose acceptance criteria the test shows met: its cases are 'acceptance 1', 'acceptance 2' and so on, one per criterion, and the test is usually level acceptance.",
          "$ref": "#/$defs/idKey"
        },
        "entity": {
          "description": "The entity under test: alone, its state machine, whose cases are its paths from an initial to a terminal state such as 'open to overdue to returned'; with constraint or transition, that one.",
          "$ref": "#/$defs/typeName"
        },
        "constraint": {
          "description": "With entity: the constraint under test.",
          "type": "string",
          "pattern": "^[a-z][a-z0-9]*(_[a-z0-9]+)*$"
        },
        "transition": {
          "description": "With entity: the transition under test.",
          "type": "object",
          "properties": {
            "from": {
              "type": "string",
              "minLength": 1
            },
            "to": {
              "type": "string",
              "minLength": 1
            }
          },
          "required": [
            "from",
            "to"
          ],
          "additionalProperties": false
        },
        "scenario": {
          "description": "golden for the path that succeeds, red for a path that fails.",
          "type": "string",
          "enum": [
            "golden",
            "red"
          ]
        },
        "level": {
          "description": "system: the test exercises the system through its interfaces as a client would; acceptance: it shows a stakeholder that a requirement is met, so it names one under 'verifies'. Unit and integration tests belong to an implementation file's suites. The levels are those of ISO/IEC/IEEE 29119-1.",
          "type": "string",
          "enum": [
            "system",
            "acceptance"
          ]
        },
        "given": {
          "description": "The state before, in plain words.",
          "type": "string",
          "minLength": 1
        },
        "when": {
          "description": "What happens, in plain words.",
          "type": "string",
          "minLength": 1
        },
        "then": {
          "description": "The outcome, in plain words.",
          "type": "string",
          "minLength": 1
        },
        "fixture": {
          "description": "SpecArch keyword. The state before the test, for a generator: caller, the role making the call or public, as a word or as an object with the role and the caller's properties, and records that exist, by entity name.",
          "type": "object",
          "properties": {
            "caller": {
              "oneOf": [
                {
                  "description": "The role making the call, or public.",
                  "type": "string",
                  "minLength": 1
                },
                {
                  "description": "The role making the call under role, or public, and a value for each property of the caller the test needs, by its name.",
                  "type": "object",
                  "properties": {
                    "role": {
                      "type": "string",
                      "minLength": 1
                    }
                  },
                  "required": [
                    "role"
                  ],
                  "propertyNames": {
                    "anyOf": [
                      {
                        "const": "role"
                      },
                      {
                        "$ref": "#/$defs/memberName"
                      }
                    ]
                  }
                }
              ]
            }
          },
          "propertyNames": {
            "anyOf": [
              {
                "const": "caller"
              },
              {
                "$ref": "#/$defs/typeName"
              },
              {
                "pattern": "^x-"
              }
            ]
          },
          "additionalProperties": {
            "type": "array",
            "items": {
              "type": "object"
            },
            "minItems": 1
          }
        },
        "input": {
          "description": "SpecArch keyword. What the call carries, for a generator: an operation's parameters and body fields by name; a command's arguments and options; a page's route parameters and action, the label of one of its actions; a files route's file, the path of the file under the route's prefix.",
          "type": "object",
          "minProperties": 1
        },
        "expect": {
          "description": "SpecArch keyword. The outcome, for a generator: an operation's status and the body fields that matter; a command's exit and lines of standardOutput; the state after, as records by entity name; and emits, the messages published, or emitsNothing.",
          "type": "object",
          "properties": {
            "status": {
              "description": "One of the operation's response statuses.",
              "type": "integer",
              "minimum": 100,
              "maximum": 599
            },
            "body": {
              "description": "Fields of the entity the response returns, with their values.",
              "type": "object",
              "minProperties": 1
            },
            "exit": {
              "description": "One of the exit codes of the command or the process under test.",
              "type": "integer",
              "minimum": 0,
              "maximum": 255
            },
            "standardOutput": {
              "description": "Lines the command prints, in order.",
              "type": "array",
              "items": {
                "type": "string"
              },
              "minItems": 1
            },
            "state": {
              "$ref": "#/$defs/testRecords"
            },
            "emits": {
              "description": "The messages published, as channel/Message.",
              "type": "array",
              "items": {
                "type": "string",
                "pattern": "^[a-z][a-z0-9]*(\\.[a-z][a-z0-9]*)*/[A-Z][A-Za-z0-9]*$"
              },
              "minItems": 1
            },
            "emitsNothing": {
              "description": "No message is published.",
              "type": "boolean",
              "const": true
            }
          },
          "minProperties": 1,
          "patternProperties": {
            "^x-": {}
          },
          "additionalProperties": false
        },
        "covers": {
          "description": "The derived cases this test covers, written exactly as the validator names them, such as 'missing memberId'.",
          "type": "array",
          "items": {
            "type": "string",
            "minLength": 1
          },
          "minItems": 1,
          "uniqueItems": true
        },
        "notApplicable": {
          "description": "Instead of given, when and then: why the derived cases in covers do not apply to this subject. Only with a written reason.",
          "type": "string",
          "minLength": 1
        },
        "verifies": {
          "$ref": "#/$defs/verifies"
        },
        "proves": {
          "description": "SpecArch keyword. The scenarios this test proves, by ID: the test walks the scenario's main path, or one of its branches. Each must be a scenario of the specification (scenario).",
          "type": "array",
          "items": {
            "type": "string",
            "pattern": "^SC-[0-9]+$"
          },
          "uniqueItems": true
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        },
        "verified": {
          "$ref": "#/$defs/verified"
        }
      },
      "required": [
        "scenario",
        "level"
      ],
      "oneOf": [
        {
          "required": [
            "operation"
          ]
        },
        {
          "required": [
            "command"
          ]
        },
        {
          "required": [
            "page"
          ]
        },
        {
          "required": [
            "job"
          ]
        },
        {
          "required": [
            "process"
          ]
        },
        {
          "required": [
            "route"
          ]
        },
        {
          "required": [
            "gateway"
          ]
        },
        {
          "required": [
            "workflow"
          ]
        },
        {
          "required": [
            "flow"
          ]
        },
        {
          "required": [
            "requirement"
          ]
        },
        {
          "required": [
            "entity"
          ]
        }
      ],
      "allOf": [
        {
          "if": {
            "required": [
              "entity"
            ]
          },
          "then": {
            "not": {
              "required": [
                "constraint",
                "transition"
              ]
            }
          }
        },
        {
          "dependentRequired": {
            "constraint": [
              "entity"
            ],
            "transition": [
              "entity"
            ]
          }
        },
        {
          "if": {
            "required": [
              "notApplicable"
            ]
          },
          "then": {
            "required": [
              "covers"
            ],
            "not": {
              "anyOf": [
                {
                  "required": [
                    "given"
                  ]
                },
                {
                  "required": [
                    "when"
                  ]
                },
                {
                  "required": [
                    "then"
                  ]
                }
              ]
            }
          },
          "else": {
            "required": [
              "given",
              "when",
              "then"
            ]
          }
        }
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "step": {
      "description": "SpecArch keyword. One step of a procedure or a check.",
      "type": "object",
      "properties": {
        "name": {
          "description": "A short name for the step, such as 'Tag the release'.",
          "type": "string",
          "minLength": 1
        },
        "action": {
          "description": "What is done, in plain words. The exact command belongs to the implementation file.",
          "type": "string",
          "minLength": 1
        },
        "check": {
          "description": "How the person running it knows the step worked.",
          "type": "string",
          "minLength": 1
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        }
      },
      "required": [
        "name",
        "action"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "steps": {
      "type": "array",
      "items": {
        "$ref": "#/$defs/step"
      },
      "minItems": 1
    },
    "procedure": {
      "description": "SpecArch keyword. An ordered procedure: a release or a rollback.",
      "type": "object",
      "properties": {
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "steps": {
          "$ref": "#/$defs/steps"
        },
        "satisfies": {
          "$ref": "#/$defs/satisfies"
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        },
        "verified": {
          "$ref": "#/$defs/verified"
        }
      },
      "required": [
        "steps"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "environment": {
      "description": "SpecArch keyword. One environment the system is installed in.",
      "type": "object",
      "properties": {
        "description": {
          "description": "What the environment is for and who uses it.",
          "type": "string",
          "minLength": 1
        },
        "promotesTo": {
          "description": "The environment a release goes to after it has passed here, by key. The last environment leaves it out.",
          "type": "string",
          "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
        },
        "trace": {
          "description": "SpecArch keyword. True when the builds for this environment show the trace to the people who test there: the web UI carries each page's, field's and column's pointer into the specification in its data attributes and draws an overlay with the pointer under the focus, the build's version and digest and a remark to copy as the start of a change request; the server sends the header Specarch-Element on every answer. Left out or false, nothing of the inside of the system reaches a user. On the last environment, the one with no promotesTo, it is a warning (ADR-222).",
          "type": "boolean"
        },
        "runBy": {
          "description": "SpecArch keyword. Who installs and runs the environment. vendor: the team that builds the system. customer: the party that takes the system builds, installs and runs it on hosts of its own, from the handover; the specification then needs handover, release and rollback, and the implementation file's deployment of it needs build, method and infrastructure. Left out, the vendor runs it (ADR-129).",
          "type": "string",
          "enum": [
            "vendor",
            "customer"
          ]
        },
        "satisfies": {
          "$ref": "#/$defs/satisfies"
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        },
        "verified": {
          "$ref": "#/$defs/verified"
        }
      },
      "required": [
        "description"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "handover": {
      "description": "SpecArch keyword. What the customer who runs an environment receives to build, install and run it, and what stays whose responsibility.",
      "type": "object",
      "properties": {
        "description": {
          "description": "The handover in plain words: what is handed over, when, and how the customer takes it.",
          "$ref": "#/$defs/markdown"
        },
        "to": {
          "description": "The stakeholder who receives the handover, by key; a role, never a person.",
          "type": "string",
          "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
        },
        "sourceDelivery": {
          "description": "How the source of a release reaches the customer, such as a tagged release of the repository that the customer imports into a repository of its own.",
          "type": "string",
          "minLength": 1
        },
        "source": {
          "description": "Deprecated: the spelling of sourceDelivery before meta-model 1.0.0, read as sourceDelivery with a meta_model_deprecated warning until 2.0.0; specarch upgrade renames it. A handover gives one of the two, never both.",
          "type": "string",
          "minLength": 1,
          "deprecated": true
        },
        "responsibilities": {
          "description": "What stays whose responsibility once the system is handed over, one plain sentence each.",
          "type": "object",
          "properties": {
            "customer": {
              "description": "What the customer is responsible for: the hosts, their patching, backups, monitoring, and so on.",
              "type": "array",
              "items": {
                "type": "string",
                "minLength": 1
              },
              "minItems": 1
            },
            "vendor": {
              "description": "What the vendor stays responsible for: the source of each release, fixes for reported defects, and so on.",
              "type": "array",
              "items": {
                "type": "string",
                "minLength": 1
              },
              "minItems": 1
            }
          },
          "required": [
            "customer",
            "vendor"
          ],
          "propertyNames": {
            "not": {
              "$ref": "#/$defs/stackSpecificKey"
            }
          },
          "patternProperties": {
            "^x-": {}
          },
          "additionalProperties": false
        },
        "satisfies": {
          "$ref": "#/$defs/satisfies"
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "verified": {
          "$ref": "#/$defs/verified"
        }
      },
      "required": [
        "description",
        "to",
        "responsibilities"
      ],
      "if": {
        "not": {
          "required": [
            "source"
          ]
        }
      },
      "then": {
        "required": [
          "sourceDelivery"
        ]
      },
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "setting": {
      "description": "SpecArch keyword. One run-time setting.",
      "type": "object",
      "properties": {
        "description": {
          "description": "What the setting controls and where its value comes from.",
          "type": "string",
          "minLength": 1
        },
        "secret": {
          "description": "True when the value must never be written in a specification or a document: a password, a key, a token. The validator refuses a default or a deployment value for a secret.",
          "type": "boolean"
        },
        "rotation": {
          "description": "SpecArch keyword. On a secret: the longest time one value is used before it is replaced, after the cryptoperiod of NIST SP 800-57 Part 1, such as P90D. A secret without one is the warning secret_unprotected (ADR-247).",
          "$ref": "#/$defs/duration"
        },
        "schema": {
          "$ref": "#/$defs/field"
        },
        "satisfies": {
          "$ref": "#/$defs/satisfies"
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        },
        "verified": {
          "$ref": "#/$defs/verified"
        }
      },
      "required": [
        "description",
        "secret",
        "schema"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "migration": {
      "description": "SpecArch keyword. One data migration a release carries.",
      "type": "object",
      "properties": {
        "description": {
          "type": "string",
          "minLength": 1
        },
        "steps": {
          "$ref": "#/$defs/steps"
        },
        "rollback": {
          "description": "How the data change is reversed. Left out only when the description says why it cannot be.",
          "$ref": "#/$defs/steps"
        },
        "satisfies": {
          "$ref": "#/$defs/satisfies"
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        },
        "verified": {
          "$ref": "#/$defs/verified"
        }
      },
      "required": [
        "description",
        "steps"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "check": {
      "description": "SpecArch keyword. One commissioning check on the installed system.",
      "type": "object",
      "properties": {
        "kind": {
          "description": "smoke: the installed system starts and answers; end-to-end: a whole use goes through on the real infrastructure; performance: it meets its load and time targets; security: access and exposure are as designed; data: the data it holds or migrated is right.",
          "type": "string",
          "enum": [
            "smoke",
            "end-to-end",
            "performance",
            "security",
            "data"
          ]
        },
        "description": {
          "type": "string",
          "minLength": 1
        },
        "environment": {
          "description": "The environment the check runs in, by key.",
          "type": "string",
          "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
        },
        "steps": {
          "$ref": "#/$defs/steps"
        },
        "verifies": {
          "$ref": "#/$defs/verifies"
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        },
        "verified": {
          "$ref": "#/$defs/verified"
        }
      },
      "required": [
        "kind",
        "description",
        "environment",
        "steps"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "monitor": {
      "description": "SpecArch keyword. One monitor of the live system.",
      "type": "object",
      "properties": {
        "description": {
          "description": "What is measured, in plain words.",
          "type": "string",
          "minLength": 1
        },
        "environment": {
          "description": "The environment the monitor watches, by key.",
          "type": "string",
          "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
        },
        "objective": {
          "description": "What the measurement must stay within, as one verifiable sentence, such as 'nine calls in ten answer within 300 ms over a day'.",
          "type": "string",
          "minLength": 1
        },
        "response": {
          "description": "SpecArch keyword. What the operator does when the objective is missed, as steps with a check for each. The operations guide writes it under the monitor (ADR-160).",
          "$ref": "#/$defs/steps"
        },
        "verifies": {
          "$ref": "#/$defs/verifies"
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        },
        "verified": {
          "$ref": "#/$defs/verified"
        }
      },
      "required": [
        "description",
        "environment",
        "objective"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "signoff": {
      "description": "SpecArch keyword. The acceptance of the installed system.",
      "type": "object",
      "properties": {
        "criteria": {
          "description": "What must be true for the system to be accepted, one plain sentence each.",
          "type": "array",
          "items": {
            "type": "string",
            "minLength": 1
          },
          "minItems": 1
        },
        "signers": {
          "description": "The roles that sign the acceptance, never people's names.",
          "type": "array",
          "items": {
            "type": "object",
            "properties": {
              "role": {
                "type": "string",
                "minLength": 1
              },
              "description": {
                "$ref": "#/$defs/markdown"
              }
            },
            "required": [
              "role"
            ],
            "propertyNames": {
              "not": {
                "$ref": "#/$defs/stackSpecificKey"
              }
            },
            "patternProperties": {
              "^x-": {}
            },
            "additionalProperties": false
          },
          "minItems": 1
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        },
        "verified": {
          "$ref": "#/$defs/verified"
        }
      },
      "required": [
        "criteria",
        "signers"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "testRecords": {
      "description": "SpecArch keyword. Records by entity name: each a list of records, each naming the fields that matter with values of the field's type.",
      "type": "object",
      "propertyNames": {
        "$ref": "#/$defs/typeName"
      },
      "additionalProperties": {
        "type": "array",
        "items": {
          "type": "object"
        },
        "minItems": 1
      },
      "minProperties": 1
    },
    "listOf": {
      "description": "SpecArch keyword. The operation answers a page of an entity's records, or of a view's rows: which fields a free-text search covers, which may be filtered and sorted by, and the page size. A client must know the lists, and a request outside them is refused, never ignored. The parameter names and the answer's envelope are the paginated-list idiom.",
      "type": "object",
      "properties": {
        "entity": {
          "description": "The entity listed.",
          "$ref": "#/$defs/typeName"
        },
        "view": {
          "description": "The view listed, in place of an entity; the whitelists then name the view's fields.",
          "$ref": "#/$defs/typeName"
        },
        "searchable": {
          "type": "array",
          "items": {
            "$ref": "#/$defs/memberName"
          },
          "minItems": 1,
          "uniqueItems": true,
          "description": "The fields a free-text search matches."
        },
        "filterable": {
          "type": "array",
          "items": {
            "$ref": "#/$defs/memberName"
          },
          "minItems": 1,
          "uniqueItems": true,
          "description": "The fields a filter may name."
        },
        "sortable": {
          "type": "array",
          "items": {
            "$ref": "#/$defs/memberName"
          },
          "minItems": 1,
          "uniqueItems": true,
          "description": "The fields the list may be sorted by."
        },
        "pageSize": {
          "description": "How many records a page holds.",
          "type": "object",
          "properties": {
            "default": {
              "type": "integer",
              "minimum": 1,
              "maximum": 2147483647
            },
            "maximum": {
              "description": "The largest page a request may ask for; above it the request is refused.",
              "type": "integer",
              "minimum": 1,
              "maximum": 2147483647
            }
          },
          "required": [
            "maximum"
          ],
          "additionalProperties": false
        }
      },
      "required": [
        "pageSize"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false,
      "oneOf": [
        {
          "required": [
            "entity"
          ]
        },
        {
          "required": [
            "view"
          ]
        }
      ]
    },
    "limits": {
      "description": "SpecArch keyword. Limits a client must keep to, and the largest answer it must be ready for: the largest request body, the largest response body of a download stream, and how many requests are taken in a time. The runtime side is the rate-limit idiom.",
      "type": "object",
      "properties": {
        "maxRequestBytes": {
          "description": "The largest request body, in bytes; a larger one is refused.",
          "type": "integer",
          "minimum": 1,
          "maximum": 9007199254740991
        },
        "maxResponseBytes": {
          "description": "The largest response body, in bytes, of an operation that streams a download; the system answers no larger file, and a client need be ready for no more. Only beside stream: {direction: download}.",
          "type": "integer",
          "minimum": 1,
          "maximum": 9007199254740991
        },
        "rate": {
          "$ref": "#/$defs/rate"
        }
      },
      "minProperties": 1,
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "rate": {
      "description": "How many requests one caller may make in a time, and how many at once above that.",
      "type": "object",
      "properties": {
        "requests": {
          "type": "integer",
          "minimum": 1,
          "maximum": 2147483647
        },
        "per": {
          "$ref": "#/$defs/duration"
        },
        "burst": {
          "type": "integer",
          "minimum": 1,
          "maximum": 2147483647
        }
      },
      "required": [
        "requests",
        "per"
      ],
      "additionalProperties": false
    },
    "problemType": {
      "description": "SpecArch keyword. One kind of problem an operation answers with, in the shape of RFC 9457, Problem Details for HTTP APIs: its HTTP status, a short title that does not change between occurrences, and the condition under which it is answered.",
      "type": "object",
      "properties": {
        "status": {
          "type": "integer",
          "minimum": 400,
          "maximum": 599
        },
        "title": {
          "type": "string",
          "minLength": 1
        },
        "condition": {
          "$ref": "#/$defs/markdown"
        },
        "remedy": {
          "description": "SpecArch keyword. What the person who meets the problem does next, in their words, such as 'ask the member to return a copy first'. The user manual writes it beside the message each page shows for the problem (ADR-160).",
          "$ref": "#/$defs/markdown"
        },
        "type": {
          "description": "The problem type's URI, when it is not derived from the name.",
          "type": "string",
          "minLength": 1
        },
        "satisfies": {
          "$ref": "#/$defs/satisfies"
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        },
        "verified": {
          "$ref": "#/$defs/verified"
        }
      },
      "required": [
        "status",
        "title",
        "condition"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "middleware": {
      "description": "SpecArch keyword. One step a request passes before an operation's handler runs: what it checks or does, and the refusals it answers when the check fails, each with its status and the problem type it names.",
      "type": "object",
      "properties": {
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "refusals": {
          "description": "The answers the step gives in place of the handler's, in the order it checks.",
          "type": "array",
          "items": {
            "type": "object",
            "properties": {
              "status": {
                "type": "integer",
                "minimum": 400,
                "maximum": 599
              },
              "problem": {
                "description": "The problem type under errors that the refusal names.",
                "type": "string",
                "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
              },
              "condition": {
                "$ref": "#/$defs/markdown"
              }
            },
            "required": [
              "status"
            ],
            "additionalProperties": false
          },
          "minItems": 1
        },
        "satisfies": {
          "$ref": "#/$defs/satisfies"
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        },
        "verified": {
          "$ref": "#/$defs/verified"
        }
      },
      "required": [
        "description"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "handshake": {
      "description": "SpecArch keyword. One key exchange between a client and the system, after which the client's requests and the system's answers on the operations that name it travel in an envelope: encrypted with the cipher under a key both derive by the key agreement, and signed by each side's signature key, so that neither a proxy nor the transport sees or alters a body. What a client must do is what this declares; the bytes on the wire belong to the stack.",
      "type": "object",
      "properties": {
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "keyAgreement": {
          "description": "The key agreement both sides run, by its name in RFC 7748: x25519 or x448. Each side sends its public key, and both derive the same shared secret.",
          "type": "string",
          "enum": [
            "x25519",
            "x448"
          ]
        },
        "signature": {
          "description": "The signature each side puts on the envelope it sends, by its name in RFC 8032: ed25519 or ed448. The public key travels with the key agreement's, so the receiver verifies who sealed the envelope.",
          "type": "string",
          "enum": [
            "ed25519",
            "ed448"
          ]
        },
        "cipher": {
          "description": "The cipher the envelope is encrypted with, under the key the key agreement gives, by its OpenSSL name: aes-256-cbc, aes-256-gcm or chacha20-poly1305.",
          "type": "string",
          "enum": [
            "aes-256-cbc",
            "aes-256-gcm",
            "chacha20-poly1305"
          ]
        },
        "establishedBy": {
          "description": "The operationId of the operation a client calls to perform the exchange: it sends its public keys in the request and receives the system's, with an index that names the handshake in every envelope after. That operation travels in no envelope itself.",
          "$ref": "#/$defs/memberName"
        },
        "lifetime": {
          "description": "How long a handshake is accepted after it is established; an envelope under one older than this is refused and the client establishes a new one. Left out, a handshake does not expire by time.",
          "$ref": "#/$defs/duration"
        },
        "uses": {
          "description": "How many envelopes one handshake carries before the client must establish a new one: 1 for a handshake used once, as a pre-key is. Left out, a handshake carries any number within its lifetime.",
          "type": "integer",
          "minimum": 1,
          "maximum": 2147483647
        },
        "satisfies": {
          "$ref": "#/$defs/satisfies"
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        },
        "verified": {
          "$ref": "#/$defs/verified"
        }
      },
      "required": [
        "description",
        "keyAgreement",
        "signature",
        "cipher",
        "establishedBy"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "job": {
      "description": "SpecArch keyword. Work the system does on its own: on a schedule, at an interval, or for each message it consumes. It acts as a role, reads and writes entities, may call dependencies and publish messages, and retries a failed item a bounded number of times.",
      "type": "object",
      "properties": {
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "trigger": {
          "description": "What starts the job: exactly one of schedule, a cron expression of five fields in UTC; every, a duration between runs; consumes, the channel/Message it handles one at a time.",
          "type": "object",
          "properties": {
            "schedule": {
              "type": "string",
              "pattern": "^\\S+( \\S+){4}$"
            },
            "every": {
              "$ref": "#/$defs/duration"
            },
            "consumes": {
              "type": "string",
              "pattern": "^[a-z][a-z0-9]*(\\.[a-z][a-z0-9]*)*/[A-Z][A-Za-z0-9]*$"
            }
          },
          "minProperties": 1,
          "maxProperties": 1,
          "additionalProperties": false
        },
        "role": {
          "description": "The role the job acts as; its permissions are what the job may do.",
          "$ref": "#/$defs/roleName"
        },
        "reads": {
          "description": "The entities the job reads.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/typeName"
          },
          "uniqueItems": true
        },
        "writes": {
          "description": "The entities the job writes.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/typeName"
          },
          "uniqueItems": true
        },
        "calls": {
          "description": "The dependencies the job calls. An entry may name one operation of a dependency that is another specification, as customerRegistry#/paths/~1customers/get.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/callRef"
          },
          "uniqueItems": true
        },
        "emits": {
          "description": "The messages the job publishes, as channel/Message.",
          "type": "array",
          "items": {
            "type": "string",
            "pattern": "^[a-z][a-z0-9]*(\\.[a-z][a-z0-9]*)*/[A-Z][A-Za-z0-9]*$"
          },
          "uniqueItems": true
        },
        "retries": {
          "description": "How often a failed item is tried again, and what becomes of it after the last try: deadLetter keeps it apart for a person, as the job's deadLetter says, discard drops it.",
          "type": "object",
          "properties": {
            "limit": {
              "type": "integer",
              "minimum": 1,
              "maximum": 1000
            },
            "then": {
              "type": "string",
              "enum": [
                "deadLetter",
                "discard"
              ]
            }
          },
          "required": [
            "limit",
            "then"
          ],
          "additionalProperties": false
        },
        "deadLetter": {
          "description": "SpecArch keyword. What becomes of an item the job keeps apart after its last try, when retries says deadLetter: the role whose people handle it, where it is kept and how to look at it, and the steps to try it again or discard it, each with a check. The operations guide writes it under the job (ADR-166).",
          "type": "object",
          "properties": {
            "role": {
              "description": "The role whose people look at a kept item and try it again or discard it.",
              "$ref": "#/$defs/roleName"
            },
            "description": {
              "description": "Where a kept item is, what is kept with it, such as the error of its last try, and how a person finds it, in the design's words; the store a stack uses is the implementation's.",
              "$ref": "#/$defs/markdown"
            },
            "steps": {
              "description": "What the person does with a kept item, in order, each with a check: look at it, then try it again or discard it.",
              "$ref": "#/$defs/steps"
            }
          },
          "required": [
            "role",
            "description",
            "steps"
          ],
          "additionalProperties": false
        },
        "satisfies": {
          "$ref": "#/$defs/satisfies"
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        },
        "verified": {
          "$ref": "#/$defs/verified"
        }
      },
      "required": [
        "description",
        "trigger",
        "role"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "process": {
      "description": "SpecArch keyword. One long-running process a service manager starts and watches (ADR-211). It names no permission and acts as no role; what it does is the jobs it runs, which keep their roles.",
      "type": "object",
      "properties": {
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "runs": {
          "description": "How the process runs. always: started when the host starts and kept running until it is stopped. scheduled: started by the service manager at a time, and exits when its run is done; the time is the trigger of each job it runs, or, when it runs none, its own schedule or every. onDemand: started by a person or another program, as the description says, and exits when its work is done.",
          "type": "string",
          "enum": [
            "always",
            "scheduled",
            "onDemand"
          ]
        },
        "schedule": {
          "description": "On a scheduled process that runs no job only, instead of every: when it is started, a cron expression of five fields in UTC, as a job's trigger. A scheduled process that runs jobs is started at each job's schedule or every, so when it runs is said once.",
          "type": "string",
          "pattern": "^\\S+( \\S+){4}$"
        },
        "every": {
          "description": "On a scheduled process that runs no job only, instead of schedule: the time from one start to the next.",
          "$ref": "#/$defs/duration"
        },
        "jobs": {
          "description": "The jobs the process runs, by name under jobs. Each keeps its trigger and its role; a job is run by one process. Under a scheduled process each job's schedule or every is when the process is started for it, so the process writes none of its own, and a job that consumes messages needs a process that runs always.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/memberName"
          },
          "uniqueItems": true
        },
        "configuration": {
          "description": "The settings the process reads when it starts, by name under configuration; a setting marked secret is a secret it reads.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/memberName"
          },
          "uniqueItems": true
        },
        "signals": {
          "description": "The POSIX signals the process honours, keyed by name, each with what it does on receiving it and, when it stops, within what time. A signal not listed has its default action. How a stack catches a signal is the implementation's.",
          "type": "object",
          "propertyNames": {
            "enum": [
              "SIGTERM",
              "SIGINT",
              "SIGHUP",
              "SIGQUIT",
              "SIGUSR1",
              "SIGUSR2"
            ]
          },
          "additionalProperties": {
            "type": "object",
            "properties": {
              "description": {
                "description": "What the process does on receiving the signal, such as 'finishes the current item, then exits 0'.",
                "$ref": "#/$defs/markdown"
              },
              "within": {
                "description": "The time within which the process has done it; for the stop signal, the time after which the service manager kills it.",
                "$ref": "#/$defs/duration"
              }
            },
            "required": [
              "description"
            ],
            "patternProperties": {
              "^x-": {}
            },
            "additionalProperties": false
          }
        },
        "exitCodes": {
          "description": "Every exit status the process can end with, keyed by number, as a command's. Status 0 is required: the process ended as asked, such as after SIGTERM, or a scheduled run that did its work.",
          "type": "object",
          "propertyNames": {
            "pattern": "^(0|[1-9][0-9]?|1[0-9][0-9]|2[0-4][0-9]|25[0-5])$"
          },
          "additionalProperties": {
            "type": "string",
            "minLength": 1
          },
          "required": [
            "0"
          ]
        },
        "restart": {
          "description": "When the service manager starts the process again after it ends, after systemd's Restart=, RestartSec=, StartLimitBurst= within StartLimitIntervalSec= and RestartPreventExitStatus=.",
          "type": "object",
          "properties": {
            "when": {
              "description": "always: whenever it ends, whatever its status; onFailure: when it ends with a status other than 0 or is killed by a signal; never: it stays ended.",
              "type": "string",
              "enum": [
                "always",
                "onFailure",
                "never"
              ]
            },
            "delay": {
              "description": "The time the service manager waits before it starts the process again.",
              "$ref": "#/$defs/duration"
            },
            "limit": {
              "description": "When the service manager gives up: started more than times within the duration, it is not started again until a person starts it. Required unless when is never: a manager's own default differs from one manager to the next.",
              "type": "object",
              "properties": {
                "times": {
                  "type": "integer",
                  "minimum": 1,
                  "maximum": 1000
                },
                "within": {
                  "$ref": "#/$defs/duration"
                }
              },
              "required": [
                "times",
                "within"
              ],
              "additionalProperties": false
            },
            "exceptExitCodes": {
              "description": "The exit statuses on which the process is never started again, each one of its exitCodes, such as the status for a wrong setting, which a restart cannot mend.",
              "type": "array",
              "items": {
                "type": "string",
                "pattern": "^(0|[1-9][0-9]?|1[0-9][0-9]|2[0-4][0-9]|25[0-5])$"
              },
              "uniqueItems": true
            }
          },
          "required": [
            "when"
          ],
          "additionalProperties": false
        },
        "health": {
          "description": "What healthy means for the process, in plain words, and how often it is looked at; the probe a stack uses is the implementation's.",
          "type": "object",
          "properties": {
            "description": {
              "$ref": "#/$defs/markdown"
            },
            "every": {
              "$ref": "#/$defs/duration"
            }
          },
          "required": [
            "description"
          ],
          "additionalProperties": false
        },
        "monitors": {
          "description": "The monitors under monitors, in the operation stage, that watch the process; where their alert goes is the implementation's.",
          "type": "array",
          "items": {
            "type": "string",
            "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
          },
          "uniqueItems": true
        },
        "satisfies": {
          "$ref": "#/$defs/satisfies"
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        },
        "verified": {
          "$ref": "#/$defs/verified"
        }
      },
      "required": [
        "description",
        "runs"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "gateway": {
      "description": "SpecArch keyword. One gateway: the token it verifies before it reads anything else, the claim whose value selects the service, the table of forwards from a value to a dependency, the dependencies it calls besides, the middlewares it runs first and the refusals it answers in place of the forwarded service (ADR-141).",
      "type": "object",
      "properties": {
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "token": {
          "description": "SpecArch keyword. The token the gateway verifies, by its key under tokens, with the meaning an operation's token has: its format, its signature algorithm and its claims are the token's own (ADR-097). When the claim is aud, the forwards are the token's fixed audience, so its aud declares no const or enum, it is not the default, and no operation names it (ADR-141).",
          "$ref": "#/$defs/memberName"
        },
        "claim": {
          "description": "RFC 7519 keyword. The name of the claim, one the token declares under claims, whose value selects the service; it is read from the verified token only. A claim whose value is a list, as aud may be, selects a service when exactly one of its values is a forward's.",
          "type": "string",
          "pattern": "^[a-z][A-Za-z0-9_]*$"
        },
        "forwards": {
          "description": "SpecArch keyword. The table of services, one row per value: value, the claim's value, and dependency, the key under dependencies of the service a request with that value is forwarded to, of kind system or identityProvider. Each value appears once. The dependency's timeout is how long the gateway waits for the service; where the service is in an environment is a server of the implementation file's deployment (ADR-136).",
          "type": "array",
          "items": {
            "type": "object",
            "properties": {
              "value": {
                "description": "RFC 7519 keyword. The claim's value, for aud an absolute URI naming the service (RFC 8707, section 2).",
                "type": "string",
                "minLength": 1
              },
              "dependency": {
                "description": "SpecArch keyword. The dependency the request is forwarded to, by its key under dependencies.",
                "$ref": "#/$defs/memberName"
              }
            },
            "required": [
              "value",
              "dependency"
            ],
            "additionalProperties": false
          }
        },
        "calls": {
          "description": "SpecArch keyword. The dependencies the gateway calls besides the ones it forwards to, as an operation's calls: the identity provider whose keys it fetches among them. A forward's dependency is not listed here too.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/callRef"
          },
          "uniqueItems": true
        },
        "middlewares": {
          "description": "SpecArch keyword. The middlewares the gateway runs before its own steps, in the order they run, by their names under middlewares; an empty list says it runs none.",
          "type": "array",
          "items": {
            "type": "string",
            "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
          }
        },
        "refusals": {
          "description": "SpecArch keyword. What the gateway answers itself, in place of the forwarded service's answer, in a middleware's form: a status, the problem type under errors and the condition.",
          "type": "array",
          "items": {
            "type": "object",
            "properties": {
              "status": {
                "type": "integer",
                "minimum": 400,
                "maximum": 599
              },
              "problem": {
                "description": "The problem type under errors that the refusal names.",
                "type": "string",
                "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
              },
              "condition": {
                "$ref": "#/$defs/markdown"
              }
            },
            "required": [
              "status"
            ],
            "additionalProperties": false
          },
          "minItems": 1
        },
        "satisfies": {
          "$ref": "#/$defs/satisfies"
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        },
        "verified": {
          "$ref": "#/$defs/verified"
        }
      },
      "required": [
        "description",
        "token",
        "claim",
        "forwards"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "menuItem": {
      "description": "SpecArch keyword. One entry of a menu: a leaf that opens a page, or a group of entries.",
      "type": "object",
      "properties": {
        "title": {
          "type": "string",
          "minLength": 1
        },
        "page": {
          "description": "The page the entry opens; it is shown to who may open the page.",
          "type": "string",
          "minLength": 1
        },
        "items": {
          "type": "object",
          "propertyNames": {
            "$ref": "#/$defs/memberName"
          },
          "additionalProperties": {
            "$ref": "#/$defs/nestedMenuItem"
          },
          "minProperties": 1
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "verified": {
          "$ref": "#/$defs/verified"
        }
      },
      "required": [
        "title"
      ],
      "oneOf": [
        {
          "required": [
            "page"
          ]
        },
        {
          "required": [
            "items"
          ]
        }
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "nestedMenuItem": {
      "description": "SpecArch keyword. One entry inside a menu's group: a leaf that opens a page, or a group of entries. The menu's own verified covers it.",
      "type": "object",
      "properties": {
        "title": {
          "type": "string",
          "minLength": 1
        },
        "page": {
          "description": "The page the entry opens; it is shown to who may open the page.",
          "type": "string",
          "minLength": 1
        },
        "items": {
          "type": "object",
          "propertyNames": {
            "$ref": "#/$defs/memberName"
          },
          "additionalProperties": {
            "$ref": "#/$defs/nestedMenuItem"
          },
          "minProperties": 1
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        }
      },
      "required": [
        "title"
      ],
      "oneOf": [
        {
          "required": [
            "page"
          ]
        },
        {
          "required": [
            "items"
          ]
        }
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "valueObject": {
      "description": "An object schema with no key: JSON Schema's properties and required, and nothing that only a stored record has (a primary key, relations, constraints, states).",
      "type": "object",
      "properties": {
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "type": {
          "type": "string",
          "const": "object"
        },
        "properties": {
          "description": "JSON Schema keyword. The schema's fields.",
          "type": "object",
          "propertyNames": {
            "$ref": "#/$defs/memberName"
          },
          "additionalProperties": {
            "$ref": "#/$defs/field"
          },
          "minProperties": 1
        },
        "required": {
          "type": "array",
          "items": {
            "$ref": "#/$defs/memberName"
          },
          "uniqueItems": true
        },
        "satisfies": {
          "$ref": "#/$defs/satisfies"
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        },
        "verified": {
          "$ref": "#/$defs/verified"
        }
      },
      "required": [
        "type",
        "properties"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "view": {
      "description": "SpecArch keyword. A read model: the entity it reads from, whose every field it carries, and the properties it adds. It may be the item of a response and, when it carries no rows, the subject of a list; never the body of a request.",
      "type": "object",
      "properties": {
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "from": {
          "description": "The entity the view reads from; the view holds one row per record of it.",
          "$ref": "#/$defs/typeName"
        },
        "properties": {
          "description": "The fields the view adds, keyed by camelCase name; none may repeat a field of the entity.",
          "type": "object",
          "propertyNames": {
            "$ref": "#/$defs/memberName"
          },
          "additionalProperties": {
            "$ref": "#/$defs/viewProperty"
          },
          "minProperties": 1
        },
        "satisfies": {
          "$ref": "#/$defs/satisfies"
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        },
        "verified": {
          "$ref": "#/$defs/verified"
        }
      },
      "required": [
        "from",
        "properties"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "viewProperty": {
      "description": "A field a view adds: exactly one of path, relations separated by dots that each lead to one record and end in a field of the last; count, a relation of the entity that leads to many records; or rows, a one-to-many relation of the entity whose records the view carries. A path has its field's type and is null when a relation has no record; a count is a 64-bit integer and leaves out softly deleted records; rows are a list of the relation's target, softly deleted records left out, and empty when it has none.",
      "type": "object",
      "properties": {
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "path": {
          "type": "string",
          "pattern": "^[a-z][A-Za-z0-9]*(\\.[a-z][A-Za-z0-9]*)+$"
        },
        "count": {
          "$ref": "#/$defs/memberName"
        },
        "rows": {
          "$ref": "#/$defs/memberName"
        }
      },
      "oneOf": [
        {
          "required": [
            "path"
          ]
        },
        {
          "required": [
            "count"
          ]
        },
        {
          "required": [
            "rows"
          ]
        }
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "caller": {
      "description": "SpecArch keyword. The one caller record of a specification.",
      "type": "object",
      "properties": {
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "properties": {
          "description": "JSON Schema keyword. The caller's properties, keyed by camelCase name, each typed as a field; a property the caller may lack, such as a member identifier a staff member has none of, allows null, and a comparison with it is false when it is null.",
          "type": "object",
          "propertyNames": {
            "$ref": "#/$defs/memberName"
          },
          "additionalProperties": {
            "$ref": "#/$defs/field"
          },
          "minProperties": 1
        },
        "satisfies": {
          "$ref": "#/$defs/satisfies"
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        },
        "verified": {
          "$ref": "#/$defs/verified"
        }
      },
      "required": [
        "description",
        "properties"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "tenant": {
      "description": "SpecArch keyword. The one tenant scope of a specification.",
      "type": "object",
      "properties": {
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "property": {
          "description": "SpecArch keyword. The caller's property that names the caller's tenant, such as organisationId.",
          "$ref": "#/$defs/memberName"
        },
        "key": {
          "description": "SpecArch keyword. The field every tenant-owned entity carries, compared with the caller's property; an entity with a field of this name is a tenant's.",
          "$ref": "#/$defs/memberName"
        },
        "shared": {
          "description": "SpecArch keyword. The entities every tenant reads whole, such as a list of countries; each carries no field named key.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/typeName"
          },
          "uniqueItems": true
        },
        "satisfies": {
          "$ref": "#/$defs/satisfies"
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "verified": {
          "$ref": "#/$defs/verified"
        }
      },
      "required": [
        "property",
        "key"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "clientName": {
      "description": "kebab-case software_id of a client; people, nobody and public are reserved.",
      "type": "string",
      "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
    },
    "proof": {
      "description": "SpecArch keyword. How a client proves its identity on each request: signedRequest, a signature over named parts of the request after RFC 9421 with the algorithm the two sides agree on and the components it covers; mutualTls, the client certificate of RFC 8705; token, a token format declared under tokens; spiffe, an X.509 or JWT SVID carrying the SPIFFE ID; or wimse, the Workload Identity Token of the WIMSE drafts. A service in a chain presents a workload identity: mutualTls, spiffe or wimse. The key itself is a secret and is never in a specification.",
      "type": "object",
      "properties": {
        "kind": {
          "type": "string",
          "enum": [
            "signedRequest",
            "mutualTls",
            "token",
            "spiffe",
            "wimse"
          ]
        },
        "algorithm": {
          "description": "For signedRequest: an algorithm RFC 9421 registers, such as hmac-sha256, ecdsa-p256-sha256 or ed25519; design, not stack, because the client cannot sign without knowing it.",
          "type": "string",
          "minLength": 1
        },
        "covers": {
          "description": "For signedRequest: the covered components, as RFC 9421 names them: @method, @path and the other derived components, or a header field by its name in lower case, such as content-digest or date.",
          "type": "array",
          "items": {
            "type": "string",
            "minLength": 1
          },
          "uniqueItems": true
        },
        "token": {
          "description": "For a token proof: the token format the client presents, a name under tokens; never a transaction token, since a workload must not authenticate itself with one (the draft, section 13.12).",
          "$ref": "#/$defs/memberName"
        }
      },
      "required": [
        "kind"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "client": {
      "description": "SpecArch keyword. One client: its kind, the versions it is admitted at, the roles it holds and its proof.",
      "type": "object",
      "properties": {
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "kind": {
          "description": "application, where a person signs in, or service, a program that calls on its own account or carries a person's call. Neither word is a role: what a client may do is its roles' permissions.",
          "type": "string",
          "minLength": 1
        },
        "softwareVersion": {
          "description": "SpecArch keyword. The versions the client is admitted at: a lower bound included and an upper bound excluded, each a Semantic Versioning 2.0.0 version, written \">=1.2.0 <2.0.0\". Checked once, at the edge, against the softwareVersion claim of the token the issuer fills from the registration; a specification whose tokens declare no such claim is refused (software_version). A refusal is 403 with the problem the design declares, never 426 (ADR-106).",
          "type": "string",
          "minLength": 1
        },
        "softwareStatement": {
          "description": "SpecArch keyword. True when the version is the publisher's, asserted in the signed software statement of RFC 7591, section 2.3, that the issuer verified at registration, so that the version check is a security check; false or left out, the version is self-asserted (section 5) and the check is a compatibility check, which is what a browser or a phone can offer.",
          "type": "boolean"
        },
        "roles": {
          "description": "The roles the client holds when it calls on its own account; a client with roles must have a proof. A service with neither only carries a person's call.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/roleName"
          },
          "minItems": 1,
          "uniqueItems": true
        },
        "proof": {
          "$ref": "#/$defs/proof"
        },
        "satisfies": {
          "$ref": "#/$defs/satisfies"
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        },
        "verified": {
          "$ref": "#/$defs/verified"
        }
      },
      "required": [
        "description",
        "kind"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "securityEvents": {
      "type": "object",
      "properties": {
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "store": {
          "description": "The dependency every module writes its security events to, append-only.",
          "$ref": "#/$defs/memberName"
        },
        "alarm": {
          "description": "The dependency that is the alarm channel.",
          "$ref": "#/$defs/memberName"
        },
        "satisfies": {
          "$ref": "#/$defs/satisfies"
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        },
        "verified": {
          "$ref": "#/$defs/verified"
        }
      },
      "required": [
        "store",
        "alarm"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "claim": {
      "description": "JSON Schema keywords of one claim, as a field has them; a registered claim of the JSON Web Token Claims registry is written as the registry names it, carries the registry's type and is not retyped.",
      "type": "object",
      "properties": {
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "type": {
          "oneOf": [
            {
              "type": "string",
              "enum": [
                "string",
                "integer",
                "number",
                "boolean",
                "array",
                "object"
              ]
            },
            {
              "description": "A type that also allows null, written as JSON Schema does: [string, 'null'].",
              "type": "array",
              "items": {
                "type": "string",
                "enum": [
                  "string",
                  "integer",
                  "number",
                  "boolean",
                  "array",
                  "object",
                  "null"
                ]
              },
              "minItems": 2,
              "maxItems": 2,
              "uniqueItems": true,
              "contains": {
                "const": "null"
              }
            }
          ]
        },
        "format": {
          "description": "The concrete type of the value, where the JSON type alone would leave it open. type says how the value is carried in JSON; format says what it is. An integer needs int32, int64 or uint64; a number needs double; a decimal is a string with format decimal, precision and scale; an int64 or uint64 that can exceed 2^53 is carried as a string with format int64 or uint64. See 'Types' in docs/conventions.md.",
          "type": "string",
          "enum": [
            "int32",
            "int64",
            "uint64",
            "double",
            "decimal",
            "date",
            "date-time",
            "time",
            "duration",
            "email",
            "uuid",
            "uri",
            "hostname",
            "ipv4",
            "ipv6",
            "byte",
            "binary",
            "password"
          ]
        },
        "const": {},
        "enum": {
          "type": "array",
          "minItems": 1,
          "uniqueItems": true
        },
        "maxLength": {
          "type": "integer",
          "minimum": 1
        },
        "pattern": {
          "type": "string"
        },
        "properties": {
          "description": "For an object claim such as tctx: its members, each a claim.",
          "type": "object",
          "additionalProperties": {
            "$ref": "#/$defs/claim"
          }
        },
        "items": {
          "$ref": "#/$defs/claim"
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        }
      },
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "tokenCheck": {
      "type": "object",
      "properties": {
        "expression": {
          "description": "A bool expression over the token's claims, in the subset of docs/conventions.md, checked wherever the token is accepted.",
          "type": "string",
          "minLength": 1
        },
        "message": {
          "description": "What the refusal says.",
          "type": "string",
          "minLength": 1
        }
      },
      "required": [
        "expression",
        "message"
      ],
      "additionalProperties": false
    },
    "token": {
      "description": "SpecArch keyword. One token format.",
      "type": "object",
      "properties": {
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "format": {
          "description": "jwt (RFC 7519) or opaque, a reference the service looks up.",
          "type": "string",
          "enum": [
            "jwt",
            "opaque"
          ]
        },
        "tokenType": {
          "description": "SpecArch keyword. access_token, the default, or txn_token, the suffix of the OAuth token type identifier of a transaction token, which is a JWT carried in the Txn-Token header and never in Authorization, declares the draft's claims txn, sub, scope and req_wl, and has no aud, since its audience is the trust domain (ADR-111).",
          "type": "string",
          "enum": [
            "access_token",
            "txn_token"
          ]
        },
        "lifetime": {
          "description": "How long one is valid.",
          "$ref": "#/$defs/duration"
        },
        "signature": {
          "description": "For a JWT: an algorithm of RFC 7518 or RFC 8037, such as ES256, RS256, EdDSA or HS256; none is refused, as RFC 8725 says a verifier must refuse it. Design, because the verifier is often another service.",
          "type": "string",
          "minLength": 1
        },
        "claims": {
          "description": "JSON Schema properties, camelCase like every property and on the wire as info.wireNames says, except the registered claims (iss, sub, aud, exp, nbf, iat, jti; act, scope, client_id, may_act; cnf; txn, events, toe; auth_time, acr, amr, azp; and the Transaction Tokens draft's req_wl, rctx and tctx), written as the registry names them and carrying its types. aud with const or enum fixes the audience an access token is accepted for. A claim fills the caller's property of the same name.",
          "type": "object",
          "propertyNames": {
            "type": "string",
            "pattern": "^[a-z][A-Za-z0-9_]*$"
          },
          "additionalProperties": {
            "$ref": "#/$defs/claim"
          },
          "minProperties": 1
        },
        "checks": {
          "description": "SpecArch keyword. Rules over the claims, each a derived red case wherever the token is accepted.",
          "type": "object",
          "propertyNames": {
            "$ref": "#/$defs/roleName"
          },
          "additionalProperties": {
            "$ref": "#/$defs/tokenCheck"
          },
          "minProperties": 1
        },
        "default": {
          "description": "SpecArch keyword. True on the one token every operation accepts unless it names another with token.",
          "type": "boolean"
        },
        "satisfies": {
          "$ref": "#/$defs/satisfies"
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        },
        "verified": {
          "$ref": "#/$defs/verified"
        }
      },
      "required": [
        "description",
        "format",
        "lifetime"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "permissionReference": {
      "description": "SpecArch keyword. A permission of another module, the one whose service enforces it: <dependency>#/permissions/<name>, through a dependency that names that module's specification (ADR-107).",
      "type": "string",
      "pattern": "^[a-z][A-Za-z0-9]*#/permissions/[a-z][a-z0-9]*(\\.[a-z][a-z0-9]*)*$"
    },
    "clientReference": {
      "description": "SpecArch keyword. A client of the identity module: <dependency>#/clients/<software_id>, through a dependency that names the identity module's specification (ADR-107).",
      "type": "string",
      "pattern": "^[a-z][A-Za-z0-9]*#/clients/[a-z][a-z0-9]*(-[a-z0-9]+)*$"
    }
  }
}
"""#

let earlierDesignSchemaJSON = #"""
{
  "$schema": "https://json-schema.org/draft/2020-12/schema",
  "$id": "https://raw.githubusercontent.com/SpecArch/specarch/main/schema/specarch-design-0.3.schema.json",
  "title": "SpecArch specification, meta-model 0.3",
  "description": "A SpecArch specification describes one system through its whole life cycle: the sources it rests on, the requirements (stakeholders, needs, requirements, glossary, assumptions, constraints), the design (enums, entities, permissions, roles, caller, tenant, clients, tokens, securityEvents, session, signIn, endpoints, commands, channels, dependencies, pages, algorithms, decisions), the tests, the deployment (environments, configuration, release, rollback, migrations) and the commissioning (checks, sign-off). On disk it is a folder whose root file is specarch.yaml; each stage listed under 'stages' lives in a folder of that name, and a stage not listed may be written inside specarch.yaml itself. The validator merges the tree into one document that this schema describes. Field keywords come from JSON Schema, endpoint keywords from OpenAPI 3, event keywords from AsyncAPI. Keywords with no standard origin are marked 'SpecArch keyword' in their description. Every object rejects unknown keys; keys starting with 'x-' are allowed everywhere as extensions.",
  "type": "object",
  "properties": {
    "specarch": {
      "description": "Meta-model version this file is written against. In 0.3 the name caller is reserved for the caller record wherever an expression's names come from, and, as in 0.2, a derived case no test covers is an error; a 0.1 file's missing tests are warnings. A file on 0.1, 0.2 or 0.3 is read beside meta-model 1.0 with one warning that the file is on an earlier version; specarch upgrade moves it to 1.0.0, which specarch-design-1.0.schema.json describes.",
      "type": "string",
      "enum": [
        "0.1",
        "0.2",
        "0.3"
      ]
    },
    "info": {
      "$ref": "#/$defs/info"
    },
    "trustDomain": {
      "description": "SpecArch keyword, in the identity module's root file. The URI that names the trust domain: the aud of every transaction token, and the base of every security event's identifier, <trustDomain>/events/<rule> (ADR-107, ADR-109).",
      "type": "string",
      "minLength": 1
    },
    "stages": {
      "description": "SpecArch keyword. The life-cycle stages this specification keeps in folders of their own, in life-cycle order. A listed stage has a folder of that name beside specarch.yaml and its sections live there; a stage that is not listed has no folder, and its sections, if any, are written in specarch.yaml. Only in specarch.yaml.",
      "type": "array",
      "items": {
        "type": "string",
        "enum": [
          "requirements",
          "design",
          "implementation",
          "tests",
          "deployment",
          "commissioning",
          "operation"
        ]
      },
      "uniqueItems": true
    },
    "sources": {
      "description": "SpecArch keyword. The external sources this specification rests on and cites: standards, regulations, documents, interviews, existing systems and external requirement sets, keyed by kebab-case name. A citation anywhere in the specification ('cites') names one of these, so a source's title, edition and URL are written once. Only in specarch.yaml.",
      "type": "object",
      "propertyNames": {
        "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
      },
      "additionalProperties": {
        "$ref": "#/$defs/source"
      }
    },
    "stakeholders": {
      "description": "SpecArch keyword. Who has an interest in the system (ISO/IEC/IEEE 29148:2018, 5.2.2), keyed by kebab-case role name, never a person's name.",
      "type": "object",
      "propertyNames": {
        "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
      },
      "additionalProperties": {
        "$ref": "#/$defs/stakeholder"
      }
    },
    "needs": {
      "description": "SpecArch keyword. Raw stakeholder needs as gathered, before they are turned into requirements (ISO/IEC/IEEE 29148:2018, 5.2.3 and 6.3), keyed by ID such as NEED-1.",
      "type": "object",
      "propertyNames": {
        "pattern": "^[A-Z][A-Z0-9]{1,15}-[A-Za-z0-9._]+$"
      },
      "additionalProperties": {
        "$ref": "#/$defs/need"
      }
    },
    "requirements": {
      "description": "SpecArch keyword. The requirements of the system (ISO/IEC/IEEE 29148:2018, 6.4), keyed by ID such as SA-1. Design elements name the requirements they satisfy under 'satisfies'; tests and commissioning checks name the ones they verify under 'verifies'.",
      "type": "object",
      "propertyNames": {
        "pattern": "^[A-Z][A-Z0-9]{1,15}-[A-Za-z0-9._]+$"
      },
      "additionalProperties": {
        "$ref": "#/$defs/requirement"
      }
    },
    "glossary": {
      "description": "SpecArch keyword. Terms of the domain and their meaning (ISO/IEC/IEEE 29148:2018, 9.2.3), keyed by the term as written.",
      "type": "object",
      "propertyNames": {
        "pattern": "^[A-Za-z][A-Za-z0-9 ./'-]*$"
      },
      "additionalProperties": {
        "$ref": "#/$defs/term"
      }
    },
    "assumptions": {
      "description": "SpecArch keyword. What is taken to be true without proof, and would change the design if it turned out false (ISO/IEC/IEEE 29148:2018, 9.5.19), keyed by ID such as ASSUME-1.",
      "type": "object",
      "propertyNames": {
        "pattern": "^[A-Z][A-Z0-9]{1,15}-[A-Za-z0-9._]+$"
      },
      "additionalProperties": {
        "$ref": "#/$defs/assumption"
      }
    },
    "constraints": {
      "description": "SpecArch keyword. Limits on the solution that are not negotiable: technical, organisational, legal (ISO/IEC/IEEE 29148:2018, 9.6.16; arc42 section 2), keyed by ID such as CON-1. Not to be confused with an entity's data constraints.",
      "type": "object",
      "propertyNames": {
        "pattern": "^[A-Z][A-Z0-9]{1,15}-[A-Za-z0-9._]+$"
      },
      "additionalProperties": {
        "$ref": "#/$defs/projectConstraint"
      }
    },
    "enums": {
      "description": "Named value sets, keyed by PascalCase name.",
      "type": "object",
      "propertyNames": {
        "$ref": "#/$defs/typeName"
      },
      "additionalProperties": {
        "$ref": "#/$defs/enum"
      }
    },
    "entities": {
      "description": "Persistent things with identity, keyed by PascalCase name. Each entity becomes a table (or collection) and a schema component.",
      "type": "object",
      "propertyNames": {
        "$ref": "#/$defs/typeName"
      },
      "additionalProperties": {
        "$ref": "#/$defs/entity"
      }
    },
    "views": {
      "description": "SpecArch keyword, after the SQL view. Read models keyed by PascalCase name: one row per record of an entity, carrying every field of it and the properties the view adds, fields read through its relations and counts of its related records. A view is never written.",
      "type": "object",
      "propertyNames": {
        "$ref": "#/$defs/typeName"
      },
      "additionalProperties": {
        "$ref": "#/$defs/view"
      }
    },
    "schemas": {
      "description": "OpenAPI's components.schemas. Value objects keyed by PascalCase name: data passed around but not stored, with no identity, such as a diagnostic, a summary or a token's claims. A schema has no key and no table; a request body, a response, a message or another schema may refer to it, and an entity may not.",
      "type": "object",
      "propertyNames": {
        "$ref": "#/$defs/typeName"
      },
      "additionalProperties": {
        "$ref": "#/$defs/valueObject"
      }
    },
    "permissions": {
      "description": "SpecArch keyword. Named rights, keyed by dotted lower-case name such as 'loans.create'. Two names are reserved and declared here like any other, so that each says why: 'public', which an operation or page grants to everyone, including unauthenticated callers, and 'nobody', which closes a route on purpose, so that it stays in the contract and refuses every caller; no role grants either (ADR-096).",
      "type": "object",
      "propertyNames": {
        "$ref": "#/$defs/permissionName"
      },
      "additionalProperties": {
        "$ref": "#/$defs/permission"
      }
    },
    "roles": {
      "description": "SpecArch keyword. Roles a caller can hold, each listing the permissions it grants. A role grants nothing it does not list.",
      "type": "object",
      "propertyNames": {
        "$ref": "#/$defs/roleName"
      },
      "additionalProperties": {
        "$ref": "#/$defs/role"
      }
    },
    "caller": {
      "description": "SpecArch keyword. Who is making the call, as the service knows it once the session or token has been checked: one record with the properties of a value object, which a role's rows rule names as caller.<property>. A token's claims fill the properties of their names, and a session fills them at sign-in; how a running service carries them from the request to the query is the implementation file's (ADR-095).",
      "$ref": "#/$defs/caller"
    },
    "tenant": {
      "description": "SpecArch keyword. The tenant scope, said once: every role reaches only the rows of an entity carrying key whose key equals the caller's property, as if each role wrote the rows rule <key> == caller.<property> for it, unless the role writes its own rule for that entity; the entities listed under shared are read whole by every tenant. An entity that carries no key, is not shared and is not limited by a rule of its own on every role is an error, so that an entity left out is never reached whole (ADR-179).",
      "$ref": "#/$defs/tenant"
    },
    "clients": {
      "description": "SpecArch keyword. The programs that call the system, keyed by the software_id of RFC 7591, the publisher's name for the software across its versions, in kebab-case: an application, where a person signs in, or a service, which calls on its own account with the roles it holds and a proof of its identity on each request, or carries a person's call. A client holds roles as a person does, so what it may do is said once, through permissions (ADR-096, ADR-106, ADR-110).",
      "type": "object",
      "propertyNames": {
        "$ref": "#/$defs/clientName"
      },
      "additionalProperties": {
        "$ref": "#/$defs/client"
      }
    },
    "tokens": {
      "description": "SpecArch keyword. The token formats the service issues and accepts, keyed by camelCase name: a JWT (RFC 7519, with the access-token profile of RFC 9068) or an opaque reference, with its lifetime, its signature algorithm, its claims as properties, checks over the claims, and whether it is the default every operation accepts. A claim fills the caller's property of the same name; a transaction token (the OAuth Transaction Tokens draft) rides in the Txn-Token header across a trust domain (ADR-097, ADR-108, ADR-109, ADR-111).",
      "type": "object",
      "propertyNames": {
        "$ref": "#/$defs/memberName"
      },
      "additionalProperties": {
        "$ref": "#/$defs/token"
      }
    },
    "securityEvents": {
      "description": "SpecArch keyword. Where the security event every refusal of a caller derives is written: store, the dependency that is the append-only store, and alarm, the dependency that is the alarm channel an event of severity high, or a repeat for one client, goes to as well. An event is a Security Event Token (RFC 8417) holding the rule, the severity, the operation, the client, the subject and the hash of the refused token, never the token; a specification with tokens and clients declares it (ADR-109).",
      "$ref": "#/$defs/securityEvents"
    },
    "separationOfDuties": {
      "description": "SpecArch keyword. Sets of permissions one holder must never have together, after the static separation of duty of ANSI INCITS 359, keyed by kebab-case name. No role may grant cardinality or more of a set's permissions; the techspec lists the combinations of roles that together reach a set, as roles never to be given to one person.",
      "type": "object",
      "propertyNames": {
        "$ref": "#/$defs/separationName"
      },
      "additionalProperties": {
        "$ref": "#/$defs/separationOfDuties"
      }
    },
    "session": {
      "description": "SpecArch keyword. How a caller's signed-in session ends: 'idleTimeout', the time without a request after which it expires, and 'absoluteTimeout', the time after signing in after which it expires whatever the caller does; at least one of the two (OWASP Session Management Cheat Sheet). Once a session is declared, every operation, command and page whose permission is not 'public' gets the derived red case 'denied with expired session'.",
      "$ref": "#/$defs/session"
    },
    "signIn": {
      "description": "SpecArch keyword. How a person signs in at an identity provider: OpenID Connect's authorisation code flow with PKCE, the provider a dependency of kind identityProvider, the application client the person signs in through, the callback operation of this system that takes the code and the state and calls the provider, the identity token it receives, and the operation the provider's back-channel logout calls. A page event navigate: signIn leaves the application for the provider. The provider's issuer, its discovery document and its keys, and the client's client_id, are the deployment's, in the implementation file (ADR-182).",
      "$ref": "#/$defs/signIn"
    },
    "middlewares": {
      "description": "SpecArch keyword. The steps a request passes before an operation's handler runs, such as checking a session, a permission, a tenant or a rate, or writing an audit line, keyed by kebab-case name and declared once. An operation lists the ones it runs, in order, under middlewares. Which function of the code each one is belongs to the implementation file (bindings.http.middlewares).",
      "type": "object",
      "propertyNames": {
        "type": "string",
        "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
      },
      "additionalProperties": {
        "$ref": "#/$defs/middleware"
      }
    },
    "handshakes": {
      "description": "SpecArch keyword. The key exchanges a client performs before it may call the operations that travel in an encrypted envelope, keyed by camelCase name and declared once: the key agreement, the signature and the cipher the envelope uses, the operation that establishes one, how long one lives and how many envelopes it carries. An operation names the one it travels in under handshake. The bytes of the envelope on the wire belong to the implementation file's stack.",
      "type": "object",
      "propertyNames": {
        "$ref": "#/$defs/memberName"
      },
      "additionalProperties": {
        "$ref": "#/$defs/handshake"
      }
    },
    "paths": {
      "description": "OpenAPI keyword. HTTP endpoints keyed by path template.",
      "type": "object",
      "propertyNames": {
        "pattern": "^/"
      },
      "additionalProperties": {
        "$ref": "#/$defs/pathItem"
      }
    },
    "commands": {
      "description": "SpecArch keyword. Command-line commands, keyed by the words a user types after the program name, such as 'validate' or 'generate techspec'. A command is an interface like an HTTP operation: it names a permission (fail-closed) and lists its arguments, options, files and exit codes.",
      "type": "object",
      "propertyNames": {
        "$ref": "#/$defs/commandName"
      },
      "additionalProperties": {
        "$ref": "#/$defs/command"
      }
    },
    "channels": {
      "description": "AsyncAPI keyword. Event channels keyed by channel name (dotted lower-case). Each channel carries one or more messages; a message is an event.",
      "type": "object",
      "propertyNames": {
        "pattern": "^[a-z][a-z0-9]*(\\.[a-z][a-z0-9]*)*$"
      },
      "additionalProperties": {
        "$ref": "#/$defs/channel"
      }
    },
    "dependencies": {
      "description": "SpecArch keyword. External systems the operations call, keyed by camelCase name: a payment gateway, a directory, a ledger. Each has a time limit per call. An operation names the ones it calls under 'calls'; the validator derives the cases where one fails and where one does not answer in time.",
      "type": "object",
      "propertyNames": {
        "$ref": "#/$defs/memberName"
      },
      "additionalProperties": {
        "$ref": "#/$defs/dependency"
      }
    },
    "jobs": {
      "description": "SpecArch keyword. The work the system does on its own, keyed by camelCase name.",
      "type": "object",
      "propertyNames": {
        "$ref": "#/$defs/memberName"
      },
      "additionalProperties": {
        "$ref": "#/$defs/job"
      }
    },
    "gateways": {
      "description": "SpecArch keyword, after RFC 9110's gateway (section 3.7). The intermediaries that forward every request no operation under paths answers, whatever its method and path, as received, to the service a claim of the verified bearer token names, keyed by camelCase name: the token verified, the claim read, the dependency each value of it selects, the dependencies called besides, the middlewares run and the refusals the gateway answers itself. A gateway names no permission: it decides nothing, and the service it forwards to checks the permission of every path it serves (ADR-141).",
      "type": "object",
      "propertyNames": {
        "$ref": "#/$defs/memberName"
      },
      "additionalProperties": {
        "$ref": "#/$defs/gateway"
      }
    },
    "workflows": {
      "description": "SpecArch keyword, a sequential subset of BPMN 2.0. Requests that finish later, after people approve them, keyed by kebab-case name: the operation that starts each, answering 202, the entity that holds the request while it waits, and its approval and operation steps in order. The person who made a request never approves it. A workflow is a test subject.",
      "type": "object",
      "propertyNames": {
        "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
      },
      "additionalProperties": {
        "$ref": "#/$defs/workflow"
      }
    },
    "errors": {
      "description": "SpecArch keyword. The catalogue of problem types the operations answer with, keyed by kebab-case name. Every 4xx and 5xx response is an RFC 9457 problem document and names its type under problem.",
      "type": "object",
      "propertyNames": {
        "type": "string",
        "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
      },
      "additionalProperties": {
        "$ref": "#/$defs/problemType"
      }
    },
    "pages": {
      "description": "SpecArch keyword. Screens, keyed by kebab-case name.",
      "type": "object",
      "propertyNames": {
        "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
      },
      "additionalProperties": {
        "$ref": "#/$defs/page"
      }
    },
    "menus": {
      "description": "SpecArch keyword. The navigation: a tree of entries whose leaves name pages, keyed by camelCase name. A leaf is shown to who has the page's permission.",
      "type": "object",
      "propertyNames": {
        "$ref": "#/$defs/memberName"
      },
      "additionalProperties": {
        "$ref": "#/$defs/menuItem"
      }
    },
    "flows": {
      "description": "SpecArch keyword, after the navigation flows of OMG's IFML. Tasks a person does across pages, keyed by kebab-case name: who does it and each step, a page and the event on it that leads to the next step's page. A flow is a test subject.",
      "type": "object",
      "propertyNames": {
        "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
      },
      "additionalProperties": {
        "$ref": "#/$defs/flow"
      }
    },
    "accessibility": {
      "description": "SpecArch keyword. The accessibility the user interface conforms to, by the standard and its level. With it, the validator checks what the design decides: a title for every field a page shows and a distinct label for every action of a page.",
      "type": "object",
      "properties": {
        "standard": {
          "description": "WCAG 2.2, the W3C Recommendation of October 2023.",
          "type": "string",
          "enum": [
            "WCAG 2.2"
          ]
        },
        "level": {
          "description": "The conformance level; AA is what most laws ask for.",
          "type": "string",
          "enum": [
            "A",
            "AA",
            "AAA"
          ]
        }
      },
      "required": [
        "standard",
        "level"
      ],
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "theme": {
      "description": "SpecArch keyword. The visual design as design tokens in the format of the W3C Design Tokens Community Group, the modes that give a token another value, and the pairs of colours shown as text or controls on a background, whose contrast the validator checks against WCAG 2.2. How a token becomes code is the stack's.",
      "type": "object",
      "properties": {
        "tokens": {
          "$ref": "#/$defs/tokenGroup"
        },
        "modes": {
          "description": "Other modes, such as dark, keyed by camelCase name: each gives tokens, by path, another value. The tokens' own values are the default mode.",
          "type": "object",
          "propertyNames": {
            "$ref": "#/$defs/memberName"
          },
          "additionalProperties": {
            "type": "object",
            "minProperties": 1
          }
        },
        "pairs": {
          "type": "array",
          "items": {
            "$ref": "#/$defs/colorPair"
          }
        }
      },
      "required": [
        "tokens"
      ],
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "algorithms": {
      "description": "SpecArch keyword. Computations that must be specified before they are written by hand, keyed by camelCase name.",
      "type": "object",
      "propertyNames": {
        "$ref": "#/$defs/memberName"
      },
      "additionalProperties": {
        "$ref": "#/$defs/algorithm"
      }
    },
    "tests": {
      "description": "SpecArch keyword. Design tests: what must hold whatever the stack, in plain given, when and then sentences. Each test is about one subject (an operation, a command, a page, or an entity's constraint or transition), has a level (system or acceptance) and is marked golden (the path that succeeds) or red (a path that fails). In a folder tree each test is a folder tests/<name>/ holding test.yaml and the scenario's own input and expected-output files. The validator derives the cases each subject needs from the rest of the specification and reports every one no test covers; see 'Tests' in docs/conventions.md.",
      "type": "object",
      "propertyNames": {
        "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
      },
      "additionalProperties": {
        "$ref": "#/$defs/test"
      }
    },
    "decisions": {
      "description": "SpecArch keyword. Architecture decision records, keyed by ID such as 'ADR-001'.",
      "type": "object",
      "propertyNames": {
        "pattern": "^ADR-[0-9]{3,}$"
      },
      "additionalProperties": {
        "$ref": "#/$defs/decision"
      }
    },
    "environments": {
      "description": "SpecArch keyword. Where the system is installed, keyed by kebab-case name such as development, staging, production: what each is for and which one a release goes to next. Hosts, URLs and ports belong to an implementation file's deployments.",
      "type": "object",
      "propertyNames": {
        "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
      },
      "additionalProperties": {
        "$ref": "#/$defs/environment"
      }
    },
    "configuration": {
      "description": "SpecArch keyword. The settings the system reads at run time, keyed by camelCase name: what each is, its type, and whether it is a secret. A secret's value is never written in a specification; the implementation file says where it comes from.",
      "type": "object",
      "propertyNames": {
        "$ref": "#/$defs/memberName"
      },
      "additionalProperties": {
        "$ref": "#/$defs/setting"
      }
    },
    "release": {
      "$ref": "#/$defs/procedure",
      "description": "SpecArch keyword. How a new version is put into an environment, as ordered steps with a check for each (ISO/IEC/IEEE 12207:2017, 6.4.10 Transition process)."
    },
    "rollback": {
      "$ref": "#/$defs/procedure",
      "description": "SpecArch keyword. How the previous version is restored when a release fails, as ordered steps with a check for each."
    },
    "migrations": {
      "description": "SpecArch keyword. Changes to stored data that a release carries, keyed by kebab-case name, each with its steps and how it is reversed. A migration that cannot be reversed says so in its description.",
      "type": "object",
      "propertyNames": {
        "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
      },
      "additionalProperties": {
        "$ref": "#/$defs/migration"
      }
    },
    "handover": {
      "$ref": "#/$defs/handover",
      "description": "SpecArch keyword. What the customer who runs an environment (runBy customer) receives to build, install and run it, and what stays whose responsibility. What another section already says, the settings, migrations, release, rollback, backup, restore, checks, sign-off and monitors, is read from there, never repeated here (ADR-129)."
    },
    "checks": {
      "description": "SpecArch keyword. The checks run on the real installed system before it is handed over (the site acceptance test of IEC 62381:2024; ISO/IEC/IEEE 12207:2017, 6.4.11 Validation process), keyed by kebab-case name. Each names its kind, the environment it runs in and its steps. The results of each run are records, kept outside the specification; see 'Commissioning records' in docs/conventions.md.",
      "type": "object",
      "propertyNames": {
        "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
      },
      "additionalProperties": {
        "$ref": "#/$defs/check"
      }
    },
    "signoff": {
      "$ref": "#/$defs/signoff",
      "description": "SpecArch keyword. What must be true for the installed system to be accepted, and which roles sign."
    },
    "monitors": {
      "description": "SpecArch keyword. What is watched on the live system (ISO/IEC/IEEE 12207:2017, 6.4.12 Operation process), keyed by kebab-case name: each says what is measured, the objective it must meet, the environment it runs in and the requirements it verifies. The tool, the query and where an alert goes are implementation; the implementation file's deployments name them per monitor. Lives in the operation stage.",
      "type": "object",
      "propertyNames": {
        "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
      },
      "additionalProperties": {
        "$ref": "#/$defs/monitor"
      }
    },
    "backup": {
      "$ref": "#/$defs/procedure",
      "description": "SpecArch keyword. How the data of the live system is saved, as ordered steps with a check for each (ISO/IEC/IEEE 12207:2017, 6.4.12 Operation process)."
    },
    "restore": {
      "$ref": "#/$defs/procedure",
      "description": "SpecArch keyword. How saved data is put back on the live system, as ordered steps with a check for each (ISO/IEC/IEEE 12207:2017, 6.4.12 Operation process)."
    },
    "questions": {
      "description": "SpecArch keyword. The open questions: what the sources do not say and a stakeholder must decide or provide, keyed by ID such as Q-12. A question is written in the folder of the stage it is about, so every stage folder may hold questions; the validator merges them into one section and checks each sits in the stage of what it blocks. A question leaves the specification when it is answered; the decision that answered it names it under answers.",
      "type": "object",
      "propertyNames": {
        "pattern": "^[A-Z][A-Z0-9]{0,15}-[A-Za-z0-9._]+$"
      },
      "additionalProperties": {
        "$ref": "#/$defs/question"
      }
    }
  },
  "required": [
    "specarch",
    "info"
  ],
  "propertyNames": {
    "not": {
      "$ref": "#/$defs/stackSpecificKey"
    }
  },
  "patternProperties": {
    "^x-": {}
  },
  "additionalProperties": false,
  "$defs": {
    "typeName": {
      "description": "PascalCase identifier for an entity or enum.",
      "type": "string",
      "pattern": "^[A-Z][A-Za-z0-9]*$"
    },
    "memberName": {
      "description": "camelCase identifier for a field, relation, algorithm or input.",
      "type": "string",
      "pattern": "^[a-z][A-Za-z0-9]*$"
    },
    "permissionName": {
      "type": "string",
      "pattern": "^[a-z][a-z0-9]*(\\.[a-z][a-z0-9]*)*$"
    },
    "roleName": {
      "type": "string",
      "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
    },
    "separationName": {
      "type": "string",
      "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
    },
    "idKey": {
      "description": "SpecArch keyword. The ID of a requirement, need, assumption or constraint: an upper-case prefix of 2 to 16 letters or digits, a dash, and an ID, such as SA-1 or NEED-12.",
      "type": "string",
      "pattern": "^[A-Z][A-Z0-9]{1,15}-[A-Za-z0-9._]+$"
    },
    "duration": {
      "description": "SpecArch keyword. A length of time as ISO 8601 writes it, in days, hours, minutes and seconds only and never zero: PT5S, PT30M, P1DT12H. Weeks, months and years are not allowed, because their length depends on the calendar, and a limit must mean the same every day.",
      "type": "string",
      "pattern": "^P(?:[0-9]+D|(?:[0-9]+D)?T(?:[0-9]+H(?:[0-9]+M)?(?:[0-9]+S)?|[0-9]+M(?:[0-9]+S)?|[0-9]+S))$"
    },
    "questionId": {
      "description": "SpecArch keyword. The ID of an open question: an upper-case prefix of 1 to 16 letters or digits, a dash, and an ID, such as Q-12 or OPEN-3.",
      "type": "string",
      "pattern": "^[A-Z][A-Z0-9]{0,15}-[A-Za-z0-9._]+$"
    },
    "requirementLink": {
      "description": "SpecArch keyword. The ID of a requirement: one defined under 'requirements' in this specification, or one in an external requirement set declared under 'sources' with kind requirement-set, whose prefix is the set's prefix.",
      "type": "string",
      "pattern": "^[A-Z][A-Z0-9]{1,15}-[A-Za-z0-9._]+$"
    },
    "satisfies": {
      "description": "SpecArch keyword. The requirements this element satisfies, by ID (the satisfy relation of ISO/IEC/IEEE 29148:2018, 6.5.1, and SysML). Every named design and deployment element carries it; fields, parameters, responses, actions and worked examples trace through the object that holds them. A requirement no element satisfies is reported by the validator.",
      "type": "array",
      "items": {
        "$ref": "#/$defs/requirementLink"
      },
      "uniqueItems": true
    },
    "verifies": {
      "description": "SpecArch keyword. The requirements this test, commissioning check or monitor verifies, by ID (the verify relation of ISO/IEC/IEEE 29148:2018, 6.5.2). A requirement no test verifies is reported by the validator.",
      "type": "array",
      "items": {
        "$ref": "#/$defs/requirementLink"
      },
      "uniqueItems": true
    },
    "why": {
      "description": "SpecArch keyword. The rationale in plain words: why this element is the way it is, what was concluded. Optional on every element; a document renders it as an Insight next to the element.",
      "type": "string",
      "minLength": 1
    },
    "citation": {
      "description": "SpecArch keyword. One citation: which source, where in it, and what it says here. A document renders it as a Note under the element's Insight.",
      "type": "object",
      "properties": {
        "source": {
          "description": "The key of a source declared under 'sources' in specarch.yaml.",
          "type": "string",
          "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
        },
        "clause": {
          "description": "The clause, section, page or question cited, as the source numbers it, such as '5.2.5' or 'Annex A'.",
          "type": "string",
          "minLength": 1
        },
        "says": {
          "description": "What the source says that applies here, in plain words: what it requires, recommends or reports.",
          "type": "string",
          "minLength": 1
        }
      },
      "required": [
        "source",
        "says"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "citations": {
      "description": "SpecArch keyword. The sources this element rests on, one citation each. Optional on every element.",
      "type": "array",
      "items": {
        "$ref": "#/$defs/citation"
      },
      "minItems": 1
    },
    "origin": {
      "description": "SpecArch keyword. How the element is known. stated: a source says it, and cites names the source and where in it. inferred: it was concluded from evidence (code, data, the source's silence), and why says from what. decided: a stakeholder settled it, answering a question or correcting the source, and decidedIn names the decision. An element without origin was written spec-first. What is not known at all is not an element with an origin but an open question under questions.",
      "type": "string",
      "enum": [
        "stated",
        "inferred",
        "decided"
      ]
    },
    "decidedIn": {
      "description": "SpecArch keyword. With origin decided: the decision record that settled this element, such as ADR-021.",
      "type": "string",
      "pattern": "^ADR-[0-9]{3,}$"
    },
    "audience": {
      "description": "SpecArch keyword. Who the element is for. internal: only the people who build and run the system, such as a note from inside the team or a requirement written as a proposal below the promises; specarch document --audience external leaves the element out and counts it, and every other document marks it. Left out, the element is for everyone. An element for everyone may not name an internal one through a $ref, a relation's target, a page's entity or a requirement's needs, since a document for everyone would then name what it may not show.",
      "type": "string",
      "enum": [
        "internal"
      ]
    },
    "markdown": {
      "description": "Prose in Markdown.",
      "type": "string"
    },
    "schemaRef": {
      "description": "A JSON pointer into the specification, such as '#/entities/Member', '#/enums/LoanStatus', '#/views/LoanRow' or '#/schemas/Diagnostic', or into another specification through a dependency that names it, the dependency's name before the #, such as 'customerRegistry#/schemas/Address'. The pointer names the object wherever its file is in the tree.",
      "type": "string",
      "pattern": "^([a-z][A-Za-z0-9]*)?#/(entities|enums|views|schemas)/[A-Z][A-Za-z0-9]*$"
    },
    "entityTarget": {
      "description": "SpecArch keyword. An entity of the specification by its name, such as Loan, or an entity of another specification through a dependency that names it, such as customerRegistry#/entities/Customer.",
      "type": "string",
      "pattern": "^([a-z][A-Za-z0-9]*#/entities/)?[A-Z][A-Za-z0-9]*$"
    },
    "operationRef": {
      "description": "SpecArch keyword. A name of the specification, such as listMembers, or an operation of another specification through a dependency that names it: the dependency's name, #/paths/, the path with each / written ~1 and each ~ written ~0, and the method, such as customerRegistry#/paths/~1customers/get.",
      "type": "string",
      "pattern": "^[a-z][A-Za-z0-9]*(#/paths/~1[^/]*/(get|post|put|patch|delete))?$"
    },
    "info": {
      "description": "OpenAPI keyword. What the system is. Only in specarch.yaml.",
      "type": "object",
      "properties": {
        "title": {
          "type": "string",
          "minLength": 1
        },
        "version": {
          "description": "Version of the specification, semantic versioning.",
          "type": "string",
          "pattern": "^[0-9]+\\.[0-9]+\\.[0-9]+(-[0-9A-Za-z.-]+)?$"
        },
        "name": {
          "description": "SpecArch keyword. The specification's name in kebab case, such as customer-registry: what another specification's dependency gives as its specification, and the key an estate lists it under. Left out, no other specification can name it.",
          "type": "string",
          "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
        },
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "owners": {
          "description": "SpecArch keyword. Teams or components accountable for the system, not people.",
          "type": "array",
          "items": {
            "type": "string"
          }
        },
        "tracksOrigin": {
          "description": "SpecArch keyword. true when the specification was built from sources and every element says how it is known: the validator then reports each element of a section that carries no origin (origin_missing, a warning).",
          "type": "boolean"
        },
        "roleNames": {
          "description": "SpecArch keyword. How a role's name goes on the wire, in a token's roles claim and in the tables a permission check reads, when not as the specification names it. upper_snake: every role goes on the wire as its kebab-case name in upper case with each hyphen an underscore (desk-supervisor is DESK_SUPERVISOR); the validator refuses two roles that map to one wire name (wire_name). Left out, every role goes on the wire as written.",
          "type": "string",
          "enum": [
            "upper_snake"
          ]
        },
        "program": {
          "description": "SpecArch keyword. The name a person types to run the system's command-line interface, such as specarch: the word before every command's words, which the user manual writes in each command's usage line. Left out, the manual writes each command by its words alone and says that this key names the program (ADR-165).",
          "type": "string",
          "pattern": "^[a-z][a-z0-9]*([-_.][a-z0-9]+)*$"
        },
        "wireNames": {
          "description": "SpecArch keyword. How the interface writes a property's name on the wire, when not as the specification names it. snake_case: every property of every entity, view, body, parameter schema and message payload goes on the wire in snake_case (loanedOn is loaned_on, userId and userID are user_id), and so do the property names an idiom gives, such as a list's paging; the validator refuses two properties of one object that map to one wire name (wire_name). A parameter's own name is written as it is on the wire and is not mapped. Left out, every name goes on the wire as written.",
          "type": "string",
          "enum": [
            "snake_case"
          ]
        }
      },
      "required": [
        "title",
        "version"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "source": {
      "description": "SpecArch keyword. One external source: where a requirement, a decision or any other element comes from, or what it cites.",
      "type": "object",
      "properties": {
        "kind": {
          "description": "What the source is: a published standard; a law or regulation; a document (a book, a manual, a report, an internal document); an interview with a stakeholder; an existing system that was observed running; the source code of an existing system, read at one commit (the edition), whose citations name a file and line or a package and function as the clause; or an external tracker that links point into: a requirement set for requirement links, a change set for the change requests and a defect set for the defects that records name.",
          "type": "string",
          "enum": [
            "standard",
            "regulation",
            "document",
            "interview",
            "system",
            "code",
            "requirement-set",
            "change-set",
            "defect-set"
          ]
        },
        "title": {
          "description": "The title as the source itself gives it, such as 'ISO/IEC/IEEE 29148:2018 Systems and software engineering, Life cycle processes, Requirements engineering'.",
          "type": "string",
          "minLength": 1
        },
        "edition": {
          "description": "The edition, version or year, as the source gives it.",
          "type": "string",
          "minLength": 1
        },
        "author": {
          "description": "Who wrote or published it: a body, an organisation or a role, not a private person's name.",
          "type": "string",
          "minLength": 1
        },
        "date": {
          "description": "When an interview was held or a document was issued, as a quoted date.",
          "type": "string",
          "format": "date"
        },
        "url": {
          "description": "Where the source can be read. For a requirement-set, change-set or defect-set, a URL template with {id} for one item.",
          "type": "string",
          "minLength": 1
        },
        "givenOutside": {
          "description": "SpecArch keyword. True when the system's owners gave this source to parties outside, such as a published interface, a manual handed to customers or a contract, so that a promise in it is not the project's alone to change. specarch merge asks a must question about an element only this source or only the code has.",
          "type": "boolean"
        },
        "language": {
          "description": "SpecArch keyword. The language the source is written in, as a BCP 47 tag such as en or pt-BR: the language subtag and the subtags after it. specarch extract documents writes it when a vocabulary was named, so a reader of the tree knows which words were applied, and specarch merge reads a number of days in a requirement by that language's vocabulary. A source without it is read as English.",
          "type": "string",
          "pattern": "^[A-Za-z]{2,3}(-[A-Za-z0-9]{1,8})*$"
        },
        "reading": {
          "description": "SpecArch keyword. For kind code: how the code was read. printed when the running system printed what was read, such as a route table, a permission table or a catalogue dump; parsed when a parser read the source itself. specarch merge tells the two apart: an operation only the parsed reading declares is asked whether the running system has it, and one only the printed reading has is asked about as code the parser does not follow. A source merged from trees that read it both ways leaves it out.",
          "type": "string",
          "enum": [
            "printed",
            "parsed"
          ]
        },
        "prefix": {
          "description": "For kind requirement-set, change-set or defect-set: the prefix of the IDs in that set, such as JIRA, so that a link JIRA-12 resolves to it. One tracker that holds several kinds is declared once per kind, and the prefixes may be the same.",
          "type": "string",
          "pattern": "^[A-Z][A-Z0-9]{1,15}$"
        },
        "clauses": {
          "description": "SpecArch keyword. The outline of a document or of code: every section a document numbers or heads, or every package, folder or file of code, each once, so that specarch gaps can show which of them the specification cites and which produced nothing. A citation's clause falls under the longest listed clause it equals or starts with, followed by a dot, a colon, a slash or a space.",
          "type": "array",
          "items": {
            "type": "object",
            "properties": {
              "clause": {
                "description": "The clause as citations name it: a section number or heading, or a path in the code.",
                "type": "string",
                "minLength": 1
              },
              "title": {
                "description": "The heading of the section, or what the code there does.",
                "type": "string",
                "minLength": 1
              }
            },
            "required": [
              "clause",
              "title"
            ],
            "additionalProperties": false
          },
          "minItems": 1
        },
        "description": {
          "$ref": "#/$defs/markdown"
        }
      },
      "required": [
        "kind",
        "title"
      ],
      "allOf": [
        {
          "if": {
            "properties": {
              "kind": {
                "enum": [
                  "requirement-set",
                  "change-set",
                  "defect-set"
                ]
              }
            }
          },
          "then": {
            "required": [
              "prefix"
            ]
          }
        },
        {
          "if": {
            "not": {
              "properties": {
                "kind": {
                  "const": "code"
                }
              }
            }
          },
          "then": {
            "properties": {
              "reading": false
            }
          }
        }
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "stakeholder": {
      "description": "SpecArch keyword. One role with an interest in the system (ISO/IEC/IEEE 29148:2018, 5.2.2).",
      "type": "object",
      "properties": {
        "description": {
          "description": "Who they are and what they do with the system.",
          "type": "string",
          "minLength": 1
        },
        "concerns": {
          "description": "What they need from the system or fear about it, one plain sentence each.",
          "type": "array",
          "items": {
            "type": "string",
            "minLength": 1
          },
          "minItems": 1
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        }
      },
      "required": [
        "description"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "need": {
      "description": "SpecArch keyword. One raw stakeholder need (ISO/IEC/IEEE 29148:2018, 6.3). A need is refined into one or more requirements, which name it under 'needs'.",
      "type": "object",
      "properties": {
        "statement": {
          "description": "The need as the stakeholder would say it, in plain words.",
          "type": "string",
          "minLength": 1
        },
        "stakeholders": {
          "description": "The stakeholders who have this need, by key.",
          "type": "array",
          "items": {
            "type": "string",
            "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
          },
          "minItems": 1,
          "uniqueItems": true
        },
        "status": {
          "description": "Where the need stands: proposed until the stakeholders confirm it, accepted when they do, rejected when it will not be met.",
          "type": "string",
          "enum": [
            "proposed",
            "accepted",
            "rejected"
          ]
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        }
      },
      "required": [
        "statement",
        "stakeholders"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "requirement": {
      "description": "SpecArch keyword. One requirement with its attributes (ISO/IEC/IEEE 29148:2018, 5.2.8): what it asks, what kind it is, how important, where it stands, how it is accepted and verified, and which needs it comes from.",
      "type": "object",
      "properties": {
        "statement": {
          "description": "The requirement as one verifiable sentence: who or what shall do what, under which condition (ISO/IEC/IEEE 29148:2018, 5.2.4 and 5.2.5).",
          "type": "string",
          "minLength": 1
        },
        "kind": {
          "description": "functional: what the system does; quality: how well (performance, usability, security, reliability); interface: how it connects to people and other systems; constraint: a limit on how it is built.",
          "type": "string",
          "enum": [
            "functional",
            "quality",
            "interface",
            "constraint"
          ]
        },
        "priority": {
          "description": "must: the system is not acceptable without it; should: expected, but a release without it can be accepted; could: wanted when it costs little (MoSCoW, as used in DSDM).",
          "type": "string",
          "enum": [
            "must",
            "should",
            "could"
          ]
        },
        "status": {
          "description": "proposed until the stakeholders agree to it, accepted when they do, rejected when it will not be met, retired when it no longer applies.",
          "type": "string",
          "enum": [
            "proposed",
            "accepted",
            "rejected",
            "retired"
          ]
        },
        "acceptance": {
          "description": "The conditions under which the requirement counts as met, one verifiable sentence each; they are what the tests and commissioning checks show.",
          "type": "array",
          "items": {
            "type": "string",
            "minLength": 1
          },
          "minItems": 1
        },
        "verification": {
          "description": "How the requirement is shown to be met: inspection (looking at the item), analysis (calculation or model), demonstration (operating it), test (measuring it against defined criteria); the four methods of MIL-STD-961E and the INCOSE handbook.",
          "type": "string",
          "enum": [
            "inspection",
            "analysis",
            "demonstration",
            "test"
          ]
        },
        "needs": {
          "description": "The needs this requirement refines, by ID.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/idKey"
          },
          "minItems": 1,
          "uniqueItems": true
        },
        "harm": {
          "description": "SpecArch keyword. What is at stake when the requirement is not met. A requirement with any harm is critical, and so is every derived test case of the elements that satisfy it; priority says whether a release may go without the requirement, not what a failure costs.",
          "type": "array",
          "items": {
            "type": "string",
            "enum": [
              "data-loss",
              "money",
              "security",
              "safety",
              "privacy",
              "availability"
            ]
          },
          "minItems": 1,
          "uniqueItems": true
        },
        "release": {
          "description": "SpecArch keyword. The release the requirement is meant for, by version: records/releases/ must hold a release of that version, planned or released. The test plan groups the requirements by it.",
          "type": "string",
          "pattern": "^[0-9]+\\.[0-9]+\\.[0-9]+$"
        },
        "ownedBy": {
          "description": "SpecArch keyword. The stakeholder whose component fulfils the requirement, when it is not this system: the requirement stays in the specification as a promise, and the validator asks no element to satisfy it and no test, check or monitor to verify it. The same word names the owner of a mapping in an implementation file.",
          "type": "string",
          "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
        },
        "fulfilledBy": {
          "description": "SpecArch keyword. With ownedBy: the requirement of another specification that fulfils this one, through a dependency that names that specification: the dependency's name, #/requirements/ and the ID, such as cardIssuer#/requirements/CI-4. It is resolved when that specification is given in the same run, and counted as unresolved otherwise.",
          "type": "string",
          "pattern": "^[a-z][A-Za-z0-9]*#/requirements/[A-Z][A-Z0-9]{1,15}-[A-Za-z0-9._]+$"
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        }
      },
      "required": [
        "statement",
        "kind",
        "priority",
        "status"
      ],
      "dependentRequired": {
        "fulfilledBy": [
          "ownedBy"
        ]
      },
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "term": {
      "description": "SpecArch keyword. One glossary term.",
      "type": "object",
      "properties": {
        "definition": {
          "description": "What the term means in this system, in plain words.",
          "type": "string",
          "minLength": 1
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        }
      },
      "required": [
        "definition"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "assumption": {
      "description": "SpecArch keyword. One assumption.",
      "type": "object",
      "properties": {
        "statement": {
          "type": "string",
          "minLength": 1
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        }
      },
      "required": [
        "statement"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "projectConstraint": {
      "description": "SpecArch keyword. One constraint on the solution.",
      "type": "object",
      "properties": {
        "statement": {
          "type": "string",
          "minLength": 1
        },
        "kind": {
          "description": "technical: a platform, language or interface that is given; organisational: a team, process, budget or deadline; legal: a law, regulation or licence.",
          "type": "string",
          "enum": [
            "technical",
            "organisational",
            "legal"
          ]
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        }
      },
      "required": [
        "statement",
        "kind"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "enum": {
      "description": "JSON Schema keywords. A closed set of string values.",
      "type": "object",
      "properties": {
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "type": {
          "type": "string",
          "const": "string"
        },
        "enum": {
          "type": "array",
          "items": {
            "type": "string",
            "pattern": "^[a-z][a-z0-9]*(_[a-z0-9]+)*$"
          },
          "minItems": 1,
          "uniqueItems": true
        },
        "valueDescriptions": {
          "description": "SpecArch keyword. Meaning of each value, keyed by value; JSON Schema has no per-value description.",
          "type": "object",
          "additionalProperties": {
            "type": "string"
          }
        },
        "satisfies": {
          "$ref": "#/$defs/satisfies"
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        }
      },
      "required": [
        "type",
        "enum"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "field": {
      "description": "JSON Schema keywords, a bounded subset. A field is either a scalar with a type, an array, a nested object, or a reference to an enum or entity.",
      "type": "object",
      "properties": {
        "$ref": {
          "$ref": "#/$defs/schemaRef"
        },
        "type": {
          "oneOf": [
            {
              "type": "string",
              "enum": [
                "string",
                "integer",
                "number",
                "boolean",
                "array",
                "object"
              ]
            },
            {
              "description": "A type that also allows null, written as JSON Schema does: [string, 'null'].",
              "type": "array",
              "items": {
                "type": "string",
                "enum": [
                  "string",
                  "integer",
                  "number",
                  "boolean",
                  "array",
                  "object",
                  "null"
                ]
              },
              "minItems": 2,
              "maxItems": 2,
              "uniqueItems": true,
              "contains": {
                "const": "null"
              }
            }
          ]
        },
        "title": {
          "description": "JSON Schema's title: the label a person reads for the field, on a page and in a document.",
          "type": "string",
          "minLength": 1
        },
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "format": {
          "description": "The concrete type of the value, where the JSON type alone would leave it open. type says how the value is carried in JSON; format says what it is. An integer needs int32, int64 or uint64; a number needs double; a decimal is a string with format decimal, precision and scale; an int64 or uint64 that can exceed 2^53 is carried as a string with format int64 or uint64. See 'Types' in docs/conventions.md.",
          "type": "string",
          "enum": [
            "int32",
            "int64",
            "uint64",
            "double",
            "decimal",
            "date",
            "date-time",
            "time",
            "duration",
            "email",
            "uuid",
            "uri",
            "hostname",
            "ipv4",
            "ipv6",
            "byte",
            "binary",
            "password"
          ]
        },
        "enum": {
          "type": "array",
          "items": {
            "type": [
              "string",
              "integer",
              "number",
              "boolean"
            ]
          },
          "minItems": 1,
          "uniqueItems": true
        },
        "const": {
          "type": [
            "string",
            "integer",
            "number",
            "boolean"
          ]
        },
        "default": {},
        "generatedDefault": {
          "description": "SpecArch keyword. A default the database computes for each new record, from a closed set every stack shares: identifier, a new random UUID, on a field of format uuid; currentTime, the instant the record is written, on a field of format date-time. The type-rendering idiom's defaults part names the expression of each dialect. A field has default or generatedDefault, not both.",
          "type": "string",
          "enum": [
            "identifier",
            "currentTime"
          ]
        },
        "examples": {
          "type": "array",
          "minItems": 1
        },
        "minimum": {
          "type": "number"
        },
        "maximum": {
          "type": "number"
        },
        "exclusiveMinimum": {
          "type": "number"
        },
        "exclusiveMaximum": {
          "type": "number"
        },
        "multipleOf": {
          "type": "number",
          "exclusiveMinimum": 0
        },
        "minLength": {
          "type": "integer",
          "minimum": 0
        },
        "maxLength": {
          "type": "integer",
          "minimum": 0
        },
        "pattern": {
          "type": "string",
          "format": "regex"
        },
        "items": {
          "$ref": "#/$defs/field"
        },
        "minItems": {
          "type": "integer",
          "minimum": 0
        },
        "maxItems": {
          "type": "integer",
          "minimum": 0
        },
        "uniqueItems": {
          "type": "boolean"
        },
        "properties": {
          "type": "object",
          "propertyNames": {
            "$ref": "#/$defs/memberName"
          },
          "additionalProperties": {
            "$ref": "#/$defs/field"
          }
        },
        "additionalProperties": {
          "description": "JSON Schema keyword, on an object only. The members an object may have beyond the ones properties names, and the type of their values: a field, a map whose keys are any text and whose values are all of that type; true, any members of any value; false, no members beyond properties. Left out, the object says nothing of other members. An object with additionalProperties and no properties is a map; with both, the named members are fixed and the rest follow additionalProperties. Open is written true, never {}.",
          "oneOf": [
            {
              "type": "boolean"
            },
            {
              "$ref": "#/$defs/field"
            }
          ]
        },
        "required": {
          "type": "array",
          "items": {
            "$ref": "#/$defs/memberName"
          },
          "uniqueItems": true
        },
        "readOnly": {
          "description": "Set by the system, never by a client (an ID, a timestamp).",
          "type": "boolean"
        },
        "writeOnly": {
          "type": "boolean"
        },
        "deprecated": {
          "type": "boolean"
        },
        "precision": {
          "description": "SpecArch keyword. Total digits of a decimal; required with format: decimal.",
          "type": "integer",
          "minimum": 1
        },
        "scale": {
          "description": "SpecArch keyword. Digits after the decimal point; required with format: decimal.",
          "type": "integer",
          "minimum": 0
        },
        "mistakes": {
          "description": "SpecArch keyword. How often users get this field wrong: frequent or rare. It replaces the default frequency of every derived test case about the field, which decides with the harm of the subject whether the case is written or left out.",
          "type": "string",
          "enum": [
            "frequent",
            "rare"
          ]
        },
        "sensitivity": {
          "description": "SpecArch keyword. How sensitive the value is: public; internal, for staff only; personal, data about a person, masked in logs and shown only to who may see it; credential, a secret such as a password or a token, which no response carries unless the field is writeOnly. The masking per sensitivity is the pii-in-logs idiom.",
          "type": "string",
          "enum": [
            "public",
            "internal",
            "personal",
            "credential"
          ]
        },
        "storage": {
          "description": "SpecArch keyword. On an entity's field that holds a schema: how the value is kept in the entity's row. columns: one column per part, named after the field and the part (address_street), the default for one value; json: one JSON column, the only way for a list of schemas.",
          "type": "string",
          "enum": [
            "columns",
            "json"
          ]
        },
        "atRest": {
          "description": "SpecArch keyword. encrypted: the value is stored encrypted, so it cannot be searched, sorted or compared in storage unless lookup gives a way. The engine function and the key are the encrypted-column idiom.",
          "type": "string",
          "enum": [
            "encrypted"
          ]
        },
        "lookup": {
          "description": "SpecArch keyword. With atRest encrypted: hash, a salted hash kept beside the value, so the field can be a key, unique or filtered by equality.",
          "type": "string",
          "enum": [
            "hash"
          ]
        }
      },
      "oneOf": [
        {
          "required": [
            "$ref"
          ]
        },
        {
          "required": [
            "type"
          ]
        }
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false,
      "allOf": [
        {
          "if": {
            "anyOf": [
              {
                "properties": {
                  "type": {
                    "const": "integer"
                  }
                },
                "required": [
                  "type"
                ]
              },
              {
                "properties": {
                  "type": {
                    "type": "array",
                    "contains": {
                      "const": "integer"
                    }
                  }
                },
                "required": [
                  "type"
                ]
              }
            ]
          },
          "then": {
            "required": [
              "format"
            ],
            "properties": {
              "format": {
                "enum": [
                  "int32",
                  "int64",
                  "uint64"
                ]
              }
            }
          }
        },
        {
          "if": {
            "anyOf": [
              {
                "properties": {
                  "type": {
                    "const": "number"
                  }
                },
                "required": [
                  "type"
                ]
              },
              {
                "properties": {
                  "type": {
                    "type": "array",
                    "contains": {
                      "const": "number"
                    }
                  }
                },
                "required": [
                  "type"
                ]
              }
            ]
          },
          "then": {
            "required": [
              "format"
            ],
            "properties": {
              "format": {
                "enum": [
                  "double"
                ]
              }
            }
          }
        },
        {
          "if": {
            "anyOf": [
              {
                "properties": {
                  "type": {
                    "const": "string"
                  }
                },
                "required": [
                  "type"
                ]
              },
              {
                "properties": {
                  "type": {
                    "type": "array",
                    "contains": {
                      "const": "string"
                    }
                  }
                },
                "required": [
                  "type"
                ]
              }
            ]
          },
          "then": {
            "properties": {
              "format": {
                "not": {
                  "enum": [
                    "int32",
                    "double"
                  ]
                }
              }
            }
          }
        },
        {
          "if": {
            "properties": {
              "format": {
                "const": "decimal"
              }
            },
            "required": [
              "format"
            ]
          },
          "then": {
            "required": [
              "precision",
              "scale"
            ]
          }
        },
        {
          "if": {
            "required": [
              "generatedDefault"
            ]
          },
          "then": {
            "properties": {
              "default": false
            }
          }
        },
        {
          "if": {
            "properties": {
              "generatedDefault": {
                "const": "identifier"
              }
            },
            "required": [
              "generatedDefault"
            ]
          },
          "then": {
            "required": [
              "format"
            ],
            "properties": {
              "format": {
                "enum": [
                  "uuid"
                ]
              }
            }
          }
        },
        {
          "if": {
            "properties": {
              "generatedDefault": {
                "const": "currentTime"
              }
            },
            "required": [
              "generatedDefault"
            ]
          },
          "then": {
            "required": [
              "format"
            ],
            "properties": {
              "format": {
                "enum": [
                  "date-time"
                ]
              }
            }
          }
        },
        {
          "if": {
            "required": [
              "additionalProperties"
            ]
          },
          "then": {
            "required": [
              "type"
            ],
            "properties": {
              "type": {
                "enum": [
                  "object",
                  [
                    "object",
                    "null"
                  ],
                  [
                    "null",
                    "object"
                  ]
                ]
              }
            }
          }
        }
      ]
    },
    "entity": {
      "type": "object",
      "properties": {
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "type": {
          "type": "string",
          "const": "object"
        },
        "properties": {
          "description": "JSON Schema keyword. The entity's fields.",
          "type": "object",
          "propertyNames": {
            "$ref": "#/$defs/memberName"
          },
          "additionalProperties": {
            "$ref": "#/$defs/field"
          },
          "minProperties": 1
        },
        "required": {
          "type": "array",
          "items": {
            "$ref": "#/$defs/memberName"
          },
          "uniqueItems": true
        },
        "primaryKey": {
          "description": "SpecArch keyword. Field or fields that identify a row.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/memberName"
          },
          "minItems": 1,
          "uniqueItems": true
        },
        "relations": {
          "description": "SpecArch keyword. Links to other entities, keyed by camelCase name.",
          "type": "object",
          "propertyNames": {
            "$ref": "#/$defs/memberName"
          },
          "additionalProperties": {
            "$ref": "#/$defs/relation"
          }
        },
        "constraints": {
          "description": "SpecArch keyword. Rules the data must satisfy beyond a single field's own keywords, keyed by snake_case name (it becomes the database constraint name).",
          "type": "object",
          "propertyNames": {
            "pattern": "^[a-z][a-z0-9]*(_[a-z0-9]+)*$"
          },
          "additionalProperties": {
            "$ref": "#/$defs/constraint"
          }
        },
        "stateField": {
          "description": "SpecArch keyword. The field whose enum values form this entity's state machine; transitions lists the allowed moves. Generators draw the state diagram from it.",
          "$ref": "#/$defs/memberName"
        },
        "transitions": {
          "description": "SpecArch keyword. Allowed state changes of stateField.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/transition"
          },
          "minItems": 1
        },
        "validity": {
          "$ref": "#/$defs/validity"
        },
        "audited": {
          "description": "SpecArch keyword. true: every record carries who created and last changed it and when, set by the system and never by a caller: createdAt, createdBy, lastModifiedAt and lastModifiedBy, which the entity does not declare itself. The columns are the audit-fields idiom.",
          "const": true
        },
        "deletion": {
          "description": "SpecArch keyword. soft: a delete marks the record deleted and keeps it; a deleted record is not listed and reads as not found. The flag, deleted, is not declared by the entity. The column is the soft-delete idiom.",
          "type": "string",
          "enum": [
            "soft"
          ]
        },
        "satisfies": {
          "$ref": "#/$defs/satisfies"
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        }
      },
      "required": [
        "type",
        "properties",
        "primaryKey"
      ],
      "dependentRequired": {
        "transitions": [
          "stateField"
        ],
        "stateField": [
          "transitions"
        ]
      },
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "relation": {
      "type": "object",
      "properties": {
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "target": {
          "description": "The entity this relation points at, of this specification or, for many-to-one and one-to-one, of another through a dependency.",
          "$ref": "#/$defs/entityTarget"
        },
        "kind": {
          "type": "string",
          "enum": [
            "one-to-one",
            "one-to-many",
            "many-to-one",
            "many-to-many"
          ]
        },
        "via": {
          "description": "For many-to-one and one-to-one: the field on this entity that holds the foreign key. For one-to-many: the field on the target that points back. For many-to-many: the join entity.",
          "type": "string",
          "pattern": "^[A-Za-z][A-Za-z0-9]*$"
        },
        "onDelete": {
          "description": "What happens to this side when the target row is deleted. Default restrict.",
          "type": "string",
          "enum": [
            "restrict",
            "cascade",
            "set_null"
          ],
          "default": "restrict"
        },
        "satisfies": {
          "$ref": "#/$defs/satisfies"
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        }
      },
      "required": [
        "target",
        "kind",
        "via"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "constraint": {
      "type": "object",
      "properties": {
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "kind": {
          "type": "string",
          "enum": [
            "unique",
            "check"
          ]
        },
        "fields": {
          "description": "For unique: the fields that together must be unique.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/memberName"
          },
          "minItems": 1,
          "uniqueItems": true
        },
        "expression": {
          "description": "For check: one expression in SpecArch's subset of CEL (docs/conventions.md) over the entity's fields, giving true or false.",
          "type": "string",
          "minLength": 1
        },
        "where": {
          "description": "For unique: one expression in SpecArch's subset of CEL over the entity's fields, giving true or false; the fields must be unique only among the records where it holds, as a partial unique index. generate sql writes it on the engines that have one and refuses on the others.",
          "type": "string",
          "minLength": 1
        },
        "message": {
          "description": "What a user is told when the constraint fails.",
          "type": "string"
        },
        "satisfies": {
          "$ref": "#/$defs/satisfies"
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        }
      },
      "required": [
        "kind",
        "message"
      ],
      "allOf": [
        {
          "if": {
            "properties": {
              "kind": {
                "const": "unique"
              }
            }
          },
          "then": {
            "required": [
              "fields"
            ]
          }
        },
        {
          "if": {
            "properties": {
              "kind": {
                "const": "check"
              }
            }
          },
          "then": {
            "required": [
              "expression"
            ],
            "properties": {
              "where": false
            }
          }
        }
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "transition": {
      "type": "object",
      "properties": {
        "from": {
          "type": "string"
        },
        "to": {
          "type": "string"
        },
        "trigger": {
          "description": "The operationId, command, channel message ('channel/Message') or algorithm that causes the move.",
          "type": "string"
        },
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "satisfies": {
          "$ref": "#/$defs/satisfies"
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        }
      },
      "required": [
        "from",
        "to"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "validity": {
      "description": "SpecArch keyword. The fields that bound when a record is current: 'from', the date or instant from which it is valid, which may be left out, and 'until', the date or instant after which it is expired. Both name fields of this entity with the same format, date or date-time. A record used outside its validity is refused; the validator derives that case for every operation that takes one.",
      "type": "object",
      "properties": {
        "from": {
          "description": "The field holding the date or instant from which the record is valid.",
          "$ref": "#/$defs/memberName"
        },
        "until": {
          "description": "The field holding the date or instant after which the record is expired.",
          "$ref": "#/$defs/memberName"
        }
      },
      "required": [
        "until"
      ],
      "additionalProperties": false
    },
    "permission": {
      "type": "object",
      "properties": {
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "implies": {
          "description": "SpecArch keyword. Permissions this one implies: a holder of it holds each of them too, and what they imply, transitively. A client depends on it, since a holder calls what an implied permission guards without being told of it. Every name is declared, none is public, and no permission implies itself through the list (the implies rule).",
          "type": "array",
          "items": {
            "$ref": "#/$defs/permissionName"
          },
          "minItems": 1,
          "uniqueItems": true
        },
        "satisfies": {
          "$ref": "#/$defs/satisfies"
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        }
      },
      "required": [
        "description"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "role": {
      "type": "object",
      "properties": {
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "permissions": {
          "description": "Permissions this role grants. Fail-closed: an empty list is not allowed; a role that grants nothing is left out.",
          "type": "array",
          "items": {
            "anyOf": [
              {
                "$ref": "#/$defs/permissionName"
              },
              {
                "$ref": "#/$defs/permissionReference"
              }
            ]
          },
          "minItems": 1,
          "uniqueItems": true
        },
        "rows": {
          "description": "SpecArch keyword. The rows the role reaches, keyed by entity: one expression over the entity's fields and the caller's properties (caller.<property>), giving true or false, in the subset of docs/conventions.md. A holder reads and changes only the records it holds for; an entity not listed is reached whole; a caller holding several roles reaches the union of their rows, after PostgreSQL's permissive row security policies. A rows rule grants nothing: the permission a holder needs is still the role's (ADR-095).",
          "type": "object",
          "propertyNames": {
            "$ref": "#/$defs/typeName"
          },
          "additionalProperties": {
            "type": "string",
            "minLength": 1
          },
          "minProperties": 1
        },
        "through": {
          "description": "SpecArch keyword. The clients a grant holds through, keyed by a permission the role grants, directly or by implies: the application the caller signed in through, or the client calling on its own account, must be one listed, checked at every hop against the token's client_id or tctx.application. A permission not listed holds through every client. Listing nobody is not written: to close the grant, drop the permission (ADR-106, ADR-108).",
          "type": "object",
          "propertyNames": {
            "anyOf": [
              {
                "$ref": "#/$defs/permissionName"
              },
              {
                "$ref": "#/$defs/permissionReference"
              }
            ]
          },
          "additionalProperties": {
            "type": "array",
            "items": {
              "$ref": "#/$defs/clientName"
            },
            "uniqueItems": true
          },
          "minProperties": 1
        },
        "satisfies": {
          "$ref": "#/$defs/satisfies"
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        }
      },
      "required": [
        "description",
        "permissions"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "separationOfDuties": {
      "type": "object",
      "properties": {
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "permissions": {
          "description": "The permissions of the set, each declared and none of them public.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/permissionName"
          },
          "minItems": 2,
          "uniqueItems": true
        },
        "cardinality": {
          "description": "How many of the set's permissions one holder may not reach: at least 2, at most the number the set names, and 2 when left out.",
          "type": "integer",
          "minimum": 2
        },
        "satisfies": {
          "$ref": "#/$defs/satisfies"
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        }
      },
      "required": [
        "description",
        "permissions"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "session": {
      "description": "SpecArch keyword. The one session object of a specification.",
      "type": "object",
      "properties": {
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "idleTimeout": {
          "description": "The time without a request after which the session expires.",
          "$ref": "#/$defs/duration"
        },
        "absoluteTimeout": {
          "description": "The time after signing in after which the session expires, whatever the caller does.",
          "$ref": "#/$defs/duration"
        },
        "satisfies": {
          "$ref": "#/$defs/satisfies"
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        }
      },
      "anyOf": [
        {
          "required": [
            "idleTimeout"
          ]
        },
        {
          "required": [
            "absoluteTimeout"
          ]
        }
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "signIn": {
      "description": "SpecArch keyword. The one sign-in flow through an identity provider of a specification (ADR-182).",
      "type": "object",
      "properties": {
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "kind": {
          "description": "The protocol: oidc, OpenID Connect Core 1.0.",
          "type": "string",
          "enum": [
            "oidc"
          ]
        },
        "provider": {
          "description": "The dependency, of kind identityProvider, the person signs in at and the callback calls to exchange the code.",
          "$ref": "#/$defs/memberName"
        },
        "client": {
          "description": "The client, of kind application, the person signs in through: the identity token's aud is its client_id, which the deployment gives (deployments.<environment>.clients.<name>.clientId).",
          "type": "string",
          "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
        },
        "flow": {
          "description": "The grant: authorizationCode, the authorisation code flow of RFC 6749, section 4.1, and OpenID Connect Core, section 3.1.",
          "type": "string",
          "enum": [
            "authorizationCode"
          ]
        },
        "pkce": {
          "description": "Proof Key for Code Exchange (RFC 7636) with the S256 method, which RFC 9700, section 2.1.1, asks of every client.",
          "const": true
        },
        "callback": {
          "description": "operationId of the operation of this system the provider sends the person back to: a GET taking code and state as required query parameters, naming the provider under calls.",
          "$ref": "#/$defs/memberName"
        },
        "identityToken": {
          "description": "The token, under tokens, the provider returns from the exchange: a JWT declaring iss, aud and nonce, with no const or enum on iss or aud, since the issuer and the client_id are the deployment's.",
          "$ref": "#/$defs/memberName"
        },
        "logout": {
          "description": "What ends a session from the provider's side.",
          "type": "object",
          "properties": {
            "backChannel": {
              "description": "operationId of the operation the provider calls when the person signs out there (OpenID Connect Back-Channel Logout 1.0), which only declared service clients may call.",
              "$ref": "#/$defs/memberName"
            }
          },
          "required": [
            "backChannel"
          ],
          "patternProperties": {
            "^x-": {}
          },
          "additionalProperties": false
        },
        "satisfies": {
          "$ref": "#/$defs/satisfies"
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        }
      },
      "required": [
        "kind",
        "provider",
        "client",
        "flow",
        "pkce",
        "callback",
        "identityToken"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "pathItem": {
      "description": "OpenAPI keyword. The operations on one path.",
      "type": "object",
      "properties": {
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "parameters": {
          "$ref": "#/$defs/parameters"
        },
        "get": {
          "$ref": "#/$defs/operation"
        },
        "post": {
          "$ref": "#/$defs/operation"
        },
        "put": {
          "$ref": "#/$defs/operation"
        },
        "patch": {
          "$ref": "#/$defs/operation"
        },
        "delete": {
          "$ref": "#/$defs/operation"
        }
      },
      "anyOf": [
        {
          "required": [
            "get"
          ]
        },
        {
          "required": [
            "post"
          ]
        },
        {
          "required": [
            "put"
          ]
        },
        {
          "required": [
            "patch"
          ]
        },
        {
          "required": [
            "delete"
          ]
        }
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "parameters": {
      "type": "array",
      "items": {
        "$ref": "#/$defs/parameter"
      }
    },
    "parameter": {
      "description": "OpenAPI keyword.",
      "type": "object",
      "properties": {
        "name": {
          "type": "string",
          "minLength": 1
        },
        "in": {
          "type": "string",
          "enum": [
            "path",
            "query",
            "header"
          ]
        },
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "required": {
          "type": "boolean"
        },
        "schema": {
          "$ref": "#/$defs/field"
        }
      },
      "required": [
        "name",
        "in",
        "schema"
      ],
      "if": {
        "properties": {
          "in": {
            "const": "path"
          }
        }
      },
      "then": {
        "properties": {
          "required": {
            "const": true
          }
        },
        "required": [
          "required"
        ]
      },
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "operation": {
      "description": "OpenAPI keywords plus the SpecArch 'permission'. An operation without a permission is invalid: access is fail-closed.",
      "type": "object",
      "properties": {
        "operationId": {
          "$ref": "#/$defs/memberName"
        },
        "summary": {
          "type": "string",
          "minLength": 1
        },
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "permission": {
          "description": "SpecArch keyword. The one permission a caller must hold. Use 'public' for an endpoint open to everyone, and 'nobody' for a route that exists and is closed to everyone on purpose, which stays in the contract and refuses every caller (ADR-096).",
          "$ref": "#/$defs/permissionName"
        },
        "callers": {
          "description": "SpecArch keyword. Who may call: the explicit subset, people (anyone signed in; which people is the roles' business) and clients by name, in any order. Left out, it is [people]: a client is refused. A client listed must hold a role that grants the permission, and a service with no roles cannot be listed (ADR-110). There is no all: a client added later is admitted only once someone writes it here.",
          "type": "array",
          "items": {
            "anyOf": [
              {
                "type": "string",
                "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
              },
              {
                "$ref": "#/$defs/clientReference"
              }
            ]
          }
        },
        "token": {
          "description": "SpecArch keyword. The token this operation accepts, when it is not the default: a name under tokens (ADR-097).",
          "$ref": "#/$defs/memberName"
        },
        "via": {
          "description": "SpecArch keyword. The immediate callers of this operation on a person's behalf: the services that call it with the transaction token, each with a workload-identity proof. Required on an operation accepting a transaction token or a token declaring act, refused elsewhere; every caller is written out, since a wildcard would admit a hop added later without anyone writing it (ADR-111).",
          "type": "array",
          "items": {
            "anyOf": [
              {
                "$ref": "#/$defs/clientName"
              },
              {
                "$ref": "#/$defs/clientReference"
              }
            ]
          }
        },
        "middlewares": {
          "description": "SpecArch keyword. The middlewares the operation runs before its handler, in the order they run, by their names under middlewares, one that runs twice named twice; an empty list says it runs none.",
          "type": "array",
          "items": {
            "type": "string",
            "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
          }
        },
        "parameters": {
          "$ref": "#/$defs/parameters"
        },
        "requestBody": {
          "$ref": "#/$defs/requestBody"
        },
        "responses": {
          "type": "object",
          "propertyNames": {
            "pattern": "^([1-5][0-9][0-9]|default)$"
          },
          "additionalProperties": {
            "$ref": "#/$defs/response"
          },
          "minProperties": 1
        },
        "emits": {
          "description": "SpecArch keyword. Channel messages this operation publishes, as 'channel/Message'.",
          "type": "array",
          "items": {
            "type": "string",
            "pattern": "^[a-z][a-z0-9]*(\\.[a-z][a-z0-9]*)*/[A-Z][A-Za-z0-9]*$"
          },
          "uniqueItems": true
        },
        "calls": {
          "description": "SpecArch keyword. The dependencies this operation calls, by their names under 'dependencies'. An entry may name one operation of a dependency that is another specification, as customerRegistry#/paths/~1customers/get.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/operationRef"
          },
          "uniqueItems": true
        },
        "idempotencyKey": {
          "description": "SpecArch keyword. The name of a header parameter of this operation by which a repeated request is told from a new one: a request repeated with the same key is answered as the first was and has no second effect, and a different request with a key already used is refused. Only on a method that is not idempotent by itself (RFC 9110, 9.2.2): post or patch.",
          "type": "string",
          "minLength": 1
        },
        "handshake": {
          "description": "SpecArch keyword. The handshake, by its name under handshakes, whose envelope this operation's request travels in, and its response too unless the operation streams a download, which leaves the envelope. A client establishes the handshake first, through the operation the handshake names under establishedBy.",
          "$ref": "#/$defs/memberName"
        },
        "stream": {
          "description": "SpecArch keyword. The operation carries a file as a stream rather than a body read whole: an upload reads the request body from its first byte to its last as it arrives, a download writes the response body the same way. The media type and that it is binary stay where OpenAPI puts them, in the request body of an upload and the success response of a download, as a string of format binary. An upload's parameters, which cannot travel in a body that is the file, go under parameters. The largest upload is limits.maxRequestBytes, the largest download limits.maxResponseBytes.",
          "type": "object",
          "properties": {
            "direction": {
              "description": "upload: the request body is the file. download: the success response's body is the file.",
              "type": "string",
              "enum": [
                "upload",
                "download"
              ]
            },
            "parameters": {
              "description": "SpecArch keyword. An upload's parameters, sent together as one JSON object in one header of the request beside the file: a schema of type object with its properties, or a $ref to a schema or an entity, as a request body's. Allowed beside direction upload only. Which header carries them is the stack's (ADR-162).",
              "$ref": "#/$defs/field"
            }
          },
          "required": [
            "direction"
          ],
          "propertyNames": {
            "not": {
              "$ref": "#/$defs/stackSpecificKey"
            }
          },
          "patternProperties": {
            "^x-": {}
          },
          "additionalProperties": false
        },
        "guard": {
          "$ref": "#/$defs/guard"
        },
        "listOf": {
          "$ref": "#/$defs/listOf"
        },
        "limits": {
          "$ref": "#/$defs/limits"
        },
        "algorithm": {
          "description": "SpecArch keyword. The algorithm this operation runs, if any.",
          "$ref": "#/$defs/memberName"
        },
        "deprecated": {
          "type": "boolean"
        },
        "enabledBy": {
          "description": "SpecArch keyword. The boolean setting of configuration that switches this on: while the setting is false it is refused as not available. The derived case 'disabled by <setting>' checks it.",
          "$ref": "#/$defs/memberName"
        },
        "satisfies": {
          "$ref": "#/$defs/satisfies"
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        }
      },
      "required": [
        "operationId",
        "summary",
        "permission",
        "responses"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "requestBody": {
      "type": "object",
      "properties": {
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "required": {
          "type": "boolean"
        },
        "content": {
          "$ref": "#/$defs/content"
        }
      },
      "required": [
        "content"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "response": {
      "type": "object",
      "properties": {
        "description": {
          "type": "string",
          "minLength": 1
        },
        "content": {
          "$ref": "#/$defs/content"
        },
        "problem": {
          "type": "string",
          "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$",
          "description": "SpecArch keyword. The problem type this response answers with, by its name under errors. Once the specification declares errors, every 4xx and 5xx response names one."
        }
      },
      "required": [
        "description"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "content": {
      "description": "OpenAPI keyword. Media type to schema.",
      "type": "object",
      "propertyNames": {
        "pattern": "^[a-z]+/[a-z0-9.+-]+$"
      },
      "additionalProperties": {
        "type": "object",
        "properties": {
          "schema": {
            "$ref": "#/$defs/field"
          }
        },
        "required": [
          "schema"
        ],
        "propertyNames": {
          "not": {
            "$ref": "#/$defs/stackSpecificKey"
          }
        },
        "patternProperties": {
          "^x-": {}
        },
        "additionalProperties": false
      },
      "minProperties": 1
    },
    "guard": {
      "description": "SpecArch keyword. What is checked together with a data change: the entity it writes, a precondition over that entity's fields that must hold on the records as they are at the moment of the change, and the exact number of records it changes. The checks run with the change itself, so a writer who read a record before another writer changed it is refused rather than overwriting the other's change, and a change that would touch more records than expected is refused as a whole. The validator derives the cases 'guard precondition fails' and 'concurrent write'.",
      "type": "object",
      "properties": {
        "entity": {
          "description": "The entity whose records the change writes.",
          "$ref": "#/$defs/typeName"
        },
        "precondition": {
          "description": "One expression in SpecArch's subset of CEL (docs/conventions.md) over the entity's fields, giving true or false, that must hold on each record as it is when the change is made.",
          "type": "string",
          "minLength": 1
        },
        "recordsChanged": {
          "description": "The exact number of records of the entity the change writes.",
          "type": "integer",
          "minimum": 0
        },
        "writes": {
          "description": "SpecArch keyword. What the change writes, when no keyword of the entry says it: set, the fields it sets, or delete, that it deletes the records (sets the soft-delete flag of an entity deleted softly). A transition the entry triggers still moves the state field, and set adds to it; a PUT of the entity by one path parameter and a DELETE by one path parameter already say what they write, so writes on one is an error. specarch-gen-scripts writes the guarded script from it (ADR-168).",
          "type": "object",
          "properties": {
            "set": {
              "description": "The fields the change sets, each with its value: one expression in SpecArch's subset of CEL (docs/conventions.md) that is a literal of the field's type (a string in double quotes, a number, true, false, or null for a field that is not required or whose type allows null) or given, the value the operator gives when running the change. Neither the key nor the state field is set here: a key names the record, and a state is moved by a transition.",
              "type": "object",
              "propertyNames": {
                "$ref": "#/$defs/memberName"
              },
              "additionalProperties": {
                "type": "string",
                "minLength": 1
              },
              "minProperties": 1
            },
            "delete": {
              "description": "The change deletes the records, or sets their soft-delete flag when the entity is deleted softly.",
              "const": true
            }
          },
          "minProperties": 1,
          "maxProperties": 1,
          "additionalProperties": false
        }
      },
      "required": [
        "entity",
        "recordsChanged"
      ],
      "additionalProperties": false
    },
    "channel": {
      "description": "AsyncAPI keywords.",
      "type": "object",
      "properties": {
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "carriedBy": {
          "description": "SpecArch keyword. The dependencies, by their keys under dependencies, that carry the channel: the broker it lives on, or the system that receives its messages directly. Left out, the channel is this system's own (ADR-134).",
          "type": "array",
          "items": {
            "type": "string",
            "minLength": 1
          },
          "minItems": 1,
          "uniqueItems": true
        },
        "messages": {
          "type": "object",
          "propertyNames": {
            "$ref": "#/$defs/typeName"
          },
          "additionalProperties": {
            "$ref": "#/$defs/message"
          },
          "minProperties": 1
        },
        "satisfies": {
          "$ref": "#/$defs/satisfies"
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        }
      },
      "required": [
        "messages"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "message": {
      "description": "AsyncAPI keywords. One event.",
      "type": "object",
      "properties": {
        "summary": {
          "type": "string",
          "minLength": 1
        },
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "payload": {
          "$ref": "#/$defs/field"
        },
        "satisfies": {
          "$ref": "#/$defs/satisfies"
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        }
      },
      "required": [
        "summary",
        "payload"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "dependency": {
      "description": "SpecArch keyword. One external system an operation calls.",
      "type": "object",
      "properties": {
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "timeout": {
          "description": "The time limit of one call: after it, the call is given up and the operation answers as it does when the dependency fails.",
          "$ref": "#/$defs/duration"
        },
        "kind": {
          "description": "SpecArch keyword. What the dependency is: system, a software system with an interface this one calls; database, a data store another party keeps that this system reads or writes directly; messageBroker, a broker that carries channels; fileStore, a file exchange or object store; identityProvider, the issuer of the tokens this system accepts. Left out, it is system. It sets the dependency's shape in the context diagram (ADR-134).",
          "enum": [
            "system",
            "database",
            "messageBroker",
            "fileStore",
            "identityProvider"
          ]
        },
        "protocol": {
          "description": "AsyncAPI keyword, from its server object: how the dependency is reached, as a lowercase URI scheme name (RFC 3986, 3.1), such as https, grpc, amqp, kafka, mqtt, postgresql, sftp or smtp. Kept open, as AsyncAPI keeps it (ADR-134).",
          "type": "string",
          "pattern": "^[a-z][a-z0-9+.-]*$"
        },
        "specification": {
          "description": "SpecArch keyword. When the dependency is a system specified on its own: that specification's name, its info.name. Its elements are then named from this specification as <dependency>#/<pointer>, in a $ref, a relation's target, a picker's or a list page's source, and calls.",
          "type": "string",
          "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
        },
        "version": {
          "description": "SpecArch keyword. The info.version of the other specification that the references were written against; the validator compares it when that specification is given.",
          "type": "string",
          "pattern": "^[0-9]+\\.[0-9]+\\.[0-9]+(-[0-9A-Za-z.-]+)?$"
        },
        "satisfies": {
          "$ref": "#/$defs/satisfies"
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        }
      },
      "required": [
        "description",
        "timeout"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false,
      "dependentRequired": {
        "specification": [
          "version"
        ],
        "version": [
          "specification"
        ]
      }
    },
    "page": {
      "description": "SpecArch keyword. A screen of one of six kinds: a list, a form or a view of an entity's records, a task that submits to an operation without loading a record, a content page of headings, text, images and links that loads and submits nothing, or a custom page, a screen the project builds by hand, for which the generators write the route, the guard and the menu entry. Generators map it onto the target project's component library.",
      "type": "object",
      "properties": {
        "kind": {
          "type": "string",
          "enum": [
            "list",
            "form",
            "view",
            "task",
            "content",
            "custom"
          ]
        },
        "title": {
          "type": "string",
          "minLength": 1
        },
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "route": {
          "description": "Client-side route; {param} marks a path parameter.",
          "type": "string",
          "pattern": "^/"
        },
        "entity": {
          "description": "The entity whose records a list, form or view shows. A task page and a content page show none and leave it out; a custom page may name the entity whose records its screen works on. A list page whose source is a list of another specification names that list's entity the same way, as customerRegistry#/entities/Customer.",
          "$ref": "#/$defs/entityTarget"
        },
        "permission": {
          "description": "Fail-closed, like an operation.",
          "$ref": "#/$defs/permissionName"
        },
        "source": {
          "description": "operationId that loads the page's data. Required for list and view; a form that creates a new row has nothing to load and leaves it out, a form that edits an existing row names the operation that loads it. A list page may name a list of another specification through a dependency, as customerRegistry#/paths/~1customers/get, with its entity named the same way.",
          "$ref": "#/$defs/operationRef"
        },
        "submit": {
          "description": "For a form or a task: operationId that receives it. A task's fields are properties of its request body.",
          "$ref": "#/$defs/memberName"
        },
        "columns": {
          "description": "For a list: fields shown, in order.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/memberName"
          },
          "minItems": 1,
          "uniqueItems": true
        },
        "compactColumns": {
          "description": "For a list: the columns a compact screen keeps, in order. What compact means in points or pixels, and how the row is laid out, is the stack's.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/memberName"
          },
          "minItems": 1,
          "uniqueItems": true
        },
        "fields": {
          "description": "For a form or view: fields of its entity shown, in order. For a task: properties of the submit operation's request body, every required one among them.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/memberName"
          },
          "minItems": 1,
          "uniqueItems": true
        },
        "sections": {
          "description": "For a form or a view, in place of fields: its fields in groups, each with a title, in the order a person reads them, which is the focus order (WCAG 2.2, 2.4.3). How groups sit on a screen is the stack's.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/pageSection"
          },
          "minItems": 1
        },
        "blocks": {
          "description": "For a content page: what it shows under its title, in the order a person reads them, which is the reading and focus order (WCAG 2.2, 1.3.2 and 2.4.3). Every text of a block is a string key of the page, translated as its title is. How blocks sit on a screen is the stack's.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/contentBlock"
          },
          "minItems": 1
        },
        "childRows": {
          "description": "For a form: the records of a one-to-many relation of its entity, edited as rows under it, one entry per relation, in the order a person reads them.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/childRows"
          },
          "minItems": 1
        },
        "filters": {
          "description": "For a list: fields the user can filter on.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/memberName"
          },
          "uniqueItems": true
        },
        "actions": {
          "type": "array",
          "items": {
            "$ref": "#/$defs/action"
          }
        },
        "onSubmitted": {
          "description": "For a form: where a successful submission leads. For a task: what each success the submit operation answers leads to, keyed by its response status. A page that submits to a workflow's trigger acts on the 202 answer, a form with its one event and a task under 202, with the message that says the request waits for approval: the page's pending state.",
          "type": "object"
        },
        "onSelect": {
          "description": "For a list: where selecting a row leads.",
          "$ref": "#/$defs/pageEvent"
        },
        "inbox": {
          "$ref": "#/$defs/inbox"
        },
        "pickers": {
          "description": "For a form: the fields that hold the key of another entity's record, keyed by field, each picked from a list of that record. The field is the via of a many-to-one relation of the page's entity, which names the record's entity.",
          "type": "object",
          "additionalProperties": {
            "$ref": "#/$defs/picker"
          },
          "minProperties": 1
        },
        "fieldConditions": {
          "description": "For a form or a view: when a field it shows is read-only or hidden, keyed by field. Which mode a page is in, create, edit or view, is the page itself: a form without source creates, a form with one edits, and a view shows.",
          "type": "object",
          "additionalProperties": {
            "$ref": "#/$defs/fieldCondition"
          },
          "minProperties": 1
        },
        "checks": {
          "description": "For a form or a task: rules across the fields it shows, checked before it is sent, keyed in kebab case. On a task the fields are properties of the request body it sends.",
          "type": "object",
          "propertyNames": {
            "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
          },
          "additionalProperties": {
            "$ref": "#/$defs/formCheck"
          },
          "minProperties": 1
        },
        "enteredTwice": {
          "description": "For a form or a task: fields a person types twice, so a mistake shows before it is sent. The second entry is compared and never sent.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/memberName"
          },
          "minItems": 1,
          "uniqueItems": true
        },
        "states": {
          "$ref": "#/$defs/pageStates"
        },
        "enabledBy": {
          "description": "SpecArch keyword. The boolean setting of configuration that switches this on: while the setting is false it is refused as not available. The derived case 'disabled by <setting>' checks it.",
          "$ref": "#/$defs/memberName"
        },
        "satisfies": {
          "$ref": "#/$defs/satisfies"
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        }
      },
      "required": [
        "kind",
        "title",
        "route",
        "permission"
      ],
      "allOf": [
        {
          "if": {
            "properties": {
              "kind": {
                "const": "list"
              }
            }
          },
          "then": {
            "required": [
              "columns",
              "source",
              "entity"
            ],
            "properties": {
              "onSubmitted": {
                "$ref": "#/$defs/pageEvent"
              }
            }
          }
        },
        {
          "if": {
            "properties": {
              "kind": {
                "const": "form"
              }
            }
          },
          "then": {
            "required": [
              "submit",
              "entity"
            ],
            "properties": {
              "onSubmitted": {
                "$ref": "#/$defs/pageEvent"
              }
            }
          }
        },
        {
          "if": {
            "properties": {
              "kind": {
                "const": "view"
              }
            }
          },
          "then": {
            "required": [
              "source",
              "entity"
            ],
            "properties": {
              "onSubmitted": {
                "$ref": "#/$defs/pageEvent"
              }
            }
          }
        },
        {
          "if": {
            "properties": {
              "kind": {
                "const": "task"
              }
            }
          },
          "then": {
            "required": [
              "submit"
            ],
            "properties": {
              "onSubmitted": {
                "$ref": "#/$defs/statusEvents"
              }
            }
          }
        },
        {
          "if": {
            "properties": {
              "kind": {
                "const": "content"
              }
            },
            "required": [
              "kind"
            ]
          },
          "then": {
            "required": [
              "blocks"
            ]
          }
        }
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "action": {
      "type": "object",
      "properties": {
        "label": {
          "type": "string",
          "minLength": 1
        },
        "kind": {
          "type": "string",
          "enum": [
            "navigate",
            "operation"
          ]
        },
        "target": {
          "description": "A page name for navigate, an operationId for operation.",
          "type": "string",
          "minLength": 1
        },
        "permission": {
          "description": "Shown only to callers holding it; defaults to the page's permission.",
          "$ref": "#/$defs/permissionName"
        },
        "confirm": {
          "description": "Question asked before an operation runs.",
          "type": "string"
        },
        "reason": {
          "description": "For an operation with confirm: the property of its request body that carries the reason the person gives in the confirmation, a string the body requires.",
          "$ref": "#/$defs/memberName"
        },
        "when": {
          "description": "An expression over the fields of the record the action is on, a row of a list or the record a view or an edit form shows, in the expression subset; the action is offered only while it is true.",
          "type": "string",
          "minLength": 1
        },
        "then": {
          "description": "For an operation: where it leads once it succeeds.",
          "$ref": "#/$defs/pageEvent"
        },
        "with": {
          "description": "For navigate on a list: the route parameters of the page it opens, each from a field of the row it is on, exactly the parameters that page's route takes. A list's action that opens a page whose route takes a parameter is offered on each row, while its when holds; one whose page takes none is a button of the list's toolbar.",
          "type": "object",
          "additionalProperties": {
            "$ref": "#/$defs/memberName"
          },
          "minProperties": 1
        }
      },
      "required": [
        "label",
        "kind",
        "target"
      ],
      "dependentRequired": {
        "reason": [
          "confirm"
        ]
      },
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "pageEvent": {
      "description": "SpecArch keyword, after the navigation flow of OMG's IFML. Where an event of a page leads: to another page with the route parameters it needs, and with a message announced to the person (WCAG 2.2, 4.1.3). Geometry and animation are a stack's.",
      "type": "object",
      "properties": {
        "navigate": {
          "description": "The page the event leads to, or signIn, the reserved word for the identity provider's sign-in (ADR-182): the one event that leaves the application, on a task page's answer or an action's then, with no with and no message.",
          "type": "string",
          "minLength": 1
        },
        "with": {
          "description": "The route parameters of the page navigated to, each from a field of this page's entity: the record submitted, selected or acted on. On a task page, each from a property of the body of the response the event follows.",
          "type": "object",
          "additionalProperties": {
            "$ref": "#/$defs/memberName"
          },
          "minProperties": 1
        },
        "message": {
          "description": "A status message, a full sentence, announced without moving focus.",
          "type": "string",
          "minLength": 1
        }
      },
      "minProperties": 1,
      "dependentRequired": {
        "with": [
          "navigate"
        ]
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "inbox": {
      "description": "SpecArch keyword. For a list: the workflow and approval step it is the inbox of, listing the requests that wait there. The list shows the workflow's subject and checks the step's permission.",
      "type": "object",
      "properties": {
        "workflow": {
          "description": "The workflow, by its name under workflows.",
          "type": "string",
          "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
        },
        "step": {
          "description": "The approval step of that workflow whose requests the list shows.",
          "$ref": "#/$defs/memberName"
        }
      },
      "required": [
        "workflow",
        "step"
      ],
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "statusEvents": {
      "description": "SpecArch keyword. What a task page does on each success its submit operation answers, keyed by the response status, each one the operation declares. A problem the operation answers is shown under the page's failed states, not here.",
      "type": "object",
      "propertyNames": {
        "pattern": "^2[0-9][0-9]$"
      },
      "additionalProperties": {
        "$ref": "#/$defs/pageEvent"
      },
      "minProperties": 1
    },
    "flow": {
      "type": "object",
      "properties": {
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "actor": {
          "description": "The role that does the task; it must be allowed to open every page on the way.",
          "$ref": "#/$defs/roleName"
        },
        "steps": {
          "description": "The pages in order, each with the event that leads to the next one's page.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/flowStep"
          },
          "minItems": 2
        },
        "satisfies": {
          "$ref": "#/$defs/satisfies"
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        }
      },
      "required": [
        "description",
        "actor",
        "steps"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "flowStep": {
      "type": "object",
      "properties": {
        "page": {
          "description": "The page of the step.",
          "type": "string",
          "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
        },
        "event": {
          "description": "What the person does on it: selects a row of a list, submits a form, or takes an action.",
          "type": "string",
          "enum": [
            "select",
            "submitted",
            "action"
          ]
        },
        "action": {
          "description": "For event action: the label of the action.",
          "type": "string",
          "minLength": 1
        }
      },
      "required": [
        "page",
        "event"
      ],
      "if": {
        "properties": {
          "event": {
            "const": "action"
          }
        },
        "required": [
          "event"
        ]
      },
      "then": {
        "required": [
          "action"
        ]
      },
      "else": {
        "if": {
          "required": [
            "event"
          ]
        },
        "then": {
          "not": {
            "required": [
              "action"
            ]
          }
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "workflow": {
      "type": "object",
      "properties": {
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "trigger": {
          "description": "The operationId that starts the workflow. Its request body is the workflow's form, and it answers 202: the request is accepted and waits.",
          "$ref": "#/$defs/memberName"
        },
        "subject": {
          "description": "The entity that holds the request while it waits.",
          "$ref": "#/$defs/typeName"
        },
        "steps": {
          "description": "The steps in order, after BPMN 2.0: an approval is a user task with its potential owners and a timer, an operation a service task. A refusal at an approval ends the request.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/workflowStep"
          },
          "minItems": 1
        },
        "emits": {
          "description": "The channel messages the workflow publishes when it ends, approved or refused, as channel/Message, so a page waiting on it knows how the end is announced.",
          "type": "array",
          "items": {
            "type": "string",
            "pattern": "^[a-z][a-z0-9]*(\\.[a-z][a-z0-9]*)*/[A-Z][A-Za-z0-9]*$"
          },
          "minItems": 1,
          "uniqueItems": true
        },
        "satisfies": {
          "$ref": "#/$defs/satisfies"
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        }
      },
      "required": [
        "description",
        "trigger",
        "subject",
        "steps"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "workflowStep": {
      "type": "object",
      "properties": {
        "name": {
          "description": "The step's name, unique in the workflow.",
          "$ref": "#/$defs/memberName"
        },
        "kind": {
          "description": "approval: people with the permission approve or refuse the request; operation: the system calls an operation once every approval before it has passed.",
          "type": "string",
          "enum": [
            "approval",
            "operation"
          ]
        },
        "approvers": {
          "description": "For an approval: the roles that may approve, each granting the permission.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/roleName"
          },
          "minItems": 1,
          "uniqueItems": true
        },
        "permission": {
          "description": "For an approval: the permission the approval checks; never the trigger's.",
          "$ref": "#/$defs/permissionName"
        },
        "deadline": {
          "description": "For an approval: how long the request waits for an answer.",
          "$ref": "#/$defs/duration"
        },
        "onDeadline": {
          "description": "For an approval: what the deadline does when it passes. refuse ends the request; escalate moves it to the later approval step named under escalateTo.",
          "type": "string",
          "enum": [
            "refuse",
            "escalate"
          ]
        },
        "escalateTo": {
          "description": "With onDeadline escalate: the later approval step the request moves to.",
          "$ref": "#/$defs/memberName"
        },
        "operation": {
          "description": "For an operation step: the operationId the system calls.",
          "$ref": "#/$defs/memberName"
        }
      },
      "required": [
        "name",
        "kind"
      ],
      "if": {
        "properties": {
          "kind": {
            "const": "approval"
          }
        }
      },
      "then": {
        "required": [
          "approvers",
          "permission",
          "deadline",
          "onDeadline"
        ],
        "not": {
          "required": [
            "operation"
          ]
        },
        "if": {
          "properties": {
            "onDeadline": {
              "const": "escalate"
            }
          }
        },
        "then": {
          "required": [
            "escalateTo"
          ]
        },
        "else": {
          "not": {
            "required": [
              "escalateTo"
            ]
          }
        }
      },
      "else": {
        "required": [
          "operation"
        ],
        "allOf": [
          {
            "not": {
              "required": [
                "approvers"
              ]
            }
          },
          {
            "not": {
              "required": [
                "permission"
              ]
            }
          },
          {
            "not": {
              "required": [
                "deadline"
              ]
            }
          },
          {
            "not": {
              "required": [
                "onDeadline"
              ]
            }
          },
          {
            "not": {
              "required": [
                "escalateTo"
              ]
            }
          }
        ]
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "pageStates": {
      "description": "SpecArch keyword. What a page shows in each state but its content: empty and filtered empty for a list, and failed per problem type it can meet. Loading and submitting have no text of their own, and a stack draws them its way. Without states, a stack shows its own.",
      "type": "object",
      "properties": {
        "empty": {
          "description": "For a list: what it shows when there are no records.",
          "$ref": "#/$defs/pageState"
        },
        "filteredEmpty": {
          "description": "For a list with filters: what it shows when no record matches them.",
          "$ref": "#/$defs/pageState"
        },
        "failed": {
          "description": "What the page shows when an operation it calls fails, keyed by problem type, or default for every problem type not named.",
          "type": "object",
          "propertyNames": {
            "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
          },
          "additionalProperties": {
            "$ref": "#/$defs/pageState"
          },
          "minProperties": 1
        }
      },
      "minProperties": 1,
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "pageState": {
      "type": "object",
      "properties": {
        "message": {
          "description": "A full sentence the person reads, and a screen reader announces (WCAG 2.2, 3.3.1 and 4.1.3).",
          "type": "string",
          "minLength": 1
        },
        "field": {
          "description": "For a failed state of a form: the field the problem is about, so the message shows beside it.",
          "$ref": "#/$defs/memberName"
        }
      },
      "required": [
        "message"
      ],
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "picker": {
      "description": "SpecArch keyword. A field picked from a list of the records it may hold the key of.",
      "type": "object",
      "properties": {
        "source": {
          "description": "operationId of the list the record is picked from, an operation whose listOf names the relation's target; or such an operation of another specification through a dependency, as customerRegistry#/paths/~1customers/get.",
          "$ref": "#/$defs/operationRef"
        },
        "shows": {
          "description": "The fields of the picked record a person reads to choose it, in order.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/memberName"
          },
          "minItems": 1,
          "uniqueItems": true
        },
        "fills": {
          "description": "Other fields of the form set from the picked record: the form's field, then the record's field of the same type.",
          "type": "object",
          "additionalProperties": {
            "$ref": "#/$defs/memberName"
          },
          "minProperties": 1
        }
      },
      "required": [
        "source",
        "shows"
      ],
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "fieldCondition": {
      "description": "SpecArch keyword. When a field a page shows is read-only or hidden. Each expression is over the fields of the record, in the expression subset.",
      "type": "object",
      "properties": {
        "readOnly": {
          "description": "For a form: the field is shown and never changed on this page.",
          "const": true
        },
        "readOnlyWhen": {
          "description": "For a form: the field is shown and not changed while this is true.",
          "type": "string",
          "minLength": 1
        },
        "hiddenWhen": {
          "description": "The field is not shown while this is true.",
          "type": "string",
          "minLength": 1
        }
      },
      "minProperties": 1,
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "formCheck": {
      "description": "SpecArch keyword. A rule across a form's fields, an expression over the fields it shows that must be true before it is sent.",
      "type": "object",
      "properties": {
        "expression": {
          "type": "string",
          "minLength": 1
        },
        "message": {
          "description": "A full sentence the person reads when the rule does not hold.",
          "type": "string",
          "minLength": 1
        },
        "field": {
          "description": "The field the message shows beside.",
          "$ref": "#/$defs/memberName"
        }
      },
      "required": [
        "expression",
        "message"
      ],
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "pageSection": {
      "type": "object",
      "properties": {
        "title": {
          "description": "The heading of the group.",
          "type": "string",
          "minLength": 1
        },
        "fields": {
          "type": "array",
          "items": {
            "$ref": "#/$defs/memberName"
          },
          "minItems": 1,
          "uniqueItems": true
        }
      },
      "required": [
        "title",
        "fields"
      ],
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "contentBlock": {
      "description": "SpecArch keyword. One block of a content page: a heading, a paragraph of text, an image or a link, exactly one of them.",
      "type": "object",
      "properties": {
        "heading": {
          "description": "A heading over the blocks after it. The page's title is the heading of level 1.",
          "type": "object",
          "properties": {
            "level": {
              "description": "Its level, 1 to 6, as HTML's h1 to h6; a level is at most one below the heading before it (WCAG 2.2, 1.3.1).",
              "type": "integer",
              "minimum": 1,
              "maximum": 6
            },
            "text": {
              "type": "string",
              "minLength": 1
            }
          },
          "required": [
            "level",
            "text"
          ],
          "additionalProperties": false
        },
        "text": {
          "description": "A paragraph.",
          "type": "string",
          "minLength": 1
        },
        "image": {
          "description": "An image the project serves at path, beside the screens; the generator copies nothing and checks no file.",
          "type": "object",
          "properties": {
            "path": {
              "description": "Where the image is served, relative to the site's root, as images/studio.jpg: no scheme, no leading / or \\, no . or .. folder and no ?, #, % or space, so it stays on the site.",
              "type": "string",
              "minLength": 1,
              "pattern": "^([^/\\\\:?#%\\s.][^/\\\\:?#%\\s]*|\\.[^/\\\\:?#%\\s.][^/\\\\:?#%\\s]*)(/([^/\\\\:?#%\\s.][^/\\\\:?#%\\s]*|\\.[^/\\\\:?#%\\s.][^/\\\\:?#%\\s]*))*$"
            },
            "alternativeText": {
              "description": "What the image shows, for who cannot see it (WCAG 2.2, 1.1.1). Required once the specification names its accessibility target.",
              "type": "string",
              "minLength": 1
            }
          },
          "required": [
            "path"
          ],
          "additionalProperties": false
        },
        "link": {
          "description": "A link to a page of the specification, whose route takes no parameter, or to an address outside it.",
          "type": "object",
          "properties": {
            "page": {
              "description": "The page it opens.",
              "type": "string",
              "minLength": 1
            },
            "href": {
              "description": "An address outside the specification: https, http or mailto only, so that no link runs script (javascript:) or carries a document (data:).",
              "type": "string",
              "pattern": "^(https?://[^\\s]+|mailto:[^\\s]+)$"
            },
            "label": {
              "description": "The link's text, which says where it leads (WCAG 2.2, 2.4.4). Required once the specification names its accessibility target.",
              "type": "string",
              "minLength": 1
            }
          },
          "oneOf": [
            {
              "required": [
                "page"
              ]
            },
            {
              "required": [
                "href"
              ]
            }
          ],
          "additionalProperties": false
        }
      },
      "oneOf": [
        {
          "required": [
            "heading"
          ]
        },
        {
          "required": [
            "text"
          ]
        },
        {
          "required": [
            "image"
          ]
        },
        {
          "required": [
            "link"
          ]
        }
      ],
      "additionalProperties": false
    },
    "childRows": {
      "description": "SpecArch keyword. The records of one relation of a form's entity, edited as rows under the form: added, changed and removed with it. Each row is validated by the target entity's own schema.",
      "type": "object",
      "properties": {
        "relation": {
          "description": "A one-to-many relation of the form's entity; its target is the entity of each row.",
          "$ref": "#/$defs/memberName"
        },
        "title": {
          "description": "The heading of the rows.",
          "type": "string",
          "minLength": 1
        },
        "fields": {
          "description": "The fields of the relation's target shown in each row, in order.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/memberName"
          },
          "minItems": 1,
          "uniqueItems": true
        },
        "maximum": {
          "description": "The most rows the form holds, loaded and new together; a row past it is refused.",
          "type": "integer",
          "minimum": 1,
          "maximum": 2147483647
        },
        "lockLoadedRows": {
          "description": "true: the rows loaded with the record are shown and cannot be changed or removed; only rows added on the form change.",
          "const": true
        }
      },
      "required": [
        "relation",
        "title",
        "fields"
      ],
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "tokenGroup": {
      "description": "A group of design tokens, after the W3C Design Tokens Community Group's Format Module 2025.10: $type gives the type of every token it holds that does not give its own, and every other key is a token, which has a $value, or a group.",
      "type": "object",
      "properties": {
        "$type": {
          "type": "string",
          "minLength": 1
        },
        "$description": {
          "type": "string"
        },
        "$extensions": {
          "description": "The format's extensions, keyed by the reverse domain of the tool that writes them; SpecArch keeps them and reads none.",
          "type": "object"
        },
        "$deprecated": {
          "description": "The format's deprecation: true, or a sentence saying what to use instead.",
          "type": [
            "boolean",
            "string"
          ]
        }
      },
      "patternProperties": {
        "^[^${}.][^{}.]*$": {
          "if": {
            "type": "object",
            "required": [
              "$value"
            ]
          },
          "then": {
            "$ref": "#/$defs/designToken"
          },
          "else": {
            "$ref": "#/$defs/tokenGroup"
          }
        }
      },
      "additionalProperties": false
    },
    "designToken": {
      "description": "A design token: its $value, of its type or an alias of another token written {group.token}, its $type when no group gives it and it is not an alias, a $description, and the format's $extensions and $deprecated.",
      "type": "object",
      "properties": {
        "$value": {},
        "$type": {
          "type": "string",
          "minLength": 1
        },
        "$description": {
          "type": "string"
        },
        "$extensions": {
          "description": "The format's extensions, keyed by the reverse domain of the tool that writes them; SpecArch keeps them and reads none.",
          "type": "object"
        },
        "$deprecated": {
          "description": "The format's deprecation: true, or a sentence saying what to use instead.",
          "type": [
            "boolean",
            "string"
          ]
        }
      },
      "required": [
        "$value"
      ],
      "additionalProperties": false
    },
    "colorPair": {
      "type": "object",
      "properties": {
        "text": {
          "description": "The colour token used as text or as the part of a control, by its path.",
          "type": "string",
          "minLength": 1
        },
        "background": {
          "description": "The colour token it is shown on.",
          "type": "string",
          "minLength": 1
        },
        "use": {
          "description": "text asks 4.5:1 at AA (1.4.3) and 7:1 at AAA (1.4.6); largeText, 18 point or 14 point bold, asks 3:1 and 4.5:1; control, the parts of a control and graphics, asks 3:1 (1.4.11).",
          "type": "string",
          "enum": [
            "text",
            "largeText",
            "control"
          ]
        }
      },
      "required": [
        "text",
        "background",
        "use"
      ],
      "additionalProperties": false
    },
    "algorithm": {
      "description": "SpecArch keyword. All three of formula, examples and pseudocode are required; the examples become test cases.",
      "type": "object",
      "properties": {
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "inputs": {
          "type": "object",
          "propertyNames": {
            "$ref": "#/$defs/memberName"
          },
          "additionalProperties": {
            "$ref": "#/$defs/field"
          },
          "minProperties": 1
        },
        "output": {
          "$ref": "#/$defs/field"
        },
        "formula": {
          "description": "The computation as one expression in SpecArch's subset of CEL (docs/conventions.md). It is type-checked against the inputs' declared types, with no implicit conversion, and its result must have the output's type. The validator evaluates it on every worked example.",
          "type": "string",
          "minLength": 1
        },
        "examples": {
          "type": "array",
          "items": {
            "$ref": "#/$defs/workedExample"
          },
          "minItems": 1
        },
        "pseudocode": {
          "type": "string",
          "minLength": 1
        },
        "satisfies": {
          "$ref": "#/$defs/satisfies"
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        }
      },
      "required": [
        "inputs",
        "output",
        "formula",
        "examples",
        "pseudocode"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "workedExample": {
      "type": "object",
      "properties": {
        "name": {
          "type": "string",
          "minLength": 1
        },
        "inputs": {
          "type": "object",
          "propertyNames": {
            "$ref": "#/$defs/memberName"
          },
          "minProperties": 1
        },
        "expected": {},
        "note": {
          "description": "Why this case matters or how the number was reached.",
          "type": "string"
        }
      },
      "required": [
        "name",
        "inputs",
        "expected"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "decision": {
      "description": "SpecArch keyword. A short architecture decision record: the context (what was true and at stake), the decision, its consequences, and under 'why' the reasoning that led from the one to the other.",
      "type": "object",
      "properties": {
        "title": {
          "type": "string",
          "minLength": 1
        },
        "status": {
          "type": "string",
          "enum": [
            "proposed",
            "accepted",
            "deprecated",
            "superseded"
          ]
        },
        "date": {
          "type": "string",
          "format": "date"
        },
        "context": {
          "$ref": "#/$defs/markdown"
        },
        "decision": {
          "$ref": "#/$defs/markdown"
        },
        "consequences": {
          "$ref": "#/$defs/markdown"
        },
        "supersededBy": {
          "type": "string",
          "pattern": "^ADR-[0-9]{3,}$"
        },
        "answers": {
          "description": "SpecArch keyword. The open questions this decision answers, by ID. The questions themselves are removed from the specification once answered, so these IDs are text, not references; the validator refuses an accepted decision that answers a question still present.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/questionId"
          },
          "minItems": 1,
          "uniqueItems": true
        },
        "opens": {
          "description": "SpecArch keyword. The open questions this decision raised, by ID: what it answered only in part, or what it made necessary to ask. Each is a question of the specification while it is open, and is named under answers by a later decision once it is answered; a decision does not open a question it answers. specarch gaps shows each such question under the decision that opened it and the questions that decision answered.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/questionId"
          },
          "minItems": 1,
          "uniqueItems": true
        },
        "decidedBy": {
          "description": "SpecArch keyword. The stakeholder who decided, by key; a role, never a person. Required when the decision answers questions.",
          "type": "string",
          "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
        },
        "satisfies": {
          "$ref": "#/$defs/satisfies"
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        }
      },
      "required": [
        "title",
        "status",
        "date",
        "context",
        "decision",
        "consequences"
      ],
      "if": {
        "properties": {
          "status": {
            "const": "superseded"
          }
        }
      },
      "then": {
        "required": [
          "supersededBy"
        ]
      },
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false,
      "dependentRequired": {
        "answers": [
          "decidedBy"
        ]
      }
    },
    "question": {
      "description": "SpecArch keyword. One open question: something the sources do not say and a stakeholder must decide or provide. ISO/IEC/IEEE 29148:2018 (5.2.6) says a complete set of requirements holds no 'to be defined' clause and that resolving them is iterative within a time set by risk; IEEE Std 830-1998 (4.3.3) says such an item carries why it is open, what must be done, who is responsible and by when. A question is the one licence for an element to be incomplete: a required key may be missing exactly where a must question says it is unknown.",
      "type": "object",
      "properties": {
        "question": {
          "description": "What is asked, as one plain question.",
          "type": "string",
          "minLength": 1
        },
        "kind": {
          "description": "decision: the stakeholder decides; material: the stakeholder provides something to read, such as a document, a file, a screenshot or a record.",
          "type": "string",
          "enum": [
            "decision",
            "material"
          ]
        },
        "priority": {
          "description": "must: what it blocks is not defined, and nothing that reads it can be generated; should: what it blocks is written as inferred and the stakeholder should confirm it before it is built on; could: the answer would improve the specification, but nothing waits for it.",
          "type": "string",
          "enum": [
            "must",
            "should",
            "could"
          ]
        },
        "certainty": {
          "description": "SpecArch keyword. On a question a reader asks about code it checked against the specification: certain when the code, as written, cannot work or disagrees with the specification; suspected when the reader sees the shape of a fault that a run or a person must confirm. Left out on every other question.",
          "type": "string",
          "enum": [
            "certain",
            "suspected"
          ]
        },
        "blocks": {
          "description": "What cannot be final until the question is answered: a stage name, a section name, or a pointer to an element (#/entities/Loan, #/paths/~1loans/post) or to one key of it (#/requirements/BR-3/priority). A must question covers the required keys missing at or under an element pointer, and the one key of a key pointer.",
          "type": "array",
          "items": {
            "type": "string",
            "minLength": 1
          },
          "minItems": 1,
          "uniqueItems": true
        },
        "decidedBy": {
          "description": "The stakeholder who decides or provides, by key; a role, never a person.",
          "type": "string",
          "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
        },
        "options": {
          "description": "For a decision with a known set of answers: the answers, two or more, so that the question can be put as a choice.",
          "type": "array",
          "items": {
            "type": "string",
            "minLength": 1
          },
          "minItems": 2,
          "uniqueItems": true
        },
        "names": {
          "description": "For a question that blocks one key a reader left out: the name the source gives there, which only another surface declares, such as the operation a workflow's trigger names. The key is left out until the name resolves; specarch merge writes it at the key and removes the question once the merged specification declares an element of that name.",
          "$ref": "#/$defs/memberName"
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        }
      },
      "required": [
        "question",
        "kind",
        "priority",
        "blocks",
        "decidedBy"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "commandName": {
      "description": "SpecArch keyword. One or more kebab-case words separated by single spaces, as typed after the program name.",
      "type": "string",
      "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*( [a-z][a-z0-9]*(-[a-z0-9]+)*)*$"
    },
    "command": {
      "description": "SpecArch keyword. One command of a command-line interface. Design only: how the arguments are parsed and which library does it belong in an implementation file.",
      "type": "object",
      "properties": {
        "summary": {
          "type": "string",
          "minLength": 1
        },
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "permission": {
          "description": "SpecArch keyword. The one permission a caller must hold. Use 'public' for an endpoint open to everyone, and 'nobody' for a route that exists and is closed to everyone on purpose, which stays in the contract and refuses every caller (ADR-096).",
          "$ref": "#/$defs/permissionName"
        },
        "callers": {
          "description": "SpecArch keyword. Who may call: the explicit subset, people (anyone signed in; which people is the roles' business) and clients by name, in any order. Left out, it is [people]: a client is refused. A client listed must hold a role that grants the permission, and a service with no roles cannot be listed (ADR-110). There is no all: a client added later is admitted only once someone writes it here.",
          "type": "array",
          "items": {
            "anyOf": [
              {
                "type": "string",
                "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
              },
              {
                "$ref": "#/$defs/clientReference"
              }
            ]
          }
        },
        "arguments": {
          "description": "Positional arguments, in order.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/commandArgument"
          }
        },
        "options": {
          "description": "Named options, keyed by the long name without its leading dashes.",
          "type": "object",
          "propertyNames": {
            "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
          },
          "additionalProperties": {
            "$ref": "#/$defs/commandOption"
          }
        },
        "reads": {
          "description": "Files and folders the command reads.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/fileUse"
          }
        },
        "writes": {
          "description": "Files and folders the command writes. A command that writes nothing leaves this out.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/fileUse"
          }
        },
        "standardOutput": {
          "description": "What the command prints on standard output.",
          "$ref": "#/$defs/markdown"
        },
        "standardError": {
          "description": "What the command prints on standard error.",
          "$ref": "#/$defs/markdown"
        },
        "exitCodes": {
          "description": "Every exit status the command can return, keyed by number. Status 0 is required.",
          "type": "object",
          "propertyNames": {
            "pattern": "^(0|[1-9][0-9]?|1[0-9][0-9]|2[0-4][0-9]|25[0-5])$"
          },
          "additionalProperties": {
            "type": "string",
            "minLength": 1
          },
          "required": [
            "0"
          ]
        },
        "remedies": {
          "description": "SpecArch keyword. What the person who ran the command does next after it exits with a status, in their words, keyed by a status exitCodes lists other than 0; the user manual writes it beside that status. Plain text with no reference in it (ADR-165).",
          "type": "object",
          "propertyNames": {
            "pattern": "^(0|[1-9][0-9]?|1[0-9][0-9]|2[0-4][0-9]|25[0-5])$"
          },
          "additionalProperties": {
            "type": "string",
            "minLength": 1
          }
        },
        "guard": {
          "$ref": "#/$defs/guard"
        },
        "algorithm": {
          "description": "SpecArch keyword. The algorithm this command runs, if any.",
          "$ref": "#/$defs/memberName"
        },
        "deprecated": {
          "type": "boolean"
        },
        "enabledBy": {
          "description": "SpecArch keyword. The boolean setting of configuration that switches this on: while the setting is false it is refused as not available. The derived case 'disabled by <setting>' checks it.",
          "$ref": "#/$defs/memberName"
        },
        "satisfies": {
          "$ref": "#/$defs/satisfies"
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        }
      },
      "required": [
        "summary",
        "permission",
        "exitCodes"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "commandArgument": {
      "type": "object",
      "properties": {
        "name": {
          "type": "string",
          "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
        },
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "required": {
          "type": "boolean"
        },
        "repeatable": {
          "description": "The argument takes one or more values; only the last argument may.",
          "type": "boolean"
        },
        "schema": {
          "$ref": "#/$defs/field"
        }
      },
      "required": [
        "name",
        "schema"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "commandOption": {
      "type": "object",
      "properties": {
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "schema": {
          "$ref": "#/$defs/field"
        },
        "required": {
          "type": "boolean"
        }
      },
      "required": [
        "description",
        "schema"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "fileUse": {
      "type": "object",
      "properties": {
        "path": {
          "description": "A path or a pattern; {name} marks a part taken from an argument or option.",
          "type": "string",
          "minLength": 1
        },
        "description": {
          "$ref": "#/$defs/markdown"
        }
      },
      "required": [
        "path",
        "description"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "stackSpecificKey": {
      "description": "Extension keys that belong to one implementation, not to the design: code-generator settings, a language or framework binding, servers, hosts, ports and deployments. They go in a SpecArch Implementation File (*.specarch-implementation.yaml), never in a design file. See 'Design and implementation' in docs/conventions.md.",
      "type": "string",
      "pattern": "^x-(oapi-codegen|ogen|openapi-generator|codegen|protoc|grpc|go|java|kotlin|python|typescript|javascript|rust|swift|dotnet|csharp|php|ruby|framework|router|middleware|cli-library|server|servers|host|port|deploy|deployment|environment)(-|$)"
    },
    "test": {
      "description": "SpecArch keyword. One test scenario. Exactly one subject: operation, command, page, job, flow, workflow, requirement, or entity, alone for its state machine or with one constraint or transition. In a folder tree it is the content of tests/<name>/test.yaml.",
      "type": "object",
      "properties": {
        "operation": {
          "description": "The operationId under test.",
          "$ref": "#/$defs/memberName"
        },
        "command": {
          "description": "The command under test.",
          "$ref": "#/$defs/commandName"
        },
        "page": {
          "description": "The page under test.",
          "type": "string",
          "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
        },
        "job": {
          "description": "The job the test is about.",
          "$ref": "#/$defs/memberName"
        },
        "gateway": {
          "description": "The gateway the test is about (ADR-141).",
          "$ref": "#/$defs/memberName"
        },
        "workflow": {
          "description": "The workflow the test is about.",
          "type": "string",
          "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
        },
        "flow": {
          "description": "The flow the test walks.",
          "type": "string",
          "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
        },
        "requirement": {
          "description": "The requirement whose acceptance criteria the test shows met: its cases are 'acceptance 1', 'acceptance 2' and so on, one per criterion, and the test is usually level acceptance.",
          "$ref": "#/$defs/idKey"
        },
        "entity": {
          "description": "The entity under test: alone, its state machine, whose cases are its paths from an initial to a terminal state such as 'open to overdue to returned'; with constraint or transition, that one.",
          "$ref": "#/$defs/typeName"
        },
        "constraint": {
          "description": "With entity: the constraint under test.",
          "type": "string",
          "pattern": "^[a-z][a-z0-9]*(_[a-z0-9]+)*$"
        },
        "transition": {
          "description": "With entity: the transition under test.",
          "type": "object",
          "properties": {
            "from": {
              "type": "string",
              "minLength": 1
            },
            "to": {
              "type": "string",
              "minLength": 1
            }
          },
          "required": [
            "from",
            "to"
          ],
          "additionalProperties": false
        },
        "scenario": {
          "description": "golden for the path that succeeds, red for a path that fails.",
          "type": "string",
          "enum": [
            "golden",
            "red"
          ]
        },
        "level": {
          "description": "system: the test exercises the system through its interfaces as a client would; acceptance: it shows a stakeholder that a requirement is met, so it names one under 'verifies'. Unit and integration tests belong to an implementation file's suites. The levels are those of ISO/IEC/IEEE 29119-1.",
          "type": "string",
          "enum": [
            "system",
            "acceptance"
          ]
        },
        "given": {
          "description": "The state before, in plain words.",
          "type": "string",
          "minLength": 1
        },
        "when": {
          "description": "What happens, in plain words.",
          "type": "string",
          "minLength": 1
        },
        "then": {
          "description": "The outcome, in plain words.",
          "type": "string",
          "minLength": 1
        },
        "fixture": {
          "description": "SpecArch keyword. The state before the test, for a generator: caller, the role making the call or public, as a word or as an object with the role and the caller's properties, and records that exist, by entity name.",
          "type": "object",
          "properties": {
            "caller": {
              "oneOf": [
                {
                  "description": "The role making the call, or public.",
                  "type": "string",
                  "minLength": 1
                },
                {
                  "description": "The role making the call under role, or public, and a value for each property of the caller the test needs, by its name.",
                  "type": "object",
                  "properties": {
                    "role": {
                      "type": "string",
                      "minLength": 1
                    }
                  },
                  "required": [
                    "role"
                  ],
                  "propertyNames": {
                    "anyOf": [
                      {
                        "const": "role"
                      },
                      {
                        "$ref": "#/$defs/memberName"
                      }
                    ]
                  }
                }
              ]
            }
          },
          "propertyNames": {
            "anyOf": [
              {
                "const": "caller"
              },
              {
                "$ref": "#/$defs/typeName"
              },
              {
                "pattern": "^x-"
              }
            ]
          },
          "additionalProperties": {
            "type": "array",
            "items": {
              "type": "object"
            },
            "minItems": 1
          }
        },
        "input": {
          "description": "SpecArch keyword. What the call carries, for a generator: an operation's parameters and body fields by name; a command's arguments and options; a page's route parameters and action, the label of one of its actions.",
          "type": "object",
          "minProperties": 1
        },
        "expect": {
          "description": "SpecArch keyword. The outcome, for a generator: an operation's status and the body fields that matter; a command's exit and lines of standardOutput; the state after, as records by entity name; and emits, the messages published, or emitsNothing.",
          "type": "object",
          "properties": {
            "status": {
              "description": "One of the operation's response statuses.",
              "type": "integer",
              "minimum": 100,
              "maximum": 599
            },
            "body": {
              "description": "Fields of the entity the response returns, with their values.",
              "type": "object",
              "minProperties": 1
            },
            "exit": {
              "description": "One of the command's exit codes.",
              "type": "integer",
              "minimum": 0,
              "maximum": 255
            },
            "standardOutput": {
              "description": "Lines the command prints, in order.",
              "type": "array",
              "items": {
                "type": "string"
              },
              "minItems": 1
            },
            "state": {
              "$ref": "#/$defs/testRecords"
            },
            "emits": {
              "description": "The messages published, as channel/Message.",
              "type": "array",
              "items": {
                "type": "string",
                "pattern": "^[a-z][a-z0-9]*(\\.[a-z][a-z0-9]*)*/[A-Z][A-Za-z0-9]*$"
              },
              "minItems": 1
            },
            "emitsNothing": {
              "description": "No message is published.",
              "type": "boolean",
              "const": true
            }
          },
          "minProperties": 1,
          "patternProperties": {
            "^x-": {}
          },
          "additionalProperties": false
        },
        "covers": {
          "description": "The derived cases this test covers, written exactly as the validator names them, such as 'missing memberId'.",
          "type": "array",
          "items": {
            "type": "string",
            "minLength": 1
          },
          "minItems": 1,
          "uniqueItems": true
        },
        "notApplicable": {
          "description": "Instead of given, when and then: why the derived cases in covers do not apply to this subject. Only with a written reason.",
          "type": "string",
          "minLength": 1
        },
        "verifies": {
          "$ref": "#/$defs/verifies"
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        }
      },
      "required": [
        "scenario",
        "level"
      ],
      "oneOf": [
        {
          "required": [
            "operation"
          ]
        },
        {
          "required": [
            "command"
          ]
        },
        {
          "required": [
            "page"
          ]
        },
        {
          "required": [
            "job"
          ]
        },
        {
          "required": [
            "gateway"
          ]
        },
        {
          "required": [
            "workflow"
          ]
        },
        {
          "required": [
            "flow"
          ]
        },
        {
          "required": [
            "requirement"
          ]
        },
        {
          "required": [
            "entity"
          ]
        }
      ],
      "allOf": [
        {
          "if": {
            "required": [
              "entity"
            ]
          },
          "then": {
            "not": {
              "required": [
                "constraint",
                "transition"
              ]
            }
          }
        },
        {
          "dependentRequired": {
            "constraint": [
              "entity"
            ],
            "transition": [
              "entity"
            ]
          }
        },
        {
          "if": {
            "required": [
              "notApplicable"
            ]
          },
          "then": {
            "required": [
              "covers"
            ],
            "not": {
              "anyOf": [
                {
                  "required": [
                    "given"
                  ]
                },
                {
                  "required": [
                    "when"
                  ]
                },
                {
                  "required": [
                    "then"
                  ]
                }
              ]
            }
          },
          "else": {
            "required": [
              "given",
              "when",
              "then"
            ]
          }
        }
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "step": {
      "description": "SpecArch keyword. One step of a procedure or a check.",
      "type": "object",
      "properties": {
        "name": {
          "description": "A short name for the step, such as 'Tag the release'.",
          "type": "string",
          "minLength": 1
        },
        "action": {
          "description": "What is done, in plain words. The exact command belongs to the implementation file.",
          "type": "string",
          "minLength": 1
        },
        "check": {
          "description": "How the person running it knows the step worked.",
          "type": "string",
          "minLength": 1
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        }
      },
      "required": [
        "name",
        "action"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "steps": {
      "type": "array",
      "items": {
        "$ref": "#/$defs/step"
      },
      "minItems": 1
    },
    "procedure": {
      "description": "SpecArch keyword. An ordered procedure: a release or a rollback.",
      "type": "object",
      "properties": {
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "steps": {
          "$ref": "#/$defs/steps"
        },
        "satisfies": {
          "$ref": "#/$defs/satisfies"
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        }
      },
      "required": [
        "steps"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "environment": {
      "description": "SpecArch keyword. One environment the system is installed in.",
      "type": "object",
      "properties": {
        "description": {
          "description": "What the environment is for and who uses it.",
          "type": "string",
          "minLength": 1
        },
        "promotesTo": {
          "description": "The environment a release goes to after it has passed here, by key. The last environment leaves it out.",
          "type": "string",
          "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
        },
        "runBy": {
          "description": "SpecArch keyword. Who installs and runs the environment. vendor: the team that builds the system. customer: the party that takes the system builds, installs and runs it on hosts of its own, from the handover; the specification then needs handover, release and rollback, and the implementation file's deployment of it needs build, method and infrastructure. Left out, the vendor runs it (ADR-129).",
          "type": "string",
          "enum": [
            "vendor",
            "customer"
          ]
        },
        "satisfies": {
          "$ref": "#/$defs/satisfies"
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        }
      },
      "required": [
        "description"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "handover": {
      "description": "SpecArch keyword. What the customer who runs an environment receives to build, install and run it, and what stays whose responsibility.",
      "type": "object",
      "properties": {
        "description": {
          "description": "The handover in plain words: what is handed over, when, and how the customer takes it.",
          "$ref": "#/$defs/markdown"
        },
        "to": {
          "description": "The stakeholder who receives the handover, by key; a role, never a person.",
          "type": "string",
          "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
        },
        "source": {
          "description": "How the source of a release reaches the customer, such as a tagged release of the repository that the customer imports into a repository of its own.",
          "type": "string",
          "minLength": 1
        },
        "responsibilities": {
          "description": "What stays whose responsibility once the system is handed over, one plain sentence each.",
          "type": "object",
          "properties": {
            "customer": {
              "description": "What the customer is responsible for: the hosts, their patching, backups, monitoring, and so on.",
              "type": "array",
              "items": {
                "type": "string",
                "minLength": 1
              },
              "minItems": 1
            },
            "vendor": {
              "description": "What the vendor stays responsible for: the source of each release, fixes for reported defects, and so on.",
              "type": "array",
              "items": {
                "type": "string",
                "minLength": 1
              },
              "minItems": 1
            }
          },
          "required": [
            "customer",
            "vendor"
          ],
          "propertyNames": {
            "not": {
              "$ref": "#/$defs/stackSpecificKey"
            }
          },
          "patternProperties": {
            "^x-": {}
          },
          "additionalProperties": false
        },
        "satisfies": {
          "$ref": "#/$defs/satisfies"
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        }
      },
      "required": [
        "description",
        "to",
        "source",
        "responsibilities"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "setting": {
      "description": "SpecArch keyword. One run-time setting.",
      "type": "object",
      "properties": {
        "description": {
          "description": "What the setting controls and where its value comes from.",
          "type": "string",
          "minLength": 1
        },
        "secret": {
          "description": "True when the value must never be written in a specification or a document: a password, a key, a token. The validator refuses a default or a deployment value for a secret.",
          "type": "boolean"
        },
        "schema": {
          "$ref": "#/$defs/field"
        },
        "satisfies": {
          "$ref": "#/$defs/satisfies"
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        }
      },
      "required": [
        "description",
        "secret",
        "schema"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "migration": {
      "description": "SpecArch keyword. One data migration a release carries.",
      "type": "object",
      "properties": {
        "description": {
          "type": "string",
          "minLength": 1
        },
        "steps": {
          "$ref": "#/$defs/steps"
        },
        "rollback": {
          "description": "How the data change is reversed. Left out only when the description says why it cannot be.",
          "$ref": "#/$defs/steps"
        },
        "satisfies": {
          "$ref": "#/$defs/satisfies"
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        }
      },
      "required": [
        "description",
        "steps"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "check": {
      "description": "SpecArch keyword. One commissioning check on the installed system.",
      "type": "object",
      "properties": {
        "kind": {
          "description": "smoke: the installed system starts and answers; end-to-end: a whole use goes through on the real infrastructure; performance: it meets its load and time targets; security: access and exposure are as designed; data: the data it holds or migrated is right.",
          "type": "string",
          "enum": [
            "smoke",
            "end-to-end",
            "performance",
            "security",
            "data"
          ]
        },
        "description": {
          "type": "string",
          "minLength": 1
        },
        "environment": {
          "description": "The environment the check runs in, by key.",
          "type": "string",
          "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
        },
        "steps": {
          "$ref": "#/$defs/steps"
        },
        "verifies": {
          "$ref": "#/$defs/verifies"
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        }
      },
      "required": [
        "kind",
        "description",
        "environment",
        "steps"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "monitor": {
      "description": "SpecArch keyword. One monitor of the live system.",
      "type": "object",
      "properties": {
        "description": {
          "description": "What is measured, in plain words.",
          "type": "string",
          "minLength": 1
        },
        "environment": {
          "description": "The environment the monitor watches, by key.",
          "type": "string",
          "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
        },
        "objective": {
          "description": "What the measurement must stay within, as one verifiable sentence, such as 'nine calls in ten answer within 300 ms over a day'.",
          "type": "string",
          "minLength": 1
        },
        "response": {
          "description": "SpecArch keyword. What the operator does when the objective is missed, as steps with a check for each. The operations guide writes it under the monitor (ADR-160).",
          "$ref": "#/$defs/steps"
        },
        "verifies": {
          "$ref": "#/$defs/verifies"
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        }
      },
      "required": [
        "description",
        "environment",
        "objective"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "signoff": {
      "description": "SpecArch keyword. The acceptance of the installed system.",
      "type": "object",
      "properties": {
        "criteria": {
          "description": "What must be true for the system to be accepted, one plain sentence each.",
          "type": "array",
          "items": {
            "type": "string",
            "minLength": 1
          },
          "minItems": 1
        },
        "signers": {
          "description": "The roles that sign the acceptance, never people's names.",
          "type": "array",
          "items": {
            "type": "object",
            "properties": {
              "role": {
                "type": "string",
                "minLength": 1
              },
              "description": {
                "$ref": "#/$defs/markdown"
              }
            },
            "required": [
              "role"
            ],
            "propertyNames": {
              "not": {
                "$ref": "#/$defs/stackSpecificKey"
              }
            },
            "patternProperties": {
              "^x-": {}
            },
            "additionalProperties": false
          },
          "minItems": 1
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        }
      },
      "required": [
        "criteria",
        "signers"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "testRecords": {
      "description": "SpecArch keyword. Records by entity name: each a list of records, each naming the fields that matter with values of the field's type.",
      "type": "object",
      "propertyNames": {
        "$ref": "#/$defs/typeName"
      },
      "additionalProperties": {
        "type": "array",
        "items": {
          "type": "object"
        },
        "minItems": 1
      },
      "minProperties": 1
    },
    "listOf": {
      "description": "SpecArch keyword. The operation answers a page of an entity's records, or of a view's rows: which fields a free-text search covers, which may be filtered and sorted by, and the page size. A client must know the lists, and a request outside them is refused, never ignored. The parameter names and the answer's envelope are the paginated-list idiom.",
      "type": "object",
      "properties": {
        "entity": {
          "description": "The entity listed.",
          "$ref": "#/$defs/typeName"
        },
        "view": {
          "description": "The view listed, in place of an entity; the whitelists then name the view's fields.",
          "$ref": "#/$defs/typeName"
        },
        "searchable": {
          "type": "array",
          "items": {
            "$ref": "#/$defs/memberName"
          },
          "minItems": 1,
          "uniqueItems": true,
          "description": "The fields a free-text search matches."
        },
        "filterable": {
          "type": "array",
          "items": {
            "$ref": "#/$defs/memberName"
          },
          "minItems": 1,
          "uniqueItems": true,
          "description": "The fields a filter may name."
        },
        "sortable": {
          "type": "array",
          "items": {
            "$ref": "#/$defs/memberName"
          },
          "minItems": 1,
          "uniqueItems": true,
          "description": "The fields the list may be sorted by."
        },
        "pageSize": {
          "description": "How many records a page holds.",
          "type": "object",
          "properties": {
            "default": {
              "type": "integer",
              "minimum": 1,
              "maximum": 2147483647
            },
            "maximum": {
              "description": "The largest page a request may ask for; above it the request is refused.",
              "type": "integer",
              "minimum": 1,
              "maximum": 2147483647
            }
          },
          "required": [
            "maximum"
          ],
          "additionalProperties": false
        }
      },
      "required": [
        "pageSize"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false,
      "oneOf": [
        {
          "required": [
            "entity"
          ]
        },
        {
          "required": [
            "view"
          ]
        }
      ]
    },
    "limits": {
      "description": "SpecArch keyword. Limits a client must keep to, and the largest answer it must be ready for: the largest request body, the largest response body of a download stream, and how many requests are taken in a time. The runtime side is the rate-limit idiom.",
      "type": "object",
      "properties": {
        "maxRequestBytes": {
          "description": "The largest request body, in bytes; a larger one is refused.",
          "type": "integer",
          "minimum": 1,
          "maximum": 9007199254740991
        },
        "maxResponseBytes": {
          "description": "The largest response body, in bytes, of an operation that streams a download; the system answers no larger file, and a client need be ready for no more. Only beside stream: {direction: download}.",
          "type": "integer",
          "minimum": 1,
          "maximum": 9007199254740991
        },
        "rate": {
          "description": "How many requests one caller may make in a time, and how many at once above that.",
          "type": "object",
          "properties": {
            "requests": {
              "type": "integer",
              "minimum": 1,
              "maximum": 2147483647
            },
            "per": {
              "$ref": "#/$defs/duration"
            },
            "burst": {
              "type": "integer",
              "minimum": 1,
              "maximum": 2147483647
            }
          },
          "required": [
            "requests",
            "per"
          ],
          "additionalProperties": false
        }
      },
      "minProperties": 1,
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "problemType": {
      "description": "SpecArch keyword. One kind of problem an operation answers with, in the shape of RFC 9457, Problem Details for HTTP APIs: its HTTP status, a short title that does not change between occurrences, and the condition under which it is answered.",
      "type": "object",
      "properties": {
        "status": {
          "type": "integer",
          "minimum": 400,
          "maximum": 599
        },
        "title": {
          "type": "string",
          "minLength": 1
        },
        "condition": {
          "$ref": "#/$defs/markdown"
        },
        "remedy": {
          "description": "SpecArch keyword. What the person who meets the problem does next, in their words, such as 'ask the member to return a copy first'. The user manual writes it beside the message each page shows for the problem (ADR-160).",
          "$ref": "#/$defs/markdown"
        },
        "type": {
          "description": "The problem type's URI, when it is not derived from the name.",
          "type": "string",
          "minLength": 1
        },
        "satisfies": {
          "$ref": "#/$defs/satisfies"
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        }
      },
      "required": [
        "status",
        "title",
        "condition"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "middleware": {
      "description": "SpecArch keyword. One step a request passes before an operation's handler runs: what it checks or does, and the refusals it answers when the check fails, each with its status and the problem type it names.",
      "type": "object",
      "properties": {
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "refusals": {
          "description": "The answers the step gives in place of the handler's, in the order it checks.",
          "type": "array",
          "items": {
            "type": "object",
            "properties": {
              "status": {
                "type": "integer",
                "minimum": 400,
                "maximum": 599
              },
              "problem": {
                "description": "The problem type under errors that the refusal names.",
                "type": "string",
                "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
              },
              "condition": {
                "$ref": "#/$defs/markdown"
              }
            },
            "required": [
              "status"
            ],
            "additionalProperties": false
          },
          "minItems": 1
        },
        "satisfies": {
          "$ref": "#/$defs/satisfies"
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        }
      },
      "required": [
        "description"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "handshake": {
      "description": "SpecArch keyword. One key exchange between a client and the system, after which the client's requests and the system's answers on the operations that name it travel in an envelope: encrypted with the cipher under a key both derive by the key agreement, and signed by each side's signature key, so that neither a proxy nor the transport sees or alters a body. What a client must do is what this declares; the bytes on the wire belong to the stack.",
      "type": "object",
      "properties": {
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "keyAgreement": {
          "description": "The key agreement both sides run, by its name in RFC 7748: x25519 or x448. Each side sends its public key, and both derive the same shared secret.",
          "type": "string",
          "enum": [
            "x25519",
            "x448"
          ]
        },
        "signature": {
          "description": "The signature each side puts on the envelope it sends, by its name in RFC 8032: ed25519 or ed448. The public key travels with the key agreement's, so the receiver verifies who sealed the envelope.",
          "type": "string",
          "enum": [
            "ed25519",
            "ed448"
          ]
        },
        "cipher": {
          "description": "The cipher the envelope is encrypted with, under the key the key agreement gives, by its OpenSSL name: aes-256-cbc, aes-256-gcm or chacha20-poly1305.",
          "type": "string",
          "enum": [
            "aes-256-cbc",
            "aes-256-gcm",
            "chacha20-poly1305"
          ]
        },
        "establishedBy": {
          "description": "The operationId of the operation a client calls to perform the exchange: it sends its public keys in the request and receives the system's, with an index that names the handshake in every envelope after. That operation travels in no envelope itself.",
          "$ref": "#/$defs/memberName"
        },
        "lifetime": {
          "description": "How long a handshake is accepted after it is established; an envelope under one older than this is refused and the client establishes a new one. Left out, a handshake does not expire by time.",
          "$ref": "#/$defs/duration"
        },
        "uses": {
          "description": "How many envelopes one handshake carries before the client must establish a new one: 1 for a handshake used once, as a pre-key is. Left out, a handshake carries any number within its lifetime.",
          "type": "integer",
          "minimum": 1,
          "maximum": 2147483647
        },
        "satisfies": {
          "$ref": "#/$defs/satisfies"
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        }
      },
      "required": [
        "description",
        "keyAgreement",
        "signature",
        "cipher",
        "establishedBy"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "job": {
      "description": "SpecArch keyword. Work the system does on its own: on a schedule, at an interval, or for each message it consumes. It acts as a role, reads and writes entities, may call dependencies and publish messages, and retries a failed item a bounded number of times.",
      "type": "object",
      "properties": {
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "trigger": {
          "description": "What starts the job: exactly one of schedule, a cron expression of five fields in UTC; every, a duration between runs; consumes, the channel/Message it handles one at a time.",
          "type": "object",
          "properties": {
            "schedule": {
              "type": "string",
              "pattern": "^\\S+( \\S+){4}$"
            },
            "every": {
              "$ref": "#/$defs/duration"
            },
            "consumes": {
              "type": "string",
              "pattern": "^[a-z][a-z0-9]*(\\.[a-z][a-z0-9]*)*/[A-Z][A-Za-z0-9]*$"
            }
          },
          "minProperties": 1,
          "maxProperties": 1,
          "additionalProperties": false
        },
        "role": {
          "description": "The role the job acts as; its permissions are what the job may do.",
          "$ref": "#/$defs/roleName"
        },
        "reads": {
          "description": "The entities the job reads.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/typeName"
          },
          "uniqueItems": true
        },
        "writes": {
          "description": "The entities the job writes.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/typeName"
          },
          "uniqueItems": true
        },
        "calls": {
          "description": "The dependencies the job calls. An entry may name one operation of a dependency that is another specification, as customerRegistry#/paths/~1customers/get.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/operationRef"
          },
          "uniqueItems": true
        },
        "emits": {
          "description": "The messages the job publishes, as channel/Message.",
          "type": "array",
          "items": {
            "type": "string",
            "pattern": "^[a-z][a-z0-9]*(\\.[a-z][a-z0-9]*)*/[A-Z][A-Za-z0-9]*$"
          },
          "uniqueItems": true
        },
        "retries": {
          "description": "How often a failed item is tried again, and what becomes of it after the last try: deadLetter keeps it apart for a person, as the job's deadLetter says, discard drops it.",
          "type": "object",
          "properties": {
            "limit": {
              "type": "integer",
              "minimum": 1,
              "maximum": 1000
            },
            "then": {
              "type": "string",
              "enum": [
                "deadLetter",
                "discard"
              ]
            }
          },
          "required": [
            "limit",
            "then"
          ],
          "additionalProperties": false
        },
        "deadLetter": {
          "description": "SpecArch keyword. What becomes of an item the job keeps apart after its last try, when retries says deadLetter: the role whose people handle it, where it is kept and how to look at it, and the steps to try it again or discard it, each with a check. The operations guide writes it under the job (ADR-166).",
          "type": "object",
          "properties": {
            "role": {
              "description": "The role whose people look at a kept item and try it again or discard it.",
              "$ref": "#/$defs/roleName"
            },
            "description": {
              "description": "Where a kept item is, what is kept with it, such as the error of its last try, and how a person finds it, in the design's words; the store a stack uses is the implementation's.",
              "$ref": "#/$defs/markdown"
            },
            "steps": {
              "description": "What the person does with a kept item, in order, each with a check: look at it, then try it again or discard it.",
              "$ref": "#/$defs/steps"
            }
          },
          "required": [
            "role",
            "description",
            "steps"
          ],
          "additionalProperties": false
        },
        "satisfies": {
          "$ref": "#/$defs/satisfies"
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        }
      },
      "required": [
        "description",
        "trigger",
        "role"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "gateway": {
      "description": "SpecArch keyword. One gateway: the token it verifies before it reads anything else, the claim whose value selects the service, the table of forwards from a value to a dependency, the dependencies it calls besides, the middlewares it runs first and the refusals it answers in place of the forwarded service (ADR-141).",
      "type": "object",
      "properties": {
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "token": {
          "description": "SpecArch keyword. The token the gateway verifies, by its key under tokens, with the meaning an operation's token has: its format, its signature algorithm and its claims are the token's own (ADR-097). When the claim is aud, the forwards are the token's fixed audience, so its aud declares no const or enum, it is not the default, and no operation names it (ADR-141).",
          "$ref": "#/$defs/memberName"
        },
        "claim": {
          "description": "RFC 7519 keyword. The name of the claim, one the token declares under claims, whose value selects the service; it is read from the verified token only. A claim whose value is a list, as aud may be, selects a service when exactly one of its values is a forward's.",
          "type": "string",
          "pattern": "^[a-z][A-Za-z0-9_]*$"
        },
        "forwards": {
          "description": "SpecArch keyword. The table of services, one row per value: value, the claim's value, and dependency, the key under dependencies of the service a request with that value is forwarded to, of kind system or identityProvider. Each value appears once. The dependency's timeout is how long the gateway waits for the service; where the service is in an environment is a server of the implementation file's deployment (ADR-136).",
          "type": "array",
          "items": {
            "type": "object",
            "properties": {
              "value": {
                "description": "RFC 7519 keyword. The claim's value, for aud an absolute URI naming the service (RFC 8707, section 2).",
                "type": "string",
                "minLength": 1
              },
              "dependency": {
                "description": "SpecArch keyword. The dependency the request is forwarded to, by its key under dependencies.",
                "$ref": "#/$defs/memberName"
              }
            },
            "required": [
              "value",
              "dependency"
            ],
            "additionalProperties": false
          }
        },
        "calls": {
          "description": "SpecArch keyword. The dependencies the gateway calls besides the ones it forwards to, as an operation's calls: the identity provider whose keys it fetches among them. A forward's dependency is not listed here too.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/operationRef"
          },
          "uniqueItems": true
        },
        "middlewares": {
          "description": "SpecArch keyword. The middlewares the gateway runs before its own steps, in the order they run, by their names under middlewares; an empty list says it runs none.",
          "type": "array",
          "items": {
            "type": "string",
            "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
          }
        },
        "refusals": {
          "description": "SpecArch keyword. What the gateway answers itself, in place of the forwarded service's answer, in a middleware's form: a status, the problem type under errors and the condition.",
          "type": "array",
          "items": {
            "type": "object",
            "properties": {
              "status": {
                "type": "integer",
                "minimum": 400,
                "maximum": 599
              },
              "problem": {
                "description": "The problem type under errors that the refusal names.",
                "type": "string",
                "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
              },
              "condition": {
                "$ref": "#/$defs/markdown"
              }
            },
            "required": [
              "status"
            ],
            "additionalProperties": false
          },
          "minItems": 1
        },
        "satisfies": {
          "$ref": "#/$defs/satisfies"
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        }
      },
      "required": [
        "description",
        "token",
        "claim",
        "forwards"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "menuItem": {
      "description": "SpecArch keyword. One entry of a menu: a leaf that opens a page, or a group of entries.",
      "type": "object",
      "properties": {
        "title": {
          "type": "string",
          "minLength": 1
        },
        "page": {
          "description": "The page the entry opens; it is shown to who may open the page.",
          "type": "string",
          "minLength": 1
        },
        "items": {
          "type": "object",
          "propertyNames": {
            "$ref": "#/$defs/memberName"
          },
          "additionalProperties": {
            "$ref": "#/$defs/menuItem"
          },
          "minProperties": 1
        }
      },
      "required": [
        "title"
      ],
      "oneOf": [
        {
          "required": [
            "page"
          ]
        },
        {
          "required": [
            "items"
          ]
        }
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "valueObject": {
      "description": "An object schema with no key: JSON Schema's properties and required, and nothing that only a stored record has (a primary key, relations, constraints, states).",
      "type": "object",
      "properties": {
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "type": {
          "type": "string",
          "const": "object"
        },
        "properties": {
          "description": "JSON Schema keyword. The schema's fields.",
          "type": "object",
          "propertyNames": {
            "$ref": "#/$defs/memberName"
          },
          "additionalProperties": {
            "$ref": "#/$defs/field"
          },
          "minProperties": 1
        },
        "required": {
          "type": "array",
          "items": {
            "$ref": "#/$defs/memberName"
          },
          "uniqueItems": true
        },
        "satisfies": {
          "$ref": "#/$defs/satisfies"
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        }
      },
      "required": [
        "type",
        "properties"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "view": {
      "description": "SpecArch keyword. A read model: the entity it reads from, whose every field it carries, and the properties it adds. It may be the item of a response and, when it carries no rows, the subject of a list; never the body of a request.",
      "type": "object",
      "properties": {
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "from": {
          "description": "The entity the view reads from; the view holds one row per record of it.",
          "$ref": "#/$defs/typeName"
        },
        "properties": {
          "description": "The fields the view adds, keyed by camelCase name; none may repeat a field of the entity.",
          "type": "object",
          "propertyNames": {
            "$ref": "#/$defs/memberName"
          },
          "additionalProperties": {
            "$ref": "#/$defs/viewProperty"
          },
          "minProperties": 1
        },
        "satisfies": {
          "$ref": "#/$defs/satisfies"
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        }
      },
      "required": [
        "from",
        "properties"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "viewProperty": {
      "description": "A field a view adds: exactly one of path, relations separated by dots that each lead to one record and end in a field of the last; count, a relation of the entity that leads to many records; or rows, a one-to-many relation of the entity whose records the view carries. A path has its field's type and is null when a relation has no record; a count is a 64-bit integer and leaves out softly deleted records; rows are a list of the relation's target, softly deleted records left out, and empty when it has none.",
      "type": "object",
      "properties": {
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "path": {
          "type": "string",
          "pattern": "^[a-z][A-Za-z0-9]*(\\.[a-z][A-Za-z0-9]*)+$"
        },
        "count": {
          "$ref": "#/$defs/memberName"
        },
        "rows": {
          "$ref": "#/$defs/memberName"
        }
      },
      "oneOf": [
        {
          "required": [
            "path"
          ]
        },
        {
          "required": [
            "count"
          ]
        },
        {
          "required": [
            "rows"
          ]
        }
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "caller": {
      "description": "SpecArch keyword. The one caller record of a specification.",
      "type": "object",
      "properties": {
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "properties": {
          "description": "JSON Schema keyword. The caller's properties, keyed by camelCase name, each typed as a field; a property the caller may lack, such as a member identifier a staff member has none of, allows null, and a comparison with it is false when it is null.",
          "type": "object",
          "propertyNames": {
            "$ref": "#/$defs/memberName"
          },
          "additionalProperties": {
            "$ref": "#/$defs/field"
          },
          "minProperties": 1
        },
        "satisfies": {
          "$ref": "#/$defs/satisfies"
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        }
      },
      "required": [
        "description",
        "properties"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "tenant": {
      "description": "SpecArch keyword. The one tenant scope of a specification.",
      "type": "object",
      "properties": {
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "property": {
          "description": "SpecArch keyword. The caller's property that names the caller's tenant, such as organisationId.",
          "$ref": "#/$defs/memberName"
        },
        "key": {
          "description": "SpecArch keyword. The field every tenant-owned entity carries, compared with the caller's property; an entity with a field of this name is a tenant's.",
          "$ref": "#/$defs/memberName"
        },
        "shared": {
          "description": "SpecArch keyword. The entities every tenant reads whole, such as a list of countries; each carries no field named key.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/typeName"
          },
          "uniqueItems": true
        },
        "satisfies": {
          "$ref": "#/$defs/satisfies"
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        }
      },
      "required": [
        "property",
        "key"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "clientName": {
      "description": "kebab-case software_id of a client; people, nobody and public are reserved.",
      "type": "string",
      "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
    },
    "proof": {
      "description": "SpecArch keyword. How a client proves its identity on each request: signedRequest, a signature over named parts of the request after RFC 9421 with the algorithm the two sides agree on and the components it covers; mutualTls, the client certificate of RFC 8705; token, a token format declared under tokens; spiffe, an X.509 or JWT SVID carrying the SPIFFE ID; or wimse, the Workload Identity Token of the WIMSE drafts. A service in a chain presents a workload identity: mutualTls, spiffe or wimse. The key itself is a secret and is never in a specification.",
      "type": "object",
      "properties": {
        "kind": {
          "type": "string",
          "enum": [
            "signedRequest",
            "mutualTls",
            "token",
            "spiffe",
            "wimse"
          ]
        },
        "algorithm": {
          "description": "For signedRequest: an algorithm RFC 9421 registers, such as hmac-sha256, ecdsa-p256-sha256 or ed25519; design, not stack, because the client cannot sign without knowing it.",
          "type": "string",
          "minLength": 1
        },
        "covers": {
          "description": "For signedRequest: the covered components, as RFC 9421 names them: @method, @path and the other derived components, or a header field by its name in lower case, such as content-digest or date.",
          "type": "array",
          "items": {
            "type": "string",
            "minLength": 1
          },
          "uniqueItems": true
        },
        "token": {
          "description": "For a token proof: the token format the client presents, a name under tokens; never a transaction token, since a workload must not authenticate itself with one (the draft, section 13.12).",
          "$ref": "#/$defs/memberName"
        }
      },
      "required": [
        "kind"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "client": {
      "description": "SpecArch keyword. One client: its kind, the versions it is admitted at, the roles it holds and its proof.",
      "type": "object",
      "properties": {
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "kind": {
          "description": "application, where a person signs in, or service, a program that calls on its own account or carries a person's call. Neither word is a role: what a client may do is its roles' permissions.",
          "type": "string",
          "minLength": 1
        },
        "softwareVersion": {
          "description": "SpecArch keyword. The versions the client is admitted at: a lower bound included and an upper bound excluded, each a Semantic Versioning 2.0.0 version, written \">=1.2.0 <2.0.0\". Checked once, at the edge, against the softwareVersion claim of the token the issuer fills from the registration; a specification whose tokens declare no such claim is refused (software_version). A refusal is 403 with the problem the design declares, never 426 (ADR-106).",
          "type": "string",
          "minLength": 1
        },
        "softwareStatement": {
          "description": "SpecArch keyword. True when the version is the publisher's, asserted in the signed software statement of RFC 7591, section 2.3, that the issuer verified at registration, so that the version check is a security check; false or left out, the version is self-asserted (section 5) and the check is a compatibility check, which is what a browser or a phone can offer.",
          "type": "boolean"
        },
        "roles": {
          "description": "The roles the client holds when it calls on its own account; a client with roles must have a proof. A service with neither only carries a person's call.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/roleName"
          },
          "minItems": 1,
          "uniqueItems": true
        },
        "proof": {
          "$ref": "#/$defs/proof"
        },
        "satisfies": {
          "$ref": "#/$defs/satisfies"
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        }
      },
      "required": [
        "description",
        "kind"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "securityEvents": {
      "type": "object",
      "properties": {
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "store": {
          "description": "The dependency every module writes its security events to, append-only.",
          "$ref": "#/$defs/memberName"
        },
        "alarm": {
          "description": "The dependency that is the alarm channel.",
          "$ref": "#/$defs/memberName"
        },
        "satisfies": {
          "$ref": "#/$defs/satisfies"
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        }
      },
      "required": [
        "store",
        "alarm"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "claim": {
      "description": "JSON Schema keywords of one claim, as a field has them; a registered claim of the JSON Web Token Claims registry is written as the registry names it, carries the registry's type and is not retyped.",
      "type": "object",
      "properties": {
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "type": {
          "oneOf": [
            {
              "type": "string",
              "enum": [
                "string",
                "integer",
                "number",
                "boolean",
                "array",
                "object"
              ]
            },
            {
              "description": "A type that also allows null, written as JSON Schema does: [string, 'null'].",
              "type": "array",
              "items": {
                "type": "string",
                "enum": [
                  "string",
                  "integer",
                  "number",
                  "boolean",
                  "array",
                  "object",
                  "null"
                ]
              },
              "minItems": 2,
              "maxItems": 2,
              "uniqueItems": true,
              "contains": {
                "const": "null"
              }
            }
          ]
        },
        "format": {
          "description": "The concrete type of the value, where the JSON type alone would leave it open. type says how the value is carried in JSON; format says what it is. An integer needs int32, int64 or uint64; a number needs double; a decimal is a string with format decimal, precision and scale; an int64 or uint64 that can exceed 2^53 is carried as a string with format int64 or uint64. See 'Types' in docs/conventions.md.",
          "type": "string",
          "enum": [
            "int32",
            "int64",
            "uint64",
            "double",
            "decimal",
            "date",
            "date-time",
            "time",
            "duration",
            "email",
            "uuid",
            "uri",
            "hostname",
            "ipv4",
            "ipv6",
            "byte",
            "binary",
            "password"
          ]
        },
        "const": {},
        "enum": {
          "type": "array",
          "minItems": 1,
          "uniqueItems": true
        },
        "maxLength": {
          "type": "integer",
          "minimum": 1
        },
        "pattern": {
          "type": "string"
        },
        "properties": {
          "description": "For an object claim such as tctx: its members, each a claim.",
          "type": "object",
          "additionalProperties": {
            "$ref": "#/$defs/claim"
          }
        },
        "items": {
          "$ref": "#/$defs/claim"
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        }
      },
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "tokenCheck": {
      "type": "object",
      "properties": {
        "expression": {
          "description": "A bool expression over the token's claims, in the subset of docs/conventions.md, checked wherever the token is accepted.",
          "type": "string",
          "minLength": 1
        },
        "message": {
          "description": "What the refusal says.",
          "type": "string",
          "minLength": 1
        }
      },
      "required": [
        "expression",
        "message"
      ],
      "additionalProperties": false
    },
    "token": {
      "description": "SpecArch keyword. One token format.",
      "type": "object",
      "properties": {
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "format": {
          "description": "jwt (RFC 7519) or opaque, a reference the service looks up.",
          "type": "string",
          "enum": [
            "jwt",
            "opaque"
          ]
        },
        "tokenType": {
          "description": "SpecArch keyword. access_token, the default, or txn_token, the suffix of the OAuth token type identifier of a transaction token, which is a JWT carried in the Txn-Token header and never in Authorization, declares the draft's claims txn, sub, scope and req_wl, and has no aud, since its audience is the trust domain (ADR-111).",
          "type": "string",
          "enum": [
            "access_token",
            "txn_token"
          ]
        },
        "lifetime": {
          "description": "How long one is valid.",
          "$ref": "#/$defs/duration"
        },
        "signature": {
          "description": "For a JWT: an algorithm of RFC 7518 or RFC 8037, such as ES256, RS256, EdDSA or HS256; none is refused, as RFC 8725 says a verifier must refuse it. Design, because the verifier is often another service.",
          "type": "string",
          "minLength": 1
        },
        "claims": {
          "description": "JSON Schema properties, camelCase like every property and on the wire as info.wireNames says, except the registered claims (iss, sub, aud, exp, nbf, iat, jti; act, scope, client_id, may_act; cnf; txn, events, toe; auth_time, acr, amr, azp; and the Transaction Tokens draft's req_wl, rctx and tctx), written as the registry names them and carrying its types. aud with const or enum fixes the audience an access token is accepted for. A claim fills the caller's property of the same name.",
          "type": "object",
          "propertyNames": {
            "type": "string",
            "pattern": "^[a-z][A-Za-z0-9_]*$"
          },
          "additionalProperties": {
            "$ref": "#/$defs/claim"
          },
          "minProperties": 1
        },
        "checks": {
          "description": "SpecArch keyword. Rules over the claims, each a derived red case wherever the token is accepted.",
          "type": "object",
          "propertyNames": {
            "$ref": "#/$defs/roleName"
          },
          "additionalProperties": {
            "$ref": "#/$defs/tokenCheck"
          },
          "minProperties": 1
        },
        "default": {
          "description": "SpecArch keyword. True on the one token every operation accepts unless it names another with token.",
          "type": "boolean"
        },
        "satisfies": {
          "$ref": "#/$defs/satisfies"
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        },
        "audience": {
          "$ref": "#/$defs/audience"
        }
      },
      "required": [
        "description",
        "format",
        "lifetime"
      ],
      "propertyNames": {
        "not": {
          "$ref": "#/$defs/stackSpecificKey"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "permissionReference": {
      "description": "SpecArch keyword. A permission of another module, the one whose service enforces it: <dependency>#/permissions/<name>, through a dependency that names that module's specification (ADR-107).",
      "type": "string",
      "pattern": "^[a-z][A-Za-z0-9]*#/permissions/[a-z][a-z0-9]*(\\.[a-z][a-z0-9]*)*$"
    },
    "clientReference": {
      "description": "SpecArch keyword. A client of the identity module: <dependency>#/clients/<software_id>, through a dependency that names the identity module's specification (ADR-107).",
      "type": "string",
      "pattern": "^[a-z][A-Za-z0-9]*#/clients/[a-z][a-z0-9]*(-[a-z0-9]+)*$"
    }
  }
}
"""#

let implementationSchemaJSON = #"""
{
  "$schema": "https://json-schema.org/draft/2020-12/schema",
  "$id": "https://raw.githubusercontent.com/SpecArch/specarch/main/schema/specarch-implementation-1.0.schema.json",
  "title": "SpecArch Implementation File, meta-model 1.0",
  "description": "A SpecArch Implementation File (<name>.<stack>.specarch-implementation.yaml) says how one stack implements one SpecArch specification: the language and toolchain, the libraries and their licences, the package layout, how each design object maps onto the stack, the document and code targets with their settings, the build and test tasks, the deployments, and the implementation decisions. It points at the specification's root file (specarch.yaml) and cannot add or change design: entities, operations, commands, events, permissions, pages and algorithms exist only in the specification, and this schema has no keyword for them. One specification can have several implementation files, one per stack, each in implementation/<stack>/ of the tree. Every object rejects unknown keys; keys starting with 'x-' are allowed everywhere as extensions.",
  "type": "object",
  "properties": {
    "specarchImplementation": {
      "description": "The implementation file format version this file is written against, in three parts, major.minor.patch: 1.0.0, or a later 1.0 patch, which is read as 1.0. A file on 0.1, the format before 1.0.0 and the same in shape, is checked against specarch-implementation-0.1.schema.json and read beside 1.0; specarch upgrade moves it to 1.0.0.",
      "type": "string",
      "pattern": "^1\\.0\\.(0|[1-9][0-9]*)$"
    },
    "info": {
      "description": "What this implementation is.",
      "type": "object",
      "properties": {
        "title": {
          "type": "string",
          "minLength": 1
        },
        "version": {
          "description": "Version of this implementation file, semantic versioning.",
          "type": "string",
          "pattern": "^[0-9]+\\.[0-9]+\\.[0-9]+(-[0-9A-Za-z.-]+)?$"
        },
        "description": {
          "$ref": "#/$defs/markdown"
        }
      },
      "required": [
        "title",
        "version"
      ],
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "implements": {
      "description": "The specification this file implements.",
      "type": "object",
      "properties": {
        "file": {
          "description": "Path of the specification's root file, specarch.yaml, relative to this file.",
          "type": "string",
          "pattern": "(^|/)specarch\\.yaml$"
        },
        "version": {
          "description": "The specification's info.version this implementation was written against. The validator fails when they differ, so a design change is noticed by every implementation of it.",
          "type": "string",
          "pattern": "^[0-9]+\\.[0-9]+\\.[0-9]+(-[0-9A-Za-z.-]+)?$"
        }
      },
      "required": [
        "file",
        "version"
      ],
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "stack": {
      "description": "The stack: the language and toolchain with their versions, and the platforms the build targets.",
      "type": "object",
      "properties": {
        "language": {
          "$ref": "#/$defs/tool"
        },
        "toolchain": {
          "$ref": "#/$defs/tool"
        },
        "platforms": {
          "description": "Operating systems and architectures the build targets, such as 'darwin/arm64'.",
          "type": "array",
          "items": {
            "type": "string",
            "minLength": 1
          },
          "uniqueItems": true
        }
      },
      "required": [
        "language"
      ],
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "libraries": {
      "description": "Every third-party library, keyed by its package or module name.",
      "type": "object",
      "additionalProperties": {
        "$ref": "#/$defs/library"
      }
    },
    "layout": {
      "description": "Packages, modules or folders of the implementation, keyed by path, with the design objects each one implements.",
      "type": "object",
      "additionalProperties": {
        "type": "object",
        "properties": {
          "description": {
            "$ref": "#/$defs/markdown"
          },
          "implements": {
            "type": "array",
            "items": {
              "$ref": "#/$defs/designRef"
            },
            "uniqueItems": true
          },
          "dependsOn": {
            "description": "CycloneDX keyword. The packages of this layout, by their keys, that this one calls, imports or links against. Left out, the entry says nothing of what it depends on, and the component diagram draws no arrow from it (ADR-133).",
            "type": "array",
            "items": {
              "type": "string",
              "minLength": 1
            },
            "uniqueItems": true
          }
        },
        "required": [
          "description"
        ],
        "patternProperties": {
          "^x-": {}
        },
        "additionalProperties": false
      }
    },
    "mappings": {
      "description": "How design objects map onto the stack, keyed by a pointer into the design file such as '#/entities/Loan' or '#/paths/~1loans/post'.",
      "type": "object",
      "propertyNames": {
        "$ref": "#/$defs/designRef"
      },
      "additionalProperties": {
        "$ref": "#/$defs/mapping"
      }
    },
    "bindings": {
      "description": "Framework binding per interface kind of the design file: the router and middleware for HTTP, the CLI library for commands, the client for messaging.",
      "type": "object",
      "propertyNames": {
        "enum": [
          "http",
          "messaging",
          "cli",
          "ui",
          "storage"
        ]
      },
      "additionalProperties": {
        "$ref": "#/$defs/binding"
      }
    },
    "targets": {
      "description": "The document and code targets this implementation produces, keyed by target name as given to specarch document or specarch generate, each with the folder it owns and its settings. Defaults: the sql target writes PostgreSQL; the ui target writes plain JavaScript for the web and SwiftUI for the iPhone.",
      "type": "object",
      "propertyNames": {
        "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
      },
      "additionalProperties": {
        "$ref": "#/$defs/target"
      }
    },
    "tasks": {
      "description": "Build, test, scan and CI commands, keyed by kebab-case name.",
      "type": "object",
      "propertyNames": {
        "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
      },
      "additionalProperties": {
        "$ref": "#/$defs/task"
      }
    },
    "testing": {
      "$ref": "#/$defs/testing"
    },
    "idioms": {
      "description": "SpecArch keyword. The idioms this implementation file deviates from; every other shipped idiom whose stacks and reads match applies by default. Each key names a shipped idiom or one of the project's own, with exclude and why, or override naming a file in the idioms folder beside this file.",
      "type": "object",
      "propertyNames": {
        "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
      },
      "additionalProperties": {
        "$ref": "#/$defs/idiomUse"
      }
    },
    "deployments": {
      "description": "Real deployments, keyed by environment name: the environment of the specification each one installs, its servers, hosts and ports, and the values of the non-secret settings.",
      "type": "object",
      "propertyNames": {
        "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
      },
      "additionalProperties": {
        "$ref": "#/$defs/deployment"
      }
    },
    "decisions": {
      "description": "Implementation decision records, keyed by ID. An ID must not also be used by a decision in the design file.",
      "type": "object",
      "propertyNames": {
        "pattern": "^ADR-[0-9]{3,}$"
      },
      "additionalProperties": {
        "$ref": "#/$defs/decision"
      }
    }
  },
  "required": [
    "specarchImplementation",
    "info",
    "implements",
    "stack"
  ],
  "patternProperties": {
    "^x-": {}
  },
  "additionalProperties": false,
  "$defs": {
    "gateCheck": {
      "description": "A check of the project's own that gates a route by something other than a permission: where it is declared and its name there.",
      "type": "object",
      "properties": {
        "package": {
          "description": "Where the check is declared, as the language names it: a Go import path, or the folder from the repository's root where no go.mod is read.",
          "type": "string",
          "minLength": 1
        },
        "function": {
          "description": "The check's name in that package: a function, or a type and its method joined by a dot, such as Server.RequireClient.",
          "type": "string",
          "pattern": "^[A-Za-z_$][A-Za-z0-9_$]*(\\.[A-Za-z_$][A-Za-z0-9_$]*)?$"
        }
      },
      "required": [
        "package",
        "function"
      ],
      "additionalProperties": false
    },
    "markdown": {
      "description": "Prose in Markdown.",
      "type": "string"
    },
    "designRef": {
      "description": "A JSON pointer into the specification, naming one of its objects: '#/entities/Loan', '#/commands/validate', '#/paths/~1loans/post', '#/jobs/markOverdue', '#/gateways/api', '#/menus/members/items/list', '#/caller/properties/memberId'. The validator checks it resolves.",
      "type": "string",
      "pattern": "^#/(entities|enums|permissions|roles|caller|paths|commands|channels|jobs|gateways|pages|menus|algorithms|decisions)/[^/]+(/.+)?$"
    },
    "satisfies": {
      "description": "SpecArch keyword. The requirements this element satisfies, by ID, as in the specification.",
      "type": "array",
      "items": {
        "type": "string",
        "pattern": "^[A-Z][A-Z0-9]{1,15}-[A-Za-z0-9._]+$"
      },
      "uniqueItems": true
    },
    "why": {
      "description": "SpecArch keyword. The rationale in plain words, as in the specification.",
      "type": "string",
      "minLength": 1
    },
    "citation": {
      "description": "SpecArch keyword. One citation, as in the specification.",
      "type": "object",
      "properties": {
        "source": {
          "description": "The key of a source declared under 'sources' in the specification's specarch.yaml.",
          "type": "string",
          "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
        },
        "clause": {
          "type": "string",
          "minLength": 1
        },
        "says": {
          "type": "string",
          "minLength": 1
        }
      },
      "required": [
        "source",
        "says"
      ],
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "citations": {
      "type": "array",
      "items": {
        "$ref": "#/$defs/citation"
      },
      "minItems": 1
    },
    "origin": {
      "description": "SpecArch keyword. How the element is known. stated: a source says it, and cites names the source and where in it. inferred: it was concluded from evidence (code, data, the source's silence), and why says from what. decided: a stakeholder settled it, answering a question or correcting the source, and decidedIn names the decision. An element without origin was written spec-first. What is not known at all is not an element with an origin but an open question under questions.",
      "type": "string",
      "enum": [
        "stated",
        "inferred",
        "decided"
      ]
    },
    "decidedIn": {
      "description": "SpecArch keyword. With origin decided: the decision record that settled this element, such as ADR-021.",
      "type": "string",
      "pattern": "^ADR-[0-9]{3,}$"
    },
    "tool": {
      "type": "object",
      "properties": {
        "name": {
          "type": "string",
          "minLength": 1
        },
        "version": {
          "description": "Exact version or the minimum, as the tool itself writes it.",
          "type": "string",
          "minLength": 1
        },
        "description": {
          "$ref": "#/$defs/markdown"
        }
      },
      "required": [
        "name",
        "version"
      ],
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "library": {
      "type": "object",
      "properties": {
        "version": {
          "description": "The exact pinned version.",
          "type": "string",
          "minLength": 1
        },
        "licence": {
          "description": "SPDX licence expression. A third-party library's must be OSI-approved. A library the project's own organisation writes is not a third-party dependency and is recorded with SPDX's form for a licence not on its list, LicenseRef-<name>, such as LicenseRef-acme-screens.",
          "type": "string",
          "pattern": "^[A-Za-z0-9.+-]+( (AND|OR) [A-Za-z0-9.+-]+)*$"
        },
        "purpose": {
          "type": "string",
          "minLength": 1
        },
        "scope": {
          "type": "string",
          "enum": [
            "runtime",
            "test",
            "build",
            "tool"
          ],
          "default": "runtime"
        },
        "files": {
          "description": "SpecArch keyword. The library's files the project commits beside the generated code, for a stack that loads a library as a file rather than through a package manager (the ui target's vue-htm framework): each by its path under the target's output folder, with the subresource integrity of the file as the page loads it, sha256-, sha384- or sha512- and the hash in base64 (W3C Subresource Integrity). specarch-gen-ui-vue-htm writes each into vendor/manifest.js with the library's version and licence, loads the files the target's settings.vendor names in index.html with their integrity, and refuses an integrity that is not in that form or that differs from the file in the output folder.",
          "type": "object",
          "propertyNames": {
            "pattern": "^[^/\\\\][^\\\\]*$"
          },
          "additionalProperties": {
            "type": "string",
            "pattern": "^sha(256|384|512)-[A-Za-z0-9+/]+={0,2}$"
          },
          "minProperties": 1
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        }
      },
      "required": [
        "version",
        "licence",
        "purpose"
      ],
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "mapping": {
      "type": "object",
      "properties": {
        "target": {
          "description": "The name on the stack: a type, a table, a function, a handler.",
          "type": "string",
          "minLength": 1
        },
        "ownedBy": {
          "description": "SpecArch keyword. The stakeholder of the specification that owns the element, when it is not this project: another team, a vendor or a shared service. The specification still describes the element, and validate, diff, gaps and the gates still read it, but no generator that builds code or data writes it (the tests target, which checks, keeps it), and an element that refers to it, such as a foreign key or a schema reference, still refers to it.",
          "type": "string",
          "minLength": 1
        },
        "indexes": {
          "description": "SpecArch keyword. On an entity's mapping: the plain indexes of its table, physical design that leaves the design file alone. Each is its fields, in the order the index holds them; specarch-gen-sql writes it as CREATE INDEX, named ix_<table>_<columns> unless name gives the name, and specarch extract database writes it from a catalogue's plain index (ADR-121). A unique index is a unique constraint of the entity, not an index here.",
          "type": "array",
          "items": {
            "type": "object",
            "properties": {
              "fields": {
                "description": "The entity's fields the index holds, in its order.",
                "type": "array",
                "items": {
                  "type": "string",
                  "pattern": "^[a-z][A-Za-z0-9]*$"
                },
                "minItems": 1,
                "uniqueItems": true
              },
              "name": {
                "description": "The index's name, when it is not the one the conventions derive, such as the name a database already gives it.",
                "type": "string",
                "pattern": "^[a-z][a-z0-9]*(_[a-z0-9]+)*$"
              }
            },
            "required": [
              "fields"
            ],
            "additionalProperties": false
          },
          "minItems": 1
        },
        "handler": {
          "$ref": "#/$defs/handler"
        },
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "settings": {
          "description": "Generator- or framework-specific settings for this object, such as code-generator extensions.",
          "type": "object"
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        }
      },
      "required": [
        "target"
      ],
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "handler": {
      "description": "SpecArch keyword. On an operation's mapping: the handler's logic as specarch extract read it from the code, function by function, each with its steps and its source at the commit named, so that the documents draw the chart beside the code and validate tells when the code has moved on.",
      "type": "object",
      "properties": {
        "commit": {
          "description": "The commit the code was read at.",
          "type": "string",
          "pattern": "^[0-9a-f]{7,64}$"
        },
        "depth": {
          "description": "How many calls from the handler a function was followed: the handler is 0, a function it calls 1, and so on.",
          "type": "integer",
          "minimum": 0
        },
        "functions": {
          "description": "The handler first, then each function its steps call that was followed, once each, in the order they were first reached.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/function"
          },
          "minItems": 1
        }
      },
      "required": [
        "commit",
        "depth",
        "functions"
      ],
      "additionalProperties": false
    },
    "function": {
      "description": "SpecArch keyword. One function of the code, with its logic and its source as they were at the record's commit: the handler, or a function the handler's steps call that was followed.",
      "type": "object",
      "properties": {
        "name": {
          "description": "The function's name as the code qualifies it: package.Function, or package.Type.Method; a function literal is named by where it is written, 'a function literal at file:line'.",
          "type": "string",
          "minLength": 1
        },
        "file": {
          "description": "The file, from the repository's root, slash-separated, as the code source's clauses name it.",
          "type": "string",
          "minLength": 1
        },
        "firstLine": {
          "description": "The first line, counted from 1.",
          "type": "integer",
          "minimum": 1
        },
        "lastLine": {
          "description": "The last line, counted from 1; the first line when it is one line.",
          "type": "integer",
          "minimum": 1
        },
        "steps": {
          "description": "The function's steps in order; an empty list for a function whose body has none.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/step"
          }
        },
        "source": {
          "description": "The function's source, from its first line to its last, each line without its trailing spaces and tabs and without the indentation of the first line, which a function literal written inside a function has.",
          "type": "string"
        }
      },
      "required": [
        "name",
        "file",
        "firstLine",
        "lastLine",
        "steps",
        "source"
      ],
      "additionalProperties": false
    },
    "step": {
      "description": "SpecArch keyword. One step of a function's logic, as specarch extract read it from the code: what it does in plain words, which lines it is, and for a branch, a choice or a loop the steps inside it. The id names the node in the flowchart the documents draw, so a viewer that shows the chart can open the step's lines.",
      "type": "object",
      "properties": {
        "id": {
          "description": "The step's id, unique in the handler record: s and a number counted from 1 in the order the steps are written, the handler's first. The flowchart's node carries it.",
          "type": "string",
          "pattern": "^s[1-9][0-9]*$"
        },
        "kind": {
          "description": "What the step is. input: a read of the request (a parameter, the body, a header). branch: an if, with the steps taken when its condition holds under then and otherwise under otherwise. choice: a switch, with its cases. loop: a for, with the steps of its body. database: a read or a write of a table. transaction: a transaction begun, committed or rolled back. call: a call of a function of the code, followed (function) or not (stopped), or a function literal called, passed or defined (reached), followed as a function of its own. external: a call of another system over HTTP. response: a response written, a success or a refusal. return: the function returns. statement: a defer, a go statement, a panic, a break (of a loop, a switch or a select), a continue, a goto or a fallthrough.",
          "type": "string",
          "enum": [
            "input",
            "branch",
            "choice",
            "loop",
            "database",
            "transaction",
            "call",
            "external",
            "response",
            "return",
            "statement"
          ]
        },
        "text": {
          "description": "What the step does, in plain words, as the chart shows it: the condition of a branch, the parameter an input reads, the table a database step touches, the call as the code writes it.",
          "type": "string",
          "minLength": 1
        },
        "file": {
          "description": "The file, from the repository's root, slash-separated, as the code source's clauses name it.",
          "type": "string",
          "minLength": 1
        },
        "firstLine": {
          "description": "The first line, counted from 1.",
          "type": "integer",
          "minimum": 1
        },
        "lastLine": {
          "description": "The last line, counted from 1; the first line when it is one line.",
          "type": "integer",
          "minimum": 1
        },
        "parameter": {
          "description": "For input: the name the request is read by, as the code writes it.",
          "type": "string",
          "minLength": 1
        },
        "label": {
          "description": "For loop and choice: the label the code gives the statement, when it has one. For a statement that leaves or goes on with a labelled loop, switch or select: that label, so the chart knows which one it leaves.",
          "type": "string",
          "minLength": 1
        },
        "then": {
          "description": "For branch: the steps taken when the condition holds.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/step"
          }
        },
        "otherwise": {
          "description": "For branch: the steps taken when the condition does not hold; left out when the code has no else.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/step"
          }
        },
        "cases": {
          "description": "For choice: each case, with when (the case's values as the code writes them, or otherwise for the default) and its steps.",
          "type": "array",
          "items": {
            "type": "object",
            "properties": {
              "when": {
                "type": "string",
                "minLength": 1
              },
              "steps": {
                "type": "array",
                "items": {
                  "$ref": "#/$defs/step"
                }
              }
            },
            "required": [
              "when",
              "steps"
            ],
            "additionalProperties": false
          },
          "minItems": 1
        },
        "body": {
          "description": "For loop: the steps of the loop's body.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/step"
          }
        },
        "table": {
          "description": "For database: the table, as the code or the SQL names it; left out when the code does not say.",
          "type": "string",
          "minLength": 1
        },
        "access": {
          "description": "For database: read, or write for an insert, an update or a delete.",
          "type": "string",
          "enum": [
            "read",
            "write"
          ]
        },
        "transaction": {
          "description": "For database: true when the read or write runs inside a transaction the function began.",
          "type": "boolean"
        },
        "function": {
          "description": "For call: the function called, as functions names it; it is one of the functions of this record when the call was followed.",
          "type": "string",
          "minLength": 1
        },
        "stopped": {
          "description": "For call: why the call was not followed, such as outside the module, deeper than the depth followed, or a function value.",
          "type": "string",
          "minLength": 1
        },
        "reached": {
          "description": "For a call of a function literal: how the literal is reached. called: it runs here, where it is written or by the name it was assigned to. passed: it is given to a call, which runs it. defined: it is written for a later call and runs nothing here, so what it does counts at the call of its name, not at the definition.",
          "type": "string",
          "enum": [
            "called",
            "passed",
            "defined"
          ]
        },
        "dependency": {
          "description": "For external: the dependency of the design the call reaches, by its name under dependencies, when the URL names a host.",
          "type": "string",
          "minLength": 1
        },
        "status": {
          "description": "For response: the HTTP status, when the code gives it as a literal.",
          "type": "integer",
          "minimum": 100,
          "maximum": 599
        },
        "problem": {
          "description": "For response: the problem type a refusal names, as the design declares it under errors.",
          "type": "string",
          "minLength": 1
        }
      },
      "required": [
        "id",
        "kind",
        "text",
        "file",
        "firstLine",
        "lastLine"
      ],
      "additionalProperties": false
    },
    "binding": {
      "type": "object",
      "properties": {
        "framework": {
          "description": "The framework or library, by its name in 'libraries' or 'standard library'.",
          "type": "string",
          "minLength": 1
        },
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "settings": {
          "type": "object"
        },
        "components": {
          "description": "SpecArch keyword. The components of the project's UI library that bind a field, which specarch extract reads in a screen's template or JSX: a component bound to a property by v-model, or whose name property names one, is a field of the page, or a column of its list (docs/reading-code.md). Read for the ui binding.",
          "type": "array",
          "items": {
            "type": "object",
            "properties": {
              "package": {
                "description": "The module the component is imported from, as an import names it, such as primevue/inputtext; a component used with no import, registered globally or imported by the framework, is matched by its name.",
                "type": "string",
                "minLength": 1
              },
              "component": {
                "description": "The component's name, as the module exports it and a template or JSX writes its tag.",
                "type": "string",
                "pattern": "^[A-Z][A-Za-z0-9]*$"
              },
              "binds": {
                "description": "What the component gives the page: a field it edits or shows, or a column of the list it is in.",
                "type": "string",
                "enum": [
                  "field",
                  "column"
                ]
              },
              "nameProperty": {
                "description": "The property whose literal value names the field, such as Column's field; when it is left out, the field is the property v-model binds.",
                "type": "string",
                "pattern": "^[A-Za-z][A-Za-z0-9-]*$"
              }
            },
            "required": [
              "package",
              "component",
              "binds"
            ],
            "additionalProperties": false
          },
          "minItems": 1
        },
        "schemaFile": {
          "description": "SpecArch keyword. The name of the file beside a page's file that holds the schema the project's component library renders the page from, by the project's convention, such as _schema.ts, a private file by the App Router's rule. specarch extract pages reads a page's content from the file of this name, and specarch-gen-ui-typescript writes each page's schema under it (ADR-115). Read for the ui binding. Left out, the name is page.schema.ts.",
          "type": "string",
          "pattern": "^[A-Za-z0-9_][A-Za-z0-9_.-]*\\.(ts|tsx|mts|cts|js|jsx|mjs|cjs)$",
          "not": {
            "pattern": "^(page|route|layout|loading|error|not-found|template|default)\\.[a-z]+$"
          }
        },
        "permissionChecks": {
          "description": "SpecArch keyword. The project's own permission checks, which specarch extract reads in source: a call of one with a literal permission is the permission of the route it wraps, guards as middleware or is made in (docs/reading-code.md). Read for the http binding.",
          "type": "array",
          "items": {
            "type": "object",
            "properties": {
              "package": {
                "description": "Where the check is declared, as the language names it: a Go import path (the folder from the repository's root where no go.mod is read), a module path of JavaScript or TypeScript, a Swift module, or a Dart file's path from the folder read without .dart.",
                "type": "string",
                "minLength": 1
              },
              "function": {
                "description": "The check's name in that package: a function, or a type and its method joined by a dot, such as Server.Require.",
                "type": "string",
                "pattern": "^[A-Za-z_$][A-Za-z0-9_$]*(\\.[A-Za-z_$][A-Za-z0-9_$]*)?$"
              },
              "permissionArgument": {
                "description": "The argument that carries the permission, counted from 1.",
                "type": "integer",
                "minimum": 1
              },
              "bypassedFor": {
                "description": "SpecArch keyword. The kind of caller the check lets through whatever its roles grant, such as a check that returns early for a machine-to-machine token: client, a caller on its own account rather than a person's. specarch extract go asks at every operation the check guards whether that kind of caller is meant to reach it (ADR-114). Left out, the check skips no caller.",
                "type": "string",
                "enum": [
                  "client"
                ]
              }
            },
            "required": [
              "package",
              "function",
              "permissionArgument"
            ],
            "additionalProperties": false
          },
          "minItems": 1
        },
        "clientChecks": {
          "description": "SpecArch keyword. The project's own checks that admit a client, a caller on its own account rather than a person's, and refuse everyone else, such as a check of an API key or a client-credentials token. specarch extract, for go, swift, javascript and dart, reads, at each operation a call of one wraps, guards as middleware or is made in, the clients its clientArgument names as literals and writes them as the operation's callers; with no clientArgument, or names it does not give as literals, it asks which clients call it and whether people do, for callers, which names them one by one (ADR-110, ADR-154). Read for the http binding.",
          "type": "array",
          "items": {
            "type": "object",
            "properties": {
              "package": {
                "description": "Where the check is declared, as the language names it: a Go import path, or the folder from the repository's root where no go.mod is read.",
                "type": "string",
                "minLength": 1
              },
              "function": {
                "description": "The check's name in that package: a function, or a type and its method joined by a dot, such as Server.RequireClient.",
                "type": "string",
                "pattern": "^[A-Za-z_$][A-Za-z0-9_$]*(\\.[A-Za-z_$][A-Za-z0-9_$]*)?$"
              },
              "clientArgument": {
                "description": "The argument that carries the names of the clients admitted, counted from 1: a string or a list of strings. Strings the call passes after it are asked about, never read as names.",
                "type": "integer",
                "minimum": 1
              }
            },
            "required": [
              "package",
              "function"
            ],
            "additionalProperties": false
          },
          "minItems": 1
        },
        "signatureChecks": {
          "description": "SpecArch keyword. The project's own checks that verify a request's signature, such as an HTTP Message Signatures or HMAC verifier. specarch extract, for go, swift, javascript and dart, asks, at each operation one guards, which client signs and with which proof: the algorithm and the request parts the signature covers (ADR-154). Read for the http binding.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/gateCheck"
          },
          "minItems": 1
        },
        "applicationChecks": {
          "description": "SpecArch keyword. The project's own checks of the application the person signed in through, the client_id of an access token or tctx.application of a transaction token. specarch extract, for go, swift, javascript and dart, asks, at each operation one guards, for the through of every role granting the operation's permission: the applications its applicationArgument names as literals, or the setting it reads them from (ADR-106). Read for the http binding.",
          "type": "array",
          "items": {
            "type": "object",
            "properties": {
              "package": {
                "description": "Where the check is declared, as the language names it: a Go import path, or the folder from the repository's root where no go.mod is read.",
                "type": "string",
                "minLength": 1
              },
              "function": {
                "description": "The check's name in that package: a function, or a type and its method joined by a dot, such as Server.RequireClient.",
                "type": "string",
                "pattern": "^[A-Za-z_$][A-Za-z0-9_$]*(\\.[A-Za-z_$][A-Za-z0-9_$]*)?$"
              },
              "applicationArgument": {
                "description": "The argument that carries the names of the applications admitted, counted from 1: a string or a list of strings. Strings the call passes after it are asked about, never read as names.",
                "type": "integer",
                "minimum": 1
              }
            },
            "required": [
              "package",
              "function"
            ],
            "additionalProperties": false
          },
          "minItems": 1
        },
        "callerChecks": {
          "description": "SpecArch keyword. The project's own checks of the immediate caller's workload identity, on a call made on a person's behalf. specarch extract, for go, swift, javascript and dart, writes the services its callerArgument names as literals as the operation's via, and asks for the setting it reads them from otherwise; either way it asks for each service's declaration with its workload-identity proof (ADR-111). Read for the http binding.",
          "type": "array",
          "items": {
            "type": "object",
            "properties": {
              "package": {
                "description": "Where the check is declared, as the language names it: a Go import path, or the folder from the repository's root where no go.mod is read.",
                "type": "string",
                "minLength": 1
              },
              "function": {
                "description": "The check's name in that package: a function, or a type and its method joined by a dot, such as Server.RequireClient.",
                "type": "string",
                "pattern": "^[A-Za-z_$][A-Za-z0-9_$]*(\\.[A-Za-z_$][A-Za-z0-9_$]*)?$"
              },
              "callerArgument": {
                "description": "The argument that carries the names of the services admitted as the immediate caller, counted from 1: a string or a list of strings. Strings the call passes after it are asked about, never read as names.",
                "type": "integer",
                "minimum": 1
              }
            },
            "required": [
              "package",
              "function"
            ],
            "additionalProperties": false
          },
          "minItems": 1
        },
        "audienceChecks": {
          "description": "SpecArch keyword. The project's own checks of a token's aud. specarch extract, for go, swift, javascript and dart, asks, at the tokens, for the aud the service accepts: the literal its audienceArgument gives, as the claim's const, or the setting it reads it from, whose value per environment goes in deployments (ADR-109). Read for the http binding.",
          "type": "array",
          "items": {
            "type": "object",
            "properties": {
              "package": {
                "description": "Where the check is declared, as the language names it: a Go import path, or the folder from the repository's root where no go.mod is read.",
                "type": "string",
                "minLength": 1
              },
              "function": {
                "description": "The check's name in that package: a function, or a type and its method joined by a dot, such as Server.RequireClient.",
                "type": "string",
                "pattern": "^[A-Za-z_$][A-Za-z0-9_$]*(\\.[A-Za-z_$][A-Za-z0-9_$]*)?$"
              },
              "audienceArgument": {
                "description": "The argument that carries the audience the check compares aud with, counted from 1: a string or a list of strings. Strings the call passes after it are asked about, never read as names.",
                "type": "integer",
                "minimum": 1
              }
            },
            "required": [
              "package",
              "function"
            ],
            "additionalProperties": false
          },
          "minItems": 1
        },
        "eventWriters": {
          "description": "SpecArch keyword. The project's own functions that write a security event. specarch extract, for go, swift, javascript and dart, names them and writes nothing from them, since every security event is derived from the refusal that writes it and no one writes one by hand (ADR-109). Read for the http binding.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/gateCheck"
          },
          "minItems": 1
        },
        "middlewares": {
          "description": "SpecArch keyword. The function of the code each middleware of the design is, by its name under middlewares: the package that declares it and its name there. Read for the http binding.",
          "type": "object",
          "propertyNames": {
            "type": "string",
            "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
          },
          "additionalProperties": {
            "type": "object",
            "properties": {
              "package": {
                "description": "Where the function is declared, as the language names it: a Go import path, a module path of JavaScript or TypeScript, a Swift module, or a Dart file's path.",
                "type": "string",
                "minLength": 1
              },
              "function": {
                "description": "The function's name in that package, or a type and its method joined by a dot.",
                "type": "string",
                "pattern": "^[A-Za-z_$][A-Za-z0-9_$]*(\\.[A-Za-z_$][A-Za-z0-9_$]*)?$"
              }
            },
            "required": [
              "package",
              "function"
            ],
            "additionalProperties": false
          }
        },
        "listRoutes": {
          "description": "SpecArch keyword. That every list is served two ways: an operation with listOf served by GET on a path is served by POST too, on that path with the literal segment named here added, its search, filter, sort and page in a JSON body, so a long filter fits. specarch generate openapi writes that twin for each such operation, named after it with Post added, and specarch extract router reads a handler that serves both routes as the two operations without a question (ADR-121). Read for the http binding.",
          "type": "object",
          "properties": {
            "postSegment": {
              "description": "The literal last segment of the POST route, such as query for /items/query.",
              "type": "string",
              "pattern": "^[a-z][a-z0-9-]*$"
            }
          },
          "required": [
            "postSegment"
          ],
          "additionalProperties": false
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        }
      },
      "required": [
        "framework"
      ],
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "target": {
      "type": "object",
      "properties": {
        "output": {
          "description": "The folder this target owns, relative to this implementation file. A document target writes <target>.md there, and <target>.docx and <target>.pdf in the formats it is written in; the books target writes its four books there.",
          "type": "string",
          "minLength": 1
        },
        "formats": {
          "description": "SpecArch keyword. For a document target: the formats specarch document writes it in when --format is not given, md (the Markdown document), docx (Word) and pdf, each a file <target>.<format> in the output folder; for the books target pdf and docx. Without it a document is written as md and the books as pdf. html and problems write their own files and take none (ADR-249).",
          "type": "array",
          "items": {
            "type": "string",
            "enum": [
              "md",
              "docx",
              "pdf"
            ]
          },
          "minItems": 1,
          "uniqueItems": true
        },
        "tool": {
          "description": "The downstream tool that takes the generator's output, if any, such as an OpenAPI code generator.",
          "type": "string"
        },
        "dialect": {
          "description": "The dialect the target writes, which is also a stack of the implementation file for its idioms: for the sql target a database dialect, postgresql by default; for the seed target the dialect its rows are written in, the sql target's of the same file when it names none, and the two must agree; for the sqlc target the database the queries run on, whose engine sqlc reads them with, postgresql the only one written; for the openapi target dxlib, the document dxlib binds, when the service runs on dxlib. Without it the openapi target writes standard OpenAPI.",
          "type": "string",
          "enum": [
            "postgresql",
            "sqlserver",
            "oracle",
            "mariadb",
            "dxlib"
          ],
          "default": "postgresql"
        },
        "platform": {
          "description": "For the ui target: where the screens run.",
          "type": "string",
          "enum": [
            "web",
            "iphone"
          ]
        },
        "framework": {
          "description": "For the ui target: the component library or UI framework. The default for platform web is plain-javascript: native ES modules in the browser, no package install, no bundler or build step, every third-party library a pinned file committed beside the generated code, and pages and components that talk through one small generated event bus (event names declared once as UPPERCASE constants with their payload shape, subscriptions registered where a component is created, no wildcard or computed names, an optional debug log of every event). For platform iphone the default is swiftui. The framework, given or by default, is also a stack of the implementation file for its idioms, as a dialect is: the ui-components idiom renders nextjs-carbon, Next.js's app router drawn with IBM's Carbon, where a page's events are navigation in its page.tsx and no event bus is written, and swiftui, where a page's events are navigation through the app's router. vue-htm is a second web framework with no build step: Vue 3's runtime-only build and htm, both vendored under the libraries' files and loaded by index.html with their integrity, the menus, pages and actions as plain data files under config/, one data file per page under pages/, the calls through one api.call, and a vendor manifest; its table component is the ui-components idiom's list-page part, which a project overrides. A plug-in named for the framework, specarch-gen-<target>-<framework>, is found before one named for the language.",
          "type": "string",
          "minLength": 1
        },
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "settings": {
          "type": "object"
        },
        "reads": {
          "description": "The sections of the specification this code target reads. A target that names none reads every section. specarch generate refuses to run a target while a must or should question blocks a section it reads, and specarch gaps says per target what waits.",
          "type": "array",
          "items": {
            "type": "string",
            "enum": [
              "stakeholders",
              "needs",
              "requirements",
              "glossary",
              "assumptions",
              "constraints",
              "enums",
              "entities",
              "permissions",
              "roles",
              "session",
              "paths",
              "commands",
              "channels",
              "dependencies",
              "pages",
              "algorithms",
              "tests",
              "decisions",
              "environments",
              "configuration",
              "release",
              "rollback",
              "migrations",
              "checks",
              "signoff",
              "monitors",
              "handover",
              "backup",
              "restore"
            ]
          },
          "minItems": 1,
          "uniqueItems": true
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        }
      },
      "required": [
        "output"
      ],
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false,
      "allOf": [
        {
          "if": {
            "properties": {
              "platform": {
                "const": "web"
              }
            },
            "required": [
              "platform"
            ]
          },
          "then": {
            "properties": {
              "framework": {
                "default": "plain-javascript"
              }
            }
          }
        },
        {
          "if": {
            "properties": {
              "platform": {
                "const": "iphone"
              }
            },
            "required": [
              "platform"
            ]
          },
          "then": {
            "properties": {
              "framework": {
                "default": "swiftui"
              }
            }
          }
        }
      ]
    },
    "task": {
      "type": "object",
      "properties": {
        "run": {
          "type": "string",
          "minLength": 1
        },
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "ci": {
          "description": "The task runs in CI on every change.",
          "type": "boolean"
        }
      },
      "required": [
        "run"
      ],
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "deployment": {
      "type": "object",
      "properties": {
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "environment": {
          "description": "The environment of the specification this deployment installs, by key. Required when the specification declares environments.",
          "type": "string",
          "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
        },
        "servers": {
          "type": "array",
          "items": {
            "type": "object",
            "properties": {
              "name": {
                "description": "SpecArch keyword. The server's name, unique within the deployment, by which a link names it. Left out, nothing can refer to the server (ADR-136).",
                "type": "string",
                "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
              },
              "kind": {
                "description": "SpecArch keyword. What the server is: service, a host that runs this implementation's packages; database, the store its migrations run on; messageBroker, the broker this system runs for its channels; proxy, a reverse proxy or load balancer in front of a service; fileStore, the store its files land in. Left out, it is service. It sets the server's shape in the deployment diagram (ADR-136).",
                "enum": [
                  "service",
                  "database",
                  "messageBroker",
                  "proxy",
                  "fileStore"
                ]
              },
              "runs": {
                "description": "SpecArch keyword. What of this implementation runs on the server: keys of layout under packages, keys of targets under targets (ADR-136).",
                "type": "object",
                "properties": {
                  "packages": {
                    "type": "array",
                    "items": {
                      "type": "string",
                      "minLength": 1
                    },
                    "minItems": 1,
                    "uniqueItems": true
                  },
                  "targets": {
                    "type": "array",
                    "items": {
                      "type": "string",
                      "minLength": 1
                    },
                    "minItems": 1,
                    "uniqueItems": true
                  }
                },
                "minProperties": 1,
                "additionalProperties": false
              },
              "dependency": {
                "description": "SpecArch keyword. The dependency of the design, by its key under dependencies, that this server is in this environment: it runs nothing of this implementation and is drawn as that dependency, in its kind's shape (ADR-136).",
                "type": "string",
                "minLength": 1
              },
              "zone": {
                "description": "IEC 62443-3-2 keyword. The network zone the server is in, a kebab-case name the file chooses: a grouping of assets that share security requirements. Servers of one zone are drawn in one subgraph (ADR-137).",
                "type": "string",
                "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
              },
              "listens": {
                "description": "SpecArch keyword. What the server accepts: each a port and the protocol on it, as a dependency's protocol is written. A link may name only a port listed here; the URL's port does not count by itself (ADR-137).",
                "type": "array",
                "items": {
                  "type": "object",
                  "properties": {
                    "port": {
                      "type": "integer",
                      "minimum": 1,
                      "maximum": 65535
                    },
                    "protocol": {
                      "type": "string",
                      "pattern": "^[a-z][a-z0-9+.-]*$"
                    }
                  },
                  "required": [
                    "port"
                  ],
                  "additionalProperties": false
                },
                "minItems": 1
              },
              "url": {
                "type": "string",
                "minLength": 1
              },
              "description": {
                "$ref": "#/$defs/markdown"
              }
            },
            "required": [
              "url"
            ],
            "patternProperties": {
              "^x-": {}
            },
            "additionalProperties": false
          },
          "minItems": 1
        },
        "links": {
          "description": "NIST SP 800-41's firewall rule. The allowed connections between the deployment's servers, each from a named server to a named server on a port the target listens on; a connection the other way is another link. The validator warns at a server whose packages call a dependency, use a channel it carries or reach the database with no link that allows it (ADR-137).",
          "type": "array",
          "items": {
            "type": "object",
            "properties": {
              "from": {
                "type": "string",
                "minLength": 1
              },
              "to": {
                "type": "string",
                "minLength": 1
              },
              "port": {
                "type": "integer",
                "minimum": 1,
                "maximum": 65535
              },
              "description": {
                "$ref": "#/$defs/markdown"
              }
            },
            "required": [
              "from",
              "to",
              "port"
            ],
            "additionalProperties": false
          },
          "minItems": 1
        },
        "configuration": {
          "description": "The value of each non-secret setting of the specification's configuration in this deployment, keyed by setting name. A secret's value is never written here; say in the setting's description where it comes from.",
          "type": "object",
          "propertyNames": {
            "pattern": "^[a-z][A-Za-z0-9]*$"
          },
          "additionalProperties": {
            "type": [
              "string",
              "integer",
              "number",
              "boolean"
            ]
          }
        },
        "clients": {
          "description": "SpecArch keyword. The client_id the authorisation server issued to each client of the design in this environment, keyed by the client's name under clients (its software_id): issued per registration and differing per environment, so a deployment value and never a design key (ADR-106).",
          "type": "object",
          "propertyNames": {
            "type": "string",
            "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
          },
          "additionalProperties": {
            "type": "object",
            "properties": {
              "clientId": {
                "description": "The client_id of RFC 6749, as the authorisation server issued it for this environment.",
                "type": "string",
                "minLength": 1
              },
              "workloadIdentity": {
                "description": "SpecArch keyword. The workload identity the client presents in this environment, which a hop's via binds to: its SPIFFE ID, the subject of its certificate, or its Workload Identity Token's subject (ADR-111).",
                "type": "string",
                "minLength": 1
              }
            },
            "required": [],
            "additionalProperties": false
          }
        },
        "signIn": {
          "description": "SpecArch keyword. The identity provider of the design's signIn in this environment: its issuer, the identity token's iss and the base of its discovery document, and its keys, each the provider's and differing per environment, so a deployment value and never a design key (ADR-182).",
          "type": "object",
          "properties": {
            "issuerUrl": {
              "description": "The provider's Issuer Identifier (OpenID Connect Core, section 1.2): the iss every identity token carries, exactly, and the URL its discovery document is read from at /.well-known/openid-configuration (OpenID Connect Discovery 1.0, section 4).",
              "type": "string",
              "pattern": "^https://[^\\s?#]+$"
            },
            "jwksUri": {
              "description": "The provider's JSON Web Key Set the identity token's signature is checked with, when it is not the jwks_uri the discovery document gives.",
              "type": "string",
              "pattern": "^https://[^\\s#]+$"
            }
          },
          "required": [
            "issuerUrl"
          ],
          "additionalProperties": false
        },
        "securityEvents": {
          "description": "SpecArch keyword. The alarm's repeat rule in this environment: how many events for one client within the window go to the alarm channel as well as the store (ADR-109).",
          "type": "object",
          "properties": {
            "repeats": {
              "type": "integer",
              "minimum": 1
            },
            "window": {
              "type": "string",
              "minLength": 1
            }
          },
          "required": [
            "repeats",
            "window"
          ],
          "additionalProperties": false
        },
        "monitors": {
          "description": "How this deployment watches each monitor of the specification, keyed by monitor name: the tool that measures, how, and where an alert goes.",
          "type": "object",
          "propertyNames": {
            "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
          },
          "additionalProperties": {
            "type": "object",
            "properties": {
              "tool": {
                "description": "The tool that measures, such as a metrics system or an uptime checker.",
                "type": "string",
                "minLength": 1
              },
              "description": {
                "$ref": "#/$defs/markdown"
              },
              "alert": {
                "description": "Where an alert goes when the objective is missed: a channel or a role, never a person.",
                "type": "string",
                "minLength": 1
              },
              "settings": {
                "description": "Free-form settings of the tool, such as the query.",
                "type": "object"
              }
            },
            "required": [
              "tool"
            ],
            "patternProperties": {
              "^x-": {}
            },
            "additionalProperties": false
          }
        },
        "build": {
          "description": "How the artifact of a release is made from the source, so that the customer who builds it, or the vendor on another machine, makes the same build: the steps in plain words, the task that runs them, the base images it starts from, how a build of the same source is compared with the vendor's, and the task that writes its software bill of materials and scans it (ADR-129).",
          "type": "object",
          "properties": {
            "description": {
              "$ref": "#/$defs/markdown"
            },
            "task": {
              "description": "The task of this file that builds the artifact from the source, by key of tasks.",
              "type": "string",
              "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
            },
            "baseImages": {
              "description": "Every image the build starts from, each pinned by its digest, since a tag moves.",
              "type": "array",
              "items": {
                "type": "object",
                "properties": {
                  "name": {
                    "description": "The image as the registry names it, with its tag, such as docker.io/library/golang:1.26-bookworm.",
                    "type": "string",
                    "minLength": 1
                  },
                  "digest": {
                    "description": "The image's digest: sha256: and 64 hexadecimal digits.",
                    "type": "string",
                    "pattern": "^sha256:[0-9a-f]{64}$"
                  },
                  "purpose": {
                    "description": "What the image is for: the build, or the runtime the artifact runs on.",
                    "type": "string",
                    "minLength": 1
                  }
                },
                "required": [
                  "name",
                  "digest",
                  "purpose"
                ],
                "patternProperties": {
                  "^x-": {}
                },
                "additionalProperties": false
              },
              "minItems": 1
            },
            "reproducible": {
              "description": "How a build of the same source on another machine is compared with the vendor's: what is fixed (the toolchain, the flags, the timestamp) and what is compared (a checksum, an image digest).",
              "$ref": "#/$defs/markdown"
            },
            "sbom": {
              "description": "The task of this file that writes the software bill of materials of the build and scans it for known vulnerabilities, by key of tasks.",
              "type": "string",
              "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
            }
          },
          "required": [
            "description",
            "task"
          ],
          "patternProperties": {
            "^x-": {}
          },
          "additionalProperties": false
        },
        "method": {
          "description": "How the build is put on the hosts of this deployment: the tool that installs it, such as a compose tool, Quadlet or a Kubernetes client, the files it reads, and the steps in plain words (ADR-129).",
          "type": "object",
          "properties": {
            "tool": {
              "description": "The tool that installs the build, with its version.",
              "type": "string",
              "minLength": 1
            },
            "files": {
              "description": "What the tool reads, such as a compose file, unit files or manifests: a path relative to this implementation file.",
              "type": "string",
              "minLength": 1
            },
            "description": {
              "$ref": "#/$defs/markdown"
            }
          },
          "required": [
            "tool"
          ],
          "patternProperties": {
            "^x-": {}
          },
          "additionalProperties": false
        },
        "infrastructure": {
          "description": "What the hosts of this deployment must provide, one plain sentence each. Required for an environment the customer runs, since the hosts are theirs (ADR-129).",
          "type": "object",
          "properties": {
            "cpu": {
              "description": "Processor cores, per host.",
              "type": "string",
              "minLength": 1
            },
            "memory": {
              "description": "Memory, per host.",
              "type": "string",
              "minLength": 1
            },
            "storage": {
              "description": "Disk, and how it grows.",
              "type": "string",
              "minLength": 1
            },
            "network": {
              "description": "What must reach what: the clients, the hosts, the services called.",
              "type": "string",
              "minLength": 1
            },
            "ports": {
              "description": "The ports each host listens on, and the setting that changes a port when one does.",
              "type": "string",
              "minLength": 1
            },
            "services": {
              "description": "The services the hosts must provide or reach, with their versions: the database engine, a message broker, the systems the design's dependencies name.",
              "type": "string",
              "minLength": 1
            }
          },
          "minProperties": 1,
          "patternProperties": {
            "^x-": {}
          },
          "additionalProperties": false
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        }
      },
      "required": [
        "description"
      ],
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "decision": {
      "type": "object",
      "properties": {
        "title": {
          "type": "string",
          "minLength": 1
        },
        "status": {
          "type": "string",
          "enum": [
            "proposed",
            "accepted",
            "deprecated",
            "superseded"
          ]
        },
        "date": {
          "type": "string",
          "format": "date"
        },
        "context": {
          "$ref": "#/$defs/markdown"
        },
        "decision": {
          "$ref": "#/$defs/markdown"
        },
        "consequences": {
          "$ref": "#/$defs/markdown"
        },
        "supersededBy": {
          "type": "string",
          "pattern": "^ADR-[0-9]{3,}$"
        },
        "restsOn": {
          "description": "SpecArch keyword. The earlier decisions this one rests on, by ID, oldest first: each must be a decision of the specification, and the chain may not come back to this decision. A decision resting on a superseded one is a warning naming the successor. A decision is never edited into a different one; a change is a new decision that supersedes the old.",
          "type": "array",
          "items": {
            "type": "string",
            "pattern": "^ADR-[0-9]{3,}$"
          },
          "minItems": 1,
          "uniqueItems": true
        },
        "alternatives": {
          "description": "SpecArch keyword. The simpler options considered and not taken, each with why it was not: what breaks, what is lost or what rule it would break. A decision that justifies a technology the design does not need names at least one (technology_unjustified).",
          "type": "array",
          "items": {
            "type": "object",
            "properties": {
              "option": {
                "description": "The option, in plain words: the simpler thing that would have done.",
                "type": "string",
                "minLength": 1
              },
              "why": {
                "description": "Why it was not taken.",
                "type": "string",
                "minLength": 1
              }
            },
            "required": [
              "option",
              "why"
            ],
            "additionalProperties": false
          },
          "minItems": 1
        },
        "satisfies": {
          "$ref": "#/$defs/satisfies"
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        }
      },
      "required": [
        "title",
        "status",
        "date",
        "context",
        "decision",
        "consequences"
      ],
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false,
      "if": {
        "properties": {
          "status": {
            "const": "superseded"
          }
        }
      },
      "then": {
        "required": [
          "supersededBy"
        ]
      }
    },
    "testing": {
      "description": "How this implementation is tested: the framework, how to run the tests, and the suites. Design tests are defined in the design file; a suite here only says how they are run on this stack.",
      "type": "object",
      "properties": {
        "framework": {
          "type": "string",
          "minLength": 1
        },
        "run": {
          "description": "The command that runs every suite.",
          "type": "string",
          "minLength": 1
        },
        "platforms": {
          "description": "Operating systems and architectures the tests run on.",
          "type": "array",
          "items": {
            "type": "string",
            "minLength": 1
          },
          "uniqueItems": true
        },
        "fixtures": {
          "$ref": "#/$defs/markdown"
        },
        "mocks": {
          "description": "What is replaced by a stand-in in tests, and why.",
          "$ref": "#/$defs/markdown"
        },
        "performance": {
          "description": "Performance and load targets.",
          "$ref": "#/$defs/markdown"
        },
        "suites": {
          "type": "object",
          "propertyNames": {
            "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
          },
          "additionalProperties": {
            "$ref": "#/$defs/suite"
          },
          "minProperties": 1
        }
      },
      "required": [
        "framework",
        "run",
        "suites"
      ],
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "suite": {
      "description": "One test suite. It runs design tests (by name, or every test of a subject) or is implementation-only, never neither.",
      "type": "object",
      "properties": {
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "run": {
          "type": "string",
          "minLength": 1
        },
        "level": {
          "description": "unit: one piece of this implementation's code alone; integration: several pieces, or the code with a real database or service; system: the design's system tests run through this implementation; acceptance: the design's acceptance tests. The levels are those of ISO/IEC/IEEE 29119-1. A suite that runs design tests is system or acceptance; an implementation-only suite is unit or integration.",
          "type": "string",
          "enum": [
            "unit",
            "integration",
            "system",
            "acceptance"
          ]
        },
        "designTests": {
          "description": "Names of design tests this suite runs.",
          "type": "array",
          "items": {
            "type": "string",
            "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
          },
          "minItems": 1,
          "uniqueItems": true
        },
        "designTestsOf": {
          "description": "Subjects whose design tests this suite runs, every one of them, such as {command: validate}.",
          "type": "array",
          "items": {
            "type": "object",
            "properties": {
              "operation": {
                "type": "string"
              },
              "command": {
                "type": "string"
              },
              "page": {
                "type": "string"
              }
            },
            "minProperties": 1,
            "maxProperties": 1,
            "additionalProperties": false
          },
          "minItems": 1
        },
        "implementationOnly": {
          "description": "The suite tests this implementation's own code and runs no design test.",
          "type": "boolean",
          "const": true
        },
        "ci": {
          "description": "The suite runs in CI on every change.",
          "type": "boolean"
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        }
      },
      "required": [
        "description",
        "run",
        "level"
      ],
      "oneOf": [
        {
          "required": [
            "designTests"
          ]
        },
        {
          "required": [
            "designTestsOf"
          ]
        },
        {
          "required": [
            "implementationOnly"
          ]
        }
      ],
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false,
      "allOf": [
        {
          "if": {
            "required": [
              "implementationOnly"
            ]
          },
          "then": {
            "properties": {
              "level": {
                "enum": [
                  "unit",
                  "integration"
                ]
              }
            }
          },
          "else": {
            "properties": {
              "level": {
                "enum": [
                  "system",
                  "acceptance"
                ]
              }
            }
          }
        }
      ]
    },
    "idiomUse": {
      "type": "object",
      "properties": {
        "exclude": {
          "description": "true: the idiom does not apply to this file; why says what the project does instead.",
          "const": true
        },
        "override": {
          "description": "The override file, relative to this file, in its idioms folder.",
          "type": "string",
          "pattern": "^idioms/[a-z][a-z0-9]*(-[a-z0-9]+)*\\.specarch-idiom\\.yaml$"
        },
        "why": {
          "$ref": "#/$defs/why"
        }
      },
      "oneOf": [
        {
          "required": [
            "exclude"
          ]
        },
        {
          "required": [
            "override"
          ]
        }
      ],
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    }
  }
}
"""#

let earlierImplementationSchemaJSON = #"""
{
  "$schema": "https://json-schema.org/draft/2020-12/schema",
  "$id": "https://raw.githubusercontent.com/SpecArch/specarch/main/schema/specarch-implementation-0.1.schema.json",
  "title": "SpecArch Implementation File, meta-model 0.1",
  "description": "A SpecArch Implementation File (<name>.<stack>.specarch-implementation.yaml) says how one stack implements one SpecArch specification: the language and toolchain, the libraries and their licences, the package layout, how each design object maps onto the stack, the document and code targets with their settings, the build and test tasks, the deployments, and the implementation decisions. It points at the specification's root file (specarch.yaml) and cannot add or change design: entities, operations, commands, events, permissions, pages and algorithms exist only in the specification, and this schema has no keyword for them. One specification can have several implementation files, one per stack, each in implementation/<stack>/ of the tree. Every object rejects unknown keys; keys starting with 'x-' are allowed everywhere as extensions.",
  "type": "object",
  "properties": {
    "specarchImplementation": {
      "description": "Meta-model version this file is written against.",
      "type": "string",
      "const": "0.1"
    },
    "info": {
      "description": "What this implementation is.",
      "type": "object",
      "properties": {
        "title": {
          "type": "string",
          "minLength": 1
        },
        "version": {
          "description": "Version of this implementation file, semantic versioning.",
          "type": "string",
          "pattern": "^[0-9]+\\.[0-9]+\\.[0-9]+(-[0-9A-Za-z.-]+)?$"
        },
        "description": {
          "$ref": "#/$defs/markdown"
        }
      },
      "required": [
        "title",
        "version"
      ],
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "implements": {
      "description": "The specification this file implements.",
      "type": "object",
      "properties": {
        "file": {
          "description": "Path of the specification's root file, specarch.yaml, relative to this file.",
          "type": "string",
          "pattern": "(^|/)specarch\\.yaml$"
        },
        "version": {
          "description": "The specification's info.version this implementation was written against. The validator fails when they differ, so a design change is noticed by every implementation of it.",
          "type": "string",
          "pattern": "^[0-9]+\\.[0-9]+\\.[0-9]+(-[0-9A-Za-z.-]+)?$"
        }
      },
      "required": [
        "file",
        "version"
      ],
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "stack": {
      "description": "The stack: the language and toolchain with their versions, and the platforms the build targets.",
      "type": "object",
      "properties": {
        "language": {
          "$ref": "#/$defs/tool"
        },
        "toolchain": {
          "$ref": "#/$defs/tool"
        },
        "platforms": {
          "description": "Operating systems and architectures the build targets, such as 'darwin/arm64'.",
          "type": "array",
          "items": {
            "type": "string",
            "minLength": 1
          },
          "uniqueItems": true
        }
      },
      "required": [
        "language"
      ],
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "libraries": {
      "description": "Every third-party library, keyed by its package or module name.",
      "type": "object",
      "additionalProperties": {
        "$ref": "#/$defs/library"
      }
    },
    "layout": {
      "description": "Packages, modules or folders of the implementation, keyed by path, with the design objects each one implements.",
      "type": "object",
      "additionalProperties": {
        "type": "object",
        "properties": {
          "description": {
            "$ref": "#/$defs/markdown"
          },
          "implements": {
            "type": "array",
            "items": {
              "$ref": "#/$defs/designRef"
            },
            "uniqueItems": true
          },
          "dependsOn": {
            "description": "CycloneDX keyword. The packages of this layout, by their keys, that this one calls, imports or links against. Left out, the entry says nothing of what it depends on, and the component diagram draws no arrow from it (ADR-133).",
            "type": "array",
            "items": {
              "type": "string",
              "minLength": 1
            },
            "uniqueItems": true
          }
        },
        "required": [
          "description"
        ],
        "patternProperties": {
          "^x-": {}
        },
        "additionalProperties": false
      }
    },
    "mappings": {
      "description": "How design objects map onto the stack, keyed by a pointer into the design file such as '#/entities/Loan' or '#/paths/~1loans/post'.",
      "type": "object",
      "propertyNames": {
        "$ref": "#/$defs/designRef"
      },
      "additionalProperties": {
        "$ref": "#/$defs/mapping"
      }
    },
    "bindings": {
      "description": "Framework binding per interface kind of the design file: the router and middleware for HTTP, the CLI library for commands, the client for messaging.",
      "type": "object",
      "propertyNames": {
        "enum": [
          "http",
          "messaging",
          "cli",
          "ui",
          "storage"
        ]
      },
      "additionalProperties": {
        "$ref": "#/$defs/binding"
      }
    },
    "targets": {
      "description": "The document and code targets this implementation produces, keyed by target name as given to specarch document or specarch generate, each with the folder it owns and its settings. Defaults: the sql target writes PostgreSQL; the ui target writes plain JavaScript for the web and SwiftUI for the iPhone.",
      "type": "object",
      "propertyNames": {
        "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
      },
      "additionalProperties": {
        "$ref": "#/$defs/target"
      }
    },
    "tasks": {
      "description": "Build, test, scan and CI commands, keyed by kebab-case name.",
      "type": "object",
      "propertyNames": {
        "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
      },
      "additionalProperties": {
        "$ref": "#/$defs/task"
      }
    },
    "testing": {
      "$ref": "#/$defs/testing"
    },
    "idioms": {
      "description": "SpecArch keyword. The idioms this implementation file deviates from; every other shipped idiom whose stacks and reads match applies by default. Each key names a shipped idiom or one of the project's own, with exclude and why, or override naming a file in the idioms folder beside this file.",
      "type": "object",
      "propertyNames": {
        "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
      },
      "additionalProperties": {
        "$ref": "#/$defs/idiomUse"
      }
    },
    "deployments": {
      "description": "Real deployments, keyed by environment name: the environment of the specification each one installs, its servers, hosts and ports, and the values of the non-secret settings.",
      "type": "object",
      "propertyNames": {
        "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
      },
      "additionalProperties": {
        "$ref": "#/$defs/deployment"
      }
    },
    "decisions": {
      "description": "Implementation decision records, keyed by ID. An ID must not also be used by a decision in the design file.",
      "type": "object",
      "propertyNames": {
        "pattern": "^ADR-[0-9]{3,}$"
      },
      "additionalProperties": {
        "$ref": "#/$defs/decision"
      }
    }
  },
  "required": [
    "specarchImplementation",
    "info",
    "implements",
    "stack"
  ],
  "patternProperties": {
    "^x-": {}
  },
  "additionalProperties": false,
  "$defs": {
    "gateCheck": {
      "description": "A check of the project's own that gates a route by something other than a permission: where it is declared and its name there.",
      "type": "object",
      "properties": {
        "package": {
          "description": "Where the check is declared, as the language names it: a Go import path, or the folder from the repository's root where no go.mod is read.",
          "type": "string",
          "minLength": 1
        },
        "function": {
          "description": "The check's name in that package: a function, or a type and its method joined by a dot, such as Server.RequireClient.",
          "type": "string",
          "pattern": "^[A-Za-z_$][A-Za-z0-9_$]*(\\.[A-Za-z_$][A-Za-z0-9_$]*)?$"
        }
      },
      "required": [
        "package",
        "function"
      ],
      "additionalProperties": false
    },
    "markdown": {
      "description": "Prose in Markdown.",
      "type": "string"
    },
    "designRef": {
      "description": "A JSON pointer into the specification, naming one of its objects: '#/entities/Loan', '#/commands/validate', '#/paths/~1loans/post', '#/jobs/markOverdue', '#/gateways/api', '#/menus/members/items/list', '#/caller/properties/memberId'. The validator checks it resolves.",
      "type": "string",
      "pattern": "^#/(entities|enums|permissions|roles|caller|paths|commands|channels|jobs|gateways|pages|menus|algorithms|decisions)/[^/]+(/.+)?$"
    },
    "satisfies": {
      "description": "SpecArch keyword. The requirements this element satisfies, by ID, as in the specification.",
      "type": "array",
      "items": {
        "type": "string",
        "pattern": "^[A-Z][A-Z0-9]{1,15}-[A-Za-z0-9._]+$"
      },
      "uniqueItems": true
    },
    "why": {
      "description": "SpecArch keyword. The rationale in plain words, as in the specification.",
      "type": "string",
      "minLength": 1
    },
    "citation": {
      "description": "SpecArch keyword. One citation, as in the specification.",
      "type": "object",
      "properties": {
        "source": {
          "description": "The key of a source declared under 'sources' in the specification's specarch.yaml.",
          "type": "string",
          "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
        },
        "clause": {
          "type": "string",
          "minLength": 1
        },
        "says": {
          "type": "string",
          "minLength": 1
        }
      },
      "required": [
        "source",
        "says"
      ],
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "citations": {
      "type": "array",
      "items": {
        "$ref": "#/$defs/citation"
      },
      "minItems": 1
    },
    "origin": {
      "description": "SpecArch keyword. How the element is known. stated: a source says it, and cites names the source and where in it. inferred: it was concluded from evidence (code, data, the source's silence), and why says from what. decided: a stakeholder settled it, answering a question or correcting the source, and decidedIn names the decision. An element without origin was written spec-first. What is not known at all is not an element with an origin but an open question under questions.",
      "type": "string",
      "enum": [
        "stated",
        "inferred",
        "decided"
      ]
    },
    "decidedIn": {
      "description": "SpecArch keyword. With origin decided: the decision record that settled this element, such as ADR-021.",
      "type": "string",
      "pattern": "^ADR-[0-9]{3,}$"
    },
    "tool": {
      "type": "object",
      "properties": {
        "name": {
          "type": "string",
          "minLength": 1
        },
        "version": {
          "description": "Exact version or the minimum, as the tool itself writes it.",
          "type": "string",
          "minLength": 1
        },
        "description": {
          "$ref": "#/$defs/markdown"
        }
      },
      "required": [
        "name",
        "version"
      ],
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "library": {
      "type": "object",
      "properties": {
        "version": {
          "description": "The exact pinned version.",
          "type": "string",
          "minLength": 1
        },
        "licence": {
          "description": "SPDX licence expression. A third-party library's must be OSI-approved. A library the project's own organisation writes is not a third-party dependency and is recorded with SPDX's form for a licence not on its list, LicenseRef-<name>, such as LicenseRef-acme-screens.",
          "type": "string",
          "pattern": "^[A-Za-z0-9.+-]+( (AND|OR) [A-Za-z0-9.+-]+)*$"
        },
        "purpose": {
          "type": "string",
          "minLength": 1
        },
        "scope": {
          "type": "string",
          "enum": [
            "runtime",
            "test",
            "build",
            "tool"
          ],
          "default": "runtime"
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        }
      },
      "required": [
        "version",
        "licence",
        "purpose"
      ],
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "mapping": {
      "type": "object",
      "properties": {
        "target": {
          "description": "The name on the stack: a type, a table, a function, a handler.",
          "type": "string",
          "minLength": 1
        },
        "ownedBy": {
          "description": "SpecArch keyword. The stakeholder of the specification that owns the element, when it is not this project: another team, a vendor or a shared service. The specification still describes the element, and validate, diff, gaps and the gates still read it, but no generator that builds code or data writes it (the tests target, which checks, keeps it), and an element that refers to it, such as a foreign key or a schema reference, still refers to it.",
          "type": "string",
          "minLength": 1
        },
        "indexes": {
          "description": "SpecArch keyword. On an entity's mapping: the plain indexes of its table, physical design that leaves the design file alone. Each is its fields, in the order the index holds them; specarch-gen-sql writes it as CREATE INDEX, named ix_<table>_<columns> unless name gives the name, and specarch extract database writes it from a catalogue's plain index (ADR-121). A unique index is a unique constraint of the entity, not an index here.",
          "type": "array",
          "items": {
            "type": "object",
            "properties": {
              "fields": {
                "description": "The entity's fields the index holds, in its order.",
                "type": "array",
                "items": {
                  "type": "string",
                  "pattern": "^[a-z][A-Za-z0-9]*$"
                },
                "minItems": 1,
                "uniqueItems": true
              },
              "name": {
                "description": "The index's name, when it is not the one the conventions derive, such as the name a database already gives it.",
                "type": "string",
                "pattern": "^[a-z][a-z0-9]*(_[a-z0-9]+)*$"
              }
            },
            "required": [
              "fields"
            ],
            "additionalProperties": false
          },
          "minItems": 1
        },
        "handler": {
          "$ref": "#/$defs/handler"
        },
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "settings": {
          "description": "Generator- or framework-specific settings for this object, such as code-generator extensions.",
          "type": "object"
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        }
      },
      "required": [
        "target"
      ],
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "handler": {
      "description": "SpecArch keyword. On an operation's mapping: the handler's logic as specarch extract read it from the code, function by function, each with its steps and its source at the commit named, so that the documents draw the chart beside the code and validate tells when the code has moved on.",
      "type": "object",
      "properties": {
        "commit": {
          "description": "The commit the code was read at.",
          "type": "string",
          "pattern": "^[0-9a-f]{7,64}$"
        },
        "depth": {
          "description": "How many calls from the handler a function was followed: the handler is 0, a function it calls 1, and so on.",
          "type": "integer",
          "minimum": 0
        },
        "functions": {
          "description": "The handler first, then each function its steps call that was followed, once each, in the order they were first reached.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/function"
          },
          "minItems": 1
        }
      },
      "required": [
        "commit",
        "depth",
        "functions"
      ],
      "additionalProperties": false
    },
    "function": {
      "description": "SpecArch keyword. One function of the code, with its logic and its source as they were at the record's commit: the handler, or a function the handler's steps call that was followed.",
      "type": "object",
      "properties": {
        "name": {
          "description": "The function's name as the code qualifies it: package.Function, or package.Type.Method; a function literal is named by where it is written, 'a function literal at file:line'.",
          "type": "string",
          "minLength": 1
        },
        "file": {
          "description": "The file, from the repository's root, slash-separated, as the code source's clauses name it.",
          "type": "string",
          "minLength": 1
        },
        "firstLine": {
          "description": "The first line, counted from 1.",
          "type": "integer",
          "minimum": 1
        },
        "lastLine": {
          "description": "The last line, counted from 1; the first line when it is one line.",
          "type": "integer",
          "minimum": 1
        },
        "steps": {
          "description": "The function's steps in order; an empty list for a function whose body has none.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/step"
          }
        },
        "source": {
          "description": "The function's source, from its first line to its last, each line without its trailing spaces and tabs and without the indentation of the first line, which a function literal written inside a function has.",
          "type": "string"
        }
      },
      "required": [
        "name",
        "file",
        "firstLine",
        "lastLine",
        "steps",
        "source"
      ],
      "additionalProperties": false
    },
    "step": {
      "description": "SpecArch keyword. One step of a function's logic, as specarch extract read it from the code: what it does in plain words, which lines it is, and for a branch, a choice or a loop the steps inside it. The id names the node in the flowchart the documents draw, so a viewer that shows the chart can open the step's lines.",
      "type": "object",
      "properties": {
        "id": {
          "description": "The step's id, unique in the handler record: s and a number counted from 1 in the order the steps are written, the handler's first. The flowchart's node carries it.",
          "type": "string",
          "pattern": "^s[1-9][0-9]*$"
        },
        "kind": {
          "description": "What the step is. input: a read of the request (a parameter, the body, a header). branch: an if, with the steps taken when its condition holds under then and otherwise under otherwise. choice: a switch, with its cases. loop: a for, with the steps of its body. database: a read or a write of a table. transaction: a transaction begun, committed or rolled back. call: a call of a function of the code, followed (function) or not (stopped), or a function literal called, passed or defined (reached), followed as a function of its own. external: a call of another system over HTTP. response: a response written, a success or a refusal. return: the function returns. statement: a defer, a go statement, a panic, a break (of a loop, a switch or a select), a continue, a goto or a fallthrough.",
          "type": "string",
          "enum": [
            "input",
            "branch",
            "choice",
            "loop",
            "database",
            "transaction",
            "call",
            "external",
            "response",
            "return",
            "statement"
          ]
        },
        "text": {
          "description": "What the step does, in plain words, as the chart shows it: the condition of a branch, the parameter an input reads, the table a database step touches, the call as the code writes it.",
          "type": "string",
          "minLength": 1
        },
        "file": {
          "description": "The file, from the repository's root, slash-separated, as the code source's clauses name it.",
          "type": "string",
          "minLength": 1
        },
        "firstLine": {
          "description": "The first line, counted from 1.",
          "type": "integer",
          "minimum": 1
        },
        "lastLine": {
          "description": "The last line, counted from 1; the first line when it is one line.",
          "type": "integer",
          "minimum": 1
        },
        "parameter": {
          "description": "For input: the name the request is read by, as the code writes it.",
          "type": "string",
          "minLength": 1
        },
        "label": {
          "description": "For loop and choice: the label the code gives the statement, when it has one. For a statement that leaves or goes on with a labelled loop, switch or select: that label, so the chart knows which one it leaves.",
          "type": "string",
          "minLength": 1
        },
        "then": {
          "description": "For branch: the steps taken when the condition holds.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/step"
          }
        },
        "otherwise": {
          "description": "For branch: the steps taken when the condition does not hold; left out when the code has no else.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/step"
          }
        },
        "cases": {
          "description": "For choice: each case, with when (the case's values as the code writes them, or otherwise for the default) and its steps.",
          "type": "array",
          "items": {
            "type": "object",
            "properties": {
              "when": {
                "type": "string",
                "minLength": 1
              },
              "steps": {
                "type": "array",
                "items": {
                  "$ref": "#/$defs/step"
                }
              }
            },
            "required": [
              "when",
              "steps"
            ],
            "additionalProperties": false
          },
          "minItems": 1
        },
        "body": {
          "description": "For loop: the steps of the loop's body.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/step"
          }
        },
        "table": {
          "description": "For database: the table, as the code or the SQL names it; left out when the code does not say.",
          "type": "string",
          "minLength": 1
        },
        "access": {
          "description": "For database: read, or write for an insert, an update or a delete.",
          "type": "string",
          "enum": [
            "read",
            "write"
          ]
        },
        "transaction": {
          "description": "For database: true when the read or write runs inside a transaction the function began.",
          "type": "boolean"
        },
        "function": {
          "description": "For call: the function called, as functions names it; it is one of the functions of this record when the call was followed.",
          "type": "string",
          "minLength": 1
        },
        "stopped": {
          "description": "For call: why the call was not followed, such as outside the module, deeper than the depth followed, or a function value.",
          "type": "string",
          "minLength": 1
        },
        "reached": {
          "description": "For a call of a function literal: how the literal is reached. called: it runs here, where it is written or by the name it was assigned to. passed: it is given to a call, which runs it. defined: it is written for a later call and runs nothing here, so what it does counts at the call of its name, not at the definition.",
          "type": "string",
          "enum": [
            "called",
            "passed",
            "defined"
          ]
        },
        "dependency": {
          "description": "For external: the dependency of the design the call reaches, by its name under dependencies, when the URL names a host.",
          "type": "string",
          "minLength": 1
        },
        "status": {
          "description": "For response: the HTTP status, when the code gives it as a literal.",
          "type": "integer",
          "minimum": 100,
          "maximum": 599
        },
        "problem": {
          "description": "For response: the problem type a refusal names, as the design declares it under errors.",
          "type": "string",
          "minLength": 1
        }
      },
      "required": [
        "id",
        "kind",
        "text",
        "file",
        "firstLine",
        "lastLine"
      ],
      "additionalProperties": false
    },
    "binding": {
      "type": "object",
      "properties": {
        "framework": {
          "description": "The framework or library, by its name in 'libraries' or 'standard library'.",
          "type": "string",
          "minLength": 1
        },
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "settings": {
          "type": "object"
        },
        "components": {
          "description": "SpecArch keyword. The components of the project's UI library that bind a field, which specarch extract reads in a screen's template or JSX: a component bound to a property by v-model, or whose name property names one, is a field of the page, or a column of its list (docs/reading-code.md). Read for the ui binding.",
          "type": "array",
          "items": {
            "type": "object",
            "properties": {
              "package": {
                "description": "The module the component is imported from, as an import names it, such as primevue/inputtext; a component used with no import, registered globally or imported by the framework, is matched by its name.",
                "type": "string",
                "minLength": 1
              },
              "component": {
                "description": "The component's name, as the module exports it and a template or JSX writes its tag.",
                "type": "string",
                "pattern": "^[A-Z][A-Za-z0-9]*$"
              },
              "binds": {
                "description": "What the component gives the page: a field it edits or shows, or a column of the list it is in.",
                "type": "string",
                "enum": [
                  "field",
                  "column"
                ]
              },
              "nameProperty": {
                "description": "The property whose literal value names the field, such as Column's field; when it is left out, the field is the property v-model binds.",
                "type": "string",
                "pattern": "^[A-Za-z][A-Za-z0-9-]*$"
              }
            },
            "required": [
              "package",
              "component",
              "binds"
            ],
            "additionalProperties": false
          },
          "minItems": 1
        },
        "schemaFile": {
          "description": "SpecArch keyword. The name of the file beside a page's file that holds the schema the project's component library renders the page from, by the project's convention, such as _schema.ts, a private file by the App Router's rule. specarch extract pages reads a page's content from the file of this name, and specarch-gen-ui-typescript writes each page's schema under it (ADR-115). Read for the ui binding. Left out, the name is page.schema.ts.",
          "type": "string",
          "pattern": "^[A-Za-z0-9_][A-Za-z0-9_.-]*\\.(ts|tsx|mts|cts|js|jsx|mjs|cjs)$",
          "not": {
            "pattern": "^(page|route|layout|loading|error|not-found|template|default)\\.[a-z]+$"
          }
        },
        "permissionChecks": {
          "description": "SpecArch keyword. The project's own permission checks, which specarch extract reads in source: a call of one with a literal permission is the permission of the route it wraps, guards as middleware or is made in (docs/reading-code.md). Read for the http binding.",
          "type": "array",
          "items": {
            "type": "object",
            "properties": {
              "package": {
                "description": "Where the check is declared, as the language names it: a Go import path (the folder from the repository's root where no go.mod is read), a module path of JavaScript or TypeScript, a Swift module, or a Dart file's path from the folder read without .dart.",
                "type": "string",
                "minLength": 1
              },
              "function": {
                "description": "The check's name in that package: a function, or a type and its method joined by a dot, such as Server.Require.",
                "type": "string",
                "pattern": "^[A-Za-z_$][A-Za-z0-9_$]*(\\.[A-Za-z_$][A-Za-z0-9_$]*)?$"
              },
              "permissionArgument": {
                "description": "The argument that carries the permission, counted from 1.",
                "type": "integer",
                "minimum": 1
              },
              "bypassedFor": {
                "description": "SpecArch keyword. The kind of caller the check lets through whatever its roles grant, such as a check that returns early for a machine-to-machine token: client, a caller on its own account rather than a person's. specarch extract go asks at every operation the check guards whether that kind of caller is meant to reach it (ADR-114). Left out, the check skips no caller.",
                "type": "string",
                "enum": [
                  "client"
                ]
              }
            },
            "required": [
              "package",
              "function",
              "permissionArgument"
            ],
            "additionalProperties": false
          },
          "minItems": 1
        },
        "clientChecks": {
          "description": "SpecArch keyword. The project's own checks that admit a client, a caller on its own account rather than a person's, and refuse everyone else, such as a check of an API key or a client-credentials token. specarch extract, for go, swift, javascript and dart, reads, at each operation a call of one wraps, guards as middleware or is made in, the clients its clientArgument names as literals and writes them as the operation's callers; with no clientArgument, or names it does not give as literals, it asks which clients call it and whether people do, for callers, which names them one by one (ADR-110, ADR-154). Read for the http binding.",
          "type": "array",
          "items": {
            "type": "object",
            "properties": {
              "package": {
                "description": "Where the check is declared, as the language names it: a Go import path, or the folder from the repository's root where no go.mod is read.",
                "type": "string",
                "minLength": 1
              },
              "function": {
                "description": "The check's name in that package: a function, or a type and its method joined by a dot, such as Server.RequireClient.",
                "type": "string",
                "pattern": "^[A-Za-z_$][A-Za-z0-9_$]*(\\.[A-Za-z_$][A-Za-z0-9_$]*)?$"
              },
              "clientArgument": {
                "description": "The argument that carries the names of the clients admitted, counted from 1: a string or a list of strings. Strings the call passes after it are asked about, never read as names.",
                "type": "integer",
                "minimum": 1
              }
            },
            "required": [
              "package",
              "function"
            ],
            "additionalProperties": false
          },
          "minItems": 1
        },
        "signatureChecks": {
          "description": "SpecArch keyword. The project's own checks that verify a request's signature, such as an HTTP Message Signatures or HMAC verifier. specarch extract, for go, swift, javascript and dart, asks, at each operation one guards, which client signs and with which proof: the algorithm and the request parts the signature covers (ADR-154). Read for the http binding.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/gateCheck"
          },
          "minItems": 1
        },
        "applicationChecks": {
          "description": "SpecArch keyword. The project's own checks of the application the person signed in through, the client_id of an access token or tctx.application of a transaction token. specarch extract, for go, swift, javascript and dart, asks, at each operation one guards, for the through of every role granting the operation's permission: the applications its applicationArgument names as literals, or the setting it reads them from (ADR-106). Read for the http binding.",
          "type": "array",
          "items": {
            "type": "object",
            "properties": {
              "package": {
                "description": "Where the check is declared, as the language names it: a Go import path, or the folder from the repository's root where no go.mod is read.",
                "type": "string",
                "minLength": 1
              },
              "function": {
                "description": "The check's name in that package: a function, or a type and its method joined by a dot, such as Server.RequireClient.",
                "type": "string",
                "pattern": "^[A-Za-z_$][A-Za-z0-9_$]*(\\.[A-Za-z_$][A-Za-z0-9_$]*)?$"
              },
              "applicationArgument": {
                "description": "The argument that carries the names of the applications admitted, counted from 1: a string or a list of strings. Strings the call passes after it are asked about, never read as names.",
                "type": "integer",
                "minimum": 1
              }
            },
            "required": [
              "package",
              "function"
            ],
            "additionalProperties": false
          },
          "minItems": 1
        },
        "callerChecks": {
          "description": "SpecArch keyword. The project's own checks of the immediate caller's workload identity, on a call made on a person's behalf. specarch extract, for go, swift, javascript and dart, writes the services its callerArgument names as literals as the operation's via, and asks for the setting it reads them from otherwise; either way it asks for each service's declaration with its workload-identity proof (ADR-111). Read for the http binding.",
          "type": "array",
          "items": {
            "type": "object",
            "properties": {
              "package": {
                "description": "Where the check is declared, as the language names it: a Go import path, or the folder from the repository's root where no go.mod is read.",
                "type": "string",
                "minLength": 1
              },
              "function": {
                "description": "The check's name in that package: a function, or a type and its method joined by a dot, such as Server.RequireClient.",
                "type": "string",
                "pattern": "^[A-Za-z_$][A-Za-z0-9_$]*(\\.[A-Za-z_$][A-Za-z0-9_$]*)?$"
              },
              "callerArgument": {
                "description": "The argument that carries the names of the services admitted as the immediate caller, counted from 1: a string or a list of strings. Strings the call passes after it are asked about, never read as names.",
                "type": "integer",
                "minimum": 1
              }
            },
            "required": [
              "package",
              "function"
            ],
            "additionalProperties": false
          },
          "minItems": 1
        },
        "audienceChecks": {
          "description": "SpecArch keyword. The project's own checks of a token's aud. specarch extract, for go, swift, javascript and dart, asks, at the tokens, for the aud the service accepts: the literal its audienceArgument gives, as the claim's const, or the setting it reads it from, whose value per environment goes in deployments (ADR-109). Read for the http binding.",
          "type": "array",
          "items": {
            "type": "object",
            "properties": {
              "package": {
                "description": "Where the check is declared, as the language names it: a Go import path, or the folder from the repository's root where no go.mod is read.",
                "type": "string",
                "minLength": 1
              },
              "function": {
                "description": "The check's name in that package: a function, or a type and its method joined by a dot, such as Server.RequireClient.",
                "type": "string",
                "pattern": "^[A-Za-z_$][A-Za-z0-9_$]*(\\.[A-Za-z_$][A-Za-z0-9_$]*)?$"
              },
              "audienceArgument": {
                "description": "The argument that carries the audience the check compares aud with, counted from 1: a string or a list of strings. Strings the call passes after it are asked about, never read as names.",
                "type": "integer",
                "minimum": 1
              }
            },
            "required": [
              "package",
              "function"
            ],
            "additionalProperties": false
          },
          "minItems": 1
        },
        "eventWriters": {
          "description": "SpecArch keyword. The project's own functions that write a security event. specarch extract, for go, swift, javascript and dart, names them and writes nothing from them, since every security event is derived from the refusal that writes it and no one writes one by hand (ADR-109). Read for the http binding.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/gateCheck"
          },
          "minItems": 1
        },
        "middlewares": {
          "description": "SpecArch keyword. The function of the code each middleware of the design is, by its name under middlewares: the package that declares it and its name there. Read for the http binding.",
          "type": "object",
          "propertyNames": {
            "type": "string",
            "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
          },
          "additionalProperties": {
            "type": "object",
            "properties": {
              "package": {
                "description": "Where the function is declared, as the language names it: a Go import path, a module path of JavaScript or TypeScript, a Swift module, or a Dart file's path.",
                "type": "string",
                "minLength": 1
              },
              "function": {
                "description": "The function's name in that package, or a type and its method joined by a dot.",
                "type": "string",
                "pattern": "^[A-Za-z_$][A-Za-z0-9_$]*(\\.[A-Za-z_$][A-Za-z0-9_$]*)?$"
              }
            },
            "required": [
              "package",
              "function"
            ],
            "additionalProperties": false
          }
        },
        "listRoutes": {
          "description": "SpecArch keyword. That every list is served two ways: an operation with listOf served by GET on a path is served by POST too, on that path with the literal segment named here added, its search, filter, sort and page in a JSON body, so a long filter fits. specarch generate openapi writes that twin for each such operation, named after it with Post added, and specarch extract router reads a handler that serves both routes as the two operations without a question (ADR-121). Read for the http binding.",
          "type": "object",
          "properties": {
            "postSegment": {
              "description": "The literal last segment of the POST route, such as query for /items/query.",
              "type": "string",
              "pattern": "^[a-z][a-z0-9-]*$"
            }
          },
          "required": [
            "postSegment"
          ],
          "additionalProperties": false
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        }
      },
      "required": [
        "framework"
      ],
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "target": {
      "type": "object",
      "properties": {
        "output": {
          "description": "The folder this target owns, relative to this implementation file. A document target writes <target>.md there.",
          "type": "string",
          "minLength": 1
        },
        "tool": {
          "description": "The downstream tool that takes the generator's output, if any, such as an OpenAPI code generator.",
          "type": "string"
        },
        "dialect": {
          "description": "The dialect the target writes, which is also a stack of the implementation file for its idioms: for the sql target a database dialect, postgresql by default; for the sqlc target the database the queries run on, whose engine sqlc reads them with, postgresql the only one written; for the openapi target dxlib, the document dxlib binds, when the service runs on dxlib. Without it the openapi target writes standard OpenAPI.",
          "type": "string",
          "enum": [
            "postgresql",
            "sqlserver",
            "oracle",
            "mariadb",
            "dxlib"
          ],
          "default": "postgresql"
        },
        "platform": {
          "description": "For the ui target: where the screens run.",
          "type": "string",
          "enum": [
            "web",
            "iphone"
          ]
        },
        "framework": {
          "description": "For the ui target: the component library or UI framework. The default for platform web is plain-javascript: native ES modules in the browser, no package install, no bundler or build step, every third-party library a pinned file committed beside the generated code, and pages and components that talk through one small generated event bus (event names declared once as UPPERCASE constants with their payload shape, subscriptions registered where a component is created, no wildcard or computed names, an optional debug log of every event). For platform iphone the default is swiftui. The framework, given or by default, is also a stack of the implementation file for its idioms, as a dialect is: the ui-components idiom renders nextjs-carbon, Next.js's app router drawn with IBM's Carbon, where a page's events are navigation in its page.tsx and no event bus is written, and swiftui, where a page's events are navigation through the app's router. A plug-in named for the framework, specarch-gen-<target>-<framework>, is found before one named for the language.",
          "type": "string",
          "minLength": 1
        },
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "settings": {
          "type": "object"
        },
        "reads": {
          "description": "The sections of the specification this code target reads. A target that names none reads every section. specarch generate refuses to run a target while a must or should question blocks a section it reads, and specarch gaps says per target what waits.",
          "type": "array",
          "items": {
            "type": "string",
            "enum": [
              "stakeholders",
              "needs",
              "requirements",
              "glossary",
              "assumptions",
              "constraints",
              "enums",
              "entities",
              "permissions",
              "roles",
              "session",
              "paths",
              "commands",
              "channels",
              "dependencies",
              "pages",
              "algorithms",
              "tests",
              "decisions",
              "environments",
              "configuration",
              "release",
              "rollback",
              "migrations",
              "checks",
              "signoff",
              "monitors",
              "handover",
              "backup",
              "restore"
            ]
          },
          "minItems": 1,
          "uniqueItems": true
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        }
      },
      "required": [
        "output"
      ],
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false,
      "allOf": [
        {
          "if": {
            "properties": {
              "platform": {
                "const": "web"
              }
            },
            "required": [
              "platform"
            ]
          },
          "then": {
            "properties": {
              "framework": {
                "default": "plain-javascript"
              }
            }
          }
        },
        {
          "if": {
            "properties": {
              "platform": {
                "const": "iphone"
              }
            },
            "required": [
              "platform"
            ]
          },
          "then": {
            "properties": {
              "framework": {
                "default": "swiftui"
              }
            }
          }
        }
      ]
    },
    "task": {
      "type": "object",
      "properties": {
        "run": {
          "type": "string",
          "minLength": 1
        },
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "ci": {
          "description": "The task runs in CI on every change.",
          "type": "boolean"
        }
      },
      "required": [
        "run"
      ],
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "deployment": {
      "type": "object",
      "properties": {
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "environment": {
          "description": "The environment of the specification this deployment installs, by key. Required when the specification declares environments.",
          "type": "string",
          "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
        },
        "servers": {
          "type": "array",
          "items": {
            "type": "object",
            "properties": {
              "name": {
                "description": "SpecArch keyword. The server's name, unique within the deployment, by which a link names it. Left out, nothing can refer to the server (ADR-136).",
                "type": "string",
                "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
              },
              "kind": {
                "description": "SpecArch keyword. What the server is: service, a host that runs this implementation's packages; database, the store its migrations run on; messageBroker, the broker this system runs for its channels; proxy, a reverse proxy or load balancer in front of a service; fileStore, the store its files land in. Left out, it is service. It sets the server's shape in the deployment diagram (ADR-136).",
                "enum": [
                  "service",
                  "database",
                  "messageBroker",
                  "proxy",
                  "fileStore"
                ]
              },
              "runs": {
                "description": "SpecArch keyword. What of this implementation runs on the server: keys of layout under packages, keys of targets under targets (ADR-136).",
                "type": "object",
                "properties": {
                  "packages": {
                    "type": "array",
                    "items": {
                      "type": "string",
                      "minLength": 1
                    },
                    "minItems": 1,
                    "uniqueItems": true
                  },
                  "targets": {
                    "type": "array",
                    "items": {
                      "type": "string",
                      "minLength": 1
                    },
                    "minItems": 1,
                    "uniqueItems": true
                  }
                },
                "minProperties": 1,
                "additionalProperties": false
              },
              "dependency": {
                "description": "SpecArch keyword. The dependency of the design, by its key under dependencies, that this server is in this environment: it runs nothing of this implementation and is drawn as that dependency, in its kind's shape (ADR-136).",
                "type": "string",
                "minLength": 1
              },
              "zone": {
                "description": "IEC 62443-3-2 keyword. The network zone the server is in, a kebab-case name the file chooses: a grouping of assets that share security requirements. Servers of one zone are drawn in one subgraph (ADR-137).",
                "type": "string",
                "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
              },
              "listens": {
                "description": "SpecArch keyword. What the server accepts: each a port and the protocol on it, as a dependency's protocol is written. A link may name only a port listed here; the URL's port does not count by itself (ADR-137).",
                "type": "array",
                "items": {
                  "type": "object",
                  "properties": {
                    "port": {
                      "type": "integer",
                      "minimum": 1,
                      "maximum": 65535
                    },
                    "protocol": {
                      "type": "string",
                      "pattern": "^[a-z][a-z0-9+.-]*$"
                    }
                  },
                  "required": [
                    "port"
                  ],
                  "additionalProperties": false
                },
                "minItems": 1
              },
              "url": {
                "type": "string",
                "minLength": 1
              },
              "description": {
                "$ref": "#/$defs/markdown"
              }
            },
            "required": [
              "url"
            ],
            "patternProperties": {
              "^x-": {}
            },
            "additionalProperties": false
          },
          "minItems": 1
        },
        "links": {
          "description": "NIST SP 800-41's firewall rule. The allowed connections between the deployment's servers, each from a named server to a named server on a port the target listens on; a connection the other way is another link. The validator warns at a server whose packages call a dependency, use a channel it carries or reach the database with no link that allows it (ADR-137).",
          "type": "array",
          "items": {
            "type": "object",
            "properties": {
              "from": {
                "type": "string",
                "minLength": 1
              },
              "to": {
                "type": "string",
                "minLength": 1
              },
              "port": {
                "type": "integer",
                "minimum": 1,
                "maximum": 65535
              },
              "description": {
                "$ref": "#/$defs/markdown"
              }
            },
            "required": [
              "from",
              "to",
              "port"
            ],
            "additionalProperties": false
          },
          "minItems": 1
        },
        "configuration": {
          "description": "The value of each non-secret setting of the specification's configuration in this deployment, keyed by setting name. A secret's value is never written here; say in the setting's description where it comes from.",
          "type": "object",
          "propertyNames": {
            "pattern": "^[a-z][A-Za-z0-9]*$"
          },
          "additionalProperties": {
            "type": [
              "string",
              "integer",
              "number",
              "boolean"
            ]
          }
        },
        "clients": {
          "description": "SpecArch keyword. The client_id the authorisation server issued to each client of the design in this environment, keyed by the client's name under clients (its software_id): issued per registration and differing per environment, so a deployment value and never a design key (ADR-106).",
          "type": "object",
          "propertyNames": {
            "type": "string",
            "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
          },
          "additionalProperties": {
            "type": "object",
            "properties": {
              "clientId": {
                "description": "The client_id of RFC 6749, as the authorisation server issued it for this environment.",
                "type": "string",
                "minLength": 1
              },
              "workloadIdentity": {
                "description": "SpecArch keyword. The workload identity the client presents in this environment, which a hop's via binds to: its SPIFFE ID, the subject of its certificate, or its Workload Identity Token's subject (ADR-111).",
                "type": "string",
                "minLength": 1
              }
            },
            "required": [],
            "additionalProperties": false
          }
        },
        "signIn": {
          "description": "SpecArch keyword. The identity provider of the design's signIn in this environment: its issuer, the identity token's iss and the base of its discovery document, and its keys, each the provider's and differing per environment, so a deployment value and never a design key (ADR-182).",
          "type": "object",
          "properties": {
            "issuerUrl": {
              "description": "The provider's Issuer Identifier (OpenID Connect Core, section 1.2): the iss every identity token carries, exactly, and the URL its discovery document is read from at /.well-known/openid-configuration (OpenID Connect Discovery 1.0, section 4).",
              "type": "string",
              "pattern": "^https://[^\\s?#]+$"
            },
            "jwksUri": {
              "description": "The provider's JSON Web Key Set the identity token's signature is checked with, when it is not the jwks_uri the discovery document gives.",
              "type": "string",
              "pattern": "^https://[^\\s#]+$"
            }
          },
          "required": [
            "issuerUrl"
          ],
          "additionalProperties": false
        },
        "securityEvents": {
          "description": "SpecArch keyword. The alarm's repeat rule in this environment: how many events for one client within the window go to the alarm channel as well as the store (ADR-109).",
          "type": "object",
          "properties": {
            "repeats": {
              "type": "integer",
              "minimum": 1
            },
            "window": {
              "type": "string",
              "minLength": 1
            }
          },
          "required": [
            "repeats",
            "window"
          ],
          "additionalProperties": false
        },
        "monitors": {
          "description": "How this deployment watches each monitor of the specification, keyed by monitor name: the tool that measures, how, and where an alert goes.",
          "type": "object",
          "propertyNames": {
            "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
          },
          "additionalProperties": {
            "type": "object",
            "properties": {
              "tool": {
                "description": "The tool that measures, such as a metrics system or an uptime checker.",
                "type": "string",
                "minLength": 1
              },
              "description": {
                "$ref": "#/$defs/markdown"
              },
              "alert": {
                "description": "Where an alert goes when the objective is missed: a channel or a role, never a person.",
                "type": "string",
                "minLength": 1
              },
              "settings": {
                "description": "Free-form settings of the tool, such as the query.",
                "type": "object"
              }
            },
            "required": [
              "tool"
            ],
            "patternProperties": {
              "^x-": {}
            },
            "additionalProperties": false
          }
        },
        "build": {
          "description": "How the artifact of a release is made from the source, so that the customer who builds it, or the vendor on another machine, makes the same build: the steps in plain words, the task that runs them, the base images it starts from, how a build of the same source is compared with the vendor's, and the task that writes its software bill of materials and scans it (ADR-129).",
          "type": "object",
          "properties": {
            "description": {
              "$ref": "#/$defs/markdown"
            },
            "task": {
              "description": "The task of this file that builds the artifact from the source, by key of tasks.",
              "type": "string",
              "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
            },
            "baseImages": {
              "description": "Every image the build starts from, each pinned by its digest, since a tag moves.",
              "type": "array",
              "items": {
                "type": "object",
                "properties": {
                  "name": {
                    "description": "The image as the registry names it, with its tag, such as docker.io/library/golang:1.26-bookworm.",
                    "type": "string",
                    "minLength": 1
                  },
                  "digest": {
                    "description": "The image's digest: sha256: and 64 hexadecimal digits.",
                    "type": "string",
                    "pattern": "^sha256:[0-9a-f]{64}$"
                  },
                  "purpose": {
                    "description": "What the image is for: the build, or the runtime the artifact runs on.",
                    "type": "string",
                    "minLength": 1
                  }
                },
                "required": [
                  "name",
                  "digest",
                  "purpose"
                ],
                "patternProperties": {
                  "^x-": {}
                },
                "additionalProperties": false
              },
              "minItems": 1
            },
            "reproducible": {
              "description": "How a build of the same source on another machine is compared with the vendor's: what is fixed (the toolchain, the flags, the timestamp) and what is compared (a checksum, an image digest).",
              "$ref": "#/$defs/markdown"
            },
            "sbom": {
              "description": "The task of this file that writes the software bill of materials of the build and scans it for known vulnerabilities, by key of tasks.",
              "type": "string",
              "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
            }
          },
          "required": [
            "description",
            "task"
          ],
          "patternProperties": {
            "^x-": {}
          },
          "additionalProperties": false
        },
        "method": {
          "description": "How the build is put on the hosts of this deployment: the tool that installs it, such as a compose tool, Quadlet or a Kubernetes client, the files it reads, and the steps in plain words (ADR-129).",
          "type": "object",
          "properties": {
            "tool": {
              "description": "The tool that installs the build, with its version.",
              "type": "string",
              "minLength": 1
            },
            "files": {
              "description": "What the tool reads, such as a compose file, unit files or manifests: a path relative to this implementation file.",
              "type": "string",
              "minLength": 1
            },
            "description": {
              "$ref": "#/$defs/markdown"
            }
          },
          "required": [
            "tool"
          ],
          "patternProperties": {
            "^x-": {}
          },
          "additionalProperties": false
        },
        "infrastructure": {
          "description": "What the hosts of this deployment must provide, one plain sentence each. Required for an environment the customer runs, since the hosts are theirs (ADR-129).",
          "type": "object",
          "properties": {
            "cpu": {
              "description": "Processor cores, per host.",
              "type": "string",
              "minLength": 1
            },
            "memory": {
              "description": "Memory, per host.",
              "type": "string",
              "minLength": 1
            },
            "storage": {
              "description": "Disk, and how it grows.",
              "type": "string",
              "minLength": 1
            },
            "network": {
              "description": "What must reach what: the clients, the hosts, the services called.",
              "type": "string",
              "minLength": 1
            },
            "ports": {
              "description": "The ports each host listens on, and the setting that changes a port when one does.",
              "type": "string",
              "minLength": 1
            },
            "services": {
              "description": "The services the hosts must provide or reach, with their versions: the database engine, a message broker, the systems the design's dependencies name.",
              "type": "string",
              "minLength": 1
            }
          },
          "minProperties": 1,
          "patternProperties": {
            "^x-": {}
          },
          "additionalProperties": false
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        }
      },
      "required": [
        "description"
      ],
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "decision": {
      "type": "object",
      "properties": {
        "title": {
          "type": "string",
          "minLength": 1
        },
        "status": {
          "type": "string",
          "enum": [
            "proposed",
            "accepted",
            "deprecated",
            "superseded"
          ]
        },
        "date": {
          "type": "string",
          "format": "date"
        },
        "context": {
          "$ref": "#/$defs/markdown"
        },
        "decision": {
          "$ref": "#/$defs/markdown"
        },
        "consequences": {
          "$ref": "#/$defs/markdown"
        },
        "supersededBy": {
          "type": "string",
          "pattern": "^ADR-[0-9]{3,}$"
        },
        "satisfies": {
          "$ref": "#/$defs/satisfies"
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        }
      },
      "required": [
        "title",
        "status",
        "date",
        "context",
        "decision",
        "consequences"
      ],
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false,
      "if": {
        "properties": {
          "status": {
            "const": "superseded"
          }
        }
      },
      "then": {
        "required": [
          "supersededBy"
        ]
      }
    },
    "testing": {
      "description": "How this implementation is tested: the framework, how to run the tests, and the suites. Design tests are defined in the design file; a suite here only says how they are run on this stack.",
      "type": "object",
      "properties": {
        "framework": {
          "type": "string",
          "minLength": 1
        },
        "run": {
          "description": "The command that runs every suite.",
          "type": "string",
          "minLength": 1
        },
        "platforms": {
          "description": "Operating systems and architectures the tests run on.",
          "type": "array",
          "items": {
            "type": "string",
            "minLength": 1
          },
          "uniqueItems": true
        },
        "fixtures": {
          "$ref": "#/$defs/markdown"
        },
        "mocks": {
          "description": "What is replaced by a stand-in in tests, and why.",
          "$ref": "#/$defs/markdown"
        },
        "performance": {
          "description": "Performance and load targets.",
          "$ref": "#/$defs/markdown"
        },
        "suites": {
          "type": "object",
          "propertyNames": {
            "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
          },
          "additionalProperties": {
            "$ref": "#/$defs/suite"
          },
          "minProperties": 1
        }
      },
      "required": [
        "framework",
        "run",
        "suites"
      ],
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "suite": {
      "description": "One test suite. It runs design tests (by name, or every test of a subject) or is implementation-only, never neither.",
      "type": "object",
      "properties": {
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "run": {
          "type": "string",
          "minLength": 1
        },
        "level": {
          "description": "unit: one piece of this implementation's code alone; integration: several pieces, or the code with a real database or service; system: the design's system tests run through this implementation; acceptance: the design's acceptance tests. The levels are those of ISO/IEC/IEEE 29119-1. A suite that runs design tests is system or acceptance; an implementation-only suite is unit or integration.",
          "type": "string",
          "enum": [
            "unit",
            "integration",
            "system",
            "acceptance"
          ]
        },
        "designTests": {
          "description": "Names of design tests this suite runs.",
          "type": "array",
          "items": {
            "type": "string",
            "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
          },
          "minItems": 1,
          "uniqueItems": true
        },
        "designTestsOf": {
          "description": "Subjects whose design tests this suite runs, every one of them, such as {command: validate}.",
          "type": "array",
          "items": {
            "type": "object",
            "properties": {
              "operation": {
                "type": "string"
              },
              "command": {
                "type": "string"
              },
              "page": {
                "type": "string"
              }
            },
            "minProperties": 1,
            "maxProperties": 1,
            "additionalProperties": false
          },
          "minItems": 1
        },
        "implementationOnly": {
          "description": "The suite tests this implementation's own code and runs no design test.",
          "type": "boolean",
          "const": true
        },
        "ci": {
          "description": "The suite runs in CI on every change.",
          "type": "boolean"
        },
        "why": {
          "$ref": "#/$defs/why"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        },
        "origin": {
          "$ref": "#/$defs/origin"
        },
        "decidedIn": {
          "$ref": "#/$defs/decidedIn"
        }
      },
      "required": [
        "description",
        "run",
        "level"
      ],
      "oneOf": [
        {
          "required": [
            "designTests"
          ]
        },
        {
          "required": [
            "designTestsOf"
          ]
        },
        {
          "required": [
            "implementationOnly"
          ]
        }
      ],
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false,
      "allOf": [
        {
          "if": {
            "required": [
              "implementationOnly"
            ]
          },
          "then": {
            "properties": {
              "level": {
                "enum": [
                  "unit",
                  "integration"
                ]
              }
            }
          },
          "else": {
            "properties": {
              "level": {
                "enum": [
                  "system",
                  "acceptance"
                ]
              }
            }
          }
        }
      ]
    },
    "idiomUse": {
      "type": "object",
      "properties": {
        "exclude": {
          "description": "true: the idiom does not apply to this file; why says what the project does instead.",
          "const": true
        },
        "override": {
          "description": "The override file, relative to this file, in its idioms folder.",
          "type": "string",
          "pattern": "^idioms/[a-z][a-z0-9]*(-[a-z0-9]+)*\\.specarch-idiom\\.yaml$"
        },
        "why": {
          "$ref": "#/$defs/why"
        }
      },
      "oneOf": [
        {
          "required": [
            "exclude"
          ]
        },
        {
          "required": [
            "override"
          ]
        }
      ],
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    }
  }
}
"""#

let recordSchemaJSON = #"""
{
  "$schema": "https://json-schema.org/draft/2020-12/schema",
  "$id": "https://raw.githubusercontent.com/SpecArch/specarch/main/schema/specarch-record-1.0.schema.json",
  "title": "SpecArch record, 1.0",
  "description": "A record is a fact about one event in the life of a system: a change request, a defect, a release, an incident in production, a commissioning run, an approval, an idea, a communication with a stakeholder, a session (a meeting or a call with its attendance), a test session, a deploy, a test run or a work package. Records live in records/ beside the specification's folder, one file per record, in a folder per kind; they point into the specification, and the specification points back only where a decision cites a communication record. A record names people only by role, except the person label a communication record may carry and the person or team a work package is assigned to, which the documents for everyone leave out. Every object rejects unknown keys; keys starting with 'x-' are allowed everywhere as extensions.",
  "type": "object",
  "properties": {
    "specarchRecord": {
      "description": "The record format version this file is written against, in three parts, major.minor.patch: 1.0.0, or a later 1.0 patch, which is read as 1.0. A file on 0.1, the format before 1.0.0 and the same in shape, is checked against specarch-record-0.1.schema.json and read beside 1.0; specarch upgrade moves it to 1.0.0.",
      "type": "string",
      "pattern": "^1\\.0\\.(0|[1-9][0-9]*)$"
    },
    "kind": {
      "description": "What the record is; it decides the folder it lives in and the keys it holds.",
      "type": "string",
      "enum": [
        "change",
        "defect",
        "release",
        "incident",
        "commissioning",
        "approval",
        "idea",
        "communication",
        "session",
        "test-session",
        "deploy",
        "test-run",
        "work-package",
        "cycle",
        "gate-signoff"
      ]
    }
  },
  "required": [
    "specarchRecord",
    "kind"
  ],
  "allOf": [
    {
      "if": {
        "properties": {
          "kind": {
            "const": "change"
          }
        },
        "required": [
          "kind"
        ]
      },
      "then": {
        "$ref": "#/$defs/change"
      }
    },
    {
      "if": {
        "properties": {
          "kind": {
            "const": "defect"
          }
        },
        "required": [
          "kind"
        ]
      },
      "then": {
        "$ref": "#/$defs/defect"
      }
    },
    {
      "if": {
        "properties": {
          "kind": {
            "const": "release"
          }
        },
        "required": [
          "kind"
        ]
      },
      "then": {
        "$ref": "#/$defs/release"
      }
    },
    {
      "if": {
        "properties": {
          "kind": {
            "const": "incident"
          }
        },
        "required": [
          "kind"
        ]
      },
      "then": {
        "$ref": "#/$defs/incident"
      }
    },
    {
      "if": {
        "properties": {
          "kind": {
            "const": "commissioning"
          }
        },
        "required": [
          "kind"
        ]
      },
      "then": {
        "$ref": "#/$defs/commissioning"
      }
    },
    {
      "if": {
        "properties": {
          "kind": {
            "const": "approval"
          }
        },
        "required": [
          "kind"
        ]
      },
      "then": {
        "$ref": "#/$defs/approval"
      }
    },
    {
      "if": {
        "properties": {
          "kind": {
            "const": "idea"
          }
        },
        "required": [
          "kind"
        ]
      },
      "then": {
        "$ref": "#/$defs/idea"
      }
    },
    {
      "if": {
        "properties": {
          "kind": {
            "const": "communication"
          }
        },
        "required": [
          "kind"
        ]
      },
      "then": {
        "$ref": "#/$defs/communication"
      }
    },
    {
      "if": {
        "properties": {
          "kind": {
            "const": "session"
          }
        },
        "required": [
          "kind"
        ]
      },
      "then": {
        "$ref": "#/$defs/session"
      }
    },
    {
      "if": {
        "properties": {
          "kind": {
            "const": "test-session"
          }
        },
        "required": [
          "kind"
        ]
      },
      "then": {
        "$ref": "#/$defs/test-session"
      }
    },
    {
      "if": {
        "properties": {
          "kind": {
            "const": "deploy"
          }
        },
        "required": [
          "kind"
        ]
      },
      "then": {
        "$ref": "#/$defs/deploy"
      }
    },
    {
      "if": {
        "properties": {
          "kind": {
            "const": "test-run"
          }
        },
        "required": [
          "kind"
        ]
      },
      "then": {
        "$ref": "#/$defs/test-run"
      }
    },
    {
      "if": {
        "properties": {
          "kind": {
            "const": "work-package"
          }
        },
        "required": [
          "kind"
        ]
      },
      "then": {
        "$ref": "#/$defs/work-package"
      }
    },
    {
      "if": {
        "properties": {
          "kind": {
            "const": "cycle"
          }
        },
        "required": [
          "kind"
        ]
      },
      "then": {
        "$ref": "#/$defs/cycle"
      }
    },
    {
      "if": {
        "properties": {
          "kind": {
            "const": "gate-signoff"
          }
        },
        "required": [
          "kind"
        ]
      },
      "then": {
        "$ref": "#/$defs/gate-signoff"
      }
    }
  ],
  "$defs": {
    "role": {
      "description": "A role: the key of a stakeholder of the specification, never a person's name.",
      "type": "string",
      "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
    },
    "name": {
      "description": "The kebab-case name of an element of the specification, such as a test, an environment, a monitor or a check.",
      "type": "string",
      "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
    },
    "date": {
      "description": "A date, quoted, as YYYY-MM-DD.",
      "type": "string",
      "format": "date"
    },
    "version": {
      "description": "A Semantic Versioning 2.0.0 version, such as 1.4.0.",
      "type": "string",
      "pattern": "^[0-9]+\\.[0-9]+\\.[0-9]+(-[0-9A-Za-z.-]+)?$"
    },
    "recordId": {
      "description": "The ID of a change request, defect, incident, idea, communication, session, test session, deploy, work package, cycle or gate sign-off: an upper-case prefix, a dash and a number or name, such as CR-12, DEF-7, INC-3, IDEA-4, COM-9, SES-2, TS-1, DEP-5, WP-3, CY-1 or GS-1. It is the record's file name, or an ID in a tracker declared under the specification's sources.",
      "type": "string",
      "pattern": "^[A-Z][A-Z0-9]{1,15}-[A-Za-z0-9._]+$"
    },
    "reference": {
      "description": "A reference into the specification: a requirement ID such as LIB-5, or a #/ pointer into the merged specification such as #/entities/Loan, #/tests/borrow-limit or #/environments/production.",
      "type": "string",
      "pattern": "^([A-Z][A-Z0-9]{1,15}-[A-Za-z0-9._]+|#/.+)$"
    },
    "references": {
      "description": "References into the specification.",
      "type": "array",
      "items": {
        "$ref": "#/$defs/reference"
      },
      "minItems": 1,
      "uniqueItems": true
    },
    "run": {
      "description": "A commissioning run, by the name of its record: its date and environment, such as 2026-10-07-production.",
      "type": "string",
      "pattern": "^[0-9]{4}-[0-9]{2}-[0-9]{2}-[a-z][a-z0-9]*(-[a-z0-9]+)*$"
    },
    "change": {
      "description": "A change request (ISO/IEC/IEEE 12207:2017, 6.4.13; ISO/IEC/IEEE 14764:2022): a request for the system to be different. Kept in records/changes/, named by its ID.",
      "type": "object",
      "properties": {
        "specarchRecord": {},
        "kind": {},
        "id": {
          "$ref": "#/$defs/recordId"
        },
        "title": {
          "description": "One line saying what is asked for.",
          "type": "string",
          "minLength": 1
        },
        "raisedBy": {
          "$ref": "#/$defs/role"
        },
        "raised": {
          "$ref": "#/$defs/date"
        },
        "phase": {
          "description": "Where it was raised: during development, at the user acceptance test on a build that is not released (acceptance), or in production.",
          "type": "string",
          "enum": [
            "development",
            "acceptance",
            "production"
          ]
        },
        "against": {
          "$ref": "#/$defs/buildOfChange"
        },
        "seenAt": {
          "description": "Where the tester saw it: the pointers copied from the trace of the build, before anyone has analysed what changes. Checked to resolve while the record is open.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/reference"
          },
          "minItems": 1,
          "uniqueItems": true
        },
        "observed": {
          "description": "What the tester saw, in their words; no customer data.",
          "type": "string",
          "minLength": 1
        },
        "expected": {
          "description": "What the tester expected, in their words.",
          "type": "string",
          "minLength": 1
        },
        "type": {
          "description": "The maintenance type of ISO/IEC/IEEE 14764:2022 other than corrective, which is a defect: additive (a new capability), perfective (a better one), adaptive (a new environment) or preventive (a problem headed off).",
          "type": "string",
          "enum": [
            "additive",
            "perfective",
            "adaptive",
            "preventive"
          ]
        },
        "urgency": {
          "description": "The change type of ITIL 4 change enablement, which sets how much assessment it gets before approval: standard (pre-approved and low risk), normal or emergency.",
          "type": "string",
          "enum": [
            "standard",
            "normal",
            "emergency"
          ]
        },
        "reason": {
          "description": "Why it is asked for, in plain words.",
          "type": "string",
          "minLength": 1
        },
        "cause": {
          "description": "Why the result was not what was wanted, written when the change is analysed. omitted: the specification left it out; nobody wrote it and nobody was asked about it. wrong: the specification said it, and it was not what was meant. changed: the specification said what was meant, and the need changed after it was written. unheard: the stakeholder who uses it was absent or never asked when the requirement was taken; pick it when the unheard warning, a session they missed or a communication record shows they were not heard. omitted, wrong and unheard measure the requirements work; changed is normal change.",
          "type": "string",
          "enum": [
            "omitted",
            "wrong",
            "changed",
            "unheard"
          ]
        },
        "questions": {
          "description": "The open questions the analysis wrote, by ID. Text, as a decision's answers are, since an answered question leaves the specification; checked to be questions of the specification while the change is proposed or analysed.",
          "type": "array",
          "items": {
            "type": "string",
            "pattern": "^[A-Z][A-Z0-9]{0,15}-[A-Za-z0-9._]+$"
          },
          "minItems": 1,
          "uniqueItems": true
        },
        "affects": {
          "description": "What it changes in the specification, written when it is analysed.",
          "type": "object",
          "properties": {
            "adds": {
              "description": "What it adds: requirement IDs or #/ pointers that resolve once it is implemented.",
              "type": "array",
              "items": {
                "$ref": "#/$defs/reference"
              },
              "minItems": 1,
              "uniqueItems": true
            },
            "changes": {
              "description": "What it changes: requirement IDs or #/ pointers that resolve before and after.",
              "type": "array",
              "items": {
                "$ref": "#/$defs/reference"
              },
              "minItems": 1,
              "uniqueItems": true
            },
            "removes": {
              "description": "What it removes: requirement IDs or #/ pointers that no longer resolve once it is implemented; a removed requirement may instead stay with status retired.",
              "type": "array",
              "items": {
                "$ref": "#/$defs/reference"
              },
              "minItems": 1,
              "uniqueItems": true
            }
          },
          "required": [],
          "minProperties": 1,
          "patternProperties": {
            "^x-": {}
          },
          "additionalProperties": false
        },
        "impact": {
          "description": "The version step it needs under Semantic Versioning 2.0.0: major when a client written for the previous version breaks, minor when the public interface only grows, patch when it does not change.",
          "type": "string",
          "enum": [
            "major",
            "minor",
            "patch"
          ]
        },
        "effort": {
          "$ref": "#/$defs/effort",
          "description": "The work that the change asks for. In a waterfall project, a value that breaks its shape is warned of (change_request_check, ADR-259); in another project it is an error."
        },
        "decision": {
          "description": "The decision on the request. In a waterfall project, a value that breaks its shape, or an approved request with no decision, is warned of (change_request_check, ADR-259); in another project it is an error.",
          "type": "object",
          "properties": {
            "by": {
              "$ref": "#/$defs/role"
            },
            "date": {
              "$ref": "#/$defs/date"
            },
            "outcome": {
              "description": "Approved or rejected.",
              "type": "string",
              "enum": [
                "approved",
                "rejected"
              ]
            },
            "why": {
              "description": "Why it was decided so.",
              "type": "string",
              "minLength": 1
            }
          },
          "required": [
            "by",
            "date",
            "outcome",
            "why"
          ],
          "patternProperties": {
            "^x-": {}
          },
          "additionalProperties": false
        },
        "release": {
          "$ref": "#/$defs/version"
        },
        "status": {
          "description": "Where it stands: proposed, analysed (affects and impact written), approved or rejected, implemented (the specification and the code carry it), released, or withdrawn by the requester.",
          "type": "string",
          "enum": [
            "proposed",
            "analysed",
            "approved",
            "rejected",
            "implemented",
            "released",
            "withdrawn"
          ]
        },
        "risk": {
          "description": "The risk of the change, as the team judges it: low, medium or high in usual use. A waterfall project states it before the client decides; the value is not checked against a list. A value that is not text is warned of (change_request_check).",
          "type": "string",
          "minLength": 1
        },
        "scheduleImpactDays": {
          "description": "The days that the change adds to the schedule, a number that is zero or more. Another value is warned of (change_request_check).",
          "type": "number",
          "minimum": 0
        },
        "waitsFor": {
          "description": "The gate of a waterfall project that must be signed off before the change is done, a gate name (ADR-260). It belongs to a waterfall project; a scrum project with it is warned of (mode_bleed). A value that is not text is warned of (change_request_check).",
          "$ref": "#/$defs/gate"
        },
        "lockedFiles": {
          "description": "The files locked by a gate sign-off that the change changes, each a path relative to the specification's folder. An approved change request covers a change to these files after the sign-off, so the scope lock does not warn of them (scope_lock, ADR-260). It belongs to a waterfall project. A value that is not such a list is warned of (change_request_check) and covers no file.",
          "type": "array",
          "items": {
            "type": "string",
            "minLength": 1
          },
          "minItems": 1,
          "uniqueItems": true
        }
      },
      "required": [
        "specarchRecord",
        "kind",
        "id",
        "title",
        "raisedBy",
        "raised",
        "phase",
        "type",
        "urgency",
        "reason",
        "status"
      ],
      "allOf": [
        {
          "if": {
            "properties": {
              "phase": {
                "const": "acceptance"
              }
            },
            "required": [
              "phase"
            ]
          },
          "then": {
            "required": [
              "against",
              "observed",
              "expected"
            ]
          }
        },
        {
          "if": {
            "properties": {
              "status": {
                "enum": [
                  "analysed",
                  "approved",
                  "rejected",
                  "implemented",
                  "released"
                ]
              }
            },
            "required": [
              "status"
            ]
          },
          "then": {
            "required": [
              "affects",
              "impact"
            ]
          }
        },
        {
          "if": {
            "properties": {
              "status": {
                "enum": [
                  "analysed",
                  "approved",
                  "rejected",
                  "implemented",
                  "released"
                ]
              }
            },
            "required": [
              "status"
            ]
          },
          "then": {
            "required": [
              "cause"
            ]
          }
        },
        {
          "if": {
            "properties": {
              "status": {
                "const": "released"
              }
            },
            "required": [
              "status"
            ]
          },
          "then": {
            "required": [
              "release"
            ]
          }
        }
      ],
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "defect": {
      "description": "A defect: the system not doing what its specification says, the corrective maintenance of ISO/IEC/IEEE 14764:2022. Kept in records/defects/, named by its ID.",
      "type": "object",
      "properties": {
        "specarchRecord": {},
        "kind": {},
        "id": {
          "$ref": "#/$defs/recordId"
        },
        "title": {
          "description": "One line saying what goes wrong.",
          "type": "string",
          "minLength": 1
        },
        "reportedBy": {
          "$ref": "#/$defs/role"
        },
        "reported": {
          "$ref": "#/$defs/date"
        },
        "phase": {
          "description": "Where it was found: during development, at the user acceptance test on a build that is not released (acceptance), or in production.",
          "type": "string",
          "enum": [
            "development",
            "acceptance",
            "production"
          ]
        },
        "environment": {
          "$ref": "#/$defs/name"
        },
        "against": {
          "$ref": "#/$defs/buildOfDefect"
        },
        "seenAt": {
          "description": "Where the tester saw it: the pointers copied from the trace of the build, before anyone has analysed what changes. Checked to resolve while the record is open.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/reference"
          },
          "minItems": 1,
          "uniqueItems": true
        },
        "observed": {
          "description": "What the tester saw, in their words; no customer data.",
          "type": "string",
          "minLength": 1
        },
        "expected": {
          "description": "What the tester expected, in their words.",
          "type": "string",
          "minLength": 1
        },
        "severity": {
          "description": "How badly it stops the system from meeting its requirements.",
          "type": "string",
          "enum": [
            "critical",
            "major",
            "minor",
            "cosmetic"
          ]
        },
        "violates": {
          "description": "The requirement IDs, or #/ pointers to the design elements, it breaks.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/reference"
          },
          "minItems": 1,
          "uniqueItems": true
        },
        "test": {
          "$ref": "#/$defs/name"
        },
        "incidents": {
          "description": "The incidents it caused, by ID.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/recordId"
          },
          "minItems": 1,
          "uniqueItems": true
        },
        "duplicateOf": {
          "$ref": "#/$defs/recordId"
        },
        "change": {
          "$ref": "#/$defs/recordId"
        },
        "release": {
          "$ref": "#/$defs/version"
        },
        "status": {
          "description": "Where it stands: reported; confirmed, not-a-defect or duplicate after triage against the specification; fixed (the fix is merged and the test passes); released.",
          "type": "string",
          "enum": [
            "reported",
            "confirmed",
            "not-a-defect",
            "duplicate",
            "fixed",
            "released"
          ]
        }
      },
      "required": [
        "specarchRecord",
        "kind",
        "id",
        "title",
        "reportedBy",
        "reported",
        "phase",
        "severity",
        "violates",
        "status"
      ],
      "allOf": [
        {
          "if": {
            "properties": {
              "status": {
                "const": "released"
              }
            },
            "required": [
              "status"
            ]
          },
          "then": {
            "required": [
              "release"
            ]
          }
        },
        {
          "if": {
            "properties": {
              "phase": {
                "enum": [
                  "acceptance",
                  "production"
                ]
              }
            },
            "required": [
              "phase"
            ]
          },
          "then": {
            "required": [
              "environment"
            ]
          }
        },
        {
          "if": {
            "properties": {
              "phase": {
                "const": "acceptance"
              }
            },
            "required": [
              "phase"
            ]
          },
          "then": {
            "required": [
              "against",
              "observed",
              "expected"
            ]
          }
        }
      ],
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "release": {
      "description": "A release of the system: one version, what it includes and what accepted it. Kept in records/releases/, named by its version.",
      "type": "object",
      "properties": {
        "specarchRecord": {},
        "kind": {},
        "version": {
          "$ref": "#/$defs/version"
        },
        "status": {
          "description": "Planned while it is being built, released once it ships, withdrawn if it is pulled.",
          "type": "string",
          "enum": [
            "planned",
            "released",
            "withdrawn"
          ]
        },
        "date": {
          "$ref": "#/$defs/date"
        },
        "includes": {
          "description": "The change requests and defects it carries, by ID.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/recordId"
          },
          "minItems": 1,
          "uniqueItems": true
        },
        "specificationVersion": {
          "$ref": "#/$defs/version"
        },
        "implementations": {
          "description": "The version of each implementation file at release, keyed by stack.",
          "type": "object",
          "propertyNames": {
            "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
          },
          "additionalProperties": {
            "$ref": "#/$defs/version"
          },
          "minProperties": 1
        },
        "commissioning": {
          "description": "The commissioning runs that accepted it, by record name.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/run"
          },
          "minItems": 1,
          "uniqueItems": true
        },
        "commit": {
          "description": "The commit the release was built from.",
          "type": "string",
          "minLength": 1
        }
      },
      "required": [
        "specarchRecord",
        "kind",
        "version",
        "status"
      ],
      "allOf": [
        {
          "if": {
            "properties": {
              "status": {
                "const": "released"
              }
            },
            "required": [
              "status"
            ]
          },
          "then": {
            "required": [
              "date"
            ]
          }
        }
      ],
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "incident": {
      "description": "An incident in production (ISO/IEC/IEEE 12207:2017, 6.4.12): the live system misbehaving. Kept in records/incidents/, named by its ID.",
      "type": "object",
      "properties": {
        "specarchRecord": {},
        "kind": {},
        "id": {
          "$ref": "#/$defs/recordId"
        },
        "detected": {
          "$ref": "#/$defs/date"
        },
        "environment": {
          "$ref": "#/$defs/name"
        },
        "monitor": {
          "$ref": "#/$defs/name"
        },
        "reportedBy": {
          "$ref": "#/$defs/role"
        },
        "summary": {
          "description": "What happened, in plain words.",
          "type": "string",
          "minLength": 1
        },
        "impact": {
          "description": "What it did to the people who use the system.",
          "type": "string",
          "minLength": 1
        },
        "status": {
          "description": "Open while it lasts, resolved once the system is back to what the specification says.",
          "type": "string",
          "enum": [
            "open",
            "resolved"
          ]
        },
        "defects": {
          "description": "The defects that follow from it, by ID.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/recordId"
          },
          "minItems": 1,
          "uniqueItems": true
        },
        "changes": {
          "description": "The change requests that follow from it, by ID.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/recordId"
          },
          "minItems": 1,
          "uniqueItems": true
        },
        "noChange": {
          "description": "For a resolved incident that leads to no defect and no change, why.",
          "type": "string",
          "minLength": 1
        },
        "rollbackUsed": {
          "description": "Whether the deployment stage's rollback was used.",
          "type": "boolean"
        }
      },
      "required": [
        "specarchRecord",
        "kind",
        "id",
        "detected",
        "environment",
        "summary",
        "impact",
        "status"
      ],
      "if": {
        "not": {
          "required": [
            "monitor"
          ]
        }
      },
      "then": {
        "required": [
          "reportedBy"
        ]
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "commissioning": {
      "description": "One commissioning run: the checks of the commissioning stage run on the installed system. Kept in records/commissioning/, named by its date and environment.",
      "type": "object",
      "properties": {
        "specarchRecord": {},
        "kind": {},
        "environment": {
          "$ref": "#/$defs/name"
        },
        "date": {
          "$ref": "#/$defs/date"
        },
        "version": {
          "$ref": "#/$defs/version"
        },
        "build": {
          "description": "The build that was installed, such as an image tag or a commit.",
          "type": "string",
          "minLength": 1
        },
        "operator": {
          "$ref": "#/$defs/role"
        },
        "results": {
          "description": "The result of each check, keyed by check name.",
          "type": "object",
          "propertyNames": {
            "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
          },
          "minProperties": 1,
          "additionalProperties": {
            "description": "The result of one check.",
            "type": "object",
            "properties": {
              "result": {
                "description": "Whether the check passed.",
                "type": "string",
                "enum": [
                  "pass",
                  "fail",
                  "skipped"
                ]
              },
              "note": {
                "description": "What was seen, or why it was skipped.",
                "type": "string",
                "minLength": 1
              }
            },
            "required": [
              "result"
            ],
            "patternProperties": {
              "^x-": {}
            },
            "additionalProperties": false
          }
        },
        "signoff": {
          "description": "Who signed the run off, and when.",
          "type": "object",
          "properties": {
            "by": {
              "$ref": "#/$defs/role"
            },
            "date": {
              "$ref": "#/$defs/date"
            }
          },
          "required": [
            "by",
            "date"
          ],
          "patternProperties": {
            "^x-": {}
          },
          "additionalProperties": false
        }
      },
      "required": [
        "specarchRecord",
        "kind",
        "environment",
        "date",
        "version",
        "operator",
        "results"
      ],
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "approval": {
      "description": "An approval for code generation, written by specarch approve. Kept in records/approvals/, named by its version.",
      "type": "object",
      "properties": {
        "specarchRecord": {},
        "kind": {},
        "version": {
          "$ref": "#/$defs/version"
        },
        "approvedBy": {
          "$ref": "#/$defs/role"
        },
        "date": {
          "$ref": "#/$defs/date"
        },
        "documents": {
          "description": "The documents the stakeholder read, by target name.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/name"
          },
          "minItems": 1,
          "uniqueItems": true
        },
        "digest": {
          "description": "The SHA-256 of every .yaml file of the specification when it was approved.",
          "type": "string",
          "pattern": "^sha256:[0-9a-f]{64}$"
        },
        "session": {
          "description": "The session, test session or communication record in which the approving role read the documents, by ID; validate checks that the record exists and lists that role as present, or as from or to of a communication.",
          "$ref": "#/$defs/recordId"
        },
        "commit": {
          "description": "The commit the specification's folder was at when it was approved, written when every file under it was committed to a git repository; diff between it and the working tree shows an approver only what changed since.",
          "type": "string",
          "minLength": 1
        }
      },
      "required": [
        "specarchRecord",
        "kind",
        "version",
        "approvedBy",
        "date",
        "documents",
        "digest"
      ],
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "citation": {
      "description": "One citation: which source, where in it, and what it says here, as an element of the specification cites one.",
      "type": "object",
      "properties": {
        "source": {
          "description": "The key of a source declared under 'sources' in specarch.yaml.",
          "type": "string",
          "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
        },
        "clause": {
          "description": "The clause, section, page or question cited, as the source numbers it, such as '5.2.5' or 'Annex A'.",
          "type": "string",
          "minLength": 1
        },
        "says": {
          "description": "What the source says that applies here, in plain words.",
          "type": "string",
          "minLength": 1
        }
      },
      "required": [
        "source",
        "says"
      ],
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "idea": {
      "description": "An idea: one proposal for the specification, taken in from a conversation, a table, an example, a document, code, a recording or a review before the specification says it, with the element it is about and the text it proposes. A person sets its status; a model or an importer only proposes. An idea comes before the specification says anything; a change request asks for an approved specification to be different. Kept in records/ideas/, named by its ID.",
      "type": "object",
      "properties": {
        "specarchRecord": {},
        "kind": {},
        "id": {
          "$ref": "#/$defs/recordId"
        },
        "statement": {
          "description": "One line saying what is proposed.",
          "type": "string",
          "minLength": 1
        },
        "raised": {
          "$ref": "#/$defs/date"
        },
        "raisedBy": {
          "$ref": "#/$defs/role"
        },
        "inputMode": {
          "description": "How it came in: chat (a conversation about the specification), table (a row of a decision table or a spreadsheet), example (a worked example), document (a passage of a document), code (read from code or a database), voice (a transcribed recording), review (a review comment) or walkthrough (a guided walkthrough, a step-by-step interview over the specification).",
          "type": "string",
          "enum": [
            "chat",
            "table",
            "example",
            "document",
            "code",
            "voice",
            "review",
            "walkthrough"
          ]
        },
        "cites": {
          "description": "The declared sources it comes from, one citation each.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/citation"
          },
          "minItems": 1
        },
        "location": {
          "description": "Where in what it came from, when that is no declared source: a conversation's file and turn, a table's row, a review comment's file and line.",
          "type": "string",
          "minLength": 1
        },
        "about": {
          "description": "The element it is about: a requirement ID or a #/ pointer. For an element the specification does not have yet, the pointer names where it would go, #/<section>/<name>, such as #/algorithms/reservationFee. Checked while the idea is open; an accepted or rejected idea keeps the pointer it had when it was decided.",
          "$ref": "#/$defs/reference"
        },
        "text": {
          "description": "The text it proposes for the specification at about, as YAML; none for an idea that is a statement only.",
          "type": "string",
          "minLength": 1
        },
        "status": {
          "description": "Where it stands, set by a person: proposed (taken in), discussed (talked over, not decided), accepted (its text taken into the specification), rejected (nothing taken in, kept with the reason) or question (turned into an open question that a stakeholder decides).",
          "type": "string",
          "enum": [
            "proposed",
            "discussed",
            "accepted",
            "rejected",
            "question"
          ]
        },
        "decision": {
          "description": "The decision on the idea, by a person: accepted or rejected, and why.",
          "type": "object",
          "properties": {
            "by": {
              "$ref": "#/$defs/role"
            },
            "date": {
              "$ref": "#/$defs/date"
            },
            "outcome": {
              "description": "Accepted or rejected.",
              "type": "string",
              "enum": [
                "accepted",
                "rejected"
              ]
            },
            "why": {
              "description": "Why it was decided so; for a rejected idea, the reason it was not taken in.",
              "type": "string",
              "minLength": 1
            }
          },
          "required": [
            "by",
            "date",
            "outcome",
            "why"
          ],
          "patternProperties": {
            "^x-": {}
          },
          "additionalProperties": false
        },
        "became": {
          "description": "What it turned into, each by its ID: the decision record that took it in, the open question it became, a change request or a defect.",
          "type": "object",
          "properties": {
            "decision": {
              "description": "The ID of a decision of the specification, such as ADR-012.",
              "type": "string",
              "pattern": "^ADR-[0-9]{3,}$"
            },
            "question": {
              "description": "The ID of a question of the specification, open or answered by a decision, such as Q-12.",
              "type": "string",
              "pattern": "^[A-Z][A-Z0-9]{0,15}-[A-Za-z0-9._]+$"
            },
            "change": {
              "$ref": "#/$defs/recordId"
            },
            "defect": {
              "$ref": "#/$defs/recordId"
            }
          },
          "minProperties": 1,
          "patternProperties": {
            "^x-": {}
          },
          "additionalProperties": false
        }
      },
      "required": [
        "specarchRecord",
        "kind",
        "id",
        "statement",
        "raised",
        "inputMode",
        "status"
      ],
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "instant": {
      "description": "An instant, quoted, as RFC 3339 writes it with its offset: \"2026-10-31T10:15:00+07:00\". The offset is the one the clock showed where the event happened; the specification's timeZone is not applied to it.",
      "type": "string",
      "format": "date-time"
    },
    "words": {
      "description": "What was said: the text, and whether it is the words as given (verbatim) or a summary in the recorder's words.",
      "type": "object",
      "properties": {
        "form": {
          "description": "verbatim when the text is the words as they were said or written; summary when it is the recorder's summary of them.",
          "type": "string",
          "enum": [
            "verbatim",
            "summary"
          ]
        },
        "text": {
          "description": "The words, or the summary.",
          "type": "string",
          "minLength": 1
        }
      },
      "required": [
        "form",
        "text"
      ],
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "evidence": {
      "description": "The files that show the event happened as recorded: a chat export, an email, minutes, a recording, a screenshot. Each by its path under records/, its media type and its SHA-256, so that a file edited later no longer matches. A record with none was recorded from memory or from a conversation that left no file, and the documents say so.",
      "type": "array",
      "items": {
        "type": "object",
        "properties": {
          "path": {
            "description": "The file's path under records/, with slashes, such as evidence/COM-12-chat.txt.",
            "type": "string",
            "minLength": 1,
            "pattern": "^[^/].*$"
          },
          "mediaType": {
            "description": "The file's media type, such as text/plain, image/png or application/pdf.",
            "type": "string",
            "pattern": "^[a-z0-9][a-z0-9!#$&^_.+-]*/[a-z0-9][a-z0-9!#$&^_.+-]*$"
          },
          "sha256": {
            "description": "The SHA-256 of the file's bytes, as sha256: and 64 hexadecimal digits.",
            "type": "string",
            "pattern": "^sha256:[0-9a-f]{64}$"
          }
        },
        "required": [
          "path",
          "mediaType",
          "sha256"
        ],
        "patternProperties": {
          "^x-": {}
        },
        "additionalProperties": false
      },
      "minItems": 1
    },
    "links": {
      "description": "What the event touches in the specification and in the other records, each list by ID or pointer; at least one list.",
      "type": "object",
      "properties": {
        "questions": {
          "description": "The questions it is about, open or already answered by a decision, by ID.",
          "type": "array",
          "items": {
            "type": "string",
            "pattern": "^[A-Z][A-Z0-9]{0,15}-[A-Za-z0-9._]+$"
          },
          "minItems": 1,
          "uniqueItems": true
        },
        "decisions": {
          "description": "The decisions it is about, by ID.",
          "type": "array",
          "items": {
            "type": "string",
            "pattern": "^ADR-[0-9]{3,}$"
          },
          "minItems": 1,
          "uniqueItems": true
        },
        "elements": {
          "$ref": "#/$defs/references"
        },
        "changes": {
          "description": "The change requests it is about, by ID.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/recordId"
          },
          "minItems": 1,
          "uniqueItems": true
        },
        "defects": {
          "description": "The defects it is about, by ID.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/recordId"
          },
          "minItems": 1,
          "uniqueItems": true
        },
        "ideas": {
          "description": "The ideas it is about, by ID.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/recordId"
          },
          "minItems": 1,
          "uniqueItems": true
        }
      },
      "minProperties": 1,
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "channel": {
      "description": "How the people met: a meeting, a chat, an email, a call or a document passed.",
      "type": "string",
      "enum": [
        "meeting",
        "chat",
        "email",
        "call",
        "document"
      ]
    },
    "communication": {
      "description": "One communication with a stakeholder: something said or written by one side to the other, in a meeting, a chat, an email, a call or a document. Kept in records/communications/, named by its ID; specarch log writes one from what the analyst reports in chat.",
      "type": "object",
      "properties": {
        "specarchRecord": {},
        "kind": {},
        "id": {
          "$ref": "#/$defs/recordId"
        },
        "direction": {
          "description": "in when the stakeholder said it to the project, out when the project said it to the stakeholder.",
          "type": "string",
          "enum": [
            "in",
            "out"
          ]
        },
        "from": {
          "description": "Who said it, by role.",
          "$ref": "#/$defs/role"
        },
        "to": {
          "description": "Who it was said to, by role.",
          "$ref": "#/$defs/role"
        },
        "person": {
          "description": "A label for the person on the stakeholder's side, when the role alone does not say who, such as the morning-shift lead; never a name a document for everyone may show, since those documents leave it out.",
          "type": "string",
          "minLength": 1
        },
        "at": {
          "$ref": "#/$defs/instant"
        },
        "channel": {
          "$ref": "#/$defs/channel"
        },
        "type": {
          "description": "What it is: an answer to a question of the specification (answer), a question the stakeholder asked (question), a request for the system to be different (request), information given by either side (information), or an objection to what was shown or proposed (objection).",
          "type": "string",
          "enum": [
            "answer",
            "question",
            "request",
            "information",
            "objection"
          ]
        },
        "words": {
          "$ref": "#/$defs/words"
        },
        "reply": {
          "description": "What the other side said back, when one record holds both: the reply to a question the stakeholder asked.",
          "$ref": "#/$defs/words"
        },
        "recordedBy": {
          "description": "The role that wrote the record down, such as the analyst who reported the conversation.",
          "$ref": "#/$defs/role"
        },
        "session": {
          "description": "The session or test session it was said in, by ID.",
          "$ref": "#/$defs/recordId"
        },
        "source": {
          "description": "The declared source of the specification it belongs to, by key: the interview it was part of.",
          "type": "string",
          "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
        },
        "evidence": {
          "$ref": "#/$defs/evidence"
        },
        "links": {
          "$ref": "#/$defs/links"
        }
      },
      "required": [
        "specarchRecord",
        "kind",
        "id",
        "direction",
        "from",
        "to",
        "at",
        "channel",
        "type",
        "words",
        "recordedBy"
      ],
      "allOf": [
        {
          "if": {
            "properties": {
              "type": {
                "const": "answer"
              }
            },
            "required": [
              "type"
            ]
          },
          "then": {
            "required": [
              "links"
            ],
            "properties": {
              "links": {
                "description": "An answer links the question it answers under questions, or the change request it settles under changes (ADR-221); the validator checks that one of them is there."
              }
            }
          }
        }
      ],
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "session": {
      "description": "One session with stakeholders: a meeting, a call or a workshop, with who was invited and who came, by role. The things said in it are communication records that name it under session. Kept in records/sessions/, named by its ID.",
      "type": "object",
      "properties": {
        "specarchRecord": {},
        "kind": {},
        "id": {
          "$ref": "#/$defs/recordId"
        },
        "title": {
          "description": "One line saying what the session was about.",
          "type": "string",
          "minLength": 1
        },
        "channel": {
          "$ref": "#/$defs/channel"
        },
        "start": {
          "$ref": "#/$defs/instant"
        },
        "end": {
          "$ref": "#/$defs/instant"
        },
        "invited": {
          "description": "The roles invited.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/role"
          },
          "uniqueItems": true
        },
        "present": {
          "description": "The roles that took part; a role invited and not here was absent.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/role"
          },
          "uniqueItems": true
        },
        "recordedBy": {
          "description": "The role that wrote the record down.",
          "$ref": "#/$defs/role"
        },
        "summary": {
          "description": "What was covered, in plain words.",
          "type": "string",
          "minLength": 1
        },
        "source": {
          "description": "The declared source of the specification the session is, by key: an interview.",
          "type": "string",
          "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
        },
        "evidence": {
          "$ref": "#/$defs/evidence"
        },
        "links": {
          "$ref": "#/$defs/links"
        }
      },
      "required": [
        "specarchRecord",
        "kind",
        "id",
        "title",
        "channel",
        "start",
        "invited",
        "present",
        "recordedBy"
      ],
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "test-session": {
      "description": "One test session: a system integration test, a user acceptance test or another kind, on one build in one environment, with who tested and the result. The remarks made in it are communication records that name it under session, and the change requests and defects they became are linked. Kept in records/test-sessions/, named by its ID.",
      "type": "object",
      "properties": {
        "specarchRecord": {},
        "kind": {},
        "id": {
          "$ref": "#/$defs/recordId"
        },
        "title": {
          "description": "One line saying what was tested.",
          "type": "string",
          "minLength": 1
        },
        "level": {
          "description": "sit for a system integration test, uat for a user acceptance test, other for any other test session.",
          "type": "string",
          "enum": [
            "sit",
            "uat",
            "other"
          ]
        },
        "environment": {
          "$ref": "#/$defs/name"
        },
        "version": {
          "description": "The version of the build under test, a release record, planned or released.",
          "$ref": "#/$defs/version"
        },
        "build": {
          "description": "The build that was tested, such as an image tag or a commit.",
          "type": "string",
          "minLength": 1
        },
        "start": {
          "$ref": "#/$defs/instant"
        },
        "end": {
          "$ref": "#/$defs/instant"
        },
        "invited": {
          "description": "The roles invited to test.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/role"
          },
          "uniqueItems": true
        },
        "present": {
          "description": "The roles that tested; a role invited and not here was absent.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/role"
          },
          "uniqueItems": true
        },
        "result": {
          "description": "passed when every planned test passed, failed when one did not, incomplete when the session ended before the planned tests were run.",
          "type": "string",
          "enum": [
            "passed",
            "failed",
            "incomplete"
          ]
        },
        "recordedBy": {
          "description": "The role that wrote the record down.",
          "$ref": "#/$defs/role"
        },
        "summary": {
          "description": "What was tested and what was seen, in plain words.",
          "type": "string",
          "minLength": 1
        },
        "evidence": {
          "$ref": "#/$defs/evidence"
        },
        "links": {
          "$ref": "#/$defs/links"
        }
      },
      "required": [
        "specarchRecord",
        "kind",
        "id",
        "title",
        "level",
        "environment",
        "version",
        "start",
        "invited",
        "present",
        "result",
        "recordedBy"
      ],
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "deploy": {
      "description": "One deploy: a version installed in an environment, when, by whom and with what result. A release record says what a version carries; a deploy record says when it was put where. Kept in records/deploys/, named by its ID.",
      "type": "object",
      "properties": {
        "specarchRecord": {},
        "kind": {},
        "id": {
          "$ref": "#/$defs/recordId"
        },
        "version": {
          "description": "The version installed, a release record, planned or released.",
          "$ref": "#/$defs/version"
        },
        "environment": {
          "$ref": "#/$defs/name"
        },
        "at": {
          "$ref": "#/$defs/instant"
        },
        "by": {
          "description": "The role that deployed.",
          "$ref": "#/$defs/role"
        },
        "build": {
          "description": "The build that was installed, such as an image tag or a commit.",
          "type": "string",
          "minLength": 1
        },
        "result": {
          "description": "succeeded when the version runs in the environment, failed when the deploy did not complete, rolled-back when it completed and was then taken back.",
          "type": "string",
          "enum": [
            "succeeded",
            "failed",
            "rolled-back"
          ]
        },
        "note": {
          "description": "What was seen, in plain words.",
          "type": "string",
          "minLength": 1
        },
        "evidence": {
          "$ref": "#/$defs/evidence"
        },
        "links": {
          "$ref": "#/$defs/links"
        }
      },
      "required": [
        "specarchRecord",
        "kind",
        "id",
        "version",
        "environment",
        "at",
        "by",
        "result"
      ],
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "buildOfChange": {
      "description": "The build a remark from acceptance is about: the specification's version (a pre-release one included), the environment it ran in, and when known the digest and the commit or build id.",
      "type": "object",
      "properties": {
        "version": {
          "$ref": "#/$defs/version"
        },
        "digest": {
          "description": "The specification's digest the build names in its generated files, as the approval record keeps it.",
          "type": "string",
          "pattern": "^sha256:[0-9a-f]{64}$"
        },
        "environment": {
          "$ref": "#/$defs/name"
        },
        "build": {
          "description": "The commit or build id, as a commissioning or test-session record names it.",
          "type": "string",
          "minLength": 1
        }
      },
      "required": [
        "version",
        "environment"
      ],
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "buildOfDefect": {
      "description": "The build a remark from acceptance is about: the specification's version (a pre-release one included), and when known the digest and the commit or build id; the environment is the defect's own.",
      "type": "object",
      "properties": {
        "version": {
          "$ref": "#/$defs/version"
        },
        "digest": {
          "description": "The specification's digest the build names in its generated files, as the approval record keeps it.",
          "type": "string",
          "pattern": "^sha256:[0-9a-f]{64}$"
        },
        "build": {
          "description": "The commit or build id, as a commissioning or test-session record names it.",
          "type": "string",
          "minLength": 1
        }
      },
      "required": [
        "version"
      ],
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "test-run": {
      "description": "One run of the tests on one build: where it ran, on what, when, by whom, the results file as its evidence, and one result per test case of that file, each with the test of the specification it maps to. Kept in records/test-runs/, named by its ID; specarch log test-run writes it from a JUnit XML file (ADR-230).",
      "type": "object",
      "properties": {
        "specarchRecord": {},
        "kind": {},
        "id": {
          "$ref": "#/$defs/recordId"
        },
        "environment": {
          "$ref": "#/$defs/name"
        },
        "version": {
          "description": "The version of the build, a release record, planned or released, when the build is one.",
          "$ref": "#/$defs/version"
        },
        "build": {
          "description": "The build that was tested, such as a commit or an image tag with its digest.",
          "type": "string",
          "minLength": 1
        },
        "digest": {
          "description": "The digest of the specification the build was generated from, as the approval record and a defect's against keep it.",
          "type": "string",
          "pattern": "^sha256:[0-9a-f]{64}$"
        },
        "at": {
          "$ref": "#/$defs/instant"
        },
        "by": {
          "description": "The role that ran the tests.",
          "$ref": "#/$defs/role"
        },
        "evidence": {
          "$ref": "#/$defs/evidence"
        },
        "results": {
          "description": "One result per test case of the results file, in the file's order; several may name one test or element, as subtests and parameterised cases run it more than once.",
          "type": "array",
          "items": {
            "type": "object",
            "properties": {
              "name": {
                "description": "The test case's name as the results file writes it.",
                "type": "string",
                "minLength": 1
              },
              "test": {
                "description": "The test of the specification the test case runs, by name; left out when it runs an algorithm's or a call mapping's worked examples (element), or when its name maps to no test or to two, which the validator warns of (test_unmapped).",
                "$ref": "#/$defs/name"
              },
              "element": {
                "description": "The algorithm, or the path of the operation whose call mapping, the test case runs the worked examples of, as a #/ pointer, such as #/algorithms/late-fee: a test the test generators write for those examples, which no entry under tests names. Its outcome counts for that element.",
                "type": "string",
                "pattern": "^#/"
              },
              "outcome": {
                "description": "passed; failed when an assertion did not hold; error when the test could not run to its end; skipped when it was not run.",
                "type": "string",
                "enum": [
                  "passed",
                  "failed",
                  "error",
                  "skipped"
                ]
              },
              "message": {
                "description": "What the results file says of a failure, an error or a skip, in one line.",
                "type": "string",
                "minLength": 1
              },
              "defect": {
                "description": "The defect this failure opened or belongs to, by ID.",
                "$ref": "#/$defs/recordId"
              }
            },
            "required": [
              "name",
              "outcome"
            ],
            "patternProperties": {
              "^x-": {}
            },
            "additionalProperties": false
          },
          "minItems": 1
        }
      },
      "required": [
        "specarchRecord",
        "kind",
        "id",
        "environment",
        "at",
        "by",
        "results"
      ],
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "effort": {
      "description": "The effort the work takes, in hours, as the team recorded it: estimatedHours when it is analysed or planned, spentHours once it is done. A change request or work package whose effort records neither as a positive number is shown as missing in the progress document, never filled in (ADR-237).",
      "type": "object",
      "properties": {
        "estimatedHours": {
          "description": "The hours the team estimated the change takes, a positive number.",
          "type": "number",
          "exclusiveMinimum": 0
        },
        "spentHours": {
          "description": "The hours the team spent on the change, a positive number.",
          "type": "number",
          "exclusiveMinimum": 0
        }
      },
      "minProperties": 1,
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "work-package": {
      "description": "One piece of the delivery, which a programmer, a team or an agent takes as a whole: the requirements it holds, the release it belongs to, the packages that come before it, who it is assigned to and where it stands. Its design elements are those that satisfy its requirements and its tests those that verify them, so it names requirements only. A tracker may call it an epic or a batch. Kept in records/work-packages/, named by its ID (ADR-245).",
      "type": "object",
      "properties": {
        "specarchRecord": {},
        "kind": {},
        "id": {
          "$ref": "#/$defs/recordId"
        },
        "title": {
          "description": "One line saying what the package delivers.",
          "type": "string",
          "minLength": 1
        },
        "release": {
          "description": "The release the package belongs to, a release record, planned or released.",
          "$ref": "#/$defs/version"
        },
        "requirements": {
          "description": "The requirements the package holds, by ID: its only content. A requirement belongs to one package; one that two packages need is split instead.",
          "type": "array",
          "items": {
            "type": "string",
            "minLength": 1
          },
          "minItems": 1,
          "uniqueItems": true
        },
        "after": {
          "description": "The packages that must be done before this one starts, by ID.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/recordId"
          },
          "minItems": 1,
          "uniqueItems": true
        },
        "assignedTo": {
          "description": "The person or the team that takes the package, as the project plans with them: a record is not the public specification, and a name is the one detail of a person it holds.",
          "type": "string",
          "minLength": 1
        },
        "status": {
          "description": "Where it stands: proposed until someone accepts it, planned, ready (checked: QA's entry criterion holds), in-progress, done (checked: QA's exit criterion holds), or withdrawn.",
          "type": "string",
          "enum": [
            "proposed",
            "planned",
            "ready",
            "in-progress",
            "done",
            "withdrawn"
          ]
        },
        "effort": {
          "$ref": "#/$defs/effort"
        },
        "why": {
          "description": "Why the package holds what it holds and comes where it comes, such as what it needs from the packages before it.",
          "type": "string",
          "minLength": 1
        },
        "boundary": {
          "description": "The files, folders or modules that the work of the package stays inside. An empty list says that the package declares no boundary on purpose. A package in a cycle without the key is warned of (cycle_check), and so is a value that is not such a list.",
          "type": "array",
          "items": {
            "type": "string",
            "minLength": 1
          },
          "uniqueItems": true
        },
        "dataImpacts": {
          "description": "The data that the package changes: the entities, tables or stored files, in plain words. An empty list says that the package changes no data. A value that is not such a list is warned of (cycle_check).",
          "type": "array",
          "items": {
            "type": "string",
            "minLength": 1
          },
          "uniqueItems": true
        },
        "invariants": {
          "description": "The rules that must still hold after the package is done, in plain words. An empty list says that the package names none on purpose. A value that is not such a list is warned of (cycle_check).",
          "type": "array",
          "items": {
            "type": "string",
            "minLength": 1
          },
          "uniqueItems": true
        }
      },
      "required": [
        "specarchRecord",
        "kind",
        "id",
        "title",
        "requirements",
        "status"
      ],
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "gate": {
      "description": "A gate of the simplified waterfall, in its order: specification-and-scope (it ends phase 1 and locks the requirements stage), design-and-contract (phase 2; the design and tests stages), build-and-quality (phase 3; the implementation stage) or acceptance-and-handover (phase 4; the deployment, commissioning and operation stages). Another name is kept and warned of (gate_signoff), never refused (ADR-259).",
      "type": "string",
      "minLength": 1
    },
    "cycle": {
      "description": "One cycle of the simplified scrum: the specification queue of 3 to 7 work packages, the rules the cycle codified, and its status. Kept in records/cycles/, named by its ID. The checks that run before a cycle closes are warnings at the record (cycle_check, ADR-259). A key that breaks its shape here is kept and warned of at its place by the same rule, never refused.",
      "type": "object",
      "properties": {
        "specarchRecord": {},
        "kind": {},
        "id": {
          "$ref": "#/$defs/recordId"
        },
        "title": {
          "description": "One line saying what the cycle delivers.",
          "type": "string",
          "minLength": 1
        },
        "start": {
          "$ref": "#/$defs/date"
        },
        "end": {
          "$ref": "#/$defs/date"
        },
        "status": {
          "description": "Where the cycle stands: planned, open or closed. Another value is kept and warned of (cycle_check).",
          "type": "string",
          "minLength": 1
        },
        "workPackages": {
          "description": "The specification queue of the cycle: 3 to 7 work-package records, by ID.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/recordId"
          },
          "uniqueItems": true
        },
        "rulesCodified": {
          "description": "Each repeated mistake or gap in the specification that the cycle turned into a rule or a check. An empty list says that the cycle codified nothing. A closed cycle without the key is warned of.",
          "type": "array",
          "items": {
            "type": "object",
            "properties": {
              "from": {
                "description": "The work package of the queue where the finding came from.",
                "$ref": "#/$defs/recordId"
              },
              "finding": {
                "description": "What went wrong or was missing, in plain words.",
                "type": "string",
                "minLength": 1
              },
              "rule": {
                "description": "The rule or the check that now prevents it.",
                "type": "string",
                "minLength": 1
              },
              "where": {
                "description": "Where the rule is written: a file, a test or a check.",
                "type": "string",
                "minLength": 1
              }
            },
            "patternProperties": {
              "^x-": {}
            },
            "additionalProperties": false
          }
        },
        "why": {
          "description": "Why the cycle holds what it holds.",
          "type": "string",
          "minLength": 1
        }
      },
      "required": [
        "specarchRecord",
        "kind",
        "id"
      ],
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "gate-signoff": {
      "description": "The sign-off of one gate of the simplified waterfall: the gate, the role that signed it and the date, and the digest of each file the gate locks. Write it with specarch log signoff. Kept in records/gate-signoffs/, named by its ID. A later change to a locked file is found by comparing the digests (scope_lock, ADR-260). A key that breaks its shape here, such as a date that is not a date, is kept and warned of at its place (gate_signoff, ADR-259), never refused; a sign-off whose date cannot be read still locks its files.",
      "type": "object",
      "properties": {
        "specarchRecord": {},
        "kind": {},
        "id": {
          "$ref": "#/$defs/recordId"
        },
        "gate": {
          "$ref": "#/$defs/gate"
        },
        "signoff": {
          "description": "Who signed the gate off, and when: a stakeholder role, the owner or the client's named person as a role, never a person's name.",
          "type": "object",
          "properties": {
            "by": {
              "$ref": "#/$defs/role"
            },
            "date": {
              "$ref": "#/$defs/date"
            }
          },
          "patternProperties": {
            "^x-": {}
          },
          "additionalProperties": false
        },
        "locked": {
          "description": "What the gate locks: its stages, and each YAML file of their folders with its digest at the sign-off.",
          "type": "object",
          "properties": {
            "stages": {
              "description": "The stages that the gate locks, each a folder of the specification.",
              "type": "array",
              "items": {
                "type": "string",
                "minLength": 1
              },
              "uniqueItems": true
            },
            "files": {
              "description": "Each locked file, its path relative to the specification's folder and its digest: sha256: and the SHA-256 of the file without its problem marks, as the approval digest is.",
              "type": "array",
              "items": {
                "type": "object",
                "properties": {
                  "path": {
                    "type": "string",
                    "minLength": 1
                  },
                  "digest": {
                    "type": "string",
                    "pattern": "^sha256:[0-9a-f]{64}$"
                  }
                },
                "patternProperties": {
                  "^x-": {}
                },
                "additionalProperties": false
              }
            }
          },
          "patternProperties": {
            "^x-": {}
          },
          "additionalProperties": false
        },
        "note": {
          "description": "What the signer said at the sign-off, in plain words.",
          "type": "string",
          "minLength": 1
        }
      },
      "required": [
        "specarchRecord",
        "kind",
        "id"
      ],
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    }
  }
}
"""#

let earlierRecordSchemaJSON = #"""
{
  "$schema": "https://json-schema.org/draft/2020-12/schema",
  "$id": "https://raw.githubusercontent.com/SpecArch/specarch/main/schema/specarch-record-0.1.schema.json",
  "title": "SpecArch record, 0.1",
  "description": "A record is a fact about one event in the life of a system: a change request, a defect, a release, an incident in production, a commissioning run or an approval. Records live in records/ beside the specification's folder, one file per record, in a folder per kind; they point into the specification, and the specification never points back at them. A record names people only by role. Every object rejects unknown keys; keys starting with 'x-' are allowed everywhere as extensions.",
  "type": "object",
  "properties": {
    "specarchRecord": {
      "description": "Record format version this file is written against.",
      "type": "string",
      "const": "0.1"
    },
    "kind": {
      "description": "What the record is; it decides the folder it lives in and the keys it holds.",
      "type": "string",
      "enum": [
        "change",
        "defect",
        "release",
        "incident",
        "commissioning",
        "approval"
      ]
    }
  },
  "required": [
    "specarchRecord",
    "kind"
  ],
  "allOf": [
    {
      "if": {
        "properties": {
          "kind": {
            "const": "change"
          }
        },
        "required": [
          "kind"
        ]
      },
      "then": {
        "$ref": "#/$defs/change"
      }
    },
    {
      "if": {
        "properties": {
          "kind": {
            "const": "defect"
          }
        },
        "required": [
          "kind"
        ]
      },
      "then": {
        "$ref": "#/$defs/defect"
      }
    },
    {
      "if": {
        "properties": {
          "kind": {
            "const": "release"
          }
        },
        "required": [
          "kind"
        ]
      },
      "then": {
        "$ref": "#/$defs/release"
      }
    },
    {
      "if": {
        "properties": {
          "kind": {
            "const": "incident"
          }
        },
        "required": [
          "kind"
        ]
      },
      "then": {
        "$ref": "#/$defs/incident"
      }
    },
    {
      "if": {
        "properties": {
          "kind": {
            "const": "commissioning"
          }
        },
        "required": [
          "kind"
        ]
      },
      "then": {
        "$ref": "#/$defs/commissioning"
      }
    },
    {
      "if": {
        "properties": {
          "kind": {
            "const": "approval"
          }
        },
        "required": [
          "kind"
        ]
      },
      "then": {
        "$ref": "#/$defs/approval"
      }
    }
  ],
  "$defs": {
    "role": {
      "description": "A role: the key of a stakeholder of the specification, never a person's name.",
      "type": "string",
      "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
    },
    "name": {
      "description": "The kebab-case name of an element of the specification, such as a test, an environment, a monitor or a check.",
      "type": "string",
      "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
    },
    "date": {
      "description": "A date, quoted, as YYYY-MM-DD.",
      "type": "string",
      "format": "date"
    },
    "version": {
      "description": "A Semantic Versioning 2.0.0 version, such as 1.4.0.",
      "type": "string",
      "pattern": "^[0-9]+\\.[0-9]+\\.[0-9]+(-[0-9A-Za-z.-]+)?$"
    },
    "recordId": {
      "description": "The ID of a change request, defect or incident: an upper-case prefix, a dash and a number or name, such as CR-12, DEF-7 or INC-3. It is the record's file name, or an ID in a tracker declared under the specification's sources.",
      "type": "string",
      "pattern": "^[A-Z][A-Z0-9]{1,15}-[A-Za-z0-9._]+$"
    },
    "reference": {
      "description": "A reference into the specification: a requirement ID such as LIB-5, or a #/ pointer into the merged specification such as #/entities/Loan, #/tests/borrow-limit or #/environments/production.",
      "type": "string",
      "pattern": "^([A-Z][A-Z0-9]{1,15}-[A-Za-z0-9._]+|#/.+)$"
    },
    "references": {
      "description": "References into the specification.",
      "type": "array",
      "items": {
        "$ref": "#/$defs/reference"
      },
      "minItems": 1,
      "uniqueItems": true
    },
    "run": {
      "description": "A commissioning run, by the name of its record: its date and environment, such as 2026-10-07-production.",
      "type": "string",
      "pattern": "^[0-9]{4}-[0-9]{2}-[0-9]{2}-[a-z][a-z0-9]*(-[a-z0-9]+)*$"
    },
    "change": {
      "description": "A change request (ISO/IEC/IEEE 12207:2017, 6.4.13; ISO/IEC/IEEE 14764:2022): a request for the system to be different. Kept in records/changes/, named by its ID.",
      "type": "object",
      "properties": {
        "specarchRecord": {},
        "kind": {},
        "id": {
          "$ref": "#/$defs/recordId"
        },
        "title": {
          "description": "One line saying what is asked for.",
          "type": "string",
          "minLength": 1
        },
        "raisedBy": {
          "$ref": "#/$defs/role"
        },
        "raised": {
          "$ref": "#/$defs/date"
        },
        "phase": {
          "description": "Where it was raised: during development, or in production.",
          "type": "string",
          "enum": [
            "development",
            "production"
          ]
        },
        "type": {
          "description": "The maintenance type of ISO/IEC/IEEE 14764:2022 other than corrective, which is a defect: additive (a new capability), perfective (a better one), adaptive (a new environment) or preventive (a problem headed off).",
          "type": "string",
          "enum": [
            "additive",
            "perfective",
            "adaptive",
            "preventive"
          ]
        },
        "urgency": {
          "description": "The change type of ITIL 4 change enablement, which sets how much assessment it gets before approval: standard (pre-approved and low risk), normal or emergency.",
          "type": "string",
          "enum": [
            "standard",
            "normal",
            "emergency"
          ]
        },
        "reason": {
          "description": "Why it is asked for, in plain words.",
          "type": "string",
          "minLength": 1
        },
        "affects": {
          "description": "What it changes in the specification, written when it is analysed.",
          "type": "object",
          "properties": {
            "adds": {
              "description": "What it adds: requirement IDs or #/ pointers that resolve once it is implemented.",
              "type": "array",
              "items": {
                "$ref": "#/$defs/reference"
              },
              "minItems": 1,
              "uniqueItems": true
            },
            "changes": {
              "description": "What it changes: requirement IDs or #/ pointers that resolve before and after.",
              "type": "array",
              "items": {
                "$ref": "#/$defs/reference"
              },
              "minItems": 1,
              "uniqueItems": true
            },
            "removes": {
              "description": "What it removes: requirement IDs or #/ pointers that no longer resolve once it is implemented; a removed requirement may instead stay with status retired.",
              "type": "array",
              "items": {
                "$ref": "#/$defs/reference"
              },
              "minItems": 1,
              "uniqueItems": true
            }
          },
          "required": [],
          "minProperties": 1,
          "patternProperties": {
            "^x-": {}
          },
          "additionalProperties": false
        },
        "impact": {
          "description": "The version step it needs under Semantic Versioning 2.0.0: major when a client written for the previous version breaks, minor when the public interface only grows, patch when it does not change.",
          "type": "string",
          "enum": [
            "major",
            "minor",
            "patch"
          ]
        },
        "decision": {
          "description": "The decision on the request.",
          "type": "object",
          "properties": {
            "by": {
              "$ref": "#/$defs/role"
            },
            "date": {
              "$ref": "#/$defs/date"
            },
            "outcome": {
              "description": "Approved or rejected.",
              "type": "string",
              "enum": [
                "approved",
                "rejected"
              ]
            },
            "why": {
              "description": "Why it was decided so.",
              "type": "string",
              "minLength": 1
            }
          },
          "required": [
            "by",
            "date",
            "outcome",
            "why"
          ],
          "patternProperties": {
            "^x-": {}
          },
          "additionalProperties": false
        },
        "release": {
          "$ref": "#/$defs/version"
        },
        "status": {
          "description": "Where it stands: proposed, analysed (affects and impact written), approved or rejected, implemented (the specification and the code carry it), released, or withdrawn by the requester.",
          "type": "string",
          "enum": [
            "proposed",
            "analysed",
            "approved",
            "rejected",
            "implemented",
            "released",
            "withdrawn"
          ]
        }
      },
      "required": [
        "specarchRecord",
        "kind",
        "id",
        "title",
        "raisedBy",
        "raised",
        "phase",
        "type",
        "urgency",
        "reason",
        "status"
      ],
      "allOf": [
        {
          "if": {
            "properties": {
              "status": {
                "enum": [
                  "analysed",
                  "approved",
                  "rejected",
                  "implemented",
                  "released"
                ]
              }
            },
            "required": [
              "status"
            ]
          },
          "then": {
            "required": [
              "affects",
              "impact"
            ]
          }
        },
        {
          "if": {
            "properties": {
              "status": {
                "const": "released"
              }
            },
            "required": [
              "status"
            ]
          },
          "then": {
            "required": [
              "release"
            ]
          }
        }
      ],
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "defect": {
      "description": "A defect: the system not doing what its specification says, the corrective maintenance of ISO/IEC/IEEE 14764:2022. Kept in records/defects/, named by its ID.",
      "type": "object",
      "properties": {
        "specarchRecord": {},
        "kind": {},
        "id": {
          "$ref": "#/$defs/recordId"
        },
        "title": {
          "description": "One line saying what goes wrong.",
          "type": "string",
          "minLength": 1
        },
        "reportedBy": {
          "$ref": "#/$defs/role"
        },
        "reported": {
          "$ref": "#/$defs/date"
        },
        "phase": {
          "description": "Where it was found: during development, or in production.",
          "type": "string",
          "enum": [
            "development",
            "production"
          ]
        },
        "environment": {
          "$ref": "#/$defs/name"
        },
        "severity": {
          "description": "How badly it stops the system from meeting its requirements.",
          "type": "string",
          "enum": [
            "critical",
            "major",
            "minor",
            "cosmetic"
          ]
        },
        "violates": {
          "description": "The requirement IDs, or #/ pointers to the design elements, it breaks.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/reference"
          },
          "minItems": 1,
          "uniqueItems": true
        },
        "test": {
          "$ref": "#/$defs/name"
        },
        "incidents": {
          "description": "The incidents it caused, by ID.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/recordId"
          },
          "minItems": 1,
          "uniqueItems": true
        },
        "duplicateOf": {
          "$ref": "#/$defs/recordId"
        },
        "change": {
          "$ref": "#/$defs/recordId"
        },
        "release": {
          "$ref": "#/$defs/version"
        },
        "status": {
          "description": "Where it stands: reported; confirmed, not-a-defect or duplicate after triage against the specification; fixed (the fix is merged and the test passes); released.",
          "type": "string",
          "enum": [
            "reported",
            "confirmed",
            "not-a-defect",
            "duplicate",
            "fixed",
            "released"
          ]
        }
      },
      "required": [
        "specarchRecord",
        "kind",
        "id",
        "title",
        "reportedBy",
        "reported",
        "phase",
        "severity",
        "violates",
        "status"
      ],
      "allOf": [
        {
          "if": {
            "properties": {
              "status": {
                "const": "released"
              }
            },
            "required": [
              "status"
            ]
          },
          "then": {
            "required": [
              "release"
            ]
          }
        },
        {
          "if": {
            "properties": {
              "phase": {
                "const": "production"
              }
            },
            "required": [
              "phase"
            ]
          },
          "then": {
            "required": [
              "environment"
            ]
          }
        }
      ],
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "release": {
      "description": "A release of the system: one version, what it includes and what accepted it. Kept in records/releases/, named by its version.",
      "type": "object",
      "properties": {
        "specarchRecord": {},
        "kind": {},
        "version": {
          "$ref": "#/$defs/version"
        },
        "status": {
          "description": "Planned while it is being built, released once it ships, withdrawn if it is pulled.",
          "type": "string",
          "enum": [
            "planned",
            "released",
            "withdrawn"
          ]
        },
        "date": {
          "$ref": "#/$defs/date"
        },
        "includes": {
          "description": "The change requests and defects it carries, by ID.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/recordId"
          },
          "minItems": 1,
          "uniqueItems": true
        },
        "specificationVersion": {
          "$ref": "#/$defs/version"
        },
        "implementations": {
          "description": "The version of each implementation file at release, keyed by stack.",
          "type": "object",
          "propertyNames": {
            "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
          },
          "additionalProperties": {
            "$ref": "#/$defs/version"
          },
          "minProperties": 1
        },
        "commissioning": {
          "description": "The commissioning runs that accepted it, by record name.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/run"
          },
          "minItems": 1,
          "uniqueItems": true
        },
        "commit": {
          "description": "The commit the release was built from.",
          "type": "string",
          "minLength": 1
        }
      },
      "required": [
        "specarchRecord",
        "kind",
        "version",
        "status"
      ],
      "allOf": [
        {
          "if": {
            "properties": {
              "status": {
                "const": "released"
              }
            },
            "required": [
              "status"
            ]
          },
          "then": {
            "required": [
              "date"
            ]
          }
        }
      ],
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "incident": {
      "description": "An incident in production (ISO/IEC/IEEE 12207:2017, 6.4.12): the live system misbehaving. Kept in records/incidents/, named by its ID.",
      "type": "object",
      "properties": {
        "specarchRecord": {},
        "kind": {},
        "id": {
          "$ref": "#/$defs/recordId"
        },
        "detected": {
          "$ref": "#/$defs/date"
        },
        "environment": {
          "$ref": "#/$defs/name"
        },
        "monitor": {
          "$ref": "#/$defs/name"
        },
        "reportedBy": {
          "$ref": "#/$defs/role"
        },
        "summary": {
          "description": "What happened, in plain words.",
          "type": "string",
          "minLength": 1
        },
        "impact": {
          "description": "What it did to the people who use the system.",
          "type": "string",
          "minLength": 1
        },
        "status": {
          "description": "Open while it lasts, resolved once the system is back to what the specification says.",
          "type": "string",
          "enum": [
            "open",
            "resolved"
          ]
        },
        "defects": {
          "description": "The defects that follow from it, by ID.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/recordId"
          },
          "minItems": 1,
          "uniqueItems": true
        },
        "changes": {
          "description": "The change requests that follow from it, by ID.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/recordId"
          },
          "minItems": 1,
          "uniqueItems": true
        },
        "noChange": {
          "description": "For a resolved incident that leads to no defect and no change, why.",
          "type": "string",
          "minLength": 1
        },
        "rollbackUsed": {
          "description": "Whether the deployment stage's rollback was used.",
          "type": "boolean"
        }
      },
      "required": [
        "specarchRecord",
        "kind",
        "id",
        "detected",
        "environment",
        "summary",
        "impact",
        "status"
      ],
      "if": {
        "not": {
          "required": [
            "monitor"
          ]
        }
      },
      "then": {
        "required": [
          "reportedBy"
        ]
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "commissioning": {
      "description": "One commissioning run: the checks of the commissioning stage run on the installed system. Kept in records/commissioning/, named by its date and environment.",
      "type": "object",
      "properties": {
        "specarchRecord": {},
        "kind": {},
        "environment": {
          "$ref": "#/$defs/name"
        },
        "date": {
          "$ref": "#/$defs/date"
        },
        "version": {
          "$ref": "#/$defs/version"
        },
        "build": {
          "description": "The build that was installed, such as an image tag or a commit.",
          "type": "string",
          "minLength": 1
        },
        "operator": {
          "$ref": "#/$defs/role"
        },
        "results": {
          "description": "The result of each check, keyed by check name.",
          "type": "object",
          "propertyNames": {
            "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
          },
          "minProperties": 1,
          "additionalProperties": {
            "description": "The result of one check.",
            "type": "object",
            "properties": {
              "result": {
                "description": "Whether the check passed.",
                "type": "string",
                "enum": [
                  "pass",
                  "fail",
                  "skipped"
                ]
              },
              "note": {
                "description": "What was seen, or why it was skipped.",
                "type": "string",
                "minLength": 1
              }
            },
            "required": [
              "result"
            ],
            "patternProperties": {
              "^x-": {}
            },
            "additionalProperties": false
          }
        },
        "signoff": {
          "description": "Who signed the run off, and when.",
          "type": "object",
          "properties": {
            "by": {
              "$ref": "#/$defs/role"
            },
            "date": {
              "$ref": "#/$defs/date"
            }
          },
          "required": [
            "by",
            "date"
          ],
          "patternProperties": {
            "^x-": {}
          },
          "additionalProperties": false
        }
      },
      "required": [
        "specarchRecord",
        "kind",
        "environment",
        "date",
        "version",
        "operator",
        "results"
      ],
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "approval": {
      "description": "An approval for code generation, written by specarch approve. Kept in records/approvals/, named by its version.",
      "type": "object",
      "properties": {
        "specarchRecord": {},
        "kind": {},
        "version": {
          "$ref": "#/$defs/version"
        },
        "approvedBy": {
          "$ref": "#/$defs/role"
        },
        "date": {
          "$ref": "#/$defs/date"
        },
        "documents": {
          "description": "The documents the stakeholder read, by target name.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/name"
          },
          "minItems": 1,
          "uniqueItems": true
        },
        "digest": {
          "description": "The SHA-256 of every .yaml file of the specification when it was approved.",
          "type": "string",
          "pattern": "^sha256:[0-9a-f]{64}$"
        }
      },
      "required": [
        "specarchRecord",
        "kind",
        "version",
        "approvedBy",
        "date",
        "documents",
        "digest"
      ],
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    }
  }
}
"""#

let estateSchemaJSON = #"""
{
  "$schema": "https://json-schema.org/draft/2020-12/schema",
  "$id": "https://raw.githubusercontent.com/SpecArch/specarch/main/schema/specarch-estate-1.0.schema.json",
  "title": "SpecArch estate, 1.0",
  "description": "A SpecArch estate lists the specifications of the modules of one estate, each owned by its own team and held in its own folder, and pins the version of each. On disk it is the file specarch-estate.yaml, usually in an umbrella repository whose submodules hold the modules. It has no stages and holds nothing of a module: it lists and pins. The validator reads every module it lists, checks each against its entry, and resolves the references between them. Every object rejects unknown keys; keys starting with 'x-' are allowed everywhere as extensions.",
  "type": "object",
  "properties": {
    "specarchEstate": {
      "description": "The estate format version this file is written against, in three parts, major.minor.patch: 1.0.0, or a later 1.0 patch, which is read as 1.0. A file on 0.1, the format before 1.0.0 and the same in shape, is checked against specarch-estate-0.1.schema.json and read beside 1.0; specarch upgrade moves it to 1.0.0.",
      "type": "string",
      "pattern": "^1\\.0\\.(0|[1-9][0-9]*)$"
    },
    "info": {
      "description": "What the estate is.",
      "type": "object",
      "properties": {
        "title": {
          "type": "string",
          "minLength": 1
        },
        "version": {
          "description": "Version of this estate file, semantic versioning: a module added, dropped or moved to another version is a new version.",
          "type": "string",
          "pattern": "^[0-9]+\\.[0-9]+\\.[0-9]+(-[0-9A-Za-z.-]+)?$"
        },
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "writingStandard": {
          "description": "SpecArch keyword. The writing standard the text of this estate file follows: its description and the description of each module. ste: Simplified Technical English; bits: Bahasa Indonesia Teknik Sederhana; a list of ste and bits: each text by the standard of its language; each checked as in a specification (writing_standard, a warning); none: no check. Left out, ste. A module's specification sets its own in its info.writingStandard; the estate's value is not passed down (ADR-256, ADR-258).",
          "oneOf": [
            {
              "type": "string",
              "enum": [
                "ste",
                "bits",
                "none"
              ]
            },
            {
              "type": "array",
              "items": {
                "type": "string",
                "enum": [
                  "ste",
                  "bits"
                ]
              },
              "minItems": 1,
              "uniqueItems": true
            }
          ]
        }
      },
      "required": [
        "title",
        "version"
      ],
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "modules": {
      "description": "The modules of the estate, each keyed by its specification's info.name, kebab case.",
      "type": "object",
      "minProperties": 1,
      "propertyNames": {
        "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
      },
      "additionalProperties": {
        "$ref": "#/$defs/module"
      }
    }
  },
  "required": [
    "specarchEstate",
    "info",
    "modules"
  ],
  "patternProperties": {
    "^x-": {}
  },
  "additionalProperties": false,
  "$defs": {
    "markdown": {
      "description": "Prose in Markdown.",
      "type": "string"
    },
    "module": {
      "description": "One module of the estate: where its specification is and the version the estate holds.",
      "type": "object",
      "properties": {
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "location": {
          "description": "The folder that holds the module's specification (its specarch.yaml), relative to this file, with slashes: a module's spec folder in a submodule, such as modules/lending-desk/spec.",
          "type": "string",
          "minLength": 1
        },
        "version": {
          "description": "The info.version of the module's specification that the estate holds; the validator compares it.",
          "type": "string",
          "pattern": "^[0-9]+\\.[0-9]+\\.[0-9]+(-[0-9A-Za-z.-]+)?$"
        }
      },
      "required": [
        "location",
        "version"
      ],
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    }
  }
}
"""#

let earlierEstateSchemaJSON = #"""
{
  "$schema": "https://json-schema.org/draft/2020-12/schema",
  "$id": "https://raw.githubusercontent.com/SpecArch/specarch/main/schema/specarch-estate-0.1.schema.json",
  "title": "SpecArch estate, 0.1",
  "description": "A SpecArch estate lists the specifications of the modules of one estate, each owned by its own team and held in its own folder, and pins the version of each. On disk it is the file specarch-estate.yaml, usually in an umbrella repository whose submodules hold the modules. It has no stages and holds nothing of a module: it lists and pins. The validator reads every module it lists, checks each against its entry, and resolves the references between them. Every object rejects unknown keys; keys starting with 'x-' are allowed everywhere as extensions.",
  "type": "object",
  "properties": {
    "specarchEstate": {
      "description": "Estate format version this file is written against.",
      "type": "string",
      "const": "0.1"
    },
    "info": {
      "description": "What the estate is.",
      "type": "object",
      "properties": {
        "title": {
          "type": "string",
          "minLength": 1
        },
        "version": {
          "description": "Version of this estate file, semantic versioning: a module added, dropped or moved to another version is a new version.",
          "type": "string",
          "pattern": "^[0-9]+\\.[0-9]+\\.[0-9]+(-[0-9A-Za-z.-]+)?$"
        },
        "description": {
          "$ref": "#/$defs/markdown"
        }
      },
      "required": [
        "title",
        "version"
      ],
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "modules": {
      "description": "The modules of the estate, each keyed by its specification's info.name, kebab case.",
      "type": "object",
      "minProperties": 1,
      "propertyNames": {
        "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
      },
      "additionalProperties": {
        "$ref": "#/$defs/module"
      }
    }
  },
  "required": [
    "specarchEstate",
    "info",
    "modules"
  ],
  "patternProperties": {
    "^x-": {}
  },
  "additionalProperties": false,
  "$defs": {
    "markdown": {
      "description": "Prose in Markdown.",
      "type": "string"
    },
    "module": {
      "description": "One module of the estate: where its specification is and the version the estate holds.",
      "type": "object",
      "properties": {
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "location": {
          "description": "The folder that holds the module's specification (its specarch.yaml), relative to this file, with slashes: a module's spec folder in a submodule, such as modules/lending-desk/spec.",
          "type": "string",
          "minLength": 1
        },
        "version": {
          "description": "The info.version of the module's specification that the estate holds; the validator compares it.",
          "type": "string",
          "pattern": "^[0-9]+\\.[0-9]+\\.[0-9]+(-[0-9A-Za-z.-]+)?$"
        }
      },
      "required": [
        "location",
        "version"
      ],
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    }
  }
}
"""#

let idiomSchemaJSON = #"""
{
  "$schema": "https://json-schema.org/draft/2020-12/schema",
  "$id": "https://raw.githubusercontent.com/SpecArch/specarch/main/schema/specarch-idiom-1.0.schema.json",
  "title": "SpecArch idiom 1.0",
  "description": "An idiom: a named, versioned statement of how one recurring implementation concern is done, with a contract that holds on every stack, renderings per stack, and the tests it implies. SpecArch ships a set under idioms/; a project overrides one, or adds its own, in implementation/<stack>/idioms/. docs/idioms.md is the design.",
  "type": "object",
  "properties": {
    "specarchIdiom": {
      "description": "The idiom format version this file is written against, in three parts, major.minor.patch: 1.0.0, or a later 1.0 patch, which is read as 1.0. A file on 0.1, the format before 1.0.0 and the same in shape, is checked against specarch-idiom-0.1.schema.json and read beside 1.0; specarch upgrade moves it to 1.0.0.",
      "type": "string",
      "pattern": "^1\\.0\\.(0|[1-9][0-9]*)$"
    },
    "name": {
      "type": "string",
      "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$",
      "description": "The idiom's name, kebab-case: the key an implementation file and an override use. An override carries the name of the idiom it overrides."
    },
    "version": {
      "description": "The idiom's own version, semantic. It moves when a contract statement, a part or a test changes.",
      "type": "string",
      "pattern": "^[0-9]+\\.[0-9]+\\.[0-9]+(-[0-9A-Za-z.-]+)?$"
    },
    "concern": {
      "description": "The concern the idiom settles, from a closed list.",
      "type": "string",
      "enum": [
        "type-rendering",
        "request-validation",
        "error-response",
        "list-operations",
        "authorization",
        "pii-logging",
        "audit-fields",
        "soft-delete",
        "identifiers",
        "transactions",
        "retries",
        "idempotency",
        "configuration",
        "secrets",
        "background-jobs",
        "migrations",
        "encryption",
        "health",
        "rate-limit",
        "ui-components",
        "design-tokens",
        "technologies",
        "other"
      ]
    },
    "stacks": {
      "description": "The stacks the idiom renders: a language such as go, swift or dart, a SQL dialect such as postgresql, sqlserver, oracle or mariadb, a UI framework such as plain-javascript, nextjs-carbon or swiftui, or any for one that is stack-neutral.",
      "type": "array",
      "items": {
        "type": "string",
        "pattern": "^(any|[a-z][a-z0-9]*(-[a-z0-9]+)*)$"
      },
      "minItems": 1,
      "uniqueItems": true
    },
    "description": {
      "$ref": "#/$defs/markdown"
    },
    "reads": {
      "description": "The design sections or keywords the idiom applies to. It applies only to a specification that uses one of them.",
      "type": "array",
      "items": {
        "type": "string",
        "minLength": 1
      },
      "minItems": 1,
      "uniqueItems": true
    },
    "why": {
      "$ref": "#/$defs/markdown"
    },
    "sources": {
      "description": "The standards and documents the idiom cites, in the shape of a specification's sources.",
      "type": "object",
      "propertyNames": {
        "type": "string",
        "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
      },
      "additionalProperties": {
        "$ref": "#/$defs/source"
      }
    },
    "cites": {
      "$ref": "#/$defs/citations"
    },
    "contract": {
      "description": "Statements that hold on every stack, keyed by id.",
      "type": "object",
      "propertyNames": {
        "type": "string",
        "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
      },
      "additionalProperties": {
        "$ref": "#/$defs/statement"
      }
    },
    "parts": {
      "description": "The renderings, keyed by part name.",
      "type": "object",
      "propertyNames": {
        "type": "string",
        "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
      },
      "additionalProperties": {
        "$ref": "#/$defs/part"
      }
    },
    "tests": {
      "description": "The cases the idiom implies for every element it applies to.",
      "type": "array",
      "items": {
        "$ref": "#/$defs/case"
      }
    },
    "technologies": {
      "description": "SpecArch keyword. The technologies the idiom approves, keyed by a kebab-case name: each with why it is the organisation's choice and the names an implementation file writes it under, a binding's framework. A binding on an approved name that no element of the design needs is not warned about (technology_unjustified); the idiom approves it for every implementation file of its stacks, whatever the design reads.",
      "type": "object",
      "propertyNames": {
        "type": "string",
        "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
      },
      "additionalProperties": {
        "type": "object",
        "properties": {
          "description": {
            "$ref": "#/$defs/markdown"
          },
          "why": {
            "description": "Why the organisation chose it: the requirement or the simpler option it rejected, as a decision record says it.",
            "type": "string",
            "minLength": 1
          },
          "names": {
            "description": "The names implementation files write the technology under, as a binding's framework names it.",
            "type": "array",
            "items": {
              "type": "string",
              "minLength": 1
            },
            "minItems": 1,
            "uniqueItems": true
          }
        },
        "required": [
          "why",
          "names"
        ],
        "additionalProperties": false
      },
      "minProperties": 1
    },
    "overrides": {
      "$ref": "#/$defs/overrides"
    }
  },
  "required": [
    "specarchIdiom",
    "name",
    "version",
    "description"
  ],
  "patternProperties": {
    "^x-": {}
  },
  "additionalProperties": false,
  "$defs": {
    "markdown": {
      "description": "Prose in Markdown.",
      "type": "string",
      "minLength": 1
    },
    "source": {
      "description": "One source an idiom cites.",
      "type": "object",
      "properties": {
        "kind": {
          "type": "string",
          "enum": [
            "standard",
            "regulation",
            "document",
            "system",
            "code"
          ]
        },
        "title": {
          "type": "string",
          "minLength": 1
        },
        "edition": {
          "type": "string",
          "minLength": 1
        },
        "author": {
          "type": "string",
          "minLength": 1
        },
        "url": {
          "type": "string",
          "minLength": 1
        }
      },
      "required": [
        "kind",
        "title"
      ],
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "citation": {
      "description": "One citation: which source, where in it, and what it says here.",
      "type": "object",
      "properties": {
        "source": {
          "type": "string",
          "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$",
          "description": "The key of a source under the idiom's sources."
        },
        "clause": {
          "type": "string",
          "minLength": 1
        },
        "says": {
          "type": "string",
          "minLength": 1
        }
      },
      "required": [
        "source",
        "says"
      ],
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "citations": {
      "type": "array",
      "items": {
        "$ref": "#/$defs/citation"
      },
      "minItems": 1
    },
    "statement": {
      "description": "One contract statement.",
      "type": "object",
      "properties": {
        "statement": {
          "type": "string",
          "minLength": 1
        },
        "check": {
          "description": "What checks it: schema (the validator, against the design and the implementation file), name (a derivation rule for names), document (the generated document or code must contain it), test (a derived test case), or guidance (no check; advice for whoever writes the code).",
          "type": "string",
          "enum": [
            "schema",
            "name",
            "document",
            "test",
            "guidance"
          ]
        },
        "why": {
          "$ref": "#/$defs/markdown"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        }
      },
      "required": [
        "statement",
        "check"
      ],
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "part": {
      "description": "One part of the idiom, rendered per stack.",
      "type": "object",
      "properties": {
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "why": {
          "$ref": "#/$defs/markdown"
        },
        "stack": {
          "description": "The rendering per stack; any for the stack-neutral one.",
          "type": "object",
          "propertyNames": {
            "type": "string",
            "pattern": "^(any|[a-z][a-z0-9]*(-[a-z0-9]+)*)$"
          },
          "additionalProperties": {
            "$ref": "#/$defs/rendering"
          },
          "minProperties": 1
        }
      },
      "required": [
        "description",
        "stack"
      ],
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "rendering": {
      "description": "How one stack renders a part.",
      "type": "object",
      "properties": {
        "libraries": {
          "description": "The libraries the rendering uses, as an implementation file's libraries: version and licence.",
          "type": "object",
          "additionalProperties": {
            "type": "object",
            "properties": {
              "version": {
                "type": "string",
                "minLength": 1
              },
              "licence": {
                "type": "string",
                "minLength": 1
              },
              "purpose": {
                "type": "string",
                "minLength": 1
              }
            },
            "required": [
              "version",
              "licence"
            ],
            "patternProperties": {
              "^x-": {}
            },
            "additionalProperties": false
          }
        },
        "settings": {
          "description": "Settings of the rendering a project may change in an override.",
          "type": "object"
        },
        "names": {
          "description": "Derived names, by the role they play.",
          "type": "object",
          "additionalProperties": {
            "type": "string",
            "minLength": 1
          }
        },
        "rows": {
          "description": "For a type rendering: ordered rows, the first that matches a field renders it.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/row"
          },
          "minItems": 1
        },
        "code": {
          "$ref": "#/$defs/markdown"
        },
        "why": {
          "$ref": "#/$defs/markdown"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "row": {
      "description": "One row of a type rendering.",
      "type": "object",
      "properties": {
        "type": {
          "description": "The field's JSON type, with null dropped from a type list. A $ref to an entity is an object.",
          "type": "string",
          "enum": [
            "string",
            "integer",
            "number",
            "boolean",
            "array",
            "object"
          ]
        },
        "format": {
          "description": "The field's format; a row without one matches any format.",
          "type": "string",
          "minLength": 1
        },
        "enum": {
          "description": "true: the row matches only an enum field, a $ref into #/enums/ or an enum list.",
          "const": true
        },
        "maxLengthAtMost": {
          "description": "The row matches only a field whose maxLength is at most this.",
          "type": "integer",
          "minimum": 1
        },
        "precisionAtMost": {
          "description": "The row matches only a decimal whose precision is at most this.",
          "type": "integer",
          "minimum": 1
        },
        "itemsType": {
          "description": "For an array: the items' JSON type.",
          "type": "string",
          "enum": [
            "string",
            "integer",
            "number",
            "boolean",
            "array",
            "object"
          ]
        },
        "itemsFormat": {
          "description": "For an array: the items' format.",
          "type": "string",
          "minLength": 1
        },
        "render": {
          "description": "What the field becomes: a type, with words in braces a generator fills from the field: {maxLength}, {maxBytePairs} (twice maxLength: the most byte-pairs that a text of maxLength characters takes in NVARCHAR of SQL Server), {precision}, {scale}, {longestValue} (the length of an enum's longest value), {items} (the rendering of the items' row). For a SQL dialect, the column type only; a constraint goes under check.",
          "type": "string",
          "minLength": 1
        },
        "check": {
          "description": "A check constraint the column needs beside its type, with words in braces a generator fills: {column}, the column's name; {values}, an enum's values, quoted and separated by commas.",
          "type": "string",
          "minLength": 1
        },
        "why": {
          "$ref": "#/$defs/markdown"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        }
      },
      "required": [
        "type",
        "render"
      ],
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "case": {
      "description": "One test case the idiom implies.",
      "type": "object",
      "properties": {
        "case": {
          "type": "string",
          "minLength": 1
        },
        "scenario": {
          "type": "string",
          "enum": [
            "golden",
            "red"
          ]
        },
        "given": {
          "type": "string",
          "minLength": 1
        },
        "when": {
          "type": "string",
          "minLength": 1
        },
        "then": {
          "type": "string",
          "minLength": 1
        }
      },
      "required": [
        "case",
        "scenario"
      ],
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "overrides": {
      "description": "In a project's file: the shipped idiom it overrides, and what it replaces.",
      "type": "object",
      "properties": {
        "idiom": {
          "type": "string",
          "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$",
          "description": "The shipped idiom this file overrides."
        },
        "version": {
          "description": "The shipped version this file was copied from.",
          "type": "string",
          "pattern": "^[0-9]+\\.[0-9]+\\.[0-9]+(-[0-9A-Za-z.-]+)?$"
        },
        "parts": {
          "description": "The parts this file replaces; the others come from the shipped idiom.",
          "type": "array",
          "items": {
            "type": "string",
            "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
          },
          "minItems": 1,
          "uniqueItems": true
        },
        "whole": {
          "description": "true: this file replaces every part.",
          "const": true
        },
        "staysBehind": {
          "description": "true: the project stays on this version on purpose, which why must say; idiom_version_behind is then silent.",
          "const": true
        }
      },
      "required": [
        "idiom",
        "version"
      ],
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    }
  }
}
"""#

let earlierIdiomSchemaJSON = #"""
{
  "$schema": "https://json-schema.org/draft/2020-12/schema",
  "$id": "https://raw.githubusercontent.com/SpecArch/specarch/main/schema/specarch-idiom-0.1.schema.json",
  "title": "SpecArch idiom 0.1",
  "description": "An idiom: a named, versioned statement of how one recurring implementation concern is done, with a contract that holds on every stack, renderings per stack, and the tests it implies. SpecArch ships a set under idioms/; a project overrides one, or adds its own, in implementation/<stack>/idioms/. docs/idioms.md is the design.",
  "type": "object",
  "properties": {
    "specarchIdiom": {
      "description": "The meta-model version of the idiom format.",
      "const": "0.1"
    },
    "name": {
      "type": "string",
      "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$",
      "description": "The idiom's name, kebab-case: the key an implementation file and an override use. An override carries the name of the idiom it overrides."
    },
    "version": {
      "description": "The idiom's own version, semantic. It moves when a contract statement, a part or a test changes.",
      "type": "string",
      "pattern": "^[0-9]+\\.[0-9]+\\.[0-9]+(-[0-9A-Za-z.-]+)?$"
    },
    "concern": {
      "description": "The concern the idiom settles, from a closed list.",
      "type": "string",
      "enum": [
        "type-rendering",
        "request-validation",
        "error-response",
        "list-operations",
        "authorization",
        "pii-logging",
        "audit-fields",
        "soft-delete",
        "identifiers",
        "transactions",
        "retries",
        "idempotency",
        "configuration",
        "secrets",
        "background-jobs",
        "migrations",
        "encryption",
        "health",
        "rate-limit",
        "ui-components",
        "design-tokens",
        "other"
      ]
    },
    "stacks": {
      "description": "The stacks the idiom renders: a language such as go, swift or dart, a SQL dialect such as postgresql, sqlserver, oracle or mariadb, a UI framework such as plain-javascript, nextjs-carbon or swiftui, or any for one that is stack-neutral.",
      "type": "array",
      "items": {
        "type": "string",
        "pattern": "^(any|[a-z][a-z0-9]*(-[a-z0-9]+)*)$"
      },
      "minItems": 1,
      "uniqueItems": true
    },
    "description": {
      "$ref": "#/$defs/markdown"
    },
    "reads": {
      "description": "The design sections or keywords the idiom applies to. It applies only to a specification that uses one of them.",
      "type": "array",
      "items": {
        "type": "string",
        "minLength": 1
      },
      "minItems": 1,
      "uniqueItems": true
    },
    "why": {
      "$ref": "#/$defs/markdown"
    },
    "sources": {
      "description": "The standards and documents the idiom cites, in the shape of a specification's sources.",
      "type": "object",
      "propertyNames": {
        "type": "string",
        "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
      },
      "additionalProperties": {
        "$ref": "#/$defs/source"
      }
    },
    "cites": {
      "$ref": "#/$defs/citations"
    },
    "contract": {
      "description": "Statements that hold on every stack, keyed by id.",
      "type": "object",
      "propertyNames": {
        "type": "string",
        "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
      },
      "additionalProperties": {
        "$ref": "#/$defs/statement"
      }
    },
    "parts": {
      "description": "The renderings, keyed by part name.",
      "type": "object",
      "propertyNames": {
        "type": "string",
        "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
      },
      "additionalProperties": {
        "$ref": "#/$defs/part"
      }
    },
    "tests": {
      "description": "The cases the idiom implies for every element it applies to.",
      "type": "array",
      "items": {
        "$ref": "#/$defs/case"
      }
    },
    "overrides": {
      "$ref": "#/$defs/overrides"
    }
  },
  "required": [
    "specarchIdiom",
    "name",
    "version",
    "description"
  ],
  "patternProperties": {
    "^x-": {}
  },
  "additionalProperties": false,
  "$defs": {
    "markdown": {
      "description": "Prose in Markdown.",
      "type": "string",
      "minLength": 1
    },
    "source": {
      "description": "One source an idiom cites.",
      "type": "object",
      "properties": {
        "kind": {
          "type": "string",
          "enum": [
            "standard",
            "regulation",
            "document",
            "system",
            "code"
          ]
        },
        "title": {
          "type": "string",
          "minLength": 1
        },
        "edition": {
          "type": "string",
          "minLength": 1
        },
        "author": {
          "type": "string",
          "minLength": 1
        },
        "url": {
          "type": "string",
          "minLength": 1
        }
      },
      "required": [
        "kind",
        "title"
      ],
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "citation": {
      "description": "One citation: which source, where in it, and what it says here.",
      "type": "object",
      "properties": {
        "source": {
          "type": "string",
          "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$",
          "description": "The key of a source under the idiom's sources."
        },
        "clause": {
          "type": "string",
          "minLength": 1
        },
        "says": {
          "type": "string",
          "minLength": 1
        }
      },
      "required": [
        "source",
        "says"
      ],
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "citations": {
      "type": "array",
      "items": {
        "$ref": "#/$defs/citation"
      },
      "minItems": 1
    },
    "statement": {
      "description": "One contract statement.",
      "type": "object",
      "properties": {
        "statement": {
          "type": "string",
          "minLength": 1
        },
        "check": {
          "description": "What checks it: schema (the validator, against the design and the implementation file), name (a derivation rule for names), document (the generated document or code must contain it), test (a derived test case), or guidance (no check; advice for whoever writes the code).",
          "type": "string",
          "enum": [
            "schema",
            "name",
            "document",
            "test",
            "guidance"
          ]
        },
        "why": {
          "$ref": "#/$defs/markdown"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        }
      },
      "required": [
        "statement",
        "check"
      ],
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "part": {
      "description": "One part of the idiom, rendered per stack.",
      "type": "object",
      "properties": {
        "description": {
          "$ref": "#/$defs/markdown"
        },
        "why": {
          "$ref": "#/$defs/markdown"
        },
        "stack": {
          "description": "The rendering per stack; any for the stack-neutral one.",
          "type": "object",
          "propertyNames": {
            "type": "string",
            "pattern": "^(any|[a-z][a-z0-9]*(-[a-z0-9]+)*)$"
          },
          "additionalProperties": {
            "$ref": "#/$defs/rendering"
          },
          "minProperties": 1
        }
      },
      "required": [
        "description",
        "stack"
      ],
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "rendering": {
      "description": "How one stack renders a part.",
      "type": "object",
      "properties": {
        "libraries": {
          "description": "The libraries the rendering uses, as an implementation file's libraries: version and licence.",
          "type": "object",
          "additionalProperties": {
            "type": "object",
            "properties": {
              "version": {
                "type": "string",
                "minLength": 1
              },
              "licence": {
                "type": "string",
                "minLength": 1
              },
              "purpose": {
                "type": "string",
                "minLength": 1
              }
            },
            "required": [
              "version",
              "licence"
            ],
            "patternProperties": {
              "^x-": {}
            },
            "additionalProperties": false
          }
        },
        "settings": {
          "description": "Settings of the rendering a project may change in an override.",
          "type": "object"
        },
        "names": {
          "description": "Derived names, by the role they play.",
          "type": "object",
          "additionalProperties": {
            "type": "string",
            "minLength": 1
          }
        },
        "rows": {
          "description": "For a type rendering: ordered rows, the first that matches a field renders it.",
          "type": "array",
          "items": {
            "$ref": "#/$defs/row"
          },
          "minItems": 1
        },
        "code": {
          "$ref": "#/$defs/markdown"
        },
        "why": {
          "$ref": "#/$defs/markdown"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        }
      },
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "row": {
      "description": "One row of a type rendering.",
      "type": "object",
      "properties": {
        "type": {
          "description": "The field's JSON type, with null dropped from a type list. A $ref to an entity is an object.",
          "type": "string",
          "enum": [
            "string",
            "integer",
            "number",
            "boolean",
            "array",
            "object"
          ]
        },
        "format": {
          "description": "The field's format; a row without one matches any format.",
          "type": "string",
          "minLength": 1
        },
        "enum": {
          "description": "true: the row matches only an enum field, a $ref into #/enums/ or an enum list.",
          "const": true
        },
        "maxLengthAtMost": {
          "description": "The row matches only a field whose maxLength is at most this.",
          "type": "integer",
          "minimum": 1
        },
        "precisionAtMost": {
          "description": "The row matches only a decimal whose precision is at most this.",
          "type": "integer",
          "minimum": 1
        },
        "itemsType": {
          "description": "For an array: the items' JSON type.",
          "type": "string",
          "enum": [
            "string",
            "integer",
            "number",
            "boolean",
            "array",
            "object"
          ]
        },
        "itemsFormat": {
          "description": "For an array: the items' format.",
          "type": "string",
          "minLength": 1
        },
        "render": {
          "description": "What the field becomes: a type, with words in braces a generator fills from the field: {maxLength}, {precision}, {scale}, {longestValue} (the length of an enum's longest value), {items} (the rendering of the items' row). For a SQL dialect, the column type only; a constraint goes under check.",
          "type": "string",
          "minLength": 1
        },
        "check": {
          "description": "A check constraint the column needs beside its type, with words in braces a generator fills: {column}, the column's name; {values}, an enum's values, quoted and separated by commas.",
          "type": "string",
          "minLength": 1
        },
        "why": {
          "$ref": "#/$defs/markdown"
        },
        "cites": {
          "$ref": "#/$defs/citations"
        }
      },
      "required": [
        "type",
        "render"
      ],
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "case": {
      "description": "One test case the idiom implies.",
      "type": "object",
      "properties": {
        "case": {
          "type": "string",
          "minLength": 1
        },
        "scenario": {
          "type": "string",
          "enum": [
            "golden",
            "red"
          ]
        },
        "given": {
          "type": "string",
          "minLength": 1
        },
        "when": {
          "type": "string",
          "minLength": 1
        },
        "then": {
          "type": "string",
          "minLength": 1
        }
      },
      "required": [
        "case",
        "scenario"
      ],
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    },
    "overrides": {
      "description": "In a project's file: the shipped idiom it overrides, and what it replaces.",
      "type": "object",
      "properties": {
        "idiom": {
          "type": "string",
          "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$",
          "description": "The shipped idiom this file overrides."
        },
        "version": {
          "description": "The shipped version this file was copied from.",
          "type": "string",
          "pattern": "^[0-9]+\\.[0-9]+\\.[0-9]+(-[0-9A-Za-z.-]+)?$"
        },
        "parts": {
          "description": "The parts this file replaces; the others come from the shipped idiom.",
          "type": "array",
          "items": {
            "type": "string",
            "pattern": "^[a-z][a-z0-9]*(-[a-z0-9]+)*$"
          },
          "minItems": 1,
          "uniqueItems": true
        },
        "whole": {
          "description": "true: this file replaces every part.",
          "const": true
        },
        "staysBehind": {
          "description": "true: the project stays on this version on purpose, which why must say; idiom_version_behind is then silent.",
          "const": true
        }
      },
      "required": [
        "idiom",
        "version"
      ],
      "patternProperties": {
        "^x-": {}
      },
      "additionalProperties": false
    }
  }
}
"""#

/// The rules of Bahasa Indonesia Teknik Sederhana, as the Go package in
/// standards/bahasa-indonesia-teknik-sederhana embeds them.
let bitsRulesJSON = #"""
{
  "standard": "bits",
  "name": "Bahasa Indonesia Teknik Sederhana",
  "batasKataInstruksi": 20,
  "batasKataDeskripsi": 25,
  "batasYang": 2,
  "batasRangkaianKataBenda": 4,
  "singkatan": ["dll.", "dsb.", "dst.", "dkk.", "mis.", "yth.", "tsb.", "hlm.", "e.g.", "i.e.", "etc.", "cf.", "vs."],
  "awalanPasif": ["di", "ter"],
  "ungkapan": [
    "air susu dibalas air tuba",
    "angin segar",
    "at the end of the day",
    "bagai air di daun talas",
    "benang merah",
    "besar pasak daripada tiang",
    "bola panas",
    "buah simalakama",
    "cuci tangan",
    "di ujung tanduk",
    "gali lubang tutup lubang",
    "game changer",
    "jalan di tempat",
    "jam karet",
    "kambing hitam",
    "kejar tayang",
    "lampu hijau",
    "lempar batu sembunyi tangan",
    "low-hanging fruit",
    "makan gaji buta",
    "naik daun",
    "nasi sudah menjadi bubur",
    "on the same page",
    "out of the box",
    "panjang tangan",
    "pukul rata",
    "sambil menyelam minum air",
    "setali tiga uang",
    "silver bullet",
    "think outside the box",
    "titik terang",
    "tong kosong nyaring bunyinya",
    "touch base"
  ],
  "kataPengisi": [
    {"teks": "adalah merupakan", "ganti": "adalah"},
    {"teks": "adapun", "ganti": ""},
    {"teks": "agar supaya", "ganti": "agar"},
    {"teks": "bahwasanya", "ganti": "bahwa"},
    {"teks": "berkenaan dengan hal tersebut", "ganti": "karena itu"},
    {"teks": "dalam rangka", "ganti": "untuk"},
    {"teks": "demi untuk", "ganti": "untuk"},
    {"teks": "pada dasarnya", "ganti": ""},
    {"teks": "perlu diketahui bahwa", "ganti": ""},
    {"teks": "perlu kami sampaikan bahwa", "ganti": ""},
    {"teks": "sebagaimana mestinya", "ganti": "dengan benar"},
    {"teks": "sehubungan dengan hal tersebut", "ganti": "karena itu"},
    {"teks": "seperti yang kita ketahui", "ganti": ""},
    {"teks": "yang mana", "ganti": "yang"}
  ],
  "istilahKaku": [
    {"teks": "daring", "pakai": "online"},
    {"teks": "gawai", "pakai": "device"},
    {"teks": "kuki", "pakai": "cookie"},
    {"teks": "luring", "pakai": "offline"},
    {"teks": "pangkalan data", "pakai": "database"},
    {"teks": "peladen", "pakai": "server"},
    {"teks": "penggelaran", "pakai": "deploy"},
    {"teks": "peramban", "pakai": "browser"},
    {"teks": "perangkat tengah", "pakai": "middleware"},
    {"teks": "pranala", "pakai": "link"},
    {"teks": "salindia", "pakai": "slide"},
    {"teks": "surel", "pakai": "email"},
    {"teks": "tetikus", "pakai": "mouse"}
  ],
  "kataTugas": [
    "ada", "adalah", "agar", "akan", "antara", "anda", "atas", "atau", "bagi", "bahwa", "bawah", "beberapa",
    "belum", "bila", "bisa", "boleh", "bukan", "dalam", "dan", "dapat", "dari", "dengan", "di", "dia",
    "hanya", "harus", "hingga", "ia", "ialah", "ini", "itu", "jangan", "jika", "juga", "kalau", "kami",
    "karena", "ke", "kemudian", "kepada", "ketika", "kita", "kurang", "lalu", "lebih", "masih", "mereka",
    "namun", "oleh", "pada", "para", "paling", "per", "perlu", "pun", "saat", "saja", "sampai", "sangat",
    "satu", "saya", "sebagai", "sebelum", "sebuah", "sedang", "sehingga", "semua", "seorang", "setelah",
    "setiap", "sudah", "supaya", "tapi", "tentang", "tersebut", "tetapi", "tiap", "tidak", "untuk", "yaitu",
    "yang",
    "agak", "apa", "apakah", "bahkan", "baru", "biasanya", "cukup", "jarang", "lagi", "lain", "maksimal",
    "maupun", "minimal", "pernah", "sama", "secara", "sedangkan", "sejak", "sekitar", "selalu", "selama",
    "sering", "seperti", "serta", "tanpa",
    "nol", "dua", "tiga", "empat", "lima", "enam", "tujuh", "delapan", "sembilan", "sepuluh", "sebelas",
    "belas", "puluh", "seratus", "ratus", "seribu", "ribu", "juta",
    "a", "an", "and", "are", "as", "at", "be", "by", "for", "from", "in", "is", "of", "on", "or", "the",
    "to", "with"
  ],
  "awalanKerja": ["me", "ber", "di", "ter"],
  "penandaBahasa": [
    "ada", "adalah", "agar", "akan", "atau", "belum", "bisa", "dalam", "dan", "dari", "dengan", "di",
    "harus", "ini", "itu", "jika", "juga", "kalau", "karena", "ke", "oleh", "pada", "setiap", "sudah",
    "tidak", "untuk", "yang"
  ]
}
"""#

/// The shipped idioms, by their path under idioms/, as idioms/embed.go embeds them.
let shippedIdiomFiles: [(path: String, text: String)] = [
    ("idioms/audit-fields/audit-fields.specarch-idiom.yaml", #"""
# yaml-language-server: $schema=https://raw.githubusercontent.com/SpecArch/specarch/main/schema/specarch-idiom-1.0.schema.json
specarchIdiom: "1.0.0"
name: audit-fields
version: 1.1.0
concern: audit-fields
stacks: [go, any]
reads: [audited]
description: The columns an audited entity carries and who sets them.
why: Who changed a record and when is only worth having if no caller can set it.
contract:
  columns:
    statement: An audited entity's table carries the creation and last-change time and user columns.
    check: document
  set-by-system:
    statement: The library sets the columns, and a caller's values for them are overwritten.
    check: guidance
parts:
  columns:
    description: The column names, by the design's field names.
    stack:
      any:
        names: { createdAt: created_at, createdBy: created_by_user_id, createdByName: created_by_user_nameid, lastModifiedAt: last_modified_at, lastModifiedBy: last_modified_by_user_id, lastModifiedByName: last_modified_by_user_nameid }
      go:
        code: |
          Set in the table layer on every insert and update from the
          session's user, as dxlib's tables/tables_table.go does; the user's
          name id is kept beside the id, so a row still says who changed it
          after the user is gone.
"""#),
    ("idioms/authorization/authorization-check.specarch-idiom.yaml", #"""
# yaml-language-server: $schema=https://raw.githubusercontent.com/SpecArch/specarch/main/schema/specarch-idiom-1.0.schema.json
specarchIdiom: "1.0.0"
name: authorization-check
version: 1.0.0
concern: authorization
stacks: [go]
reads: [permissions]
description: Where the permission an operation names is checked, and what a caller without it is told.
why: Access is fail-closed in the design; the code has to be fail-closed in the same place every time.
contract:
  denied-case:
    statement: A caller without the operation's permission is refused, and that case is tested.
    check: test
  order:
    statement: The check runs after authentication and before the handler; an unauthenticated caller gets 401, an authenticated one without the permission 403.
    check: guidance
  fail-closed:
    statement: An operation whose permission is not known to the check is refused, never let through.
    check: guidance
parts:
  middleware:
    description: Where the check sits.
    stack:
      go:
        code: |
          A middleware reads the caller's session, then the permission the
          generated document names in x-specarch-permission, and asks the
          role store whether a role of the caller grants it. dxlib does this
          in the session middleware of dxlib_module's self module, against
          an endpoint's Privileges.
"""#),
    ("idioms/background-jobs/background-jobs.specarch-idiom.yaml", #"""
# yaml-language-server: $schema=https://raw.githubusercontent.com/SpecArch/specarch/main/schema/specarch-idiom-1.0.schema.json
specarchIdiom: "1.0.0"
name: background-jobs
version: 1.0.0
concern: background-jobs
stacks: [go]
reads: [jobs]
description: How a job runs, stops and retries.
why: A job runs when no one is watching, so it must be safe to run twice and must say when it gives up.
contract:
  cases:
    statement: A job's derived cases, runs twice and its dependencies failing, are tested.
    check: test
  lifecycle:
    statement: A job runs once or repeats with a delay, stops on shutdown, retries a failed item a bounded number of times, and then sets it aside or drops it as the design says.
    check: guidance
parts:
  runner:
    description: The runner.
    stack:
      go:
        names: { once: once, repeat: always, delay: after_delay_sec }
        code: |
          A task with once or always and a delay, as dxlib's task package
          has; a queue is drained in a loop that marks each item done,
          retried or dead, as the notification module does.
"""#),
    ("idioms/configuration/configuration-and-secrets.specarch-idiom.yaml", #"""
# yaml-language-server: $schema=https://raw.githubusercontent.com/SpecArch/specarch/main/schema/specarch-idiom-1.0.schema.json
specarchIdiom: "1.0.0"
name: configuration-and-secrets
version: 1.0.0
concern: configuration
stacks: [go]
reads: [configuration]
description: How settings and secrets reach a process.
why: A secret in a file is a secret in every copy of the file.
contract:
  no-secret-value:
    statement: No secret's value is written in any file of the specification or the implementation.
    check: schema
  secret-from-vault:
    statement: A secret is read from a vault into locked memory and resolved only where it is used.
    check: guidance
parts:
  settings:
    description: Where settings and secrets come from.
    stack:
      go:
        code: |
          Settings come from a file and the environment, the environment
          winning; a setting marked secret is read from a vault into locked
          memory and handed out only where it is used, as dxlib's
          configuration (with SensitiveDataKey), secure_memory and vault
          packages do.
"""#),
    ("idioms/design-tokens/design-tokens.specarch-idiom.yaml", #"""
# yaml-language-server: $schema=https://raw.githubusercontent.com/SpecArch/specarch/main/schema/specarch-idiom-1.0.schema.json
specarchIdiom: "1.0.0"
name: design-tokens
version: 1.1.0
concern: design-tokens
stacks: [nextjs-carbon, swiftui]
reads: [theme]
description: |
  How the theme's design tokens become a stack's own tokens. The design
  holds values and names only (design/theme.yaml); which of them plays
  which part, such as the text or the background, is the ui target's
  settings.tokens, and this idiom names, per part, the token of the stack's
  component library that takes it, and the library's own themes the
  specification's colours are laid over in each mode.
why: |
  A component library draws with its own tokens, and a generated screen
  looks like one built by hand only when the specification's colours reach
  those tokens. Naming them in an idiom keeps the library's token names out
  of the design and the generator, and lets a project that draws through a
  library of its own name its tokens instead.

contract:
  modes:
    statement: The light mode is the library's light theme with the parts' colours laid over it, and the dark mode its dark theme with the dark mode's colours, taken where the system asks for dark; a part with no dark value keeps its own value in both.
    check: document
  colours-only:
    statement: Only colours are laid over the library's themes; its spacing and type scale stay its own, and a part the settings give that no token takes is reported and left out.
    check: document
  contrast:
    statement: The colours laid over the themes are the ones the theme's pairs check for contrast; the library's own tokens around them keep the contrast the library gives them.
    check: guidance

parts:
  themes:
    description: The library's own themes the colours are laid over, and the modules that hold them.
    stack:
      nextjs-carbon:
        names: { light: white, dark: g100, themes: "@carbon/styles/scss/themes", theme: "@carbon/styles/scss/theme" }
        code: |
          The generator writes theme.scss in the target's output: in :root,
          Carbon's theme mixin with the light theme's map merged with the
          parts' colours, and under prefers-color-scheme: dark the dark
          theme's map merged with the dark mode's. The application's own
          styles use it after Carbon's, so its custom properties win.
      swiftui:
        names: { light: light, dark: dark }
        code: |
          The generator writes Theme.swift in the target's output: a Color
          per token below, each the light mode's colour or, where the
          system asks for dark, the dark mode's, read through the colour
          scheme of the environment. The app sets the accent as its tint
          and draws its own views with the rest.
  tokens:
    description: The library's theme token each part of the theme takes, a name per token with the part it takes.
    stack:
      nextjs-carbon:
        names:
          text-primary: text
          background: background
          interactive: accent
          focus: accent
          border-interactive: accent
          link-primary: link
          support-error: danger
          text-error: danger
          border-strong-01: border
        code: |
          Each key is a token of Carbon's theme, written as its custom
          property --cds-<token>; each value is a part the ui target's
          settings.tokens maps to a token of the specification's theme.
          Carbon's component tokens, such as button-primary, are resolved
          from its theme after it and keep Carbon's values; so do the hover
          and active shades of every token.
      swiftui:
        names:
          text: text
          background: background
          accent: accent
          link: link
          danger: danger
          border: border
        code: |
          Each key is a static Color of Theme, named for the part it takes;
          each value is a part the ui target's settings.tokens maps to a
          token of the specification's theme. SwiftUI's own controls keep
          the system's colours but for the accent, which the app sets as
          its tint.

tests:
  - { case: theme with a dark mode, scenario: golden, then: "theme.scss holds the light theme with the parts' colours and, under prefers-color-scheme dark, the dark theme with the dark mode's" }
  - { case: part no token takes, scenario: red, then: it is reported and left out }
"""#),
    ("idioms/encryption/encrypted-column.specarch-idiom.yaml", #"""
# yaml-language-server: $schema=https://raw.githubusercontent.com/SpecArch/specarch/main/schema/specarch-idiom-1.0.schema.json
specarchIdiom: "1.0.0"
name: encrypted-column
version: 1.1.0
concern: encryption
stacks: [go, any, postgresql, sqlserver, oracle, mariadb]
reads: [atRest]
description: How a field encrypted at rest is stored and still found.
why: Encryption in the engine keeps the plain value out of backups and dumps; a hash beside it keeps the field usable as a key.
contract:
  rendered-or-refused:
    statement: A field encrypted at rest renders through this idiom on every SQL dialect of the implementation, or generation fails.
    check: document
  key-in-memory:
    statement: The encryption runs in the engine with a session key from locked memory, and a salted hash is kept beside a field looked up by hash.
    check: guidance
parts:
  column:
    description: The encrypted column and its hash.
    stack:
      any:
        names: { hashSuffix: _hash }
        why: The hash is a hex SHA-256 of the salted value, 64 characters, so it can be a key and unique where the ciphertext cannot.
      postgresql:
        names: { ciphertext: BYTEA, hash: CHAR(64) }
      sqlserver:
        names: { ciphertext: VARBINARY(MAX), hash: CHAR(64) }
      oracle:
        names: { ciphertext: BLOB, hash: CHAR(64) }
      mariadb:
        names: { ciphertext: LONGBLOB, hash: CHAR(64) }
      go:
        code: |
          The column holds the ciphertext from the engine's own function
          with the session key; a field with lookup hash gets a companion
          column, its name and _hash, holding a salted hash used for
          equality and uniqueness. dxlib's EncryptionColumnDef with
          HashFieldName, and the per-dialect expressions of
          databases/db/encryption_expression.go, do this.
"""#),
    ("idioms/error-response/error-response.specarch-idiom.yaml", #"""
# yaml-language-server: $schema=https://raw.githubusercontent.com/SpecArch/specarch/main/schema/specarch-idiom-1.0.schema.json
specarchIdiom: "1.0.0"
name: error-response
version: 1.1.0
concern: error-response
stacks: [go, any, dxlib]
reads: [errors]
description: How a refusal is answered, from the design's catalogue of problem types.
why: A client branches on a problem's type, never on its message, so the type and its status are fixed by the design and every refusal has one shape.
sources:
  rfc-9457:
    kind: standard
    title: RFC 9457, Problem Details for HTTP APIs
    edition: "2023"
    author: IETF
    url: https://www.rfc-editor.org/rfc/rfc9457
contract:
  problem-document:
    statement: Every 4xx and 5xx response is an application/problem+json document of a type from the catalogue, with its status.
    check: document
    cites:
      - { source: rfc-9457, clause: "3", says: "A problem details object carries type, title, status, detail and instance." }
  every-refusal-typed:
    statement: Once the catalogue exists, every 4xx and 5xx response of the design names its type.
    check: schema
  validation-lists-fields:
    statement: A validation problem lists each failing field with its reason.
    check: guidance
parts:
  shape:
    description: The body of a refusal.
    stack:
      any:
        code: |
          { "type": "<the type's URI, or about:blank>", "title": "<the type's title>",
            "status": 409, "detail": "<this occurrence>", "instance": "<this request>" }
      dxlib:
        names: { status: status, statusCode: status_code, reason: reason, reasonMessage: reason_message }
        code: |
          { "status": "<the status text>", "status_code": 409, "reason": "<the problem type's name>",
            "reason_message": "<this occurrence>" }
        why: dxlib answers every refusal in this shape today; the problem type's name goes in reason until the runtime answers with a problem document.
      go:
        code: |
          One function writes every problem document from the catalogue's
          name, setting Content-Type to application/problem+json. A library
          that answers in its own shape ({status, status_code, reason,
          reason_message} in dxlib) has its shape rendered from the problem
          until the runtime answers with a problem document.
"""#),
    ("idioms/health/health-endpoint.specarch-idiom.yaml", #"""
# yaml-language-server: $schema=https://raw.githubusercontent.com/SpecArch/specarch/main/schema/specarch-idiom-1.0.schema.json
specarchIdiom: "1.0.0"
name: health-endpoint
version: 1.0.0
concern: health
stacks: [go]
reads: [paths]
description: How a monitor asks a service whether it is up.
why: A monitor needs one cheap request that touches nothing and says which build answered.
contract:
  ping:
    statement: A public operation answers the service's name and version.
    check: guidance
parts:
  ping:
    description: The operation.
    stack:
      go:
        code: GET /ping, public, answering the name and version, as dxlib_module's oam module does.
"""#),
    ("idioms/identifiers/identifiers.specarch-idiom.yaml", #"""
# yaml-language-server: $schema=https://raw.githubusercontent.com/SpecArch/specarch/main/schema/specarch-idiom-1.0.schema.json
specarchIdiom: "1.0.0"
name: identifiers
version: 1.1.0
concern: identifiers
stacks: [go, any]
reads: [entities]
description: The keys a record carries and which of them leave the service.
why: An integer key is fast and must never be guessable from outside; an opaque id is safe to show and slow to index; a record often needs both.
contract:
  columns:
    statement: A table carries the internal key and, when the design exposes one, the public id, under the idiom's column names.
    check: document
  internal-key-stays-in:
    statement: The internal integer key never leaves the service.
    check: guidance
  public-id:
    statement: A public id is opaque, at most 255 characters, and cannot be enumerated.
    check: guidance
parts:
  columns:
    description: The key columns.
    stack:
      any:
        names: { internalKey: id, publicId: uid, nameId: nameid, versionTag: utag }
      go:
        code: |
          id is a 64-bit generated key; uid is the hexadecimal microsecond
          time followed by a UUID, generated in the application or by the
          engine, so it sorts roughly by creation and cannot be guessed;
          nameid is an optional unique human-readable id; utag an optional
          version tag for optimistic writes.
"""#),
    ("idioms/list-operations/paginated-list.specarch-idiom.yaml", #"""
# yaml-language-server: $schema=https://raw.githubusercontent.com/SpecArch/specarch/main/schema/specarch-idiom-1.0.schema.json
specarchIdiom: "1.0.0"
name: paginated-list
version: 1.1.0
concern: list-operations
stacks: [any, dxlib]
reads: [listOf]
description: |
  How an operation that lists an entity takes its search, filter, sort and
  page, and what it answers. The design says which fields may be searched,
  filtered and sorted by and how large a page may be (listOf); this idiom
  gives the names on the wire and the answer's envelope, so every list of
  every service has one shape and one client component reads them all.
why: |
  Every list answers the same four questions: which page, how large, in
  what order, matching what. One shape means one client component and one
  set of tests.

contract:
  page:
    statement: The operation takes a page number from 1 and a page size, and answers the page's records with the total count of records and of pages.
    check: document
  page-size-limit:
    statement: A page size above the maximum of listOf is refused, never cut down silently.
    check: test
  sortable:
    statement: A sort by a field not in sortable is refused, never ignored.
    check: test
  filterable:
    statement: A filter on a field not in filterable is refused, never ignored.
    check: test
  search:
    statement: Free-text search matches any of the searchable fields, case-insensitively.
    check: guidance
  safe-totals:
    statement: The totals are integers a JSON reader holds exactly, at most 2^53 - 1.
    check: document

parts:
  parameters:
    description: The names of the request's parts. A GET takes them as query parameters; any other method takes them as properties of its request body.
    stack:
      any:
        names: { search: search, filter: filter, sort: sort, page: page, pageSize: pageSize }
        code: |
          search is free text. filter is an object whose properties are the
          filterable fields, each matched by equality; in a query it is
          written filter[status]=open (OpenAPI style deepObject). sort is a
          sortable field, ascending, or the field after a minus sign,
          descending. page counts from 1. pageSize has the default and the
          maximum of listOf.
        why: Plain words a client developer reads without a glossary; the deepObject style is the one OpenAPI defines for an object in a query.
      dxlib:
        names: { search: search_text, filter: filter_key_values, sort: order_by, sortField: field_name, sortDirection: direction, page: page_index, pageSize: row_per_page, includeDeleted: is_include_deleted }
        code: |
          Every list is a POST with a JSON body. search_text is free text;
          filter_key_values an object of the filterable fields; order_by a
          list of {field_name, direction}, direction asc or desc; page_index
          counts from 0; row_per_page is the page size; is_include_deleted
          asks for softly deleted records too. These are the names dxlib's
          tables package reads in RequestSearchPagingList.
  envelope:
    description: The answer's shape.
    stack:
      any:
        names: { items: items, totalItems: totalItems, totalPages: totalPages }
        code: |
          { "items": [ ... ], "totalItems": 0, "totalPages": 0 }
        why: The records under one name, so the envelope can grow without breaking a client, and both totals, so a client can draw the pages without counting.
      dxlib:
        names: { items: list.rows, totalItems: list.total_rows, totalPages: list.total_page }
        code: |
          { "list": { "rows": [ ... ], "total_rows": 0, "total_page": 0 } }

tests:
  - { case: page beyond last, scenario: golden, then: an empty page with the true totals }
  - { case: page size above maximum, scenario: red, then: it is refused }
  - { case: sort by a field not sortable, scenario: red, then: it is refused }
  - { case: filter by a field not filterable, scenario: red, then: it is refused }
"""#),
    ("idioms/migrations/migrations.specarch-idiom.yaml", #"""
# yaml-language-server: $schema=https://raw.githubusercontent.com/SpecArch/specarch/main/schema/specarch-idiom-1.0.schema.json
specarchIdiom: "1.0.0"
name: migrations
version: 1.0.0
concern: migrations
stacks: [go]
reads: [entities]
description: How a schema change reaches a database.
why: A migration that edits an older one changes history that other databases already ran.
contract:
  new-files-only:
    statement: A change is a new migration file; a destructive step is in a file of its own.
    check: document
  model-is-source:
    statement: The model is the source and the DDL is derived from it.
    check: guidance
parts:
  files:
    description: The migration files.
    stack:
      go:
        code: |
          The DDL is derived from the model (models.ModelDBTable and
          CreateDDL in dxlib), and a snapshot of the model beside the
          generated SQL shows what changed since the last migration.
"""#),
    ("idioms/pii-logging/pii-in-logs.specarch-idiom.yaml", #"""
# yaml-language-server: $schema=https://raw.githubusercontent.com/SpecArch/specarch/main/schema/specarch-idiom-1.0.schema.json
specarchIdiom: "1.0.0"
name: pii-in-logs
version: 1.0.0
concern: pii-logging
stacks: [go]
reads: [sensitivity]
description: How a personal or secret value is kept out of logs and out of the answers it does not belong in.
why: A log is read by more people than the data it records, and is kept longer.
contract:
  credential-not-answered:
    statement: A credential field never appears in a response unless it is writeOnly.
    check: schema
  masked-in-logs:
    statement: Every personal field is masked by its rule in every log line, request dump and response dump; credential headers are masked whole.
    check: guidance
parts:
  masks:
    description: The mask rule per kind of value.
    stack:
      go:
        names: { partial: MaskPartial, email: MaskEmail, initials: MaskInitials, location: MaskLocation, dump: MaskForLog }
        code: |
          partial keeps a few characters at the front and the back; an email
          keeps two characters of each part; a name keeps the first letter
          of each word; a location is rounded to two decimals. Every dump of
          a request or a response goes through MaskForLog, which applies
          the rule of each field's sensitivity. These are the rules of
          dxlib's utils/utils.go.
"""#),
    ("idioms/request-validation/request-validation.specarch-idiom.yaml", #"""
# yaml-language-server: $schema=https://raw.githubusercontent.com/SpecArch/specarch/main/schema/specarch-idiom-1.0.schema.json
specarchIdiom: "1.0.0"
name: request-validation
version: 1.1.0
concern: request-validation
stacks: [go, any, dxlib]
reads: [paths]
description: |
  How a request is checked before its handler runs: every bound, format,
  enum and required field of the design, with one refusal per failing
  field, and how a field that may be left out differs from one that may be
  null.
why: |
  A handler that receives only valid input has one job. Checking in one
  place, from the design, means no handler forgets a bound and every
  refusal looks the same.
contract:
  constraints-in-document:
    statement: Every bound, format, enum and required field of the design is in the emitted interface document, so the generated server checks it.
    check: document
  red-cases:
    statement: Every boundary of a field has its derived red case, just outside the limit, and its golden case on it.
    check: test
  refusal-names-field:
    statement: A refusal names the path of each failing field, such as customer.email.
    check: guidance
  absent-and-null:
    statement: A field that may be left out (required false) and a field whose value may be null (a type list with null) are told apart, and a handler never reads one as the other, except on a stack whose rendering reads both as one case, not given; there the handler does what the specification says for a value not given, its default or the branch it names.
    check: guidance
parts:
  validation:
    description: Where and in what order the checks run.
    stack:
      go:
        code: |
          Before the handler runs, in this order: a required field is
          present; its value has the declared type (a JSON number for an
          integer arrives as a float without a fraction or as a string of
          digits, since a query string carries only strings); it is inside
          its bounds, matches its format and pattern, and is one of its enum
          values; the children of an object are checked the same way. The
          generated strict server of oapi-codegen does the shape, and a
          middleware the rest, from the OpenAPI document.
        why: dxlib checks the same list in api/api_endpoint_request.go before a handler is called, and its services have relied on it for years.
  absence-and-null:
    description: How a field that may be left out and a field that may be null are held.
    stack:
      go:
        code: |
          Left out only (required false, not nullable): the plain Go type,
          with a presence flag or an accessor the request layer sets, such
          as Has(name); the zero value never stands for "not given". Null
          only (required, a type list with null): a pointer. Both: a pointer
          and the presence flag.
        why: In a REST request, absence and null are two different things a client can send; a pointer alone cannot say which one it was.
      dxlib:
        code: |
          One case, not given. dxlib reads a parameter sent as null and one
          left out alike: its value stays nil and the getter answers
          isExist false, for a nullable-X type and for any parameter that
          is not required. A field that may be null takes dxlib's nullable
          type where its base has one (nullable-string, nullable-int32,
          nullable-int64) and is never required, since a required one would
          refuse the null. The handler reads it with the base getter into
          the plain Go type and a Has flag, and when Has is false it does
          what the specification says for a value not given: takes the
          field's default, or follows the branch the operation names.
        why: In dxlib, nullable means the parameter may be not given, whether left out or sent as null; a handler that tried to tell the two apart would find nothing to tell them by, and the specification's default or branch is what gives "not given" its meaning.
"""#),
    ("idioms/soft-delete/soft-delete.specarch-idiom.yaml", #"""
# yaml-language-server: $schema=https://raw.githubusercontent.com/SpecArch/specarch/main/schema/specarch-idiom-1.0.schema.json
specarchIdiom: "1.0.0"
name: soft-delete
version: 1.1.0
concern: soft-delete
stacks: [go, any]
reads: [deletion]
description: How a softly deleted record is kept and hidden.
why: A delete that can be undone keeps the record for audit and recovery, and must still look like a delete to every caller.
contract:
  column:
    statement: The table carries a boolean deleted column, false by default.
    check: document
  hidden:
    statement: A deleted record is not listed and reads as not found.
    check: test
  hard-delete-separate:
    statement: A hard delete is a separate operation with its own permission.
    check: guidance
parts:
  column:
    description: The flag and the filter.
    stack:
      any:
        names: { deleted: is_deleted }
      go:
        names: { softDelete: RequestSoftDelete, hardDelete: RequestHardDelete }
        code: |
          Every list and read adds is_deleted = false unless the caller asks
          for deleted records and may see them; the delete operation sets
          the flag, as dxlib's RequestSoftDelete does beside
          RequestHardDelete.
"""#),
    ("idioms/transactions/transactions.specarch-idiom.yaml", #"""
# yaml-language-server: $schema=https://raw.githubusercontent.com/SpecArch/specarch/main/schema/specarch-idiom-1.0.schema.json
specarchIdiom: "1.0.0"
name: transactions
version: 1.0.0
concern: transactions
stacks: [go]
reads: [paths]
description: How a change is made all or nothing.
why: Half a change is worse than none, because nothing records that it happened.
contract:
  one-per-change:
    statement: One transaction per operation that changes data, with its audit entry inside it, rolled back on any error.
    check: guidance
parts:
  transaction:
    description: The transaction and its forms.
    stack:
      go:
        code: |
          Begin with the database's transaction (DXDatabaseTx through
          TransactionBegin in dxlib), use the Tx forms of insert, update and
          delete, and commit only when the handler returns without an
          error; a panic or an error rolls back.
"""#),
    ("idioms/type-rendering/type-rendering.specarch-idiom.yaml", #"""
# yaml-language-server: $schema=https://raw.githubusercontent.com/SpecArch/specarch/main/schema/specarch-idiom-1.0.schema.json
specarchIdiom: "1.0.0"
name: type-rendering
version: 1.4.3
concern: type-rendering
stacks: [go, postgresql, sqlserver, oracle, mariadb, any]
reads: [entities]
description: |
  What each field type of the design becomes on a stack: a Go type, and a
  column type on PostgreSQL, SQL Server, Oracle and MariaDB. The design
  says what a value is (type, format, width, precision and scale, null);
  this idiom says how each stack holds it. A row matches a field by its
  JSON type, its format, whether it is an enum, and its width or precision;
  the first row that matches renders it.
why: |
  One design type, many targets. The rows are kept where the readers are,
  a generator and the agent that writes the code, so a field is rendered
  the same way in every service on the stack. The SQL rows are the ones a
  library proven in production carries, with the reasons it wrote next to
  them, and changed where SpecArch's types say more.

sources:
  oracle-data-types:
    kind: standard
    title: Oracle Database SQL Language Reference, Data Types
    edition: "19c"
    author: Oracle
    url: https://docs.oracle.com/en/database/oracle/oracle-database/19/sqlrf/Data-Types.html
  oracle-max-string-size:
    kind: standard
    title: Oracle Database Reference, MAX_STRING_SIZE
    edition: "19c"
    author: Oracle
    url: https://docs.oracle.com/en/database/oracle/oracle-database/19/refrn/MAX_STRING_SIZE.html
  oracle-lob-restrictions:
    kind: standard
    title: Oracle Database SecureFiles and Large Objects Developer's Guide, LOB Restrictions
    edition: "23ai"
    author: Oracle
    url: https://docs.oracle.com/en/database/oracle/oracle-database/23/adlob/LOB-restrictions.html
  sqlserver-nvarchar:
    kind: standard
    title: nchar and nvarchar (Transact-SQL)
    author: Microsoft
    url: https://learn.microsoft.com/en-us/sql/t-sql/data-types/nchar-and-nvarchar-transact-sql
  postgresql-uuid-functions:
    kind: standard
    title: PostgreSQL Documentation, UUID Functions
    edition: "17"
    author: The PostgreSQL Global Development Group
    url: https://www.postgresql.org/docs/17/functions-uuid.html
  sqlserver-newid:
    kind: standard
    title: NEWID (Transact-SQL)
    author: Microsoft
    url: https://learn.microsoft.com/en-us/sql/t-sql/functions/newid-transact-sql
  mariadb-uuid:
    kind: standard
    title: MariaDB Server Documentation, UUID
    author: MariaDB
    url: https://mariadb.com/kb/en/uuid/
  mariadb-create-table:
    kind: standard
    title: MariaDB Server Documentation, CREATE TABLE, DEFAULT Column Option
    author: MariaDB
    url: https://mariadb.com/kb/en/create-table/#default-column-option
  mariadb-utc-timestamp:
    kind: standard
    title: MariaDB Server Documentation, UTC_TIMESTAMP
    author: MariaDB
    url: https://mariadb.com/kb/en/utc_timestamp/
  mariadb-date-format:
    kind: standard
    title: MariaDB Server Documentation, DATE_FORMAT
    author: MariaDB
    url: https://mariadb.com/kb/en/date_format/
  sqlserver-trailing-spaces:
    kind: standard
    title: How SQL Server compares strings with trailing spaces
    author: Microsoft
    url: https://support.microsoft.com/en-us/topic/inf-how-sql-server-compares-strings-with-trailing-spaces-b62b1a2d-27d3-4260-216d-a605719003b0
  ieee-754:
    kind: standard
    title: IEEE Standard for Floating-Point Arithmetic, IEEE 754
    edition: "2019"
    author: IEEE

contract:
  every-field-rendered:
    statement: Every field of every entity has a row for every stack of the implementation file that this idiom renders.
    check: schema
  exact-decimal:
    statement: A decimal renders as an exact decimal on every stack, and never as a binary floating-point number; a money amount is a decimal.
    check: document
    why: A binary float cannot hold most decimal fractions exactly, so a sum of amounts drifts by fractions of a cent.
    cites:
      - { source: ieee-754, says: "Binary formats represent a value as a binary significand times a power of two, so 0.1 has no exact binary representation." }
  nullable-column:
    statement: An entity field that is nullable, or not in the entity's required list, renders as a nullable column; every other field renders as NOT NULL.
    check: document
  enum-as-text:
    statement: An enum renders as text as wide as its longest value, with a check constraint on its values, never as a native enum type.
    check: document
    why: The native enum types of PostgreSQL and MariaDB make renaming or removing a value a change of the column's type; text with a check constraint changes with one constraint.
  enum-exact-value:
    statement: The check of an enum column accepts only the values as the design writes them. It refuses another case and a trailing space on every SQL stack. A space after the longest value of the enum does not fit the column, so PostgreSQL, MariaDB and SQL Server cut it and store the value, and Oracle refuses the row. A list of enum values has no check of its words on any SQL stack, so the code that writes the list checks each of them.
    check: document
    why: A comparison under the collation of the column follows the database, not the design. MariaDB's usual collations ignore case and pad trailing spaces. SQL Server pads trailing spaces under every collation, and its usual collations ignore case. A check of each word of a list needs a subquery over the list, which a check constraint of SQL Server cannot hold.
  oracle-varchar2:
    statement: On Oracle, text renders as VARCHAR2 with character length semantics, never as VARCHAR.
    check: document
  key-width:
    statement: A key or a unique text column is at most 255 characters wide.
    check: document
    why: MariaDB with utf8mb4 indexes at most 3072 bytes, and 255 characters fit. SQL Server keeps at most 900 bytes in a primary key and 1700 in another index, and a character takes at most 4. So 255 characters always fit a unique constraint, and 225 always fit a primary key. A generator warns at a key that can take more.
  absent-and-null:
    statement: A field that may be left out of a request and a field whose value may be null are two things, and each stack renders them apart.
    check: guidance

parts:
  types:
    description: The rows, per stack.
    stack:
      go:
        libraries:
          github.com/shopspring/decimal:
            version: v1.4.0
            licence: MIT
            purpose: Exact decimal arithmetic for decimal fields, money included.
        rows:
          - { type: string, enum: true, render: "a named string type with one constant per value" }
          - type: string
            format: decimal
            render: decimal.Decimal
            why: The standard library has no exact decimal type, and neither float64 nor int64 holds an amount of a currency with many zeros and an exact fraction; shopspring/decimal does, with arbitrary precision.
          - { type: string, format: int64, render: int64 }
          - { type: string, format: uint64, render: uint64 }
          - { type: string, format: date-time, render: time.Time }
          - { type: string, format: date, render: time.Time, why: "The standard library has no calendar date type; the date is a time.Time at midnight UTC, and only its year, month and day are read." }
          - { type: string, format: time, render: string, why: "The standard library has no time-of-day type; the value stays the RFC 3339 partial time, HH:MM:SS." }
          - { type: string, format: duration, render: time.Duration }
          - { type: string, format: byte, render: "[]byte" }
          - { type: string, format: binary, render: "[]byte" }
          - { type: string, render: string }
          - { type: integer, format: int32, render: int32 }
          - { type: integer, format: int64, render: int64 }
          - { type: integer, format: uint64, render: uint64 }
          - { type: number, render: float64 }
          - { type: boolean, render: bool }
          - { type: array, render: "[]{items}" }
          - type: object
            render: "the entity's or the schema's struct; for a map, an object with additionalProperties a field and no properties, map[string] and its values' rendering, a pointer for a value that may be null; map[string]any for an object without properties or with additionalProperties true"
            why: encoding/json writes a map as a JSON object, each key as text, so map[string]T holds a map of the design with its values typed and refuses a value of another type when it decodes.
      postgresql:
        rows:
          - { type: string, enum: true, render: "VARCHAR({longestValue})", check: "{column} IN ({values})" }
          - { type: string, format: decimal, precisionAtMost: 1000, render: "NUMERIC({precision},{scale})" }
          - { type: string, format: int64, render: BIGINT }
          - { type: string, format: uint64, render: "NUMERIC(20,0)", why: "BIGINT is signed, so an unsigned 64-bit value above 2^63 - 1 needs twenty digits." }
          - { type: string, format: date-time, render: TIMESTAMP WITH TIME ZONE }
          - { type: string, format: date, render: DATE }
          - { type: string, format: time, render: TIME }
          - { type: string, format: duration, render: INTERVAL }
          - { type: string, format: uuid, render: UUID }
          - { type: string, format: byte, render: BYTEA }
          - { type: string, format: binary, render: BYTEA }
          - { type: string, maxLengthAtMost: 10485760, render: "VARCHAR({maxLength})" }
          - { type: string, render: TEXT }
          - { type: integer, format: int32, render: INT }
          - { type: integer, format: int64, render: BIGINT }
          - { type: integer, format: uint64, render: "NUMERIC(20,0)" }
          - { type: number, render: DOUBLE PRECISION }
          - { type: boolean, render: BOOLEAN }
          - { type: array, render: "{items}[]", why: "PostgreSQL has array columns, so a list is one." }
          - { type: object, render: JSONB }
      sqlserver:
        rows:
          - type: string
            enum: true
            render: "NVARCHAR({longestValue})"
            check: "{column} COLLATE Latin1_General_100_BIN2 IN ({values}) AND {column} NOT LIKE '% '"
            why: |
              A binary collation compares the case, whatever the collation of
              the database is. SQL Server pads trailing spaces in = and IN
              under every collation, so a binary one included accepts 'open '
              for 'open'; LIKE keeps the trailing space of its pattern.
            cites:
              - { source: sqlserver-trailing-spaces, says: "The SQL Server Database Engine follows the ANSI/ISO SQL-92 specification (Section 8.2, Comparison Predicate, General rules #3) on how to compare strings with spaces. The ANSI standard requires padding for the character strings used in comparisons so that their lengths match before comparing them." }
          - type: string
            format: decimal
            precisionAtMost: 38
            render: "DECIMAL({precision},{scale})"
            why: 38 digits is SQL Server's ceiling; a wider decimal has no row and is refused.
          - { type: string, format: int64, render: BIGINT }
          - { type: string, format: uint64, render: "DECIMAL(20,0)" }
          - { type: string, format: date-time, render: DATETIMEOFFSET }
          - { type: string, format: date, render: DATE }
          - { type: string, format: time, render: TIME }
          - { type: string, format: duration, render: "VARCHAR(32)", why: "SQL Server has no interval type; the value is ISO 8601 duration text." }
          - { type: string, format: uuid, render: UNIQUEIDENTIFIER }
          - { type: string, format: byte, render: "VARBINARY(MAX)" }
          - { type: string, format: binary, render: "VARBINARY(MAX)" }
          - type: string
            maxLengthAtMost: 2000
            render: "NVARCHAR({maxBytePairs})"
            why: |
              VARCHAR holds the code page of the column's collation unless the
              collation is a UTF-8 one, so it can lose characters. NVARCHAR
              holds Unicode on every collation. Its width counts byte-pairs,
              and a character outside the basic plane, such as an emoji, takes
              two. So the width is two for each character of maxLength, and
              2000 characters is the most that the largest width, 4000, always
              holds. The column also takes a longer text of the basic plane,
              and the service refuses it.
            cites:
              - { source: sqlserver-nvarchar, says: "nvarchar [ ( n | max ) ]: n defines the string size in byte-pairs, and can be a value from 1 through 4,000. max indicates that the maximum storage size is 2^31-1 bytes." }
          - { type: string, render: "NVARCHAR(MAX)", why: "NVARCHAR(n) cannot always hold text of more than 2000 characters. SQL Server cannot index such a column." }
          - { type: integer, format: int32, render: INT }
          - { type: integer, format: int64, render: BIGINT }
          - { type: integer, format: uint64, render: "DECIMAL(20,0)" }
          - { type: number, render: FLOAT }
          - { type: boolean, render: BIT }
          - { type: array, render: "NVARCHAR(MAX)", check: "ISJSON({column}) = 1", why: "SQL Server has no array type; the list is JSON text, a documented representation rather than a silent loss." }
          - { type: object, render: "NVARCHAR(MAX)", check: "ISJSON({column}) = 1" }
      oracle:
        settings:
          maxStringSize: standard
        rows:
          - { type: string, enum: true, render: "VARCHAR2({longestValue} CHAR)", check: "{column} IN ({values})" }
          - type: string
            format: decimal
            precisionAtMost: 38
            render: "NUMBER({precision},{scale})"
            why: 38 digits is Oracle's ceiling; a wider decimal has no row and is refused.
          - { type: string, format: int64, render: "NUMBER(19)" }
          - { type: string, format: uint64, render: "NUMBER(20)" }
          - { type: string, format: date-time, render: TIMESTAMP WITH TIME ZONE }
          - { type: string, format: date, render: DATE, why: "Oracle's DATE also holds a time of day; a date field keeps it at midnight." }
          - { type: string, format: time, render: "INTERVAL DAY(0) TO SECOND(0)", why: "Oracle has no time-of-day type; an interval from midnight compares and sorts as a time does, which a DATE on a fixed day only does by convention." }
          - { type: string, format: duration, render: INTERVAL DAY TO SECOND }
          - { type: string, format: uuid, render: "VARCHAR2(36 CHAR)" }
          - { type: string, format: byte, render: BLOB }
          - { type: string, format: binary, render: BLOB }
          - type: string
            maxLengthAtMost: 1000
            render: "VARCHAR2({maxLength} CHAR)"
            why: |
              VARCHAR2 is Oracle's text type; VARCHAR is reserved and must not
              be used. Its limit is in bytes: 4000 under MAX_STRING_SIZE =
              STANDARD, the default, and 32767 under EXTENDED. A length in
              characters is a limit, not a capacity, since a character may take
              four bytes, so 1000 characters is the most a column always holds
              under STANDARD (8191 under EXTENDED, which a project sets in an
              override of this part).
            cites:
              - { source: oracle-data-types, clause: VARCHAR2 Data Type, says: "Maximum size is 32767 bytes or characters if MAX_STRING_SIZE = EXTENDED; 4000 bytes or characters if MAX_STRING_SIZE = STANDARD. The value of size in characters is a length constraint, not guaranteed capacity: to always store size characters, use a size of at most 8191 if EXTENDED, or 1000 if STANDARD." }
              - { source: oracle-max-string-size, says: "The default value is STANDARD, under which the limits before Oracle Database 12c apply: 4000 bytes for VARCHAR2." }
          - type: string
            render: CLOB
            why: |
              Text wider than VARCHAR2 can always hold. It costs: a CLOB cannot
              be part of an ordinary index key, cannot appear in ORDER BY,
              GROUP BY, DISTINCT or a join, and cannot be compared with = or
              IN in SQL, so such a field is never a key, a sort field or a
              filter by equality.
            cites:
              - { source: oracle-lob-restrictions, says: "LOB columns cannot be specified in an ORDER BY clause, a GROUP BY clause, an aggregate function, SELECT DISTINCT, a join, or as part of an index key." }
          - { type: integer, format: int32, render: "NUMBER(10)" }
          - { type: integer, format: int64, render: "NUMBER(19)" }
          - { type: integer, format: uint64, render: "NUMBER(20)" }
          - { type: number, render: BINARY_DOUBLE }
          - { type: boolean, render: "NUMBER(1)", check: "{column} IN (0, 1)" }
          - { type: array, render: CLOB, check: "{column} IS JSON", why: "Oracle has no array column type; the list is JSON text, a documented representation rather than a silent loss." }
          - { type: object, render: CLOB, check: "{column} IS JSON" }
      mariadb:
        rows:
          - type: string
            enum: true
            render: "VARCHAR({longestValue})"
            check: "CONVERT({column} USING utf8mb4) COLLATE utf8mb4_nopad_bin IN ({values})"
            why: |
              A column that names no collation takes the server's, which
              ignores case and accents and pads trailing spaces.
              utf8mb4_nopad_bin compares code points and counts trailing
              spaces. The value is converted to utf8mb4 first, which holds
              every character set that a column may have.
          - type: string
            format: decimal
            precisionAtMost: 65
            render: "DECIMAL({precision},{scale})"
            why: 65 digits is MariaDB's ceiling; a wider decimal has no row and is refused.
          - { type: string, format: int64, render: BIGINT }
          - { type: string, format: uint64, render: BIGINT UNSIGNED }
          - type: string
            format: date-time
            render: "VARCHAR(35)"
            why: MariaDB has no column type that keeps an offset, as DATETIME drops it and TIMESTAMP reads through the session's time zone. Fixed-width UTC text with nine fractional digits, 2006-01-02T15:04:05.000000000Z, is the one form whose byte order is time order, which ORDER BY, BETWEEN, MIN and MAX depend on.
          - { type: string, format: date, render: DATE }
          - { type: string, format: time, render: TIME }
          - { type: string, format: duration, render: "VARCHAR(32)", why: "MariaDB has no interval type; the value is ISO 8601 duration text." }
          - { type: string, format: uuid, render: "CHAR(36)" }
          - { type: string, format: byte, render: LONGBLOB }
          - { type: string, format: binary, render: LONGBLOB }
          - { type: string, maxLengthAtMost: 8000, render: "VARCHAR({maxLength})" }
          - { type: string, render: LONGTEXT, why: "A row of MariaDB holds at most 65535 bytes across its VARCHAR columns, so wider text goes out of the row." }
          - { type: integer, format: int32, render: INT }
          - { type: integer, format: int64, render: BIGINT }
          - { type: integer, format: uint64, render: BIGINT UNSIGNED }
          - { type: number, render: DOUBLE }
          - { type: boolean, render: BOOLEAN }
          - { type: array, render: JSON, why: "MariaDB has no array column type; the list is JSON text, a documented representation rather than a silent loss." }
          - { type: object, render: JSON }

  defaults:
    description: |
      The literals a column default is written with on each dialect, and the
      expression of each generatedDefault of the design: identifier, a new
      random UUID, and currentTime, the instant the record is written. A
      reader of a catalogue writes generatedDefault only where the
      catalogue's expression is the one named here; any other expression
      stays a question.
    stack:
      postgresql:
        names: { "true": "true", "false": "false", identifier: gen_random_uuid(), currentTime: CURRENT_TIMESTAMP }
        cites:
          - { source: postgresql-uuid-functions, says: "gen_random_uuid () returns uuid: generates a version 4 (random) UUID." }
      sqlserver:
        names: { "true": "1", "false": "0", identifier: NEWID(), currentTime: SYSDATETIMEOFFSET() }
        cites:
          - { source: sqlserver-newid, says: "NEWID creates a unique value of type uniqueidentifier." }
      oracle:
        names: { "true": "1", "false": "0", currentTime: SYSTIMESTAMP }
        why: |
          Oracle refuses DEFAULT after NOT NULL, so a generator writes the
          default first, as dxlib does. It has no identifier: a uuid is
          VARCHAR2(36 CHAR) here, and SYS_GUID gives 16 raw bytes that are
          not a version 4 UUID, so a project names its own expression in an
          override of this part.
      mariadb:
        names: { "true": "true", "false": "false", identifier: (UUID()), currentTime: "(DATE_FORMAT(UTC_TIMESTAMP(6), '%Y-%m-%dT%H:%i:%s.%f000Z'))" }
        why: |
          UUID gives the 36-character text form a uuid's CHAR(36) column
          holds; an expression default is written in parentheses.
          currentTime fills a date-time, which is VARCHAR(35) UTC text with
          nine fractional digits here, so it is written in that form:
          CURRENT_TIMESTAMP in a text column gives the server's own form,
          2006-01-02 15:04:05 in the session's time zone with no fraction,
          which sorts apart from every other value of the column. The
          server keeps microseconds, so the last three digits are zeros.
        cites:
          - { source: mariadb-uuid, says: "UUID returns a Universally Unique Identifier as a string of five hexadecimal numbers, aaaaaaaa-bbbb-cccc-dddd-eeeeeeeeeeee." }
          - { source: mariadb-create-table, says: "The DEFAULT clause takes an expression or a function." }
          - { source: mariadb-utc-timestamp, says: "Returns the current UTC date and time." }
          - { source: mariadb-date-format, says: "%f: Microseconds (6 digits)." }

  money:
    description: How a money amount is declared, so that every stack holds it exactly.
    stack:
      any:
        code: |
          A money amount is a decimal: type string, format decimal, with the
          precision and scale the field needs. For a currency with many
          zeros, precision 23 and scale 4 holds 19 integer digits and 4
          decimals, which fits the 38-digit ceiling of SQL Server and Oracle
          and the 65 of MariaDB. The currency is a field of its own, or fixed
          by the design, never part of the type.
        why: Large amounts with an exact fraction overflow a 64-bit integer of minor units once the fraction is kept, and a double loses digits; a decimal of declared precision holds both on every stack.
      go:
        libraries:
          github.com/shopspring/decimal:
            version: v1.4.0
            licence: MIT
            purpose: Exact decimal arithmetic for money.
        code: |
          A money field is a decimal.Decimal. It is read with
          decimal.NewFromString from the JSON string, never through a
          float64, and written back as a string, which is the library's
          default JSON form. Arithmetic stays in decimal.Decimal (Add, Sub,
          Mul, and Round or RoundBank to the field's scale before storing);
          converting to float64 or int64 on the way is the mistake this
          rendering exists to prevent. At the database driver, the value
          goes in and out as the NUMERIC text, not as a float.
        why: This is how dxlib carries money, with the same library, because Go's built-in number types cannot hold a large amount of a currency with many zeros and an exact fraction at once.

  absence-and-null:
    description: A field left out of a request against a field whose value is null.
    why: |
      They are two ideas. required false on a request field says the caller
      may leave the field out; a type list with null says the value may be
      null. A REST parameter that may be absent need not be a pointer in Go,
      because the request layer records whether it was given. A library
      whose type names say "nullable" for a parameter that may be left out
      is describing absence, and maps to required false, not to a type list
      with null.
    stack:
      any:
        code: |
          JSON: an absent field has no key; a null field has the key with the
          value null. JavaScript: undefined against null; never treat one as
          the other. SQL: a nullable column holds null; absence has no column
          of its own, so an entity field that is not required is a nullable
          column, as one that is nullable is.
      go:
        code: |
          Absent only (required false, not nullable): the plain type, with a
          presence flag or an accessor the request layer sets, such as
          Has(name). Null only (required, type list with null): a pointer, or
          a sql.Null type at the storage layer. Both: a pointer and the
          presence flag. Never a pointer to say only that a field may be left
          out.

  wire:
    description: How a value travels in JSON and is read in JavaScript.
    stack:
      any:
        code: |
          The design already says how each value travels: a decimal and a
          64-bit integer above 2^53 as a JSON string, everything else as its
          JSON type. In JavaScript a decimal string is never turned into a
          Number, since a Number is a binary double and loses digits; it is
          kept as text, or read into an exact decimal type. A 64-bit integer
          carried as a string is read as a BigInt.
        cites:
          - { source: ieee-754, says: "A binary64 value has a 53-bit significand, so integers above 2^53 and most decimal fractions are not exact." }
"""#),
    ("idioms/ui-components/ui-components.specarch-idiom.yaml", #"""
# yaml-language-server: $schema=https://raw.githubusercontent.com/SpecArch/specarch/main/schema/specarch-idiom-1.0.schema.json
specarchIdiom: "1.0.0"
name: ui-components
version: 1.12.0
concern: ui-components
stacks: [nextjs-carbon, swiftui, vue-htm]
reads: [pages]
description: |
  What draws each page kind and each field type of a front end: on the
  web, Next.js's app router and IBM's Carbon design system, or Vue's
  runtime-only build with htm and no build step; on the iPhone,
  SwiftUI. The design says what a page holds and how it behaves (pages,
  menus); this idiom names, per thing drawn, the component, where it is
  imported from, the schema type it takes and the keys of that schema, so
  a generated page is data handed to a component. The shipped renderings
  draw with plain Carbon and with plain SwiftUI, through thin components
  the generator writes once per application under its screens folder. A
  project that draws through a library of its own overrides the parts,
  naming its package, its components and the keys its schemas use.
why: |
  A screen built by hand and a generated one look and work alike only when
  both are drawn by the same components. Naming them in one idiom keeps
  the components out of the design, lets a project swap in its own library
  part by part with the reason, and leaves the generator one place to read.

contract:
  guard:
    statement: A page opens only to someone who holds its permission, and shows its failed state to anyone else without calling its operation.
    check: test
  menu:
    statement: A menu entry is shown only to someone who holds the permission of the page it opens, read from the same permission as the page's guard.
    check: test
  schema-data:
    statement: A page's schema file holds data only, one object literal typed with satisfies by its part's schemaType; a behaviour data cannot say is a hook imported from a file the generator never writes.
    check: document
  strings:
    statement: Every text a page shows is a string key with an entry in the strings file, in the specification's language and in every translation the settings name; a key without an entry in one fails generation.
    check: document
  validation:
    statement: A field is checked by the JSON Schema keywords of its property, as the specification writes them, before the request is sent.
    check: document
  no-form-library:
    statement: The generated code adds no form or state library; a project whose components use one keeps it inside its own library, behind its override.
    check: guidance

parts:
  application:
    description: The packages every generated screen imports, and where the components that read the schemas live.
    stack:
      nextjs-carbon:
        libraries:
          next: { version: 16.4.5, licence: MIT, purpose: "the app router, server routes and the build" }
          react: { version: 19.3.0, licence: MIT, purpose: rendering }
          react-dom: { version: 19.3.0, licence: MIT, purpose: rendering }
          "@carbon/react": { version: 1.118.0, licence: Apache-2.0, purpose: the components }
          "@carbon/styles": { version: 1.117.0, licence: Apache-2.0, purpose: the styles }
          "@carbon/icons-react": { version: 11.90.0, licence: Apache-2.0, purpose: icons }
        names: { components: "@/screens", carbon: "@carbon/react" }
        code: |
          The generator writes the components that read the schemas once per
          application, under screens/ in the target's output, built on
          @carbon/react only, and imports them as @/screens, the path alias
          a Next.js TypeScript project maps to its root. The versions are
          the ones checked; the example's package.json pins the newest at
          the time and the implementation file records them.
      swiftui:
        names: { components: Screens, swiftui: SwiftUI }
        code: |
          The generator writes the components that read the schemas once
          per package, under Sources/<module>/Screens in the target's
          output, built on SwiftUI and Foundation alone, so the package
          takes no dependency; components is the module the pages import
          nothing from, since they are in it, and the name a project's own
          library replaces in an override.
      vue-htm:
        names: { components: ./screens, vue: Vue, htm: htm }
        code: |
          The generator writes the components that read the pages once per
          application, under screens/ in the target's output, as ES modules on
          Vue's runtime-only build and htm alone, which index.html loads as the
          globals Vue and htm from the files the implementation file vendors under
          libraries.vue.files and libraries.htm.files, each with its integrity.
          components is the folder the pages' data is drawn by, and the name a
          project's own library replaces part by part in an override; a part that
          names a module under import is drawn from that module instead.
  list-page:
    description: A page of kind list.
    stack:
      nextjs-carbon:
        names: { component: ListPage, schemaType: ListPageSchema, carbonTable: Table, carbonToolbar: TableToolbar, carbonSearch: TableToolbarSearch, carbonPagination: Pagination, carbonRowMenu: OverflowMenu, carbonColumns: MultiSelect, title: title, permission: permission, source: source, columns: columns, filters: filters, search: search, actions: actions, rowActions: rowActions, select: select, pageSize: pageSize, pageSizes: pageSizes, empty: empty, filteredEmpty: filteredEmpty, failed: failed, wire: wire }
        code: |
          The rows of source in a Carbon Table under a TableToolbar with the
          search, the column picker, a refresh that keeps the page and the
          actions that open a page whose route takes no parameter; the
          filters in a form above it; the page under it in Pagination, the
          page size from listOf. The service pages, sorts, searches and
          filters, through the paginated-list idiom's names on the wire. columns are the page's
          columns in order, each with its title key and whether it sorts
          and stays on a compact screen; each row's actions are in an
          OverflowMenu, offered while their rule holds for the row and their
          permission is held: one that runs an operation after its
          confirmation in a Modal that asks for the reason it sends, and one
          that opens a page whose route takes a parameter as a link, its
          route filled from the row's fields its with names.
          import, when a part names one, is where its component and schema
          type come from in place of the application's components.
      swiftui:
        names: { component: ListPage, schemaType: ListPageSchema, swiftuiList: List, swiftuiSearch: searchable, swiftuiMenu: Menu, swiftuiColumns: Toggle, swiftuiRefresh: refreshable, swiftuiPicker: Picker, title: title, permission: permission, source: source, columns: columns, filters: filters, search: search, actions: actions, rowActions: rowActions, select: select, pageSize: pageSize, pageSizes: pageSizes, empty: empty, filteredEmpty: filteredEmpty, failed: failed, wire: wire }
        code: |
          The rows of source in a List, each row its columns' values in a
          row of labels, with searchable for the search, a toolbar Menu
          for the column picker, the actions that open a page whose route
          takes no parameter and the page sizes, refreshable to read the
          page again, and the filters in a Section above the rows; the
          page after the last row with the row count under it. The service
          pages, sorts, searches and filters, through the paginated-list
          idiom's names on the wire, a sort chosen from a Picker of the
          sortable columns. Each row's actions are in a swipe Menu,
          offered while their rule holds for the row and their permission
          is held: one that runs an operation after its confirmation in a
          confirmationDialog that asks for the reason it sends, and one
          that opens a page whose route takes a parameter as a
          NavigationLink, its route filled from the row's fields its with
          names.
      vue-htm:
        names: { component: ListPage, table: DataTable, tableModule: ./DataTable.js, title: title, permission: permission, source: source, columns: columns, filters: filters, search: search, actions: actions, rowActions: rowActions, select: select, pageSize: pageSize, pageSizes: pageSizes, empty: empty, filteredEmpty: filteredEmpty, failed: failed, wire: wire }
        code: |
          The rows of source in the table component table, imported from
          tableModule by screens/table.js, which the generator writes so that the
          project's table replaces the shipped one by this part alone: DataTable, a
          plain HTML table, unless the override names another. The table takes the
          props columns (each its field, its title as text, whether it sorts and
          whether it stays on a compact screen), rows, sort (the field and whether
          it descends, or null), rowKey (a function of the row and its index),
          label and actionsLabel, emits sort with a column's field when its heading
          is chosen, and draws each cell through its cell slot (the row, the column
          and the index) and each row's actions through its actions slot (the row
          and the index) when the page gives one; a
          table that honours this contract, such as a virtual table of a component
          library wrapped in a module the project writes, replaces the shipped one
          with no other change. Above it the search, the column picker, a refresh
          that keeps the page and the actions that open a page whose route takes
          no parameter; the filters in a form above those; the page and the page
          size under it. The service pages, sorts, searches and filters, through
          the paginated-list idiom's names on the wire, every call through
          api.call with the operation's name. Each row's actions are offered while
          their rule holds for the row and their permission is held: one that runs
          an operation after its confirmation in the confirm dialog, which asks for
          the reason it sends, and one that opens a page whose route takes a
          parameter as a link, its route filled from the row's fields its with
          names.
  form-page:
    description: A page of kind form, which creates a record or, with source, loads one and changes it.
    stack:
      nextjs-carbon:
        names: { component: FormPage, schemaType: FormPageSchema, carbonForm: Form, carbonSection: FormGroup, carbonTabs: Tabs, carbonSteps: ProgressIndicator, carbonSubmit: Button, carbonError: InlineNotification, carbonRows: FormGroup, carbonRemove: Button, title: title, permission: permission, source: source, submit: submit, layout: layout, sections: sections, rows: rows, checks: checks, failed: failed, events: events }
        code: |
          The sections in a Form, each a FormGroup under its title, laid
          out as the ui target's settings.layouts say: on one page, as
          Tabs, or as steps under a ProgressIndicator, each step checked
          before the next. A form with source loads its record first, its
          path filled from the route's parameters. Each field is drawn by
          its field part, read-only or hidden while its rule holds, and
          checked by its keywords, its second entry and the page's checks
          before the request is sent with the fields its body takes, an
          idempotency key in the header the operation names, kept
          while a request goes unanswered and chosen anew after an answer. A refusal shows under the field it names or in
          an InlineNotification, and a success leads where onSubmitted
          says. A field the settings name under hooks starts with the
          value of the hook of its name, which page.tsx imports from
          page.hooks.ts beside it, a file the project writes, typed
          FieldHook: (record) => string.

          Child rows follow the sections, each set in a FormGroup under
          its title: the loaded rows read-only, and the rows added on the
          form drawn inline by their field parts, each with a Button that
          removes it, up to the maximum, loaded and added together. Each
          added row is checked by its fields' keywords, and the rows are
          sent as the array of the body named for the relation, each with
          the fields its items take; a loaded row is never sent.
      swiftui:
        names: { component: FormPage, schemaType: FormPageSchema, swiftuiForm: Form, swiftuiSection: Section, swiftuiTabs: TabView, swiftuiSteps: ProgressView, swiftuiSubmit: Button, swiftuiError: Text, swiftuiRows: Section, swiftuiRemove: Button, title: title, permission: permission, source: source, submit: submit, layout: layout, sections: sections, rows: rows, checks: checks, failed: failed, events: events }
        code: |
          The sections in a Form, each a Section under its title, laid out
          as the ui target's settings.layouts say: on one page, as a
          TabView, or as steps under a ProgressView, each step checked
          before the next. A form with source loads its record first, its
          path filled from the route's parameters. Each field is drawn by
          its field part, read-only or hidden while its rule holds, and
          checked by its keywords, its second entry and the page's checks
          before the request is sent with the fields its body takes, an
          idempotency key in the header the operation names, kept while a
          request goes unanswered and chosen anew after an answer. A
          refusal shows under the field it names or above the form, and a
          success leads where onSubmitted says. A field the settings name
          under hooks starts with the value of the hook of its name, which
          the page's view reads from the member of its name of
          <Page>Hooks beside it, a type the project writes, so a missing
          hook fails the build.

          Child rows follow the sections, each set in a Section under its
          title: the loaded rows read-only, and the rows added on the form
          drawn inline by their field parts, each with a Button that
          removes it, up to the maximum, loaded and added together. Each
          added row is checked by its fields' keywords, and the rows are
          sent as the array of the body named for the relation, each with
          the fields its items take; a loaded row is never sent.
      vue-htm:
        names: { component: FormPage, title: title, permission: permission, source: source, submit: submit, layout: layout, sections: sections, rows: rows, checks: checks, failed: failed, events: events }
        code: |
          The sections in a form element, each a fieldset under its title as its
          legend, laid out as the ui target's settings.layouts say: on one page, as
          tabs, or as steps, each step checked before the next. A form with source
          loads its record first, through api.call with its operation and the
          route's parameters. Each field is drawn by its field part, read-only or
          hidden while its rule holds, and checked by its keywords, its second
          entry and the page's checks before the request is sent with the fields
          its body takes, an idempotency key in the header the operation names,
          kept while a request goes unanswered and chosen anew after an answer. A
          refusal shows under the field it names or above the form, and a success
          leads where onSubmitted says. A field the settings name under hooks
          starts with the value of the hook of its name, a named export of
          hooks/<page>.js beside the pages, a module the project writes and app.js
          imports when the form opens, so a missing hook is said on the page.

          Child rows follow the sections, each set in a fieldset under its title:
          the loaded rows read-only in a table, and the rows added on the form
          drawn inline by their field parts, each with a button that removes it,
          up to the maximum, loaded and added together. Each added row is checked
          by its fields' keywords, and the rows are sent as the array of the body
          named for the relation, each with the fields its items take; a loaded
          row is never sent.
  view-page:
    description: A page of kind view, one record's sections read-only.
    stack:
      nextjs-carbon:
        names: { component: ViewPage, schemaType: ViewPageSchema, carbonList: StructuredListWrapper, carbonRow: StructuredListRow, carbonActions: ButtonSet, carbonDialog: Modal, title: title, permission: permission, source: source, sections: sections, actions: actions, operations: operations }
        code: |
          The record source answers, its path filled from the route's
          parameters, each section a StructuredList of label and value
          under its title, a field hidden while its rule holds for the
          record. The actions that open a page are buttons, offered to
          whoever holds their permission, their route's parameters taken
          from the record's fields of their names or the view's route.
          The actions that run an operation on the record are buttons too,
          offered while their rule holds for the record, each asking its
          confirmation in a Modal, with a TextArea for the reason it
          requires and sends; a success says its message and reads the
          record again, and a refusal shows in an InlineNotification.
      swiftui:
        names: { component: ViewPage, schemaType: ViewPageSchema, swiftuiList: List, swiftuiRow: LabeledContent, swiftuiActions: Menu, swiftuiDialog: confirmationDialog, title: title, permission: permission, source: source, sections: sections, actions: actions, operations: operations }
        code: |
          The record source answers, its path filled from the route's
          parameters, each section a Section of LabeledContent rows under
          its title, a field hidden while its rule holds for the record.
          The actions that open a page are NavigationLinks in the toolbar,
          offered to whoever holds their permission, their route's
          parameters taken from the record's fields of their names or the
          view's route. The actions that run an operation on the record
          are buttons too, offered while their rule holds for the record,
          each asking its confirmation in a confirmationDialog, with a
          TextField for the reason it requires and sends; a success says
          its message and reads the record again, and a refusal shows
          above the sections.
      vue-htm:
        names: { component: ViewPage, title: title, permission: permission, source: source, sections: sections, actions: actions, operations: operations }
        code: |
          The record source answers, through api.call with its operation and the
          route's parameters, each section a description list of label and value
          under its title, a field hidden while its rule holds for the record. The
          actions that open a page are links, offered to whoever holds their
          permission, their route's parameters taken from the record's fields of
          their names or the view's route. The actions that run an operation on
          the record are buttons, offered while their rule holds for the record,
          each asking its confirmation in the confirm dialog, with a text area for
          the reason it requires and sends; a success says its message and reads
          the record again, and a refusal shows above the sections.
  task-page:
    description: A form that submits to an operation without loading a record, such as sign-in.
    stack:
      nextjs-carbon:
        names: { component: TaskPage, schemaType: TaskPageSchema, carbonForm: Form, carbonSubmit: Button, carbonError: InlineNotification, title: title, submit: submit, fields: fields, checks: checks, failed: failed, events: events }
        code: |
          The fields in a Form, each drawn by its field part, checked by
          their keywords and the page's checks before the request is sent;
          a refusal under the field it names or in an InlineNotification;
          each success the operation answers leads where its event says.
          An event to another task page hands on returnTo, the page
          sign-in was asked for from; an event to any other page gives way
          to it.
      swiftui:
        names: { component: TaskPage, schemaType: TaskPageSchema, swiftuiForm: Form, swiftuiSubmit: Button, swiftuiError: Text, title: title, submit: submit, fields: fields, checks: checks, failed: failed, events: events }
        code: |
          The fields in a Form, each drawn by its field part, checked by
          their keywords and the page's checks before the request is sent;
          a refusal under the field it names or above the form; each
          success the operation answers leads where its event says, through
          the router. An event to another task page keeps the page sign-in
          was asked for from; an event to any other page gives way to it.
      vue-htm:
        names: { component: TaskPage, title: title, submit: submit, fields: fields, checks: checks, failed: failed, events: events }
        code: |
          The fields in a form element, each drawn by its field part, checked by
          their keywords and the page's checks before the request is sent through
          api.call; a refusal under the field it names or above the form; each
          success the operation answers leads where its event says, through the
          router. An event to another task page hands on returnTo, the page
          sign-in was asked for from; an event to any other page gives way to it.
  content-page:
    description: A page of kind content, its headings, paragraphs, images and links under its title.
    stack:
      nextjs-carbon:
        names: { component: ContentPage, schemaType: ContentPageSchema, carbonLink: Link, title: title, permission: permission, blocks: blocks }
        code: |
          The blocks in order under the title, the page's h1: a heading as
          the HTML heading of its level, a paragraph, an image with its
          alternative text as alt, and a link as a Carbon Link to the
          route of the page it opens or to its address outside the
          specification. A page that needs a permission is drawn inside
          the Guard, as a list is.
      vue-htm:
        names: { component: ContentPage, title: title, permission: permission, blocks: blocks }
        code: |
          The blocks in order under the title, the page's h1: a heading as the
          HTML heading of its level, a paragraph, an image with its alternative
          text as alt, and a link to the route of the page it opens or to its
          address outside the specification. A page that needs a permission is
          drawn inside the Guard, as a list is.
  custom-page:
    description: A page of kind custom, a screen the project builds by hand, drawn inside the route the generator writes.
    stack:
      nextjs-carbon:
        names: { schemaType: CustomPageSchema, propsType: CustomPageProps, title: title, permission: permission, actions: actions }
        code: |
          The page.tsx of the route draws the default export of
          ./custom/<page>, a module the project writes beside it, inside
          the Guard, with the schema, the texts, the route's parameters
          and the routes of the page's actions as CustomPageProps; a
          missing module fails tsc.
      swiftui:
        names: { schemaType: CustomPageSchema, title: title, permission: permission, actions: actions }
        code: |
          The page's view draws <Page>Screen, a view the project writes
          in the screens module beside Pages/, inside the Guard, with the schema, the route's
          parameters and the routes of the page's actions; a missing view
          fails the build.
      vue-htm:
        names: { module: custom, title: title, permission: permission, actions: actions }
        code: |
          app.js draws the default export of custom/<page>.js, a Vue component
          the project writes beside the pages, inside the Guard, with the schema,
          the texts, the route's parameters and the routes of the page's actions
          as its props; the module is imported when the page opens, and one that
          is missing or fails is said on the page, which is never blank.
  text-field:
    description: A field of type string with no format the other field parts take.
    stack:
      nextjs-carbon:
        names: { type: text, schemaType: TextFieldSchema, carbon: TextInput, name: name, label: label, required: required, minLength: minLength, maxLength: maxLength, pattern: pattern, readOnly: readOnly, readOnlyWhen: readOnlyWhen, hiddenWhen: hiddenWhen, readOnlyUnless: readOnlyUnless, hiddenUnless: hiddenUnless, hook: hook, twice: twice }
      swiftui:
        names: { type: text, schemaType: FieldSchema, swiftui: TextField, name: name, label: label, required: required, minLength: minLength, maxLength: maxLength, pattern: pattern, readOnly: readOnly, readOnlyWhen: readOnlyWhen, hiddenWhen: hiddenWhen, readOnlyUnless: readOnlyUnless, hiddenUnless: hiddenUnless, hook: hook, twice: twice }
      vue-htm:
        names: { type: text, element: input, name: name, label: label, required: required, minLength: minLength, maxLength: maxLength, pattern: pattern, readOnly: readOnly, readOnlyWhen: readOnlyWhen, hiddenWhen: hiddenWhen, readOnlyUnless: readOnlyUnless, hiddenUnless: hiddenUnless, hook: hook, twice: twice }
  text-area-field:
    description: A field of type string wider than one line holds, a maxLength above 255 or none.
    stack:
      nextjs-carbon:
        names: { type: textArea, schemaType: TextAreaFieldSchema, carbon: TextArea, name: name, label: label, required: required, maxLength: maxLength, readOnly: readOnly, readOnlyWhen: readOnlyWhen, hiddenWhen: hiddenWhen, readOnlyUnless: readOnlyUnless, hiddenUnless: hiddenUnless, hook: hook, twice: twice }
      swiftui:
        names: { type: textArea, schemaType: FieldSchema, swiftui: TextEditor, name: name, label: label, required: required, maxLength: maxLength, readOnly: readOnly, readOnlyWhen: readOnlyWhen, hiddenWhen: hiddenWhen, readOnlyUnless: readOnlyUnless, hiddenUnless: hiddenUnless, hook: hook, twice: twice }
      vue-htm:
        names: { type: textArea, element: textarea, name: name, label: label, required: required, maxLength: maxLength, readOnly: readOnly, readOnlyWhen: readOnlyWhen, hiddenWhen: hiddenWhen, readOnlyUnless: readOnlyUnless, hiddenUnless: hiddenUnless, hook: hook, twice: twice }
  email-field:
    description: A field of format email.
    stack:
      nextjs-carbon:
        names: { type: email, schemaType: EmailFieldSchema, carbon: TextInput, name: name, label: label, required: required, maxLength: maxLength, readOnly: readOnly, readOnlyWhen: readOnlyWhen, hiddenWhen: hiddenWhen, readOnlyUnless: readOnlyUnless, hiddenUnless: hiddenUnless, hook: hook, twice: twice }
      swiftui:
        names: { type: email, schemaType: FieldSchema, swiftui: TextField, name: name, label: label, required: required, maxLength: maxLength, readOnly: readOnly, readOnlyWhen: readOnlyWhen, hiddenWhen: hiddenWhen, readOnlyUnless: readOnlyUnless, hiddenUnless: hiddenUnless, hook: hook, twice: twice }
      vue-htm:
        names: { type: email, element: input, name: name, label: label, required: required, maxLength: maxLength, readOnly: readOnly, readOnlyWhen: readOnlyWhen, hiddenWhen: hiddenWhen, readOnlyUnless: readOnlyUnless, hiddenUnless: hiddenUnless, hook: hook, twice: twice }
  password-field:
    description: A field of format password, its rules shown under it.
    stack:
      nextjs-carbon:
        names: { type: password, schemaType: PasswordFieldSchema, carbon: PasswordInput, name: name, label: label, required: required, minLength: minLength, maxLength: maxLength, pattern: pattern, rules: rules, readOnly: readOnly, readOnlyWhen: readOnlyWhen, hiddenWhen: hiddenWhen, readOnlyUnless: readOnlyUnless, hiddenUnless: hiddenUnless, hook: hook, twice: twice }
      swiftui:
        names: { type: password, schemaType: FieldSchema, swiftui: SecureField, name: name, label: label, required: required, minLength: minLength, maxLength: maxLength, pattern: pattern, rules: rules, readOnly: readOnly, readOnlyWhen: readOnlyWhen, hiddenWhen: hiddenWhen, readOnlyUnless: readOnlyUnless, hiddenUnless: hiddenUnless, hook: hook, twice: twice }
      vue-htm:
        names: { type: password, element: input, name: name, label: label, required: required, minLength: minLength, maxLength: maxLength, pattern: pattern, rules: rules, readOnly: readOnly, readOnlyWhen: readOnlyWhen, hiddenWhen: hiddenWhen, readOnlyUnless: readOnlyUnless, hiddenUnless: hiddenUnless, hook: hook, twice: twice }
  number-field:
    description: A field of type integer or number.
    stack:
      nextjs-carbon:
        names: { type: number, schemaType: NumberFieldSchema, carbon: NumberInput, name: name, label: label, required: required, minimum: min, maximum: max, step: step, readOnly: readOnly, readOnlyWhen: readOnlyWhen, hiddenWhen: hiddenWhen, readOnlyUnless: readOnlyUnless, hiddenUnless: hiddenUnless, hook: hook, twice: twice }
      swiftui:
        names: { type: number, schemaType: FieldSchema, swiftui: TextField, name: name, label: label, required: required, minimum: minimum, maximum: maximum, step: step, readOnly: readOnly, readOnlyWhen: readOnlyWhen, hiddenWhen: hiddenWhen, readOnlyUnless: readOnlyUnless, hiddenUnless: hiddenUnless, hook: hook, twice: twice }
      vue-htm:
        names: { type: number, element: input, name: name, label: label, required: required, minimum: min, maximum: max, step: step, readOnly: readOnly, readOnlyWhen: readOnlyWhen, hiddenWhen: hiddenWhen, readOnlyUnless: readOnlyUnless, hiddenUnless: hiddenUnless, hook: hook, twice: twice }
  date-field:
    description: A field of format date.
    stack:
      nextjs-carbon:
        names: { type: date, schemaType: DateFieldSchema, carbon: DatePicker, carbonInput: DatePickerInput, name: name, label: label, required: required, readOnly: readOnly, readOnlyWhen: readOnlyWhen, hiddenWhen: hiddenWhen, readOnlyUnless: readOnlyUnless, hiddenUnless: hiddenUnless, hook: hook, twice: twice }
      swiftui:
        names: { type: date, schemaType: FieldSchema, swiftui: DatePicker, name: name, label: label, required: required, readOnly: readOnly, readOnlyWhen: readOnlyWhen, hiddenWhen: hiddenWhen, readOnlyUnless: readOnlyUnless, hiddenUnless: hiddenUnless, hook: hook, twice: twice }
      vue-htm:
        names: { type: date, element: input, name: name, label: label, required: required, readOnly: readOnly, readOnlyWhen: readOnlyWhen, hiddenWhen: hiddenWhen, readOnlyUnless: readOnlyUnless, hiddenUnless: hiddenUnless, hook: hook, twice: twice }
  select-field:
    description: A field whose values are an enum.
    stack:
      nextjs-carbon:
        names: { type: select, schemaType: SelectFieldSchema, carbon: Select, carbonItem: SelectItem, name: name, label: label, required: required, options: options, readOnly: readOnly, readOnlyWhen: readOnlyWhen, hiddenWhen: hiddenWhen, readOnlyUnless: readOnlyUnless, hiddenUnless: hiddenUnless, hook: hook, twice: twice }
      swiftui:
        names: { type: select, schemaType: FieldSchema, swiftui: Picker, name: name, label: label, required: required, options: options, readOnly: readOnly, readOnlyWhen: readOnlyWhen, hiddenWhen: hiddenWhen, readOnlyUnless: readOnlyUnless, hiddenUnless: hiddenUnless, hook: hook, twice: twice }
      vue-htm:
        names: { type: select, element: select, name: name, label: label, required: required, options: options, readOnly: readOnly, readOnlyWhen: readOnlyWhen, hiddenWhen: hiddenWhen, readOnlyUnless: readOnlyUnless, hiddenUnless: hiddenUnless, hook: hook, twice: twice }
  checkbox-field:
    description: A field of type boolean.
    stack:
      nextjs-carbon:
        names: { type: checkbox, schemaType: CheckboxFieldSchema, carbon: Checkbox, name: name, label: label, required: required, readOnly: readOnly, readOnlyWhen: readOnlyWhen, hiddenWhen: hiddenWhen, readOnlyUnless: readOnlyUnless, hiddenUnless: hiddenUnless, hook: hook, twice: twice }
      swiftui:
        names: { type: checkbox, schemaType: FieldSchema, swiftui: Toggle, name: name, label: label, required: required, readOnly: readOnly, readOnlyWhen: readOnlyWhen, hiddenWhen: hiddenWhen, readOnlyUnless: readOnlyUnless, hiddenUnless: hiddenUnless, hook: hook, twice: twice }
      vue-htm:
        names: { type: checkbox, element: input, name: name, label: label, required: required, readOnly: readOnly, readOnlyWhen: readOnlyWhen, hiddenWhen: hiddenWhen, readOnlyUnless: readOnlyUnless, hiddenUnless: hiddenUnless, hook: hook, twice: twice }
  lookup-field:
    description: A field that holds the key of another entity's record, picked from a list an operation reads.
    stack:
      nextjs-carbon:
        names: { type: lookup, schemaType: LookupFieldSchema, carbon: ComboBox, name: name, label: label, required: required, source: source, value: value, text: text, fills: fills, readOnly: readOnly, readOnlyWhen: readOnlyWhen, hiddenWhen: hiddenWhen, readOnlyUnless: readOnlyUnless, hiddenUnless: hiddenUnless, hook: hook, twice: twice }
        code: |
          A ComboBox of the records source lists, a page at a time through
          the paginated-list idiom's names: searched by the service as the
          person types when source names search, and otherwise among the
          one page read. value is the field of the record the key is, text
          the fields shown to choose by, and fills the fields of the form
          the chosen record fills, each from one of its own.
      swiftui:
        names: { type: lookup, schemaType: FieldSchema, swiftui: NavigationLink, name: name, label: label, required: required, source: source, value: value, text: text, fills: fills, readOnly: readOnly, readOnlyWhen: readOnlyWhen, hiddenWhen: hiddenWhen, readOnlyUnless: readOnlyUnless, hiddenUnless: hiddenUnless, hook: hook, twice: twice }
        code: |
          A NavigationLink to a List of the records source lists, a page at
          a time through the paginated-list idiom's names: searched by the
          service as the person types when source names search, and
          otherwise among the one page read. value is the field of the
          record the key is, text the fields shown to choose by, and fills
          the fields of the form the chosen record fills, each from one of
          its own.
      vue-htm:
        names: { type: lookup, element: input, name: name, label: label, required: required, source: source, value: value, text: text, fills: fills, readOnly: readOnly, readOnlyWhen: readOnlyWhen, hiddenWhen: hiddenWhen, readOnlyUnless: readOnlyUnless, hiddenUnless: hiddenUnless, hook: hook, twice: twice }
        code: |
          A text input with a datalist of the records source lists, a page at a
          time through the paginated-list idiom's names and api.call: searched by
          the service as the person types when source names search, and otherwise
          among the one page read. value is the field of the record the key is,
          text the fields shown to choose by, and fills the fields of the form
          the chosen record fills, each from one of its own.
  value-field:
    description: A field holding a value of a schema, its parts drawn in a section of their own.
    stack:
      nextjs-carbon:
        names: { type: value, schemaType: ValueFieldSchema, carbon: FormGroup, name: name, label: label, required: required, parts: parts, readOnly: readOnly, readOnlyWhen: readOnlyWhen, hiddenWhen: hiddenWhen }
        code: |
          A FormGroup under the field's label holding a field for each part
          of the schema, each drawn by its own field part, a part holding a
          value or a list nested in its turn. An optional value is left out
          of the request while none of its parts is given, and has its
          required parts required once one is.
      swiftui:
        names: { type: value, schemaType: FieldSchema, swiftui: Section, name: name, label: label, required: required, parts: parts, readOnly: readOnly, readOnlyWhen: readOnlyWhen, hiddenWhen: hiddenWhen }
        code: |
          A Section under the field's label holding a field for each part
          of the schema, each drawn by its own field part, a part holding a
          value or a list nested in its turn. An optional value is left out
          of the request while none of its parts is given, and has its
          required parts required once one is.
      vue-htm:
        names: { type: value, element: fieldset, name: name, label: label, required: required, parts: parts, readOnly: readOnly, readOnlyWhen: readOnlyWhen, hiddenWhen: hiddenWhen }
        code: |
          A fieldset under the field's label holding a field for each part of
          the schema, each drawn by its own field part, a part holding a value or
          a list nested in its turn. An optional value is left out of the request
          while none of its parts is given, and has its required parts required
          once one is.
  value-list-field:
    description: A field holding a list of values of a schema, drawn as a repeating group.
    stack:
      nextjs-carbon:
        names: { type: valueList, schemaType: ValueListFieldSchema, carbon: FormGroup, carbonAdd: Button, carbonRemove: Button, name: name, label: label, required: required, parts: parts, minimum: minimum, maximum: maximum, readOnly: readOnly, readOnlyWhen: readOnlyWhen, hiddenWhen: hiddenWhen }
        code: |
          A FormGroup under the field's label with an item per value, each
          the schema's parts drawn by their field parts and a Button that
          removes it, and a Button that adds an item while there are fewer
          than maximum; it starts with minimum items. The list is sent as
          an array of its items, each with the parts given.
      swiftui:
        names: { type: valueList, schemaType: FieldSchema, swiftui: Section, swiftuiAdd: Button, swiftuiRemove: Button, name: name, label: label, required: required, parts: parts, minimum: minimum, maximum: maximum, readOnly: readOnly, readOnlyWhen: readOnlyWhen, hiddenWhen: hiddenWhen }
        code: |
          A Section under the field's label with an item per value, each
          the schema's parts drawn by their field parts and a Button that
          removes it, and a Button that adds an item while there are fewer
          than maximum; it starts with minimum items. The list is sent as
          an array of its items, each with the parts given.
      vue-htm:
        names: { type: valueList, element: fieldset, name: name, label: label, required: required, parts: parts, minimum: minimum, maximum: maximum, readOnly: readOnly, readOnlyWhen: readOnlyWhen, hiddenWhen: hiddenWhen }
        code: |
          A fieldset under the field's label with an item per value, each the
          schema's parts drawn by their field parts and a button that removes it,
          and a button that adds an item while there are fewer than maximum; it
          starts with minimum items. The list is sent as an array of its items,
          each with the parts given.
  confirm-dialog:
    description: The confirmation an action asks for before it runs.
    stack:
      nextjs-carbon:
        names: { component: ConfirmDialog, schemaType: ConfirmDialogSchema, carbon: Modal, title: title, body: body, confirm: confirm, cancel: cancel, danger: danger }
      swiftui:
        names: { component: ConfirmDialog, schemaType: ConfirmDialogSchema, swiftui: confirmationDialog, title: title, body: body, confirm: confirm, cancel: cancel, danger: danger }
      vue-htm:
        names: { component: Confirm, element: dialog, title: title, body: body, confirm: confirm, cancel: cancel, danger: danger }
  notification:
    description: The message an event shows.
    stack:
      nextjs-carbon:
        names: { component: Notice, schemaType: NoticeSchema, carbon: ToastNotification, kind: kind, title: title }
      swiftui:
        names: { component: Notice, schemaType: NoticeSchema, swiftui: Text, kind: kind, title: title }
      vue-htm:
        names: { component: Notice, element: output, kind: kind, title: title }
  language-choice:
    description: The choice of the language the screens are shown in, kept across sessions.
    stack:
      nextjs-carbon:
        names: { component: LanguageChoice, carbon: Select, carbonItem: SelectItem, cookie: language }
        code: |
          A Select of the languages strings.ts holds, each by its own name,
          which keeps the one chosen in the cookie for a year and draws the
          page again in it; the pages read it on the server through
          chosenLanguage in language.ts, the specification's language when
          the cookie holds none. The application's layout places it.
      swiftui:
        names: { component: LanguageChoice, swiftui: Picker, key: language }
        code: |
          A Picker of the languages Strings holds, each by its own name,
          which keeps the one chosen under the key in the app's defaults
          (AppStorage) and draws the screens again in it; the pages read
          it through Language.chosen, the specification's language when
          the defaults hold none. The app's settings place it.
      vue-htm:
        names: { component: LanguageChoice, element: select, key: screens.language }
        code: |
          A select of the languages strings.js holds, each by its own name, which
          keeps the one chosen under the key in the browser's local storage and
          draws the screens again in it; the pages read it through language.js,
          the specification's language when the storage holds none. The shell
          places it beside the menu.
  menu:
    description: The application's menu, from menus.
    stack:
      nextjs-carbon:
        names: { component: Menu, schemaType: MenuSchema, carbonNav: SideNav, carbonGroup: SideNavMenu, carbonLink: SideNavLink, items: items, title: title, route: route, permission: permission }
      swiftui:
        names: { component: MainMenu, schemaType: MenuSchema, swiftuiList: List, swiftuiSection: Section, swiftuiLink: NavigationLink, items: items, title: title, route: route, permission: permission }
      vue-htm:
        names: { component: Menu, element: nav, items: items, title: title, route: route, permission: permission }

tests:
  - { case: page opened without its permission, scenario: red, then: "the page's failed state, and no call to its operation" }
  - { case: menu seen without a page's permission, scenario: golden, then: no entry for that page }
"""#),
]
