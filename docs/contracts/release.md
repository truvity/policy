# The release contract

Version: 1.2 · Effective: 2026-12-15 · Changes: see [CHANGELOG](../../CHANGELOG.md)

**Normative.** How a version is cut, what it means, and what a consumer
must see before adopting it.

## 1. One tag stamps everything

Pushing `vX.Y.Z` releases every artifact the repository produces at that
version: the images, the charts, the modules, the packages, the documents.
Committed chart versions are a placeholder that never moves; the release
stamps them.

A consumer therefore pins **one version per repository**. Two artifacts from
one repository at two versions is a lag to close, never a choice.

The one exception is the **mirror chart**: a chart that republishes a
third-party artifact unchanged is not the repository's own artifact, carries
the upstream's version, and is published at that version only if it does not
exist yet ([component.md C1](component.md)).

## 2. Versions mean what they mean to the consumer

Read from the outside, not from the diff:

- **Major** — something that worked stops working: a removed or renamed
  value, a changed object name, a changed selector (immutable on a live
  object, so the upgrade becomes a delete and a recreate), a new required
  field with no default.
- **Minor** — a capability is added, and its default renders exactly what the
  previous version rendered.
- **Patch** — no rendered output changes and no interface changes.

A module whose language requires a major suffix in its path carries it
**before** the tag is pushed. A tag whose metadata disagrees with its path
can never be fetched, and a tag that has been fetched once cannot be taken
back.

### Until a product is stable

A product declares its state in its **README**: `stable` or `stabilizing`.
Absent means `stable`. A product that is **stabilizing** is still finding the
shape of its documents, values and schemas, and for it the rules above bend in
exactly two ways:

- **A breaking change may ship in a MINOR release**, never in a patch. Its
  changelog entry starts with **Breaking:**, names the step to take, and links
  the versioned upgrade page ([docs.md rule 7](docs.md)).
- **Automation cuts a patch only for non-breaking `fix:` changes** (§4). A
  breaking change that reached the default branch under a `fix:` subject is a
  mislabelled change, and is released by a person as a minor.

A major is not the tool *yet* because, in a language whose module path
carries the major (Go's `/v2`), every importer must change its import path at
once, mid-rollout, for a change a minor can announce just as well.

**Exit criteria.** A product is `stable` when ALL of these hold; its README
says so in the pull request that makes them true:

1. **Document N/N-1 reading is in place** ([config.md §7](config.md)) for
   every document the product reads.
2. **A chart value that is renamed keeps the old key**, with a deprecation
   warning, for one minor.
3. **The schemas are published as release assets**, so a consumer validates
   against the version it runs.
4. **The CI gates exist**: a preset names only built adapters
   ([config.md §9](config.md)); a sub-module requires the root module at the
   tag's version; the catalogue and schema bundles ship with the release.
5. After that, **a breaking change is a major**, and §2 holds without bend.

The criteria are a checklist a person ticks, not a tool's output; criteria 3
and 4 are machine-checkable and are checked where the product has the gate.

### The current line starts at v1.25.0

This repository's url-shortener chart continues a line that used to be
published from another repository, whose last release on that line was in
the 1.22.x series. **The next tag this repository cuts is v1.25.0**, not a
reset to 1.0.0 and not a continuation of this repository's own 0.x tags —
so that a consumer's version range stays meaningful across the move. A 0.x
→ 1.22.x comparison would tell that consumer nothing about continuity, and
it would make the chart that replaces the old one look OLDER than what it
replaces, which is backwards for anything a semver range picks by. From
v1.25.0 on, this repository's tags follow ordinary semver exactly as
described above — no more starting lines to account for.

## 3. The changelog is written for the consumer

`CHANGELOG.md`, newest first, one heading per version, prose bullets. The
pull request that changes something a consumer can see adds its bullet under
the heading it will be released as, creating the heading if it is the first.
A breaking bullet starts with **Breaking:** and names the step to take.

Not the commit subjects: those are written for the reviewer of a diff. A
consumer reading a pin bump needs a different sentence — what changes in the
output, what must be done first, whether a default moved. The file also
travels with the source where a hosted release page does not.

Every minor and major tag has a heading, written by the person who cuts it
([component.md C5](component.md)): one `## vX.Y.Z — <date>` per minor or
major tag, newest first, and at most one `## Unreleased` on top (an automatic
patch that carries entries gets its heading too, below). A release that
changed nothing a consumer can see still gets its heading, and says so.

**The heading is the declaration.** A minor or major is cut from a
**release pull request** titled `chore: release vX.Y.Z`. It renames the
first `## Unreleased` to `## vX.Y.Z — <date>` (or, when nothing is pending,
adds that heading) at the top of `CHANGELOG.md`, and changes nothing else.
When it merges, the auto-release workflow reads the first `## ` heading of
the changelog; if it names a version newer than the newest tag, the workflow
tags exactly that version on the default branch's tip, at once, outside the
weekly batch. `## Unreleased` on top declares nothing. A heading pull
request under any other title is still tagged, but only by the next weekly
run.

An **automatic patch release** (a patch tag cut by the auto-release
workflow) must not ship changes under `## Unreleased`. Before it cuts the
tag `vX.Y.Z`:

- If the first `## Unreleased` section has entries, the workflow **must**
  rename it to `## vX.Y.Z` (with ` — YYYY-MM-DD` only where the newest
  version heading carries a date) through a pull request that it
  auto-merges, and **must** then tag the merge commit, so the tag names the
  commit that carries its own heading. The workflow does not push to the
  default branch directly.
- If `## Unreleased` is empty or absent (a dependency-only patch), the
  workflow need not write a heading: C5's automatic-patch exemption applies.
  It **must** write a `## vX.Y.Z` heading only under `changelog-heading:
  always`, or when the repository's convention gives every patch a heading
  (the newest patch tag has one).
- A `## vX.Y.Z` heading that already exists **must not** be rewritten.
- It **must** stand aside, cutting no tag and opening no pull request,
  while a hand-prepared heading pull request for a minor or major release
  is open. The person who cuts that release writes its heading; it covers
  everything since the previous heading.
- When the first heading already declares a version newer than the newest
  tag, it **must** tag exactly that version and write no heading of its
  own, so a patch is never cut over a declared minor or major.
- A repository whose rules require an approving review on every pull
  request **must** set `changelog-heading: never`, which restores the
  previous behaviour (tag, touch nothing, notes in the GitHub release): the
  release App cannot approve its own pull request.

If the heading's pull request does not merge in time, the run fails with no
tag cut and the next run resumes that pull request.

**How to check.** The latest tag has a heading, except a tag `vX.Y.Z` with
Z > 0 whose `X.Y` equals the `X.Y` of the newest heading (the newest
`## vX.Y.Z` in the file, which the tag may exceed). Such a tag is an
automatic patch and its missing heading is correct. Any other tag without a
heading fails: every `vX.Y.0`, `vX.0.0` and pre-release, and a patch of a
line no heading carries. An earlier tag is not re-read; it was judged when
it was the latest.

**A change to a contract is a CHANGELOG entry too**, under a `### Contracts`
sub-heading of the version it ships in. Each contract carries a header
naming its version and the date it took effect; the entry says what a
repository held to it must now do differently.

## 4. Who cuts a tag

**Every first release is a person's tag**, pushed after the changelog heading
for that version has merged.

**Every minor and every major is a person's release pull request** (§3):
`chore: release vX.Y.Z`, whose heading `## vX.Y.Z — <date>` at the top of
`CHANGELOG.md` declares the version. A minor or major carries a decision, and
merging that pull request is the moment someone made it; the bot tags the
merge at once, so no release tag is pushed by hand.

Automation otherwise cuts **patches only**: immediately for a security fix or
a `fix:` merge, and on a schedule when merged dependency bumps have moved the
default branch past the latest tag. It never chooses a minor or a major by
itself; it only tags the one a person's release pull request declared.

The trap in that split, worth stating because it has caught people: the
scheduled lane asks whether the branch has moved, not *what* moved it. A
feature merged and left without its release pull request ships in the next
automatic **patch**. So the `chore: release vX.Y.0` pull request is opened
when the feature merges, not when it is convenient.

## 5. The build is the release

Artifacts are built once, in CI, from the tagged commit, and published from
that build. Nothing is built on a laptop and pushed. A release that can be
produced by one person's machine is a release nobody else can reproduce.

Images are referenced by digest in everything the release publishes, so what
a consumer installs cannot be moved under them by a tag being repointed.

That is an ORDERING requirement before it is a preference. A digest exists
only once the image is built, so anything that embeds one — a chart, a
manifest, a lockfile — is produced **after** the images and **from** them.
A release that publishes a chart first publishes one with the field empty.

The ordering is made impossible to get wrong rather than merely written
down: **one job** builds and pushes the images and then packages the
charts from the file that build produced. A chart cannot be published
before its images exist, because it is packaged from something that does
not exist until they do. And the release refuses outright to package a
chart whose image entries are not all digest-pinned.

**Two tools, and nothing of ours between them.** The build tool builds and
pushes; the registry tool reads what it pushed, bakes the digests into the
charts and pushes those. A script in this path is a third thing to keep
correct, and — being ours — the one most likely to reproduce a schema
somebody else owns.

Each language's own compiler still runs, as a hook: a jar, a wheel and a
JavaScript bundle are what `go build` is for Go. That is a build, not a
release step, and the difference is that nothing there publishes anything.

**ONE destination per repository.** Public artifacts to a public registry,
private to a private one, never both. What varies between a local loop, a
CI loop and a release is *where* — one environment variable — and never
*what is built*. A release that can be told to publish somewhere else is a
release that eventually will be.

## 6. Adoption is proved, not asserted

A consumer adopts a release only when the output it produces is
**byte-identical to what runs**, or differs exactly by the change the
release announced. That render, or that plan, is the evidence attached to
the pull request that moves the pin.

Moving from hand-written objects to a chart is one change whose diff is
empty. Tightening a default is a separate release, adopted separately, with
its diff visible.

This is the rule that makes the rest of the contract worth anything: without
it, "no rendered output changes" in a patch is a claim rather than a fact.

## 7. A published artifact is tested AS PUBLISHED

The artifact a consumer installs is not the one in the tree, and the
difference is invisible from inside the repository.

This repository published a chart that could not render a single
Deployment. Its image values were empty, because the release built the
images in a later job than the one that packaged the chart. Every test
passed — each supplied images of its own, as a test naturally does — and
the release was green. It was found by installing the published chart onto
a cluster, which is the only place the two versions of the artifact differ.

So, for every artifact this repository publishes:

- **There is a test for the as-published case** — the chart with no values
  supplied, the package imported by nothing but its own name, the binary
  run with no flags. That case is the only one every consumer has, and it
  is the one a fixture-driven suite never covers.
- **A test that supplies what a consumer would not supply proves nothing
  about the artifact.** It is still worth having; it is not evidence that
  the thing installs.
- **A check that reads a shape is checked against the shape in use.** A
  guard looking for `images:` in a chart that spells them `image:` finds
  nothing, passes, and reports that it verified something. A guard that
  silently does not guard is worse than no guard, because it is believed.

The gate for this is [decision 0005](../decisions/0005-kind-is-the-gate.md),
run as its own CI job the way rule 2 of the
[repository contract](repository.md) requires of anything heavier than the
gate: the example is installed on a real cluster, from the published
artifacts, and that install is what a release is measured by.

## Conformance

| Rule | Mechanism |
|---|---|
| 1. one tag | the release workflow stamps every artifact from one tag |
| 2. versioning | review |
| 3. changelog | the component contract's C5 check: a heading for the latest tag except an automatic patch (Z > 0, X.Y of the newest heading), one `Unreleased`; the auto-release workflow writes the heading of a patch that carries entries before it tags, and tags the version a merged release pull request's first heading declares |
| 4. who cuts | a first release is a person's tag; a minor or major is a person's `chore: release vX.Y.Z` pull request, tagged by the auto-release workflow (`.github/workflows/auto-release.yaml`, ci-workflows v7.1.0) on merge; every other automatic tag is a patch |
| 2. stabilizing: no breaking patch; automatic patches are non-breaking `fix:` only | review — unchecked (the auto-release workflow does not yet read the product's state) |
| 2. stable: the exit criteria | review — unchecked; criteria 3 and 4 are CI checks where a product has them |
| 5. built in CI | the release runs only from a tag, in CI; one job builds then packages; the chart publish refuses an unpinned image; a test asserts every image declares every architecture, that no Dockerfile executes while building, and that no registry is hard-coded |
| 6. adoption | the consumer's pin bump carries the diff |
| 7. tested as published | a chart test renders with NO values supplied; the kind lane installs the published artifacts |
