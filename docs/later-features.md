# Later features

Features accepted for later. They are kept here so they are not lost while
the work goes to the features being built now. Nothing on this page is
built, and no release is promised for it. When one is started, its design
moves to its own file in `docs/`, and its entry here goes.

Each entry says what it is, what it reads, what it writes and what must be
true before it is started.

## 1. A Flutter screen generator

`specarch-gen-ui-flutter`: list, view, form and task pages in Dart and
Flutter, for a project whose screens are built there.

- **Reads**: the page analysis that the SwiftUI and web generators share
  (`internal/genscreens`). So SpecArch reads the pages once for every
  generator that writes a page as data. Do not fork the analysis for
  Flutter. A page that reads differently in Flutter than in SwiftUI is a
  defect in the design, not a reason for a second reader.
- **Writes**: a Dart package, for which the project writes the
  `pubspec.yaml`. Each page is a Dart literal, typed by its component's
  schema type. The navigation is one route table that the app's navigator
  follows, with the strings and the theme. The components are the idiom's
  `flutter` rendering, which a project overrides. The generator finds it by
  the target's framework before the file's language, as the SwiftUI
  generator does (`docs/ui-swiftui.md`).
- **Same pages**: task pages such as sign-in, lists, forms and views, and
  the role's home page and `navigate: callerHome`. Also sign-in through an
  OpenID Connect provider. Calls use the same transport rules that the other
  generators follow, under the names on the wire that `wireNames` gives.
  They include the handshake and the streams that an operation declares.
- **Checked by**: a conformance case beside `spec/tests/generate-ui-swiftui`
  and a worked example beside `examples/library-lending/ios/`. The test
  generator `specarch-gen-tests-dart`, already in the tree, checks the Dart
  side.
- **Before it is started**: a project names Flutter as the target of its
  screens. The owner decides the state-management package that the pages
  use, since the generated code cannot leave that choice open.

## 2. A Go generator for a framework other than dxlib

`specarch-gen-go-dxlib` writes the service for dxlib. A second Go target
would write the service for another framework, for a project that does not
use dxlib.

- **Reads**: the same design the dxlib target reads: operations, guards,
  permissions, rows rules, the handshake and stream declarations, jobs and
  the identity module. Nothing stack-specific enters the design for it; the
  framework's choices live in an implementation file
  (`implementation/go/<name>.go.specarch-implementation.yaml`).
- **Writes**: handlers, routing, the permission and rows checks and the
  hooks to which an operation's algorithm is wired. It uses the framework's
  own conventions, and leaves the algorithm bodies for a person to write by
  hand, as for dxlib.
- **Checked by**: the conformance cases of the dxlib target run against it.
  So the same specification generates a service that passes the same
  generated tests (`specarch-gen-tests-go`).
- **Before it is started**: a project names the framework. Until then no
  framework is chosen on a guess, since each one's routing, middleware and
  error model differ and the target's settings follow from them.

## 3. A fresh environment for Kubernetes and for a VM

`generate deploy` writes Docker Compose files, Kubernetes manifests and
cloud-init for a VM. But only the Compose output can be rebuilt from nothing
for a full regression run: the fresh-environment mode refuses the other two.
This entry brings Kubernetes and VMs to the same level. Then a full
regression can run on a clean copy of whichever target a deployment names.

- **Reads**: the deployment's environment, its build, method and
  infrastructure. Also the specification's seed and the images by tag or
  digest, as the Compose mode does.
- **Writes**: for Kubernetes, a script that creates a throwaway namespace or
  local cluster, applies the manifests, loads the seed and runs the full
  test package. Then it removes it all. For a VM, the same around a new VM
  that starts
  from the cloud-init file on the named hypervisor.
- **Checked by**: the conformance cases of the Compose mode, repeated for
  each target, and one end-to-end run per target in CI.
- **Before it is started**: a project deploys to Kubernetes or to VMs and
  names the cluster or hypervisor the throwaway environment runs on.

## 4. An early warning when the schedule slips

`document progress` shows the size, the open work, the effort a change
records and a burn-up per release. Nothing says when the trend no longer
meets the date a release is planned for.

- **Reads**: the burn-up and effort `document progress` already computes,
  and a planned date per release.
- **Writes**: a warning in the progress document and in `problems` when the
  projected finish passes the planned date. It names the release, the gap in
  days and the open work that drives it.
- **Checked by**: a conformance case with a release on track and one that
  slips, beside the progress cases.
- **Before it is started**: a release can carry its planned date. The owner
  decides how to make the projection (the recent rate of closed work, or the
  effort recorded against open work).

## 5. Templates per project type

`specarch init` starts one shape of specification, the smallest that
validates, with `--profile lean` or `--profile full` as the only choice. A
team that builds the same kinds of system again and again would start from
a template of that kind instead.

- **Reads**: a named template. It holds the modules, the stages filled in,
  the roles, the environments and the decisions that this kind of project
  always takes. It also holds the questions that the project always has to
  ask.
- **Writes**: the starting specification, as `init` does now, from the
  template given with `init --template <name>`, and a list of the
  templates with `specarch help start`.
- **Checked by**: a conformance case per template that validates clean
  and asks its open questions in `gaps --next`.
- **Before it is started**: two or more finished projects of the same kind.
  A template then takes what they share, and nobody designs it ahead of
  them.

## 6. Test results from spreadsheets and documents

`specarch log test-run` reads JUnit XML only. Results a customer reports in
a spreadsheet or a document have to be turned into JUnit XML by hand first.

- **Reads**: a results sheet in Excel, CSV or TSV through the reader that
  `extract tables` uses. Also a results table in a Word or PDF report
  through the `extract documents` readers. Also a mapping of columns to the
  test name, the outcome, the date and the remark.
- **Writes**: the same test-run records that `log test-run` writes from
  JUnit XML. It matches each result to its test or derived case, and records
  a problem at every row that names no test.
- **Checked by**: conformance cases with a sheet and a document whose
  results equal a JUnit XML case's, so the three give the same records.
- **Before it is started**: a real results report, so the column mapping
  and the outcome words come from one and are not guessed.
