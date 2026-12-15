# The component contract

Version: 1.2 · Effective: 2026-11-10 · Changes: see [CHANGELOG](../../CHANGELOG.md)

**Normative.** What a public repository that ships *mechanism* looks like,
so that a stranger who has read one can install, audit and change the next
without being told anything.

## Purpose

The other contracts here are about a **service**: a process with a
configuration file, probes and a log stream ([service.md](service.md)), the
platform it runs on ([platform.md](platform.md)), and the repository and
release around it ([repository.md](repository.md),
[release.md](release.md)). Most public repositories in the estate are not
services. They ship a chart that installs someone else's server, a Go
module an estate imports, a Pulumi component, a command-line tool, a
GitHub Action, or several of these released together. This contract is what
each of those is held to on top of the repository and release contracts.

It replaces two doctrines that grew beside the shared CI, one in
`truvity/ci-workflows` (`docs/component-contract.md`) and one in
`truvity/ci-plane` (`docs/normalization.md`). They agreed on most things and
contradicted each other on two; this page decides both (see
[Retired forms](#retired-forms)) and is the only copy. A repository links
here rather than restating a rule, because a restated rule is a second
version of it.

Every rule has an ID, **C1** to **C18**, so that a review comment, a
ticket and a failing check can say "C5" instead of paraphrasing. Each says
what must be true, why, and how it is checked. **C1 to C13 and C18 are checked
mechanically** by the `policy-conformance` action in `truvity/ci-actions`,
which reads a checkout and reports each rule by its ID; **C13 is checked
only for the five shapes a script can tell from a neutral default with
confidence, and the rest is review**, because telling an estate's fact from a
neutral default in general takes a reader; and **C14 to C17 are checked by
the chart's own tests** in the repository that ships the chart, with the
helpers in [`conformance`](../../conformance) that exist for the purpose.

## Scope

A **component repository** is a public repository in the `truvity`
organisation that ships any of:

- Helm charts;
- container images;
- Go libraries (a module other repositories import);
- Pulumi components;
- command-line tools;
- GitHub Actions or reusable workflows.

A repository that also ships a service is held to both this contract and
[service.md](service.md). A private repository is not in scope; it may
follow these rules, and nothing here requires it to.

The repository and release contracts apply in full. Where this contract
repeats one of their rules, it is to give the rule an ID a machine can
report; the reasoning stays where it is.

---

## C1. Committed chart versions are `0.0.0`

**What.** Every `charts/*/Chart.yaml` commits `version: 0.0.0`, and
`appVersion: 0.0.0` when the repository ships an image. The release
workflow stamps both from the tag.

**Why.** One tag stamps every artifact ([release.md §1](release.md)). A
real version committed in the tree is dead weight that reads as the truth
and is wrong the moment the next tag is cut; a placeholder that never moves
cannot be mistaken for anything. `0.0.0` rather than a pre-release suffix
because a suffix makes `helm` and every semver range treat the chart as a
pre-release, which changes how a consumer's constraint resolves against a
locally packaged copy — and the one value every repository uses is the one
nobody has to look up.

**Conformance.** Every `charts/*/Chart.yaml` parses; `version` is exactly
`0.0.0`; when the repository builds an image, `appVersion` is exactly
`0.0.0`. A declared mirror chart (below) is judged against its mirrored
version instead.

**Exception: mirror charts.** A chart that republishes a third-party
artifact unchanged, such as the CustomResourceDefinitions of an upstream
project vendored into a chart, is not stamped from this repository's tag:
the thing it carries has its own version, and consumers pin that one. It
declares so in `Chart.yaml`:

```yaml
annotations:
  truvity.io/mirror: "<owner>/<repo>@<version>"
```

and its `version`, and its `appVersion` when it has one, are exactly that
`<version>`. The annotation is the whole declaration: it names the upstream
and the version in one place, travels inside the packaged chart, and needs
no entry in `.github/policy-conformance.yaml`. An annotation not shaped
`<owner>/<repo>@<version>`, or a `version` or `appVersion` that differs
from it, fails; a chart without the annotation is still held to `0.0.0`.
The release publishes a mirror chart at exactly that version and only if
that version is not in the registry yet: an existing version is skipped and
never overwritten, so a release that does not move the upstream publishes
nothing for it.

## C2. Every chart has a values schema

**What.** Every chart has `values.schema.json`. It is strict:
`additionalProperties: false` at the top level and inside every object the
chart itself defines. It is **open** at every extension point a consumer
legitimately fills — annotations, labels, `resources`, affinity,
tolerations, selectors — which accept any string map or pass through
Kubernetes' own shape.

**Why.** Without a schema a typo in a values file is silently ignored, and
the install runs with the default nobody chose. Strictness is what makes
the typo fail at render. Closing an extension point is the opposite
failure: a chart whose `serviceAccount` block refused unknown keys made
attaching any annotation a fork of the chart.

**Conformance.** `charts/*/values.schema.json` exists for every chart and is
valid JSON Schema. Strictness and openness are proved by C3's fixtures.

**Exception: library charts.** A chart with `type: library` in
`Chart.yaml` renders no manifests of its own — it exports templates an
application chart includes with `{{- include }}` — and takes no values a
consumer sets directly; whatever it reads comes from the including chart's
own, already-schema'd `values.yaml`. It carries no `values.schema.json` and
is skipped by C2. Declare it via `.github/policy-conformance.yaml` (see
[Exemptions](#exemptions)) so the exception is named, not merely absent.

## C3. Every chart has golden renders and a refused fixture

**What.** Every chart has golden renders under `tests/golden/<chart>/` —
at least a minimal case and a case that sets every value — and at least one
negative fixture under `tests/invalid/<chart>/`, one per refusal (a schema
rule or a render-time `fail`), each otherwise valid so it fails for its one
reason. `unknown-key.yaml` is always one of them.

A repository that tests its charts in Go instead (this one does, under
[`charts/`](https://github.com/truvity/url-shortener/tree/master/charts)) satisfies C3 when those tests compare
committed renders byte for byte and render at least one values file the
chart must refuse, and assert that it is refused.

**Why.** A golden is the only way a reviewer sees what a change does to the
output, and the only way "no rendered output changes" in a patch
([release.md §2](release.md)) is a fact rather than a claim. A refusal with
no fixture is a refusal that quietly stops working: nothing fails when the
schema loosens.

**Conformance.** For every chart: `tests/golden/<chart>/` holds at least
one file and `tests/invalid/<chart>/` holds at least one file; or the
repository's Go chart tests reference a directory of rejected values files
and a golden directory.

## C4. The leak canary is in the gate

**What.** `hack/leak-canary.sh` exists, reads **tracked files only**
(`git ls-files`), and `just check` runs it. The canonical copy is this
repository's [`hack/leak-canary.sh`](../../hack/leak-canary.sh); a
repository vendors it and may narrow or drop a pattern only with a comment
in the script's header saying why the matched text is mechanism.

**Why.** A public repository's history cannot be unpublished
([repository.md §7](repository.md)). The canary is the mechanical floor of
that rule. The traps every copy has met, so the next one does not:

- **Hex that looks like an account ID.** A 12-digit run inside a commit
  SHA matched an unanchored pattern. The pattern is anchored on word
  boundaries; `go.sum` holds public dependency data by definition.
- **Generated state.** A recursive walk descended into a gitignored
  directory whose hashes matched. Tracked files are the right scope.
- **Mechanism that is the matched text.** A path Kubernetes mounts
  credentials at, a module that composes ARNs from caller inputs: the
  repository says so in the header rather than weakening the pattern for
  everyone.
- **Commit messages.** The canary cannot read history. A commit that fixed
  a pattern quoted a real account ID in its message as the example — and
  landed in every repository that vendors the script. Quote a placeholder.

**Conformance.** The file exists and is executable; the `check` recipe in
`Justfile` depends on `leak-canary`, which runs it.

## C5. The CHANGELOG has one heading per hand-cut tag

**What.** `CHANGELOG.md` exists at the root. Its version headings are
`## vX.Y.Z`, optionally followed by ` — YYYY-MM-DD`: **one per
hand-cut tag**, newest first. An optional `## Unreleased` sits on top, and
there is only one. Bullets are prose written for a consumer
([release.md §3](release.md)); a breaking one starts with **Breaking:** and
names the step to take. An automatic patch (a patch tag cut by the
auto-release workflow) **must** carry a heading when it ships entries: the
workflow renames the first `## Unreleased` that has entries to `## vX.Y.Z`
through a pull request it auto-merges, then tags the merge commit
([release.md §3](release.md)). A dependency-only automatic patch, with
`## Unreleased` empty or absent, needs no heading and may leave it so; it
gets one only under `changelog-heading: always` or where the repository
gives every patch a heading. The next hand-cut minor or major closes any
open `## Unreleased` into its own heading, which covers everything since the
previous heading. The checker's rule is unchanged: it accepts a heading on
an automatic patch and exempts one without.

**What counts as an automatic patch, exactly.** A tag `vX.Y.Z` with
**Z > 0** whose `X.Y` equals the `X.Y` of the **newest** `## vX.Y.Z` heading
in the file. Nothing else is one: every `vX.Y.0`, every `vX.0.0`, every
pre-release, and a patch of a line no heading carries (`v1.2.1` when the
newest heading is `v1.1.0`) is a hand-cut tag and needs its own heading. The
checker cannot tell who cut a tag, so it applies this test and no other; a
person who hand-cuts a patch with something a consumer must read still adds
its heading, and the checker accepts it.

**Why.** A consumer reading a pin bump needs to find the version they are
moving to, and every other version between the two. A heading that covers
several versions, or several `Unreleased` sections that each shipped in a
different tag, make that search a guess — and a missing heading on a hand-cut tag reads as
"nothing changed" whether or not that is true. An automatic patch that
ships entries gets its heading from the release workflow before it tags, so
no shipped change sits under `## Unreleased`. One heading per hand-cut tag
is a rule a machine can check.

**Conformance.** The file exists; every `## ` heading that is not
`## Unreleased` matches `^## v\d+\.\d+\.\d+( — \d{4}-\d{2}-\d{2})?$`;
there is at most one `## Unreleased` and it is first; the headings are in
descending version order; the **latest** `v*` tag on the default branch (the
highest, where several sit on one commit) has a heading unless it is an
automatic patch as defined above. Earlier tags are not re-read: a tag already
superseded was judged when it was the latest.

## C6. The toolchain names a version for every tool

**What.** `devbox.json` pins every package to a version. No `latest`, no
bare name.

**Why.** "Latest" means two checkouts of the same commit build with
different tools, which turns a reproducible build into a coincidence and a
failure on one machine into an argument ([repository.md §3](repository.md)).
A version that should move is moved by the bot, in a pull request, where
the move is visible and revertable.

**Conformance.** Every entry of `packages` in `devbox.json` names a version
(`name@X…` in the list form, a non-empty version other than `latest` in the
map form).

## C7. Dependency bumps come from the shared configuration

**What.** `renovate.json` is

```json
{
  "$schema": "https://docs.renovatebot.com/renovate-schema.json",
  "extends": ["github>truvity/ci-workflows"]
}
```

plus overrides that each carry a `description` saying why this repository
differs.

**Why.** The shared preset is where the estate's lessons about bumps live
— which monorepos move as one, that a 0.x minor is breaking, that `go.sum`
needs a tidy. A repository that writes its own configuration misses the
next lesson; an override with no reason is one nobody dares remove
([repository.md §6](repository.md)).

**Conformance.** The file exists; `extends` contains
`github>truvity/ci-workflows`; every entry of `packageRules` carries a
`description`.

## C8. The README answers a newcomer's questions, in order

**What.** `README.md` opens with the title, one sentence saying what this
is, and the table of what ships and where it is published. The table may link
to the releases. Prefer that link to a typed "latest version" number, because
a typed number goes stale (install lines still pin a version, C12). Then these
`## ` headings, in this order (others may sit between them). Two are optional
in this contract and are marked so. The shared checker still asks for one of
them, as the Conformance paragraph says:

1. `Who it is for` — the platform it assumes, and what it deliberately
   does not install.
2. `The model` — the two or three nouns a reader needs and how they relate.
3. `Install and a worked example` — the install line (C12) and a values
   file or snippet with **neutral values** (`example.com`,
   `eu-example-1`, the cloud's own documented placeholder account) that
   renders or compiles as written.
4. `Platform part and company part` — what the platform admin applies and
   what a company's SRE applies, for every component (see
   [below](#the-platform-part-and-the-company-part)). **Optional today;
   required from a later version of this contract.**
5. `Consumers` — optional in this contract from 2026-11-10. The shared
   checker keeps requiring it until the `truvity/ci-actions` release named in
   the CHANGELOG, so keep an existing section until then. After that release,
   prefer to remove it when it would not be kept true. If it is present, it is
   the one place a consuming repository is named: who uses this and through
   which surface (chart, Go module, action, CLI); never a version, an
   environment or a cluster.
6. `Neighbours` — the repositories a reader must know about, one line
   each, with the boundary between them.
7. `Documentation` — links into `docs/`.
8. `The rule that makes this repository public` — mechanism only, and that
   `hack/leak-canary.sh` enforces it.
9. `Status` — what is true today. A "pending", "not yet" or "next" is
   checked against the releases and the tree, and deleted or made true.
10. `Development` — `devbox shell`, `just check`, how to regenerate
    goldens.
11. `Releasing` — the release mode in a sentence or two: whether
    auto-release is armed, and that minors and majors are manual.
12. `Licence`.

`docs/` holds the reference: `adoption.md` (install order, the zero-diff
gate, every breaking upgrade), `safety.md` (each refusal and the failure
that earned it), `reference.md` (every value, flag, input and output), and
whatever the repository genuinely needs beyond that. A repository's design
rules are this contract; a `docs/doctrine.md` links here rather than
restating it.

**Why.** A reader deciding whether this is theirs to use asks the same
questions in the same order every time: what is it, is it for me, how do I
see it work, who already relies on it, what else must I know, where is the
reference, can I trust it, how do I change it. A README in that order
answers them without a table of contents, and a reader who has read one
knows where to look in the next.

`Consumers` exists because a component's blast radius is invisible from
inside it. A change that renames a value is a major for every consumer
listed and a patch for none, and the author cannot tell which without the
list. Naming the consuming repository and the surface — not the version
it pins, which lives with the consumer's own pin — is the smallest thing
that answers the question. The contract stopped asking for it on 2026-11-10,
because a list nobody keeps true misleads more than no list. A review that
day found the `Consumers` section, and typed latest-version numbers, stale in
about ten READMEs each. A reader who needs the blast radius can ask the
consuming side, which holds the pins.

**Conformance.** The file exists and contains each of the ten required
headings as a `## ` line, in this order. `Platform part and company part`
and `Consumers` may be present or absent. When `Platform part and company
part` is present, its shape is the one described below. The checker lives in
`truvity/ci-actions`, not in this repository. Until it is changed to match
this text, it still asks for `Consumers` (eleven headings) and does not look
at the new section. Keep an existing `Consumers` section until the CHANGELOG
announces the release that drops that check. A repository that keeps it passes
either way, so no repository that passes today fails.

### The platform part and the company part

Every component has a platform part and a company part, as the
[delegation model](../delegation-model.md#the-platform-and-a-company-meet-at-the-box)
describes, and either may be empty. The README states both, under a
`## Platform part and company part` heading that sits after `Install and a
worked example`. The section holds two labelled paragraphs or lists, in this
order:

- `**Platform part.**` What the platform admin applies: the chart or stack,
  where it runs, and which settings the platform owns. A component with no
  platform part, such as a Go library, an action or a CLI, says so in one
  line: `**Platform part.** None.`
- `**Company part.**` What a company's SRE applies: the documents the company
  writes into its box for this component, and where it writes them. A
  component with no company part says so in one line: `**Company part.** None.`

Each label opens a non-empty paragraph or list. The section links to the
reference in `docs/` for the detail instead of copying it.

**Required from a later version.** The section is optional in version 1.2 so
that no repository that passes today fails. A later version of this contract
will make it required, once each repository has had its README pull request.
That version will say its date, and the CHANGELOG will announce it before the
checker starts to ask for it.

## C9. The licence is MIT, at the root

**What.** `LICENSE` exists at the root and is the MIT licence.

**Why.** A licence claim in a README or a package manifest is not a grant;
the file is. A repository without one is, legally, not open for anyone to
use, whatever it says about itself.

**Conformance.** `LICENSE` exists and its text is the MIT licence.

**Exception: a fork of a non-MIT upstream.** A repository that is a fork
of, or vendors the source of, an upstream project under a licence other
than MIT keeps that licence — a derivative work cannot unilaterally
relicense itself, whatever this contract would otherwise prefer. Declare
it via `.github/policy-conformance.yaml` (see [Exemptions](#exemptions));
the reason names the upstream project and its licence.

## C10. Vulnerability scanning is its own workflow, never the gate

**What.** A repository with a `go.mod` has
`.github/workflows/security.yaml`, which runs the `vuln` recipe through the
shared `check.yaml` workflow in `truvity/ci-workflows`, on push, on pull
requests and on a daily schedule. `vuln` is **not** one of the recipes
`ci.yaml` requires, and `just check` does not reach it: `vuln` is not a
dependency of the `check` recipe, not a dependency of any recipe `check`
depends on, and no line of their bodies runs `just vuln`.

**Why.** A new advisory is news about the world, not about the change
under review. In the gate, a standard-library advisory with no released fix
turns every pull request red on a finding nobody can act on — which is how
a repository learns to ignore its gate. On its own schedule the same finding
is reported daily, visibly, and blocks nothing it should not.

**Conformance.** When `go.mod` exists: the workflow file exists and runs the
`vuln` recipe; no workflow other than `security.yaml` lists `vuln` in its
recipes (`ci.yaml`'s in particular); and the `Justfile`'s `check` recipe does
not reach `vuln`. Reaching is followed through the `Justfile`: `check`
depending on `vuln`, `check` depending on a recipe that depends on `vuln`
(and so on), or a body line of either running `just vuln`. A recipe named
`vuln` that nothing in `check`'s closure names is fine, and is what
`security.yaml` runs.

## C11. Image names never repeat the repository

**What.** Images are published as `ghcr.io/truvity/<repo>/<component>`,
where `<component>` is a role (`server`, `runner`, `operator`, `broker`)
or the component's own name — never the repository's name again.
`gemaal/server` is right; `ci-cache/ci-cache` is wrong. Charts are flat,
`ghcr.io/truvity/charts/<chart>`, tagged with the bare version.

**Why.** The repository segment already says whose image it is. A repeat
carries no information, and it breaks the moment a second image joins the
first: one of them is then named after the repository and the other after
what it does, and a reader cannot tell which is which. With `ko`, the name
comes from the command's directory — its `repositories:` key is inert when
`base_import_paths` is set — so the directory is named for the role.

A repository that ships several images under one registry prefix may have
one component legitimately named after the repository itself — a
repository shipping a writer, a query service and a server under one
prefix is not wrong for one of them matching the repository's own name.
The rule is about the degenerate case: a *sole* image whose full path is
`<repo>/<repo>`, with nothing published beside it.

**Conformance.** The image repositories named by `.goreleaser.yaml`, `.ko.yaml`
and the release workflow's `image-repo` input do not end in
`<repo>/<repo>`, unless that image has a sibling published under the same
prefix.

## C12. Install instructions pin a version

**What.** Every install line the repository publishes — README, `docs/`, a
chart's own README — names a version: `go install …@vX.Y.Z`,
`helm install … --version X.Y.Z`, `uses: …@<sha> # vX.Y.Z`. Never
`@latest`, never an unversioned chart.

**Why.** An instruction that installs "latest" installs something
different every week, so the worked example beside it stops matching what
it installs, and two people following the same page get two versions. A
pinned line is also what makes the next consumer's upgrade a pin bump they
can review.

**Conformance.** No tracked Markdown file contains `@latest` in an install
command, and no `helm install`/`helm upgrade` line with an `oci://` chart
omits `--version`.

## C13. Estate facts are inputs, never defaults

**What.** Nothing the consuming estate owns has a default in `values.yaml`,
a module's options, or a CLI's flags: no region, no account, no namespace
other than the chart's own release namespace, no `nodeSelector`, no
toleration, no internal hostname, no registry host. The keys exist; their
defaults are empty or absent; the schema or the documentation says where
one is required.

The rule has a second half that is not about defaults: **no internal ticket
key** (`INF-` and a number) appears in any tracked file. A key is an internal
name, the public history keeps it for ever ([repository.md §7](repository.md)),
and the change it points at is described where a stranger can read it, in
prose, without the key. The CHANGELOG is not an exception: its history is the
part that stays longest.

**Why.** A default that names one estate's fact installs correctly for that
estate and silently wrongly for every other: a chart defaulting a region
creates the bucket in the wrong one, and nobody notices until the data is
somewhere it should not be. It is also a leak — the value is the estate's
([platform.md §1](platform.md), [§9](platform.md)). An empty default fails
loudly where the value was needed, which is the failure a stranger can
diagnose.

**Conformance.** Five checks are mechanical, chosen because each can be told
from a neutral value with almost no false positives; `policy-conformance`
reports each finding as `file:line`:

| check | flags | in |
|---|---|---|
| `domain` | an organisation domain: the organisation's name followed by `.com`, `.xyz`, `.co` or `.private` | a chart's `values.yaml` and the `default` of its `values.schema.json`; the non-comment lines of Go and TypeScript |
| `tenancy` | the organisation's tenancy API group | the same |
| `env` | `kernel`, `devel`, `stage` or `prod` as the default of a key or identifier named `env`, `environment`, `cluster`, `stage` or `tier` | the same |
| `region` | a real cloud region (`eu-west-1`, `us-east-2` ...) as a chart default, or as the default of a Go or TypeScript identifier named `region` | the same |
| `ticket` | an internal ticket key | every tracked text file |

Neutral placeholders (`example.com`, `eu-example-1`) match none of them. A
comparison (`env == "prod"`), a `case` label and a list of names are tests of
a name, not defaults, and are not flagged; comments are not read (except by
`ticket`); nor are tests, fixtures, goldens, generated code and vendored
code (again except by `ticket`). The rest of C13 (a namespace, a
`nodeSelector`, a toleration, a registry host, any estate fact these five do
not name) is review: a reviewer reads every `values.yaml` and every flag
default for a value only one estate would choose. The leak canary (C4)
catches the mechanical half of the hostnames, accounts and registries.

A repository whose subject is the estate's own fact (a tool that must name
the organisation's API group, a worked example that documents one region)
does not skip the rule; it declares the exception, narrowed to the check and
the path, in `.github/policy-conformance.yaml` (see
[Exemptions](#exemptions)).

---

## C14. Each component runs as its own ServiceAccount

**What.** A chart that deploys more than one workload runs every component
(and any migration or other Job) as its own Kubernetes ServiceAccount. No two
components share one. A component that needs rights outside the cluster
keeps its own account for them; the account is never shared to reach them.
Where a chart wires one component to another over mutually authenticated
transport, it grants each caller by ITS account, never a shared one.

**Why.** A workload identity is a namespace plus a ServiceAccount (a SPIFFE
ID is `spiffe://<trust domain>/ns/<namespace>/sa/<account>`). A shared
account gives every component holding it the same identity, so an allow-list
cannot admit one and refuse another: mTLS authorisation degrades to "anyone
in this release". Distinct accounts are also what keep a migration's rights
off the request path.

**Conformance.** The chart's own render test: no two Deployments or Jobs
render the same `serviceAccountName`, in the default render and in a fully
set one, and the render itself refuses a values file that makes two
components collide ([`url-shortener`](https://github.com/truvity/url-shortener):
`TestNoTwoWorkloadsShareAServiceAccount`). The migration hook is not
exempt. Review for a chart in another repository.

---

## C15. A service chart renders its platform pieces with the library chart

**What.** A chart that deploys a service (a process [service.md](service.md)
describes) renders its Deployment, its ServiceAccount, its Service and its
ConfigMap with the library chart `service-lib`
([`charts/service-lib`](../../charts/service-lib)),
from a `platform` block and a `config` block
([0009](../decisions/0009-charts-pass-config-through-and-share-a-library.md)).
No template of the chart writes a container port, a probe, a ServiceAccount,
the identity mount, the telemetry variables or the environment variable of a
secret. In particular:

- **ports are derived from the file**: the container's ports and the
  Service's are `config.listen`, `config.probes` and, under a permissive
  transport, `config.tls.address`, and nothing else, so that they always
  equal what the binary listens on;
- **the environment is the OpenTelemetry variables**, and nothing else but what
  a platform client library reads (`platform.env`): the file is the only
  structural input. **Secrets are files** (`platform.secretFiles`, each a secret
  name and the Secret and key it comes from, mounted at `config.secrets.root`),
  never variables;
- **every component has its own ServiceAccount**, and `default` is refused
  (C14, which the library enforces for its own pods);
- the chart **depends on** the library as `service-lib`, version `0.0.0`, by a
  `file://` path to `charts/service-lib`, and commits its `Chart.lock`; what the
  lock resolves to is never committed (the release tool, `helmctl package`,
  runs `helm dependency build` itself when the dependency is missing, from
  that lock, and refuses a stale one).

**Why.** The same hundred lines per component, in every chart, differing in a
port number, is where the port number goes wrong: the container, the Service
and the file are three spellings of one fact. A library makes the fact one
spelling, and makes "what does a pod of ours look like" a single change in a
single place. A copy of it in each chart would be a second version of the
truth, which is why a chart resolves the one library from its lock instead.

**Conformance.** The chart's own render test: `conformance.PortsEqualConfig`
(the container ports and the Service's equal what `config` binds, and the
probes are on the probes port), `conformance.EnvIsDeclared` (no environment
variable is neither telemetry nor one the chart allows, and none is read from a
Secret), `conformance.SecretsAreFiles`, `conformance.NoEnvSecretFields`, and
a test that the chart declares the library by path and commits its lock
([`url-shortener`](https://github.com/truvity/url-shortener): `TestTheApplicationChartResolvesTheLibraryFromItsLock`),
with `just chart-deps` (and so `drift`) failing on a stale lock. The library
is a `type: library` chart, exempt from C2 as that rule says. C3's check wants
goldens and a refused fixture per chart under `charts/`, and a library renders
only through the charts that include it: the repository's Go tests under
`charts/` satisfy it (`TestEveryDefinedTemplateCarriesTheLibrarysPrefix` there
holds the library's one structural rule), and the including charts' goldens are
where its output is held. Review for a chart in another repository.

## C16. A service chart passes its configuration through verbatim

**What.** A service chart's values are `platform` and `config` and nothing
else of the service's own. `config` is **exactly the service's configuration
schema**, and the chart renders it into the ConfigMap the process reads as the
YAML of `.Values.config`: no key renamed, none added, none given a default in a
template, none dropped. The rendered Deployment carries a `checksum/config`
annotation of that file, so a change to it restarts the pods.

**One exception, named so it does not grow: the product chart.** A chart that
wires several components to each other and must agree with itself on what is
**derived** from the release (a stream name from the namespace and the install
name, a caller's account from the release name, the address of one component
from another's transport mode) may take product-level values and build each
component's `platform` and `config` from them. It does so in **one** template,
and ends it at a dict handed to the library: the library still renders `config`
verbatim from what it was given, and still derives everything it derives. Such
a chart is held to what survives the mapping (C15's ports, environment and
checksum checks, on the file it built, and the schema validation of that file
against the binary's own schema) and to review of the mapping itself. The worked
example's application chart is the one such chart here.

**Why.** A template that writes the file is a second schema, and a second
schema drifts: a key the binary stopped reading keeps being rendered, and a
default in the template is one nobody chose. Rendering `config` as it came makes
the chart unable to disagree with the binary, and the values schema (C17) the
same document as the binary's. The exception exists because a literal in a values
file cannot be computed from the release it is installed into, and a name two
components must share, typed twice, is how two installs find each other's
stream.

**Conformance.** The chart's own render test: `conformance.ConfigMapEqualsConfig`
(the file the render puts in the ConfigMap is exactly the chart's `config`,
parsed, for the default render and for one that sets every value),
`conformance.ChecksumFollowsConfig` (the pod annotation is the checksum of the
file) and `conformance.ValidDocument` with the service's own schema
([`url-shortener`](https://github.com/truvity/url-shortener): `TestAFollowingChartRendersItsConfigurationVerbatim`
on the example chart, `TestWhatTheChartRendersIsWhatTheBinariesAccept` on the
product chart). Review for the mapping of a product chart.

## C17. A service chart's values schema is composed, not written

**What.** A service chart's `values.schema.json` is the platform schema
([`schemas/fragments/platform.json`](../../schemas/fragments/platform.json)) as
`platform` and the service's own schema as `config` (a `$ref`), bundled into one
document by [`chartschema`](../../chartschema) from a `values.schema.src.json`
committed beside it. Both files are committed; `just chart-schemas` rewrites the
first from the second, and `just drift` fails when they disagree. The schema
stays strict as C2 asks, because both parts are.

A product chart (C16) keeps a hand-written schema for the values it takes, which
C2 holds to the same strictness; it is not composed because its values are not
the service's.

**Why.** The schema Helm validates the values with and the schema the binary
validates its file with must be one document, or a values file passes one and
fails the other, in a cluster. A bundled copy is not editable by hand without a
test noticing, which is the point of committing it.

**Conformance.** The chart's own test: `conformance.ChartSchemaIsComposed` for
every `values.schema.src.json` ([`url-shortener`](https://github.com/truvity/url-shortener):
`TestEveryCommittedChartSchemaIsTheComposedOne`), and the `drift` recipe.
`chartschema`'s own tests prove the composed schema is self-contained (it refers
to nothing Helm would have to fetch) and refuses what the sources do.

## C18. Workflow and action YAML is runner-agnostic

**What.** The workflow and action files of a repository (`.github/workflows/*.yaml`
and every `action.yaml`) do not know which runner they run on. They contain no
in-cluster service address (`<svc>.<ns>.svc`, with or without the cluster domain
after it), no expression that branches on `runner.environment`, and no static AWS
credential (`AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY` or `AWS_SESSION_TOKEN` in
an `env:` block or a script, a secret of one of those names, the
`aws-access-key-id` family of inputs). Addresses are inputs (the estate's org
variables); a capability is probed, not inferred from the kind of runner; the AWS
identity is the runner's own (a pod identity) or the job's OIDC token. Clearing a
variable (`AWS_ACCESS_KEY_ID: ""`) is not a credential.

**Why.** A job has to run, and mean the same thing, on an ARC runner, a
GitHub-hosted one and the pool that replaces either. A service address resolves
inside one cluster only; a branch on the kind of runner makes two behaviours of
which one is never tested; a key in a repository's secrets is a credential that
outlives the job that needed it and is rotated by hand. Each of the three is how a
job quietly stops working when the pool changes.

**Conformance.** `policy-conformance` reads the tracked workflow and action files
(comments, and test, fixture, golden and vendored directories, excepted) and
prints each finding as `C18 <file>:<line>`. **C18 is an error**: a finding fails
`strict`. Existing code that still violates it is exempted per repository; an
[exemption](#exemptions) (`exempt: C18`) names a reviewed exception, with a
reason and the `paths` it covers.

---

## Exemptions

A rule can be wrong for a repository's *kind* without being wrong in
general — a library chart has no values of its own to schema (C2); a fork
of a non-MIT upstream cannot relicense itself (C9). When that happens, the
rule is amended here, in its own pull request, with the reason (see "When
the contract is wrong" in this repository's `CLAUDE.md`), and the
repository declares the exception mechanically so it stays visible rather
than merely absent.

A mirror chart is not an exception: C1 itself accepts it when it declares
`truvity.io/mirror` (see C1), so it needs no entry here.

A repository declares an exception in `.github/policy-conformance.yaml`:

```yaml
exempt:
  C2:
    reason: library chart takes no values
    charts: [example-routes]
  C9:
    reason: fork of an Apache-2.0 upstream; cannot relicense
  C13:
    reason: the worked example documents one region on purpose
    checks: [region]
    paths: [examples/regional/*]
```

`reason` is required and reviewed like any other change. `charts:`, where
the rule is chart-scoped (C1, C2, C3), names which charts the exception
covers; a rule with no `charts:` line is exempted for the whole
repository. C13 takes two narrowing lines of its own: `checks:` names which
of its five checks the exception suppresses (`domain`, `tenancy`, `env`,
`region`, `ticket`) and `paths:` the shell globs of the files it covers;
omitted, each means all. This is not the `policy-conformance` action's `skip:` input —
that silences a whole rule for one CI run and demands a reason on every
invocation, for a rule that genuinely cannot be checked here yet or a temporary gap being tracked elsewhere. An exemption is
committed, permanent until the exception is removed, and answers to a
named rule and reason rather than a blanket skip.

An exempted rule is not silently `PASS`: `policy-conformance` reports it
as `EXEMPT` (C9) or narrows exactly which sub-check the exemption
suppresses (C1, C2 by chart; C5, the missing-heading-for-the-latest-tag
check only — format, order and duplicate headings still run; C13, the
findings the exemption covers, counted on the line), so the job
summary shows a reviewed exception rather than indistinguishable
conformance.

**A repository is not free to invent its own exception.** An exemption
file naming a rule this section does not list, or a reason that does not
match the kind of case above, is itself a gap: fix the rule text first,
here, then adopt it.

---

## What the rules assume

These are not numbered, because a checkout cannot show them; they are how a
component is built and released, and they are held by the shared workflows
rather than by each repository.

- **One tag stamps every artifact**, and a consumer pins one version per
  repository ([release.md §1](release.md)). A Go module at v2 or later
  carries `/vN` in its path before the tag is pushed.
- **The release is the shared workflow.** `release.yaml` is a thin caller of
  `truvity/ci-workflows`' `release-public.yaml`; a hand-rolled release
  needs a written reason. Images are built by goreleaser (with `ko`,
  distroless, unless the image *is* the product); charts are packaged and
  pushed by `helmctl` from `truvity/ocictl`, deterministically, so the same
  content is the same registry digest; a chart pins its own images by digest
  and the release refuses to package one that does not
  ([release.md §5](release.md)).
- **Who cuts a tag.** Automation cuts patches only — immediately for a
  security fix, weekly when merged bumps have moved the default branch —
  and only once `vars.AUTO_RELEASE` arms it. Every first release, minor and
  major is a person's tag ([release.md §4](release.md)).
- **Promotion is pull-based.** A producer releases and stops. A consumer
  moves its own pin, and that pull request carries the zero-diff render as
  its evidence ([release.md §6](release.md)). No producer pushes a pin into
  a consumer.
- **The shared-workflow pin is a commit SHA with the tag in a comment**,
  moved by the bot, never by hand.
- **Hosted runners only**, enforced by the shared workflows' refusal of a
  self-hosted runner for a public caller ([repository.md §7](repository.md)).
- **A chart is agnostic about how a workload gets its cloud identity.** It
  exposes `serviceAccount.{create,name,annotations}` and grants nothing;
  whether Pod Identity, IRSA or something else binds the account is the
  platform's ([platform.md §2](platform.md)).

## Retired forms

Retired on **2026-09-29**, when this contract replaced the two doctrines it
folds in. A repository still carrying one fails the rule named.

| Retired | Replaced by | Rule |
|---|---|---|
| `version: 0.0.0-dev` in a committed `Chart.yaml` (the ci-plane doctrine's form; five charts used it, seventeen used `0.0.0`) | `0.0.0` | C1 |
| grouped CHANGELOG headings — several `## Unreleased` sections, a suffixed `## Unreleased — <topic>`, or one heading covering several versions | one `## vX.Y.Z` per tag, one `## Unreleased` | C5 |
| "a patch cut for dependency bumps alone has no CHANGELOG heading" (the ci-workflows doctrine) | every hand-cut tag has a heading; an automatic patch needs none unless it ships entries, when the workflow writes it (amended 2026-09-30, 2026-10-01) | C5 |
| "a public repository never names its consumers" (the ci-workflows doctrine) | a `Consumers` section naming repository and surface, never version | C8 |
| a per-repository `docs/doctrine.md` restating design rules | a link to this contract | C8 |

The road not taken on consumers, because git will not keep it: keeping the
consumer map only in the consuming estate was the previous rule, and it
kept versions out of public text, which this contract still does. What it
lost was the blast radius — an author could not see who a rename would
break. Naming the repository and the surface, and nothing else, recovers
that without publishing anything a consumer's own pin does not already
say.

Amended 2026-11-10: the `Consumers` section is optional in this contract, as
[C8](#c8-the-readme-answers-a-newcomers-questions-in-order) says, and the
shared checker keeps asking for it until its release is announced. The map was
found stale in about ten READMEs, and a stale map is worse than none.

## Applies to

The scope is the rule in [Scope](#scope); this list is that rule applied on
2026-09-29, for the conformance action's first run. A repository created
later is in scope by the rule, not by being added here.

| Repository | Ships |
|---|---|
| `access-roster` | charts, images, Go module, CLI, action |
| `amazon-eks-pod-identity-webhook` | chart, image |
| `argocd-ecr-updater` | chart, image |
| `audit` | chart, images, Go module |
| `ci-actions` | actions |
| `ci-cache` | chart, image, CLI |
| `ci-plane` | charts, images |
| `ci-workflows` | reusable workflows, renovate preset |
| `cloudflare` | charts, image, Go module |
| `cnpg` | charts |
| `gateway` | charts |
| `gemaal` | chart, image, Go module |
| `github-structure` | Go module |
| `nats` | chart, image, Go module |
| `observability` | charts, image |
| `ocictl` | CLIs, charts |
| `openbao` | charts, Go module |
| `policy` | contracts, Go module, packages, example charts and images |
| `tailscale` | chart, image, Go module |
| `workstation` | CLIs |

## Conformance

| Rule | Mechanism |
|---|---|
| C1 chart versions | `policy-conformance`: every `Chart.yaml` reads `0.0.0` |
| C2 values schema | `policy-conformance`: `values.schema.json` beside every `Chart.yaml`, unless a library chart is [exempted](#exemptions) |
| C3 goldens and refusals | `policy-conformance`: `tests/golden/<chart>/` and `tests/invalid/<chart>/` are non-empty, or the Go chart tests name both |
| C4 leak canary | `policy-conformance`: the script exists and `check` depends on `leak-canary` |
| C5 CHANGELOG | `policy-conformance`: heading grammar, order, one `Unreleased`, a heading for the latest tag unless it is an automatic patch (Z > 0, `X.Y` of the newest heading) |
| C6 devbox pins | `policy-conformance`: no `latest` in `devbox.json` |
| C7 renovate | `policy-conformance`: extends the shared preset; every override has a `description` |
| C8 README | `policy-conformance`: the eleven headings, in order, until the checker is changed in `truvity/ci-actions`; after that, the ten required headings, with `Consumers` and `Platform part and company part` optional and the second checked for shape when present |
| C9 licence | `policy-conformance`: `LICENSE` is MIT, unless a fork is [exempted](#exemptions) |
| C10 security workflow | `policy-conformance`: `security.yaml` exists with `go.mod`; `vuln` in no other workflow's recipes, and not reachable from the `Justfile`'s `check` |
| C11 image names | `policy-conformance`: no image repository ends in `<repo>/<repo>` with nothing published beside it |
| C12 pinned installs | `policy-conformance`: no `@latest`, no unversioned `oci://` install |
| C13 estate facts | `policy-conformance`: the five checks above (`domain`, `tenancy`, `env`, `region`, `ticket`); review for the rest; the leak canary catches the hostname, account and registry half |
| C14 ServiceAccount per component | the chart's own render test; review elsewhere |
| C15 library chart | the chart's own render tests (`PortsEqualConfig`, `EnvIsDeclared`) and the lock test; review elsewhere |
| C16 configuration verbatim | the chart's own render test (`ConfigMapEqualsConfig`, `ChecksumFollowsConfig`, `ValidDocument`); review of a product chart's mapping |
| C17 composed schema | the chart's own test (`ChartSchemaIsComposed`) and the `drift` recipe |
| C18 runner-agnostic YAML | `policy-conformance`: no in-cluster service address, no `runner.environment` branch, no static AWS credential in workflow and action YAML |
