# Changelog

What changed for someone consuming this repository, newest first, one
heading per tag. The prose bullets are written for a consumer; the commit
subjects under them are the GitHub Release's own list.

## v1.63.4 — 2026-12-30

- Dependency updates.

## v1.63.3 — 2026-12-30

- Dependency updates.

## v1.63.2 — 2026-12-30

- Dependency updates.

## v1.63.1 — 2026-12-30

- Dependency updates.

## v1.63.0 — 2026-12-29

### Contracts

- **A [UI contract](docs/contracts/ui.md), version 1.0**, with its
  [guide](docs/guides/ui.md) and a neutral default theme: design tokens, the
  page frame, navigation, components, states, words, accessibility and the
  limits a strict content security policy sets
  ([0017](docs/decisions/0017-ui-is-rules-and-tokens-not-a-library.md)). It
  binds only a repository that adopts it. **Adoption:** none required.

## v1.62.0 — 2026-12-28

### Added

- **`service-lib` has optional blocks a chart can include beside its
  components**, each off unless `enabled`: `service-lib.networkPolicy`
  (`apiServer.{cidrs,port}`, `dns.to`, `extraIngress`, `extraEgress`; an
  enabled policy with a needed list left empty is refused, and
  `apiServer.ciliumEntity` also renders a CiliumNetworkPolicy for the
  `kube-apiserver` entity, so far rendered only, not run),
  `service-lib.monitoring` (a PodMonitor or ServiceMonitor) and
  `service-lib.alerts` (the chart's rule groups as a PrometheusRule or a
  VMRule). Their shapes are `schemas/fragments/network-policy.json`,
  `monitoring.json` and `alerts.json`. **`service-lib.image` also reads a
  chart's own `image` block** handed in the spec. Charts that include none of
  these render unchanged. **Adoption:** none required.

## v1.61.2 — 2026-12-28

- Dependency updates.

## v1.61.1 — 2026-12-21

- Dependency updates.

## v1.61.0 — 2026-12-18

### Changed

- **The catalog's estate check admits a row that only workload tokens can
  use.** A project that mints no certificate identity in an environment may
  still carry a row there when the row grants at least one peer, every peer
  states a workload-token identity, and the row is not `strict`. A project
  peer whose project mints no certificate identity is accepted when it states
  a token identity. Any other row or peer on such a project is refused as
  before, and the message still says "no workload identity". The `Estate`
  interface does not change.

### Fixed

- **The component contract's "Applies to" table lists `tailscale`'s image.**
  The repository now publishes one, so it ships a chart, an image and a Go
  module.
- **`golang.org/x/net` v0.64.0**, which fixes GO-2026-7051. The module's
  `x/sync`, `x/sys` and `x/text` requirements move with it.

## v1.60.0 — 2026-12-15

### Added

- **A peer's SPIFFE ID is read in either form.** `transport` now accepts
  `spiffe://<trust domain>/k8s/<cluster>/ns/<namespace>/sa/<account>` as well
  as `spiffe://<trust domain>/ns/<namespace>/sa/<account>` and admits the same
  account from both: the cluster is read, not compared, so an allow-list needs
  no change. `transport.ParseSpiffeID` returns the trust domain, the cluster
  (empty for the short form), the namespace and the account, and refuses any
  other shape. `transport.SpiffeIDK8s` builds the new form. **Nothing emits
  it yet:** `transport.SpiffeID`, `Peer.Resolve` and the certificates a
  platform issues keep the short form. **Adoption:** a service built on this
  version admits both forms; take it before a platform starts issuing the long
  one.
- **The calls catalog can say how a caller's workload token is recognised,
  and which audience a callee takes.** A peer in `schemas/calls.json` takes
  three optional fields: `name`, and `issuer` (an https URL) with `subject`,
  which come together (the pair is the token identity). An environment of a
  service takes an optional `audience` object with `eks` and `azure`: the
  callee's one audience for each cloud, stated once on the callee and never
  per caller. By convention the EKS value is `<service>.<namespace>.svc`; the
  Azure value is the callee's Entra application client id, which differs per
  environment. They are on `catalog.Peer` (`Name`, `Issuer`, `Subject`) and
  `catalog.ServiceEnvironment` (`Audience`, type `catalog.Audience`).
  `Catalog.WorkloadTokenPeers(project, environment)` returns the peers that
  state any of the peer fields, per component, and
  `Catalog.AudienceFor(project, component, environment)` the callee's
  audience. `TLSPeers` and the grant rules are unchanged, and a catalog
  without the fields validates as before. The audience also takes `aws` (for
  callers using AWS outbound identity federation, `sts:GetWebIdentityToken`;
  `catalog.Audience{EKS, Azure, AWS}`): when it is absent, a consumer may fall
  back to `eks`. A project peer without `issuer` and `subject` is derived by
  the consumer as the EKS issuer of the callee's cluster with subject
  `system:serviceaccount:<ns>:<sa>`; a peer on another cluster (cross_cluster)
  MUST state both.
- **The catalog has a third peer form, for a caller with no Kubernetes
  identity.** A token-only peer (an AWS role, whose subject is the role ARN; an
  Azure Container Apps managed identity, whose subject is its object id)
  states exactly `name`, `issuer`, `subject` and `why`, all required, and no
  project, platform, namespace or serviceAccount. The two existing forms are
  unchanged. A token-only peer is not a certificate identity:
  `Catalog.TLSPeers` skips it (the `tls.peers` it feeds gets no empty entry,
  and is the same as without the peer), `Peer.Resolve` returns empty strings,
  the estate checks pass over it, and `Catalog.WorkloadTokenPeers` returns it
  with an empty namespace and account. `Peer.IsTokenOnly()` tells the form.

### Contracts

- **The release contract is 1.2: a minor or a major is cut from a release
  pull request.** [§4](docs/contracts/release.md) no longer says every minor
  and major is a hand-pushed tag. A person opens `chore: release vX.Y.Z`,
  which writes `## vX.Y.Z — <date>` at the top of `CHANGELOG.md` (§3), and
  the auto-release workflow tags that merge at once; a heading pull request
  under another title is tagged only by the next weekly run. A first release
  stays a person's tag, and the patch lanes are unchanged. The trap in §4 is
  reworded for the new lane: a feature merged without its release pull
  request still ships in the next automatic patch. The workflow moves to
  ci-workflows v7.1.0. **What a repository held to the contract does
  differently:** nothing, unless it arms the same workflow; then it opens a
  `chore: release` pull request instead of pushing a tag. Nothing a consumer
  runs changes.

## v1.59.2 — 2026-12-14

- Dependency updates.

## v1.59.1 — 2026-12-07

- Dependency updates.

## v1.59.0 — 2026-12-03

### Changed

- **The library's containers have a read-only root file system, and its pods
  no token for the cluster's API**
  ([guide](docs/guides/charts.md#what-the-library-derives-so-you-do-not-write-it)).
  Every container it renders (the process, the steps of `platform.prepare`,
  the identity check) gets `readOnlyRootFilesystem: true`, and the Deployment
  and the identity check's Job get `automountServiceAccountToken: false`.
  `platform.podSecurity.readOnlyRootFilesystem: false` and
  `platform.serviceAccount.automountToken: true` turn either back, for one
  component. **Adoption:** a process that writes outside its volumes (`/tmp`,
  a cache) fails at start until the chart gives it an `emptyDir`; one that
  talks to the cluster's API sets `automountToken: true`. A chart whose
  `values.schema.json` is composed re-runs `just chart-schemas`, and its
  goldens gain the two fields.

## v1.58.0 — 2026-12-03

### Added

- **The library runs one image as several processes, and steps before a
  process** ([0016](docs/decisions/0016-a-component-names-its-process-and-the-steps-before-it.md),
  [guide](docs/guides/charts.md#one-image-several-processes)).
  `platform.command` is the process a component runs when the image's entry
  point is not it; the file still arrives by `pathEnv` or `pathFlag`.
  `platform.prepare` is a list of `{name, command}` steps, run as init
  containers in order, each with the component's image, file, environment,
  secrets, mounts, resources and security context. A step named like another
  container of the pod is refused. A chart that sets neither renders the same
  bytes as before. **Adoption:** a chart whose `values.schema.json` is
  composed bundles this fragment, so run `just chart-schemas` and commit the
  result when taking this release (`TestEveryCommittedChartSchemaIsTheComposedOne`
  in the example fails until then).

### Changed

- **The migration skills are read against `v1.57.1` and the example's current
  commit** (`.agents/skills/`). helm-kubernetes gains the shared-cluster
  database mode (client certificates, no role from `-infra`) with its gap
  against step 15, `exposure.parentRefs`, and `platform.command` and
  `platform.prepare`; github-ci gains the example's auto-release on
  ci-workflows v7.2.5 (a release pull request for every release) and its gap
  against release.md §4. `AGENTS.md` now asks that a change which alters what a
  skill says updates the skill in the same pull request.
- **The testing guide says where the example's lanes went.** Its links to the
  example's former kind lane (the fixture, the suite image, the install and
  prober scripts, the identity smoke test) were dead since the example moved
  its integration to a shared cluster on 2026-10-23. They now point at the
  last commit that had each file, and the guide names the example's current
  recipes. The mTLS guide says no check in the example replaces the identity
  smoke test.

## v1.57.1 — 2026-11-30

### Contracts

- **The component contract is 1.2: a README states its platform part and its
  company part.** C8 gains an optional `Platform part and company part`
  section, with a stated shape, after `Install and a worked example`. The
  contract no longer asks for a `Consumers` section, and says a README table
  needs no typed latest-version number, because nobody keeps them true. The
  shared checker still requires `Consumers` until it is changed in
  `truvity/ci-actions`, so keep the section until that release is announced
  here. The new section becomes required in a later version of the contract,
  after each repository has had its README pull request. Nothing a repository
  passes today fails.
- **Proposed: the box contract** ([contracts/box.md](docs/contracts/box.md)).
  What a shared platform publishes about a company's box, the places a company
  writes to, and the four things each place needs. It is a proposal with two
  open questions and changes nothing a consumer runs.

### Added

- **A working agreement** ([working-agreement.md](docs/working-agreement.md)):
  how people and agents work on a shared platform. The
  [delegation model](docs/delegation-model.md) now lists twelve areas, shows the
  per-project gitops layout, and has a section on how the platform and a
  company meet at the box. The glossary defines box, platform part, company
  part, platform admin and company SRE.

## v1.57.0 — 2026-11-06

### Added

- **A command for a company's CI: `cmd/tenant-validate`.**
  `tenant-validate [-digest] DIR` runs `tenant.Load`, `Bundle.Validate` and
  `Digest` over the bundle in `DIR` and prints the company and the pin
  (`-digest`: the pin alone), which is the digest `ocictl digest DIR` prints.
  A refused bundle prints every failure, one per line with its code, and
  exits 1; a check that could not run (a bad flag, no directory) exits 2. It
  does not run `Check`, which needs the platform's record of the company.
  Run it with `go run github.com/truvity/policy/cmd/tenant-validate@<version>`.
  Nothing existing changes.

## v1.56.0 — 2026-11-06

### Contracts

- **New: the tenant bundle contract** ([contracts/tenant.md](docs/contracts/tenant.md),
  [decision 0015](docs/decisions/0015-a-companys-configuration-is-a-pinned-validated-bundle.md)).
  What a company hands a shared platform as its configuration: a directory of
  strict YAML sections plus a manifest, checked against the platform's record
  of that company, accepted whole or refused with stable codes, and pinned by
  the OCI manifest digest of the bundle as `ocictl static push` publishes it.
  It is distinct from the tenancy contract, which describes a tenant namespace;
  the glossary now tells the two apart. Nothing a consumer runs changes: the
  schemas and the checker arrive in later changes.

### Added

- **Schemas for a company's configuration bundle:** `schemas/tenant.v1/`.
  One strict schema per section file (`manifest`, `projects`, `clients`,
  `access`, `alerts`, `status`, `ci`, `registry`, `github`) plus the `defs`
  they share. A name is one bare name and never a pattern, a redirect never has
  a wildcard, a webhook receiver's target is the name of a secret and never a
  URL, an e-mail receiver's target is one address, and an unknown field is
  refused. The `github` section is checked for its organisation key only; the
  rest of its shape stays with the tool that applies it. A grant's `why` is
  deliberately left to the validator, so a missing reason has its own code.
  They are embedded in `policy.Schemas` and load with `config.Validate`; no
  existing schema changes.
- **New package `tenant`: the checker for a company's configuration bundle.**
  `tenant.Load(fs.FS)` checks each section against its schema, decodes it
  strictly and refuses a file the contract does not name or an interface newer
  than it reads. `Bundle.Validate()` checks what needs no platform: bare
  names, no duplicate, a reason on every grant, every reference defined in the
  bundle. `Bundle.Check(Registration, Estate)` checks the bundle against what
  the platform holds about the company (zones, e-mail domains, registries, the
  organisation, reserved names, and one opaque ceiling per domain that the
  `Estate` enforces; an omitted ceiling admits nothing). A refusal is
  all-or-nothing and aggregated: every failure is returned as `tenant.Errors`,
  each with a stable code (`unknown-field`, `invalid`, `unknown-interface`,
  `duplicate`, `missing-reason`, `cross-company-ref`, `provider-owned`,
  `ceiling-exceeded`, `wrong-org`), a file, a path and a reason. `Digest`
  gives the pin: the OCI manifest digest of the bundle as `ocictl static push`
  packs it (ocictl's own deterministic packer, the default artifact shape, no
  annotation and no source date), so a company publishes with
  `ocictl static push`, checks with `ocictl digest <dir>`, and the platform
  pins the real manifest digest a registry reports. It is unchanged by file
  modes, times or order. The module now requires `github.com/truvity/ocictl`
  (v0.12.0) and lists its `ocictl` command as a tool; a new ocictl can move
  every pin, and the golden digests in the tests say so. A file holds one YAML
  document and is a regular file, no two names differ only in case, a host is
  claimed once, and a receiver's target is a bare secret name or one address.
  Nothing links the package yet, so a pin bump changes no behaviour.

## v1.55.1 — 2026-11-02

- Dependency updates.

## v1.55.0 — 2026-10-28

### Added

- **The who-calls-whom catalog for mutual TLS has a home.** New package
  `transport/catalog` and schema `schemas/calls.json`: for each callee (a
  component exposing `tls.peers.<component>`), the identities outside its own
  release that may call it, per environment. `catalog.Parse` checks a catalog
  file against the schema and validates it (bare names, a reason on every
  grant, exactly one of project or platform, no duplicate grant, no strict on
  a gateway-fronted component); `ValidateEstate` binds it to an estate you
  describe through the small `catalog.Estate` interface (known projects and
  environments, workload identity, enforcement) and refuses a strict
  component that omits a caller granted on a sibling; `TLSPeers` derives a
  release's `tls.peers` values; `Peer.Resolve` takes the trust domain as an
  argument. Nothing in it names an estate.

## v1.54.5 — 2026-10-26

- Dependency updates.

## v1.54.4 — 2026-10-23

- Dependency updates.

## v1.54.3 — 2026-10-22

- Dependency updates.

## v1.54.2 — 2026-10-21

### Added

- **Component contract rule C18: workflow and action YAML is runner-agnostic.** No in-cluster service address, no expression branching on `runner.environment`, no static AWS credential. `policy-conformance` (truvity/ci-actions) checks it and reports an error; a repository that still has findings carries a reviewed exemption per repository (`exempt: C18`, with a reason and the paths), and the contract says so. The rules are now C1 to C18.

### Changed

- Documentation only: the url-shortener README describes the database connection as it is (libpq environment, no URL; the cnpg client's default retry for a call in flight, a longer start-up wait, `Health` as readiness) and lists the real negative fixtures; `docs/canon/go.md` names the cnpg `pgclient` for the connection; `docs/contracts/platform.md` no longer speaks of a connection URL. No chart, schema or code changes.

## v1.54.1 — 2026-10-19

- Dependency updates.

## v1.54.0 — 2026-10-18

### Added

- **`service-lib.identityCheck` takes an optional `expectAccount`, the AWS account the pod must run in.** A 12-digit string; the template fails the render on anything else, and passes `-expect-account <id>` to the check only when it is set (nothing changes for a chart that does not set it). The check then fails, and with it the install, on an identity from another account, so a wrong estate is reported by the hook instead of as a permissions error later. The command compares the STS `Account` and the account in the caller's ARN. **It needs an `identity-check` image from truvity/k8s v0.34.0 or later**; an older image does not know the flag and fails every retry, so move the chart's `images.identity-check` pin first. The url-shortener example gains `identityCheck.expectAccount` (empty by default; a chart test sets it); its `images.identity-check` pin moves to truvity/k8s v0.34.0 (`tag: "0.34.0"`, digest of the multi-arch index), the first image that knows the flag. [Decision 0013](docs/decisions/0013-pods-are-admitted-with-their-identity.md) and platform.md rule 11 name the account among what the check verifies.

### Changed

- **`docs/landscape.md` lists `truvity/edge` instead of `truvity/gateway` and `truvity/cloudflare`.** Both were folded into `truvity/edge` (Go module `github.com/truvity/edge/v3`, all charts at 3.x); `gateway` is archived and `cloudflare` is the old name of `edge`. The Edge rows and the "How they fit" paragraph name `edge`, and `hack/landscape.sh` generates its row instead of the two old ones. Documentation only.

## v1.53.1 — 2026-10-16

- Dependency updates.

## v1.53.0 — 2026-10-16

### Changed

- **[`url-shortener`](https://github.com/truvity/url-shortener) uses `truvity/cnpg` client v2.30.0 and drops its own request retry.** v2.30.0's `DefaultRetryPolicy` is bound by time, not by a try count (no cap on tries, 0.2 s to 2 s back-off, a 45 s budget), which is what the example's `requestRetry` (1000 tries, 0.2 s to 2 s, 30 s) was a copy of after the old five-try default ran out in about 1.5 s. A call in flight now uses the library default, so it waits up to 45 s for a CloudNativePG switchover (10 to 30 s) instead of 30 s; a caller's own deadline still ends the wait sooner. The start-up policy stays separate, and `CNPG_CLIENT_RETRY_*` still overrides both.
- **`url-shortener-infra` renders the runtime role's password through cnpg-database 2.31.0 in both modes, and has no database template of its own.** The subchart is now unconditional. Where the chart owns its Cluster (the Cluster declares the managed role), `templates/credential.yaml` is gone: the password comes from one `cnpg-database.roles` entry with `databaseRole: false`, which renders only the Password generator and the once-only ExternalSecret, with the same names, keys, labels and `refreshInterval: "0"`, so no password regenerates. The platform-owned render is byte-identical for the live Argo values. **Breaking for a platform that relied on the defaults:** `cnpg-database.roles` now defaults to empty (the old default was the live install's role), so a platform-owned install states the role itself (the live platform already does), and an install that sets `postgres.runtimePassword.generate` on its own Cluster adds the one `databaseRole: false` entry; the render fails, naming the value, when `roles` and `postgres` disagree. See `charts/testdata/infra-generated-password.yaml`.

## v1.52.1 — 2026-10-16

### Fixed

- **`config.Load`, `config.LoadKind` and `config.Validate` compile each JSON schema once per process, not on every call.** Each call used to compile the caller's schema and parse and compile every shared schema this repository embeds, about 3 ms and 10,000 allocations for a small schema, which a service with a reload loop or a test that validates in a loop paid again and again. The compiled schema is now kept per schema text and shared by concurrent callers (the compiled form is immutable; a `-race` test covers it). Results and error text are unchanged, including for a schema that does not compile, which fails with the same message every time. Measured on the config package benchmarks: `Validate` 3.4 ms to 0.03 ms per call, `Load` 9 ms to 0.12 ms. Nothing to do to adopt it.

## v1.52.0 — 2026-10-16

### Changed

- **The url-shortener example's infrastructure chart renders the runtime role of a platform-owned database through the cnpg-database chart (2.29.0, `oci://ghcr.io/truvity/charts`).** With `postgres.platformOwned` the `DatabaseRole`, the Password generator and the once-only ExternalSecret are the subchart's, not this chart's. The objects render as before (same names, spec and password Secret, so the password does not rotate and the role is not recreated), except that the `DatabaseRole` no longer carries the platform's `postgres.labels` (a chart default cannot hold a platform's label keys, and a subchart cannot read `postgres`), only the chart's own two labels. A platform that passes nothing new gets exactly this: the `cnpg-database` values default to the live install (release `url-shortener-infra`, role `url_shortener_app`, Secret `url-shortener-pg-runtime`). A platform that wants labels on the role states them in `cnpg-database.roles[0].labels`. A subchart's values cannot be computed from the chart's, so a platform with another release name, role or Secret states `cnpg-database.clusterName` and `.roles` itself; the render fails, naming the value, when they disagree with `postgres`. Without `postgres.platformOwned` nothing changes. [`hack/prove-infra-render.sh`](https://github.com/truvity/url-shortener/blob/master/hack/prove-infra-render.sh) renders the chart at any ref beside this tree with real values and compares the two object by object.

## v1.51.1 — 2026-10-16

### Fixed

- **The url-shortener example no longer fails requests during a database switchover.** A failover drill (continuous Create then Delete over HTTP while the primary pod was deleted) failed 9 of 587 requests in an 18 s window. Two causes, both in the example. First, every read on the request path (`GetURL`, `GetURLByLongURL`, `FindURLByLongURL`, `ListURLs`, the click-count lookup) ran outside the retry, so the Create handler's look-up failed on the first refused connection or `57P01` (admin shutdown); reads are idempotent and now run inside the store's `Database.Do`, as the writes already did. The click counter's increment stays unretried. Second, the request retry was the client's default of 5 tries, which is spent in about 1.5 s of back-off, while a switchover lasts 10 to 30 s: `PutURL` was retried four times and then returned the connection error. A call in flight now retries every 0.2 to 2 s until its 30 s budget is spent (`requestRetry`; the count is a safety net, the budget ends the wait), and `CNPG_CLIENT_RETRY_*` still overrides. The warning line is now `database call interrupted, retrying` (was `database write interrupted, retrying`) since reads log it too. The error type survives pgx, `database/sql` and gorm (tested against a real pgx pool for refused, hung-up, `57P01` and `57P03`), so the client's `IsRetryable` needed no change.

## v1.51.0 — 2026-10-16

### Added

- **A pod is checked to be admitted with its cloud identity before a release's workloads exist** ([decision 0013](docs/decisions/0013-pods-are-admitted-with-their-identity.md)). On EKS a Pod Identity association is `Synced` seconds before the admission webhook can see it, and credentials are injected only when a pod is created, so a pod created in the gap runs without them for its whole life and a container restart never repairs it. `service-lib.identityCheck` renders a `pre-install,pre-upgrade` hook Job (`restartPolicy: Never`, so every retry is a new pod; `backoffLimit: 6`, `activeDeadlineSeconds: 300`) that runs the `identity-check` image as the component's account and fails until STS answers for an injected identity. The command and its image are owned by [truvity/k8s](https://github.com/truvity/k8s) (`cmd/identity-check`); this repository holds the rule and the template and releases no binary for it. A chart passes the component spec plus `cloudIdentity` (true renders the Job, anything else renders nothing), optionally `expectRole` (a role name) and `image`; absent `image`, the chart's own `images.identity-check` entry. The check pod has labels no Service or budget selects, and the example's infrastructure chart renders its egress policy.
- **The url-shortener example renders the check on a primary install**, for `log`, the one component whose account carries a cloud identity. Its values and schema gain `images.identity-check`, pinned to truvity/k8s v0.31.0 (`tag: "0.31.0"`, digest of the multi-arch index).

### Changed

- **platform.md 1.4, rule 11: a component with a cloud identity must be split.** The infrastructure chart renders the role, the binding, then the ServiceAccount in a later wave (with the `Prune=false,Delete=false` guard); the application chart only names the account and renders the identity check; the infrastructure release is installed and healthy first. Adoption for a chart that renders the account itself: move the account to the infrastructure chart, add `images.identity-check` to the application chart, and include `service-lib.identityCheck` for that component. A chart with no cloud identity changes nothing.
- **The url-shortener example uses the current database client (cnpg v2.29.0), for readiness and for its writes.** Readiness is the client's `Health` (a `SELECT 1` through the real Service, TLS and password, bounded to two seconds). The store's writes that are safe to run twice (`PutURL`, `UpdateURL`, `DeleteURL`, `RestoreURL`) run inside the client's retry, so a switchover or a crash costs a retry and not a failed request; a call in flight gets the client's default patience (5 tries, 30 s), not the minutes the process waits at start-up. The click counter is not retried: it adds one, and a run that committed before the connection broke would count twice. `CNPG_CLIENT_RETRY_*` still tunes it.

## v1.50.3 — 2026-10-12

- Dependency updates.

## v1.50.2 — 2026-10-11

### Fixed

- **The url-shortener example's dashboard has a per-cluster uid, and its folder is applied first.** Dashboard uids are global in the shared Grafana, and the fixed `product-url-shortener` collided: the first cluster to apply it owned it, and another cluster's operator got `[POST /dashboards/db][403] postDashboardForbidden`. The uid is now `<clusterFolderUID>-url-shortener-overview` (the JSON's `uid` is injected, `spec.uid` stays unset), so `clusterFolderUID` is capped at 17 characters (was 26) to keep the uid within Grafana's 40. The `GrafanaFolder` is Argo CD sync wave `0` and the `GrafanaDashboard` wave `1`; before, a first install applied the dashboard before its folder existed, it failed, and the operator does not retry by itself. Migration: when the uid changes, grafana-operator (v5.25, `controllers/dashboard_controller.go`, `content.IsUpdatedUID`) sees `status.UID` differ from the JSON's uid, deletes the dashboard under the old uid and re-creates it under the new one, so the old `product-url-shortener` goes away by itself on the cluster that had created it; verify in Grafana once after the rollout. A product repository that copied the template needs the same three changes.

## v1.50.1 — 2026-10-11

### Fixed

- **The url-shortener example's dashboards folder can be imported across namespaces.** The `GrafanaFolder` now sets `allowCrossNamespaceImport: true`, as the `GrafanaDashboard` already did. The shared `Grafana` lives in the observability namespace, so without the flag the operator skipped the folder, the `url-shortener` subfolder was never created, and the dashboard failed with 403. A product repository that copied the template needs the same line.

## v1.50.0 — 2026-10-11

### Added

- **The url-shortener example ships its own Grafana dashboards.** `observability.dashboards` (off by default, because a cluster without the grafana-operator has no `GrafanaFolder` or `GrafanaDashboard` kind) renders a `GrafanaFolder` (the subfolder `url-shortener`) and a `GrafanaDashboard` from `dashboards/overview.json` (HTTP and RPC rate, errors and latency, replicas, restarts, CPU, memory, error logs). The cluster's grafana-operator places them in the shared Grafana under that cluster's folder. Enabling it needs `clusterFolderUID` and both datasource uids (`datasources.metrics`, `datasources.logs`); `instanceSelector` overrides the shared-Grafana label. It renders nothing with `alerts.remote`. This is the template a product repository copies for its own dashboards.

## v1.49.3 — 2026-10-10

### Fixed

- **Every other component of the url-shortener example now has a memory limit.** `redirect`, `urls`, `migrate` and `verify` are limited to 128Mi, `log` and `web` to 256Mi, and the prober (`prober.resources`) to 128Mi, each 2-3x the peak working set seen over seven days on every environment (never below 128Mi). The requests are unchanged. They are values: `resources.<component>.limits` and `prober.resources.limits`.

## v1.49.2 — 2026-10-10

### Fixed

- **The url-shortener example's counter (`stat`, the JVM component) is limited in memory and sizes its heap from that limit.** It requests 256Mi and is limited to 384Mi, and `JAVA_TOOL_OPTIONS=-XX:MaxRAMPercentage=60 -XX:+ExitOnOutOfMemoryError` makes the heap a share of the container's limit instead of a quarter of the node, and a process that runs out of memory exit at once. Both are values: `resources.stat` and the new `jvmOptions.stat`.

## v1.49.1 — 2026-10-09

### Fixed

- **The url-shortener example survives a slow first database connection.** It moves to `cnpg` client v2.18.3, where the first connection's health-check timeout is retried instead of ending the process, so the service's own 3-minute start-up retry now runs. Every failed attempt is logged at warn level with its number, the error and the delay.

### Added

- **The tenancy contract** ([contracts/tenancy.md](docs/contracts/tenancy.md)): what a tenant namespace on a shared cluster must be (labels, Pod Security with a recorded reason for any departure, a default-deny baseline NetworkPolicy, quota, the role spine, an identity service account per component) and what the platform owes it. It is the replacement for a single chart that rendered a tenant's whole kit.

## v1.49.0 — 2026-10-06

### Added

- **`transport.SpiffeID(trustDomain, namespace, serviceAccount)`** builds the identity string a workload's certificate carries, in the shape `transport` reads a peer by. The trust domain is the caller's.
- **`tls.gatewayFronted` and `transport.CheckMode`.** A workload an edge fronts (the edge terminates TLS and forwards cleartext) can say so, and the `tls` fragment's schema and `transport.Load` then refuse `mode: strict` on it: a strict listener would refuse its only caller. Absent means false, so nothing existing changes.

## v1.48.0 — 2026-10-06

The url-shortener charts adopt delivery-interface steps 14 and 15 and declare interface 15, and the end-to-end chart is folded into the application chart. This is the template a product repository copies.

**Breaking:** the `url-shortener-e2e` chart is no longer published, and `database.owner.*` is deprecated for `database.migration.*`. Both are allowed here because the only installer of the e2e chart is the platform that pins this repository, and it stops installing it at the same pin it declares interface 15 for. The steps to take are below.

### Added

- **`availability: single | high` (interface step 14).** The application chart sizes its replicas and PodDisruptionBudget from it: `single` (the default when the key is absent) runs one replica of every component and renders no budget; `high` runs two and renders a budget with `maxUnavailable: 1`. An explicit `replicas.<component>` and an explicit `disruption.enabled` still win. **A default moved:** `replicas.*` no longer defaults to 2 and `disruption.enabled` no longer defaults to true; a consumer that passed neither now gets one replica and no budget until it passes `availability: high`.
- **`database.migration.*` (interface step 15).** The owner's credential has one route into the chart: `database.migration.passwordSecret` (with `.role`, default `url_shortener_owner`, and `.passwordKey`, default `password`), mounted by the migration hook Job and nothing else. The long-running workloads get `database.app.*` only, as before. `conformance.MigrationSecretOnlyInJobs` now runs in the chart tests, with a prober and `availability: high` switched on.
- **The prober is a workload of the application chart** (`prober.enabled`, off by default; `images.prober`). It takes the release's own `tls`, `otel`, `podSecurity` and `pullPolicy`, runs as `<release>-prober` (or `prober.serviceAccount.name`) and accepts answers from exactly the accounts the chart renders for `urls` and `redirect`. The request-identity Role binds its account too. The release stamps `images.prober` with its digest.

### Changed

- All charts of the product declare delivery interface 15.
- **`database.owner.*` is the deprecated spelling of `database.migration.*`** and is read only when `migration` leaves a key unset. Neither is required by the schema; the render refuses a release that sets neither `database.migration.passwordSecret` nor `database.owner.passwordSecret`. Rename the key when you next touch your values; the old one is removed in a later minor.

### Removed

- **The `url-shortener-e2e` chart (breaking).** It carried the end-to-end suite as a Job and the prober. The prober moved into the application chart (above); the suite is not a chart: it runs from the product's own CI against an ephemeral environment, from the published `e2e` image or `go test`. A platform that installed the chart sets `e2e.enabled: false` from this pin; its prober settings move to `prober.*` on the application release, and the prober's account is now `<release>-prober` (grant that name in `tls.peers`, not `<release>-e2e-prober`). `just example-e2e-chart` and `hack/install-e2e-chart.sh` are removed; `just example-prober` enables the prober on the application release.
- The platform-owned objects are not in the product charts: the application chart renders no NetworkPolicy and the infra chart keeps only the app-specific egress rule to its store; the standalone database Cluster stays only behind `postgres.platformOwned: false`.

## v1.47.0 — 2026-10-06

An amendment to delivery-interface step 15, before any product declares it. No chart changes.

### Contracts

- **delivery-interface.md 1.2, step 15 amended in place; platform.md 1.3, section 10.** Step 15 as released in v1.46.0 let a product opt in to the owner credential for the application chart (`postgres.ownerAccess: true`). That is withdrawn: the application chart's long-running workloads get `database.app.*` only, always, and `ownerAccess` no longer exists. The owner credential is now exposed under a separate key, `database.migration.passwordSecret` (`.role`, `.passwordKey`), passed from interface 15 only to a product that declares `postgres.migrations: true`, and a chart may mount it only in a Job, or a Helm or Argo CD hook Job, that runs schema migrations. From 15 a platform no longer passes `database.owner.*`. Step 15 is amended rather than followed by a step 16 because no product pin declares it (the url-shortener charts are at 13, dms has not adopted), and the key it removes was introduced by step 15 itself, so rule 1 (a step never renames or removes an earlier step's key) is not touched.
- **New check, `conformance.MigrationSecretOnlyInJobs`:** renders-in, fails when any non-Job manifest names the migration secret. A product at interface 15 or higher runs it in its chart tests.
- A platform must know the amended step before a product declares it (`truvity/cd` `cd-delivery` v0.13.0 does).

## v1.46.0 — 2026-10-06

Two delivery-interface steps. No chart or code changes: the url-shortener charts stay at interface 13 and render exactly as before; a product adopts a step later, after the platforms that implement the interface know it.

### Contracts

- **delivery-interface.md 1.1, step 14: `availability`.** The platform passes `availability: single | high` per cluster to the application chart; the product sizes its replicas and PodDisruptionBudget from it, so a platform no longer carries per-product replica stanzas. Absent means `single`.
- **delivery-interface.md 1.1, step 15: the database runtime role is the default, owner access the exception.** From interface 15 the `-infra` chart always renders the least-privilege runtime role (`DatabaseRole`), the `postgres.runtimeRole: false` opt-out is refused, and the application chart is passed `database.app.*` only; `database.owner.passwordSecret` is passed only when the product's delivery values say `postgres.ownerAccess: true`.
- **platform.md 1.2, section 10:** the `availability` row, and the owner credential row split from the runtime one.
- A platform that implements the interface must know steps 14 and 15 before a product declares them (`truvity/cd` `cd-delivery` v0.11.0 does).

## v1.45.0 — 2026-10-05

**Breaking:** secrets are referenced by NAME and resolved through one declared source; the `…Env` spellings are removed from the shared fragments and from the library chart, which now delivers secrets as files. Upgrade steps: [docs/how-to/upgrade/v1.45.md](docs/how-to/upgrade/v1.45.md). Allowed in a minor because `sluis` and `audit` are `stabilizing` ([release.md 1.1](docs/contracts/release.md)).

### Breaking

- **`schemas/fragments/postgres.json`: `passwordEnv` is replaced by `passwordSecret`** (a secret name). **`bucket.json`: `credentialsEnv` is replaced by `credentialsSecret`** (two names). A document that still has either is refused, naming the key.
- **`schemas/fragments/platform.json`: `secrets` (variable name to Secret and key) is replaced by `secretFiles`** (secret name to Secret and key). **service-lib** projects them as one volume, mode 0440, mounted at `config.secrets.root`, and refuses `config.secrets.source: env`, a `…Secret` field with no `config.secrets` block, a `platform.volumes` entry named `secrets`, a root that overlaps another mount, and `secretFiles` without `source: file` and an absolute, clean root. The chart renders no `valueFrom.secretKeyRef` for a secret. `platform.config.pathEnv` is kept: it carries the path of the file, not a secret.
- **Go `config.Secret(envName)` is removed**; use `config.NewSecrets`. **`conformance.EnvIsDeclared` loses its `secrets` argument** and fails any variable read from a Secret.

### Added

- **`schemas/fragments/secrets.json`**: the shared `secrets` block, `{source: env | file | ssm | openbao, root}`, and `$defs/name`, the pattern of a secret name.
- **`config.SecretsSource`, `config.NewSecrets`, `(*Secrets).Get`, `config.Store`, `config.WithStore`**: one implementation of the source for every Go service. It checks the root (no empty, `.` or `..` segment; absolute for `file` and `ssm`), refuses `env` when `AWS_LAMBDA_FUNCTION_NAME` is set, and never puts a name or a value in an error: an error from a `Store` is not printed (the cause stays reachable with `errors.Is`, and `config.ErrNotFound` marks a missing secret), so a store must still not echo paths in what it logs itself. `NewSecrets` also refuses `env` on a function at construction. The `secrets` fragment holds the root to the source (an absolute directory for `file` and `ssm`; no leading slash for `openbao`, whose KV v2 mount includes the `data` segment). `ssm` and `openbao` read through a `Store` the service supplies, so the module links no cloud client.
- **`conformance.NoEnvSecretFields`** (a document with a key ending `Env` fails) and **`conformance.SecretsAreFiles`**, which holds every Secret-backed volume to mode 0440 or tighter and read-only mounts. `EnvIsDeclared` now walks every container and init container, and rejects `envFrom` of a Secret.

### Contracts

- **config.md 1.2, rule 5: `…Env` is retired in the fragments, not only as a spelling**, and the conformance row for it is now checked.
- **config.md 1.2, rule 5: a secret is referenced by NAME in a field ending `Secret` and resolved through ONE declared source per service (`secrets.source: env | file | ssm | openbao`, plus a root); `…Env` is retired as a spelling.** A function's own environment is not an acceptable source (a 4 KB budget, plaintext in the console): a function uses `ssm` or a file in a layer. A source that refreshes may re-read a credential; the configuration is immutable.
- **config.md 1.2, rule 7: a service document's group is `<product>.truvity.github.io`** (`sluis.truvity.github.io/sluis/v3`), absent still means v1, N and N-1 are read, and the schema's `$id` carries the document's version.
- **config.md 1.2, new rules 8 and 9: a service may read a policy document beside its service document** (own kind, schema and `apiVersion`; both immutable; the service document names the policy file); **a preset** is a bundle of adapter or deployment choices that expands at load time and names only implemented choices, and a compliance bundle is a **profile**. Both defined in the glossary.
- **release.md 1.1: a product that declares itself `stabilizing` in its README may ship a breaking change in a minor, with a `**Breaking:**` entry and migration steps, and never in a patch**; automation may cut patches only for non-breaking `fix:` changes. The exit criteria for `stable` are listed (N/N-1 reading, one-minor deprecation of renamed chart values, schemas as release assets, three CI gates); after them a breaking change is a major. `sluis` and `audit` are stabilizing.
- **docs.md 1.0 (new): the documentation contract.** Diataxis layout, generated reference checked for drift, an ADR index with a Status column, one runbook template, estates link instead of restating, link and banned-name checks, upgrade steps in `docs/how-to/upgrade/vX.Y.md` rather than the changelog, pages under about 400 lines. Most rules are review, unchecked, and the table says so.
- **service.md 1.2, rule 1** follows config.md 1.2 (secret spelling, policy document).
- **Decision 0012** records these and the roads not taken (majors now, `truvity.github.io` as the one group, keeping `…Env`); it amends 0002 and 0011. The decisions index gains a Status column.

## v1.44.1 — 2026-10-05

- Dependency updates.

## v1.44.0 — 2026-10-05

### Contracts

- **config.md 1.1: a document may say which version it is, and a binary reads two (new rule 7).** `apiVersion: <group>/<kind>/v<N>` at the root of a configuration; absent means v1, so no existing document changes. The envelope (`schemas/service.json`) now declares the key and its form, so a service's schema that references the envelope accepts it with no change of its own. A binary reads N and N-1 and refuses anything else at start-up, naming `apiVersion`. Rollout order across a version: the binary first, then the file; a rollback is the file first, then the binary.
- **config.md 1.1, rule 5: a secret is a declared name, delivered by environment variable, a mounted file, or a declared secret source resolved at start-up; never a value in the file.** Was: an environment variable only. The source is for a platform with no secret object (a serverless function, whose environment is capped, and per-client secrets); platform.md 1.1 §3 says that on Kubernetes the secret is still a Secret, as a variable or a file. Nothing that conformed stops conforming.
- **config.md 1.1, rule 6: the file is read once, at start-up.** A change is new instances; credentials and a service's own state are read live and are not configuration. 0002 had left reloading open.
- **service.md 1.1, rule 1: the path is `--config <path>` (`-config` is the same flag), else one variable the service names, conventionally `<APP>_CONFIG`; the argument wins.** The library chart's `-config` already is this.
- **Decision 0011** records the three, and amends 0002.

### Features

- **Go: `config.PathFrom(args, envName)`, `config.Kind` and `config.LoadKind(path, kind, &v)`.** `PathFrom` resolves the file as service.md rule 1 says. `LoadKind` reads a document's `apiVersion`, validates against that version's schema, converts N-1 to N with the service's `Upgrade`, validates the result against N, and decodes it into N's type. `config.Error` gains `As`, naming the version the failures are against.
- **TypeScript: `configPath(args, envName, env?)`, `Kind` and `loadKind(path, kind)`**, the same behaviour and the same words, against the same shared case tables (`config/testdata/path-from.json`, `config/testdata/versions/cases.json`). `ConfigError` gains `as`.

### Behaviour change

- **The plain loaders (`config.Load`, `load`, in all four languages) refuse a document whose `apiVersion` names a version after v1**, and one whose `apiVersion` is not of the form. A document with no `apiVersion`, or with `…/v1`, loads as before. Python and Kotlin read v1 only; reading two versions there is not implemented yet.
- **The postgres fragment refuses a password in the database URL**: `user:password@host`, a `password=` or `sslpassword=` parameter, and a percent-encoded parameter name. A file that loaded under v1.43.0 with one of these is refused at start-up, naming `database.url` (or wherever the fragment is referenced); the fix is to move the password to the variable `passwordEnv` names. `passfile=` is still accepted: it names a file.
- **No refusal quotes the refused value any more.** The Go loader's message for a failed `pattern` quoted it, and the Python loader's for `pattern`, `type`, `const` and `enum` did; a failed `not` now reads `is in a form the schema forbids here (its description says why)` in every loader.

## v1.43.0 — 2026-10-04

### Behaviour change

- **url-shortener: on the primary tier the identity ServiceAccount moves to url-shortener-infra.** `url-shortener-infra` on a primary install now ALWAYS renders the account `cloud.serviceAccount` (name, labels and `cloud.serviceAccountAnnotations` as the application chart rendered them) in sync-wave 2, after the IAM Role (wave 0) and the PodIdentityAssociation (wave 1), with `argocd.argoproj.io/sync-options: Prune=false,Delete=false`. `url-shortener` with `tier: primary` no longer renders the account `serviceAccount.app.name` names (`log`'s); its Deployment still names it. With `tier: test`, the default, nothing moves. There is no switch. Switching an existing primary install over can mean a short outage while the account changes hands.

### Contracts

- **Delivery interface step 13: the identity ServiceAccount lives in the `-infra` chart.** The three url-shortener charts now declare interface 13. A platform that implements the interface must know step 13 before it promotes a release that declares it (`docs/contracts/delivery-interface.md`); the first release is written there as `next` until it is cut. The one key it adds: the platform passes `tier` to the application chart too, the same value the `-infra` chart gets. Without it the application chart's default (`test`) renders the account in both charts on a primary install.

## v1.42.1 — 2026-10-04

### Fixes

- **url-shortener log: a closed NATS connection no longer crashes the archiver on acknowledge.** The broker closing the connection (a rotated credential) between the archive write and the acknowledgement raised `ConnectionClosedError` out of `ack` and restarted the pod, a dozen times a day per cluster. The records are already archived, so the unacknowledged ones are redelivered (at-least-once, a duplicate archive record at worst), the next fetch re-dials with a fresh token, and a connection still closed after the re-dial exits with one log line.

## v1.42.0 — 2026-10-04

### Contracts

- **url-shortener: four alert values are absent by default.** `alerts.interval`,
  `alerts.prober.namespace`, `alerts.remote.namespace` and `alerts.remote.clusterName`
  shipped `""` in `values.yaml`; the keys are now left out (`alerts.prober` is `{}`),
  and the templates read an absent value as none, as they read `""`. Not breaking:
  the schema is unchanged, so `""` is still accepted and means none, and every
  render of v1.41.0 (a value set, `""`, or left out; the remote install with and
  without its cluster and namespace, refused with the same message) is
  byte-identical. `helm show values` no longer lists the four keys, so a values file
  that edits a copy of the old defaults can drop its empty lines.

### Tooling

- **The Pkl shadow moves to pkl-contracts v0.4.0 and closes the gaps it was built for.**
  The url-shortener's shadow contract uses `PromDuration`, `DnsLabel`,
  `StatusCodeList` and `GatewayTlsMode`, exclusive `@A.Range` bounds, `@A.DenyKeys` on
  `alerts.alertLabels` and `@A.RequiredUnless` for the values an install must give
  unless it only renders rules. `just shadow-diff` reads v0.3.1's output: a block
  with a default is `required-to-default`, `x-set-at-install` is a marker and not an
  unknown keyword, a bar escaped in the reference table is read back, an `else` is
  compared, and the empty form the hand-written schema keeps is `expected`. Shadow
  only: the hand-written schemas stay authoritative.

## v1.41.0 — 2026-10-03

### Contracts

- **The values only an install can give are no longer in `values.yaml`; the
  schema asks for them by name.** The three url-shortener charts used to ship
  `""` for them. Now the key is absent from the defaults: `database.host`,
  `database.owner.passwordSecret`, `database.app.passwordSecret`, `events.url`
  and `archive.bucket.name` of the application chart, and `appRelease`,
  `database.{host,name,owner.role,app.role,app.passwordSecret}`,
  `events.{stream,redirectSubject,requestSubject,statConsumer,logConsumer}` and
  `archive.bucket` of the test chart. Nothing that rendered before stops
  rendering: each of them was already refused, in every configuration where it is
  refused now (the application chart renders all five components whatever their
  replicas, so the archiver's `archive.bucket.name` check always ran; the test
  chart's schema already required all of them). What differs is the message:
  `helm template`, `lint` and `install` report a missing property from the schema
  where they reported an empty string or, for `archive.bucket.name`, the
  template's own error. `helm show values` no longer lists the keys, so a values
  file that edits a copy of the old defaults can drop its empty lines. With
  `alerts.remote.enabled` the application chart still needs none of them.
- **`route.faro.requestBufferLimit` is absent by default.** Absent renders no
  policy; `""` is still accepted and means none, exactly as before.

### Tooling

- **The Pkl shadow moves to pkl-contracts v0.3.0 and adopts its vocabulary.** The
  url-shortener's shadow contract now marks what only an install can give as
  set-at-install, bounds fields with `@A.Range` and `@A.Length`, gives the
  `resources` blocks object defaults, and uses the vocabulary's `OtelProtocol` and
  `BufferLimit`; `just shadow-diff` recognises v0.3.0's line-break guard and
  explicit white-space classes. Shadow only: the hand-written schemas stay
  authoritative and nothing a consumer depends on changes.
- **The Pkl shadow models the application chart's `alerts` block.** Every verdict
  the shadow gave on the chart's fixtures now agrees with the hand-written schema.
  What the v0.3.0 vocabulary cannot say shows in `just shadow-diff` as gaps for
  pkl-contracts (the `s|m|h` durations, the exclusive lower bounds, the closed
  set of label names, the `alerts.remote` conditional); nothing a consumer
  depends on changes in this entry.

## v1.40.0 — 2026-10-03

### Features

- **url-shortener: the chart renders the product's own alert rules.** New
  `alerts` block (off by default; `alerts.enabled`) renders a `VMRule`
  (`operator.victoriametrics.com`) named `<release>-alerts` with eight alerts
  over what the product pushes over OTLP, under the names a Prometheus-compatible
  store gives it: `UrlShortenerJourneyFailing` (critical; the prober's
  non-success ratio per journey, `probe_journey_total{result!="success"}`),
  `UrlShortenerProberAbsent`, `UrlsRpcLatencyHigh` (p99 of
  `rpc_server_call_duration_seconds`), `UrlsRpcErrorRatio` (server-fault
  `rpc_response_status_code` values only; the caller's own refusals are an
  answer), and for redirect and web `RedirectHttp5xxRatio`,
  `RedirectHttpLatencyHigh`, `WebHttp5xxRatio`, `WebHttpLatencyHigh` from
  `http_server_request_duration_seconds_*` (needs a release that exports the
  request metrics). Every aggregation is `by (k8s_cluster_name, ...)`,
  thresholds, windows and `for` are values, each rule has an `enabled` switch,
  `alerts.ruleLabels` labels the object and `alerts.alertLabels` every alert.
  `alerts.remote.{enabled,clusterName,namespace}` renders the rule object ALONE
  (named `<release>-alerts-<clusterName>`, the cluster in every selector and on
  every alert), for an install that runs on another cluster and is evaluated
  where the shared store's evaluator runs; no other value is required then,
  and no workload, route or database object renders. A VMRule operator defaults
  `record: ""` on alert rules, which the chart does not render, so a GitOps
  controller that compares the object ignores `/spec/groups/*/rules/*/record`.

### Contracts

- **Delivery interface step 12: `alerts`.** The three url-shortener charts now
  declare interface 12. A platform that implements the interface must know step
  12 before it promotes a release that declares it
  (`docs/contracts/delivery-interface.md`); the first release is written there
  as `next` until it is cut. The application chart's schema no longer lists
  `database`, `events` and the other workload keys as required when
  `alerts.remote.enabled` is true (they are still required otherwise).

## v1.39.0 — 2026-10-03

### Features

- **url-shortener: redirect and web export HTTP server request metrics.** Both
  record the OpenTelemetry semantic-convention histogram
  `http.server.request.duration` (seconds; a Prometheus-compatible store sees
  `http_server_request_duration_seconds_*`) with `http.request.method`,
  `http.route`, `http.response.status_code` and `url_shortener.component`
  (`redirect` or `web`: a store that keeps no resource attribute as a label
  cannot otherwise tell the two apart). The route is the registered
  template (`/r/:key`, `/api/urls/:key`, `unmatched` for a 404 no route
  matched), never the path, so a short key never becomes a label value.
  Recorded where each service already traces a request, and exported only when
  a telemetry endpoint is configured, as the other signals are. redirect
  recorded runtime metrics only and web none, so a request ratio or latency
  for either needed the gateway's metrics until now.

- **url-shortener: the chart renders the request body limit in front of the
  telemetry rule.** New optional `route.faro.requestBufferLimit` (a quantity
  such as `256Ki`, empty by default) renders a `BackendTrafficPolicy`
  (`gateway.envoyproxy.io`) named `<release>-faro` that targets the telemetry
  rule of the route (`route.faro.ruleName`) alone and buffers a request before
  forwarding it, answering 413 above the limit. It is the bound that counts in
  front of a public write endpoint, because the collector compares a body with
  its limit only after it has read it. A platform that renders this policy
  itself today sees the same name and spec, so the hand-over is a change of
  owner, not of object. Nothing renders unless the key is set and the rule is
  enabled.

- **The Pkl shadow phase of decision 0010 begins.** The url-shortener's data
  contracts (the configuration of each component, and the values of each of
  its charts, the product chart included) are written in Pkl under
  [`contract/`](https://github.com/truvity/url-shortener/tree/master/contract) and generated beside the hand-written
  schemas: JSON Schemas, each chart's values schema, TypeScript with zod,
  Python with pydantic and a reference. **The hand-written schemas stay
  authoritative; nothing reads the generated files.** `just shadow-diff`
  reports every difference, with category and cause and a count by category,
  and never fails on one; `just shadow-generated` fails when the committed
  files are stale. Both run in CI as a `shadow` job. Pkl is `bin/pkl`, a pinned
  and checksum-verified download, temporary until nixpkgs ships 0.32. See
  `docs/guides/pkl-shadow.md`.

### Contracts

- **Delivery interface step 11: `route.faro.requestBufferLimit`.** The three
  url-shortener charts now declare interface 11. A platform that implements the
  interface must know step 11 before it promotes a release that declares it
  (`docs/contracts/delivery-interface.md`); the first release is written there
  as `next` until it is cut.

## v1.38.2 — 2026-10-03

### Fixes

- **url-shortener: web logs why a call to the URL service was refused.** With
  the authenticated transport on, a refused answer made the page answer 502
  with nothing in the log. A refused answer is now logged at error level with
  the reason, and every refused call logs its Connect code and underlying
  cause. The trust bundle (`tls.caFile`) must contain a self-signed anchor the
  URL service's chain leads to: Node's chain verification (OpenSSL) is left on
  and refuses a bundle that holds only an issuing authority with "unable to get
  issuer certificate", which the log now shows. The answering peer's SPIFFE
  identity is checked against `tls.peers` as before. A test builds the
  platform's certificate shape (empty subject, critical URI name, issuing
  authority under a root) and runs the front end's own client against each
  bundle shape.

## v1.38.1 — 2026-10-03

### Fixes

- **url-shortener: the front end verifies the URL service over the
  authenticated transport.** `web` (a Node process) read its `tls` block and
  never used it: it trusted only Node's built-in roots, so with the transport
  on every listing failed with "unable to get local issuer certificate" and the
  page answered 502 while every probe stayed green, and it presented no client
  certificate to a service that demands one. The rendered Deployments and
  ConfigMaps are unchanged from 1.36.0 (the identity mounts, `caFile`,
  `certFile` and `keyFile` are all still there; the chart test now holds them);
  the gap was in the front end, which now builds its connection from
  `tls`: the platform's bundle as the only trust, the mounted certificate as
  its identity, re-read at each connect so a rotation is picked up, and the
  answering peer checked by its SPIFFE identity against `tls.peers` instead of
  by name, as the Go components do. The e2e suite gains a journey that asks
  `web` for its listing, which is the one path no other journey used.

### Contracts

- **Decision 0010: data contracts are to be written once in Pkl and generated.**
  Service configuration schemas, chart values (`platform` and `config`) and
  deployment fragments will have one typed source, built into JSON Schemas, chart
  values schemas and defaults, Go, Kotlin, TypeScript and Python types, and
  documentation. The generated JSON Schema stays the validator in every language;
  Pkl is a build tool and is never present at run time; and nothing that is the
  shape of a program is generated. It supersedes
  [0003](docs/decisions/0003-schemas-not-generators.md) for data contracts only.
  **Nothing changes for a consumer yet:** a time-boxed shadow phase produces the
  generated files beside the hand-written ones, which remain authoritative, and a
  later decision switches or stops. The configuration contract carries a forward
  note to the same effect.

## v1.38.0 — 2026-10-03

### Features

- **A library chart, `service-lib`, and a convention for the charts that use
  it.** A service chart's values are now two blocks: `config`, which is exactly
  the service's own configuration schema and is rendered into its ConfigMap
  verbatim, and `platform`, which is everything the platform provides (image,
  replicas, resources, the account, probes, where the identity mounts, declared
  secrets, telemetry). From them `service-lib` renders the Deployment, a
  ServiceAccount per component (never `default`), the Service and the ConfigMap,
  and it **derives** from the file what the file already says: the container
  and Service ports from `config.listen`, `config.probes` and
  `config.tls.address`, the probes' port from the probes listener, the identity
  mount from `config.tls`, the grace period from `config.drain.seconds`, and a
  `checksum/config` annotation so a changed file restarts the pods. Environment
  variables are OpenTelemetry's and the declared secrets, nothing else. The
  library is released beside the other charts under the same tag, as a
  `type: library` chart; it lives at `charts/service-lib`, a chart depends on it by a `file://` path and
  commits its `Chart.lock`, and `helmctl package` resolves it with `helm
  dependency build`. The chart guide is `docs/guides/charts.md`.
- **`schemas/fragments/platform.json`, the shape of the `platform` block, and
  `chartschema`, which composes a chart's `values.schema.json` from it.** The
  composed schema is the platform schema plus `config` as the service's own
  schema, bundled into one document Helm can validate offline (every `$ref`
  embedded under `$defs` by its `$id`). A chart commits a
  `values.schema.src.json` and `just chart-schemas` writes the schema beside it;
  `just drift` fails when they disagree.
- **`conformance` checks for the convention:** `ConfigMapEqualsConfig`,
  `ChecksumFollowsConfig`, `PortsEqualConfig`, `EnvIsDeclared` and
  `ChartSchemaIsComposed`, each computed from the chart's own `config` in Go
  and never by asking the template. `testdata/service-example` is the smallest
  chart that follows the convention, and renders under all of them.

### Contracts

- **The component contract is 1.1: C15, C16 and C17.** A service chart renders
  its platform pieces with the library chart (C15), passes `config` through
  verbatim (C16) and has a composed values schema (C17), each checked by the
  chart's own tests with the helpers above. One exception is named so it does
  not grow: a product chart that derives each component's configuration from
  the release (stream and subject names, callers' accounts) builds it in one
  template and hands the library the same two dicts. Decision 0009
  (`docs/decisions/0009-charts-pass-config-through-and-share-a-library.md`)
  records why. A chart that is not a service chart is unaffected.

- **`docs/contracts/delivery-interface.md` section 4 gains a column per
  product, and the second product, dms, starts at step 2.** Its charts read
  the explicit interface and `installName` beside their older keys, and
  declare interface 2; steps 3 to 10 are not yet read. A platform that
  implements the interface needs nothing new for this: the steps are the same.

### Charts

- **The release publishes `service-lib` from `charts/service-lib`, with the
  shared release workflow moved to v3.20.0** (every workflow here, not only
  the release). The new release workflow takes a chart as a path from the
  repository root and packages with helmctl 0.8.0, which resolves a chart's
  `file://` dependency from its committed `Chart.lock` with `helm dependency
  build`, so `url-shortener` is published with the library inside it and no
  copy of it is kept in the tree.
- **The `url-shortener` chart renders its components with `service-lib`, and
  renders the same objects.** Its values, its schema and its defaults are
  unchanged, so no values file moves. Compared as parsed objects, before and
  after, for the chart's three example values files and for twelve further
  variants (every transport mode, the broker's identity and token, the archive
  credentials, telemetry, the front end's policy and browser telemetry, a
  qualified database host, accounts renamed or not created, the route, zero
  replicas and a zero drain), the only differences are the three below, and the
  values the chart refused it still refuses with the same message. Each component's configuration still
  reaches its process as the same document, validated by the same schema. The
  differences: **each component has its own ConfigMap**
  (`<release>-<component>-config`, holding its one file at the same path)
  instead of one shared `<release>-config` holding all five, so a pod mounts
  only its own file and a change to one file restarts that component alone;
  the `checksum/config` pod annotation is therefore a different hash; and the
  migration's ServiceAccount and ConfigMap carry an
  `app.kubernetes.io/component: migrate` label. A platform that read the shared
  ConfigMap by name, which nothing here does, must read the per-component one.
  The chart now depends on the library at `charts/service-lib`
  (`Chart.lock` committed), so a published chart carries it, and allows an empty
  `service-lib` key in its values (Helm adds one for every sub-chart); nobody
  sets it.

### Components

- **The URL shortener's page builds hidden source maps, keeps them out of the
  image, and the release can push them.** `vite build` writes maps without
  referencing them; the build moves them to `dist-sourcemaps/` at the
  repository root, each at its served path, and fails if any `*.map` remains
  under `dist/`. The release passes `sourcemaps-image` to the shared release
  workflow (ci-workflows v3.20.0), **off** until the repository variable
  `SOURCEMAPS_ENABLED` is `true`: `smctl push` then runs right after
  GoReleaser, in the same job, and publishes the maps as an OCI artifact to
  `ghcr.io/<owner>/sourcemaps/url-shortener`, tagged with the release version.
  The page now reports that same version as Faro's `app.version` and
  `app.release` (it was the commit id), so a browser error finds its maps.
  See `docs/guides/source-maps.md`. No image or chart change.

## v1.37.0 — 2026-10-02

### Contracts

- **New: `docs/contracts/delivery-interface.md`, the delivery interface
  registry.** A chart's schema refuses a key it does not know, so a platform
  cannot hand every pin every key it has, and platforms have been keeping one
  version string per key to avoid it. A product's charts now declare the
  highest interface they read as one whole number, and the registry says what
  each step adds (ten, from the explicit interface to the browser telemetry
  keys) and the first url-shortener release of each, so a platform written
  against it renders the keys of every step up to the number and compares no
  version. A platform that implements the platform contract (section 10) and
  delivers these charts must know the steps; nothing changes for a platform
  that does not. `platform.md` section 10 points at it.

- **C1 gains the mirror chart.** A chart that republishes a third-party
  artifact unchanged (vendored CRDs) carries the upstream component's
  version instead of `0.0.0`, declared in `Chart.yaml` as
  `annotations: {truvity.io/mirror: "<owner>/<repo>@<version>"}`; `version`
  and `appVersion` must equal that version, and the release publishes it
  once at that version, never overwriting. Every other chart is still
  `0.0.0`. It is a declaration, not an exemption: nothing goes in
  `.github/policy-conformance.yaml`. The check is in `truvity/ci-actions`
  `policy-conformance`; a repository that was exempting such a chart from C1
  can drop the exemption once it pins a `policy-conformance` that knows the
  annotation.

### Charts

- **The three url-shortener charts carry
  `annotations: {delivery.truvity.io/interface: "10"}`.** The number is the
  highest step the product's charts read (the browser telemetry keys, from
  1.35.0), the same on `url-shortener`, `url-shortener-infra` and
  `url-shortener-e2e`. A platform that does not read the annotation sees no
  change: it is metadata, and no value, template or schema moved.

## v1.36.0 — 2026-10-02

### Features

- **The URL shortener's `urls`, `redirect` and migration connect through the
  platform's PostgreSQL client library.** The three binaries used to carry a
  copy each of a helper that put a password into a connection URL, and a
  connection URL is a string a parameter can be dropped from on its way to the
  driver: a dropped `sslrootcert` turns `verify-full` into a connection that
  does not verify. They now build one client from parts
  (`pgclient.New`), hand gorm the same pool, and the client enforces
  `verify-full` with the given root as the only trust, re-reads the root and
  the password file for every new connection (a rotated Secret reaches a
  running pod without a restart), and retries a connection broken by a
  failover. The three copies, the connection URL and the `database` block of
  the three configuration files are gone. Query tracing is unchanged: the
  service's own gorm plugin still records each statement, with placeholders and
  never arguments, and the client's own pgx tracer is deliberately not
  enabled, so no statement is traced twice.

### Behaviour change

- **The URL shortener's database connection is `verify-full` only, and takes a
  root.** The chart's `database.tls.mode: require` (the old default, which
  encrypted and verified nobody) is refused, and
  `database.tls.rootCA.configMapName` is now required; `mode: verify-full`
  stays accepted so a platform that already sets it keeps rendering, and
  nothing else about `database.host`, `.name`, `.clusterDomain`, `.tls.rootCA.key`
  and the two roles' `passwordSecret` and `passwordKey` changes. A release that
  has no such root cannot move to this version until the platform provides
  one. The `database` key is removed from `schemas/urls.json`,
  `schemas/redirect.json` and `schemas/migrate.json` (a file that still has it
  is refused by name); the shared `fragments/postgres.json` is untouched.
  The services now apply the client's defaults: a 30 s statement timeout and a
  60 s idle-in-transaction timeout (the migration gets 10 minutes), a 30 minute
  connection lifetime. Start-up still waits for the database up to 3 minutes;
  `CNPG_CLIENT_RETRY_ATTEMPTS`, `_RETRY_MAX_DELAY` and `_RETRY_BUDGET` replace
  `DATABASE_CONNECT_INITIAL_BACKOFF`, `DATABASE_CONNECT_MAX_BACKOFF` and
  `DATABASE_CONNECT_TIMEOUT`, which nothing reads any more.

### Charts

- **The URL shortener's workloads that dial the database get the libpq
  environment instead of a URL and a password variable.** `urls`, `redirect`
  and the migration render `PGHOST` (the fully-qualified service name),
  `PGPORT`, `PGDATABASE`, `PGUSER` (the runtime role, or the owner for the
  migration), `PGSSLMODE=verify-full`, `PGSSLROOTCERT`, `PGAPPNAME` and
  `CNPG_CLIENT_POOL_MAX` (20 for `urls`, 10 for `redirect`, what
  `database.maxConnections` was), plus `CNPG_CLIENT_PASSWORD_FILE`. The
  password is the same Secret and key as before, now projected as a file in a
  directory mount (`/etc/url-shortener-pg-password`) instead of a variable
  (`DATABASE_PASSWORD`, removed). `stat`, `log` and `web` still hold no
  database credential.

## v1.35.0 — 2026-10-02

### Charts

- **The URL shortener's front end sends a Content-Security-Policy, report-only.**
  `Content-Security-Policy-Report-Only` goes out on every response with
  `default-src 'self'`, `script-src 'self'`, `connect-src 'self'` and the
  origins in the new `web.csp.connectSrc`; a browser reports what it would
  have blocked and blocks nothing. `web.csp.mode` is `report-only` (the
  default), `enforce` or `off`, and `web.csp.reportUri` adds a `report-uri`.
  The same keys are a new optional `csp` block in `schemas/web.json`; a
  consumer that sets none sees the report-only header and no other change.
- **The URL shortener's front end can report browser telemetry to a Grafana
  Faro collector, off by default.** New optional `web.faro` values
  (`enabled`, `collectorUrl`, `apiKey`, `appName`, `environment`,
  `sampleRate`) render the same optional `faro` block in `schemas/web.json`;
  the server writes its public part into the page. The collector defaults to
  the same-origin path `/faro/collect` (so `connect-src 'self'` suffices); an
  absolute HTTPS URL is accepted and its origin is added to `connect-src`.
  `route.faro` (off by default) renders a public, POST-only, exact-path rule
  that routes that path to a collector Service. `apiKey` is a public identifier, not a
  secret. A consumer that sets nothing sees no change. The Faro libraries load
  only when enabled.

## v1.34.3 — 2026-10-02

### Charts

- **Every workload of `url-shortener` and `url-shortener-e2e` meets the Pod
  Security `restricted` profile.** The pods gain a `RuntimeDefault` seccomp
  profile and every container, the migration's included, sets
  `allowPrivilegeEscalation: false` and drops all capabilities. The pods
  already ran as a non-root user; nothing else about them changes, so a
  namespace can enforce `restricted` without exempting them.

## v1.34.2 — 2026-10-01

### Charts

- **The URL shortener's migration hook resources are deleted once the hook
  succeeds.** The migration Job and its ServiceAccount and ConfigMap kept only
  `before-hook-creation`, so after a successful sync they lingered and ArgoCD
  showed them as resources requiring pruning. They now also carry
  `hook-succeeded`; a failed hook is still kept for debugging. No values change.

## v1.34.1 — 2026-10-01

### Fixes

- **The URL shortener's `urls` and `redirect` no longer crash-loop while the
  database is briefly away.** Both used to exit on the first refused
  connection at start-up, so a one-minute database reload became a
  CrashLoopBackOff that outlasted it. They now start the probe listener first
  and retry the connection with exponential back-off and jitter, logging each
  attempt at WARN. Until it connects, `/health/ready` answers 503 and
  `/health/live` keeps answering 200, so the pod waits unready rather than
  being restarted; SIGTERM during the wait exits cleanly. The defaults are 0.5 s
  doubling to 10 s, for up to 3 minutes, after which the process exits with the
  last error. Tune them with `DATABASE_CONNECT_INITIAL_BACKOFF`,
  `DATABASE_CONNECT_MAX_BACKOFF` and `DATABASE_CONNECT_TIMEOUT` (Go durations).
  A connection that drops after start-up already reconnected through the
  connection pool; readiness reports the gap. No chart change.

## v1.34.0 — 2026-10-01

### Contracts

- **An automatic patch that ships entries now gets its CHANGELOG heading
  before it is tagged.** [release.md §3](docs/contracts/release.md) and C5
  say what the auto-release workflow does: it renames a first
  `## Unreleased` that has entries to `## vX.Y.Z` through a pull request it
  auto-merges, then tags the merge commit. A dependency-only patch with an
  empty or absent `## Unreleased` still needs no heading (C5's exemption),
  and gets one only under `changelog-heading: always` or where every patch
  already has one. `changelog-heading: never` restores the previous
  behaviour; repositories that require an approving review on every pull
  request must set it, because the release App cannot approve its own pull
  request. The workflow stands aside while a hand-prepared minor-release
  heading pull request is open. The checker is unchanged.

### Charts

- **`url-shortener-infra` takes `postgres.annotations`**, stamped on the
  database resource as given. It defaults to empty, so a default render is
  unchanged. A platform uses it to tell the controller that installs the
  chart not to prune or delete the database, which is what lets another
  installer take the same resource over without recreating it.
- **`url-shortener-infra` takes `postgres.platformOwned`.** True renders no
  `Cluster`: the database is the platform's. The chart renders the runtime
  role as a `DatabaseRole` against the platform's database (and still the
  password generator, if asked); the bootstrap database and owner are the
  platform's to declare with the cluster. Off by default, so a default render
  is unchanged. It is how a platform hands the database to its own cluster
  chart without the two installers ever rendering it at once.

## v1.33.1 — 2026-09-30

### Contracts

- **Automatic patch releases need no CHANGELOG heading.** C5 and
  [release.md §3](docs/contracts/release.md) now require a heading for every
  hand-cut (minor or major) tag only. A patch cut by the auto-release bot
  may leave `## Unreleased` open; its notes are the GitHub release's. The
  next hand-cut release closes `## Unreleased` into its own heading, covering
  everything since the previous hand-cut heading, patches included. A checker
  allows a missing heading only for `vX.Y.Z` with Z > 0 whose `X.Y` equals
  the latest heading's.
- **C5 says exactly what an automatic patch is, and what is checked.** `vX.Y.Z`
  with Z > 0 whose `X.Y` is the newest heading's; every `vX.Y.0`, `vX.0.0`,
  pre-release and patch of an unheaded line needs its own heading. The
  checker judges the latest tag, not the whole history.
- **C10 says what "not the gate" reaches.** `check` must not depend on
  `vuln`, directly or through another recipe it depends on, and must not run
  `just vuln`; a repository whose `check` lists `vuln` now fails the check.
- **C13 is partly mechanical.** Five checks are named and run by
  `policy-conformance`: an organisation domain, the tenancy API group, a real
  cluster or environment name and a real cloud region as a default, and an
  internal ticket key in any tracked file, the CHANGELOG included. The rest
  stays review. An exemption may name `checks:` and `paths:`.

### Dependencies

- The Go module `github.com/truvity/policy` moves to v0.9.3, and the
  non-major dependencies of the TypeScript package and the url-shortener
  example are updated. Auto-release pins
  ci-workflows v3.15.0. No chart or API change.

## v1.33.0 — 2026-09-29

### Features

- **The URL shortener's chart can verify the database server.**
  `database.tls.mode` (`require`, the default, or `verify-full`),
  `database.tls.rootCA.{configMapName,key}` and `database.clusterDomain`.
  Under `verify-full` the connection URL of `urls`, `redirect` and the
  migration carries `sslmode=verify-full&sslrootcert=<mounted root>`, the host
  is dialled by its fully-qualified service name (the form a server
  certificate carries) and the root ConfigMap is mounted as a directory into
  those three workloads, so a rotation is picked up. `require` renders
  byte-identically to before. The end-to-end suite still reaches the database
  through a port-forward, which cannot present the service name, so it keeps
  `sslmode=disable` against its own box database.
- **The URL shortener's `stat` no longer receives `DATABASE_PASSWORD`.** It
  has no database; the unused credential is gone from its Deployment.

## v1.32.0 — 2026-09-29

### Features

- **A publisher can authenticate to the broker with its workload identity.**
  The `nats` configuration fragment gains an optional `tls` object
  (`caFile`, `serverName`): the client dials TLS, presents the certificate
  the service's own `tls` block loads, and verifies the broker's certificate
  against a bundle of its own; the broker maps the identity in it to a user
  with its own permissions. New `transport.Identity.ClientTo(roots,
  serverName)` builds the client configuration (the certificate is re-read on
  every connect, a rotation drops no connection already made, the server is
  verified by chain and name). The URL shortener's chart takes
  `events.tls.{enabled,serverName,caConfigMap,caKey}`, for `redirect` only,
  off by default; when on, redirect sends no token, so a certificate the
  broker cannot map is refused instead of succeeding as the token's account.
  Turning it on needs `tls.mode` for redirect not `off` and a trust bundle
  ConfigMap for the broker. A service that does not declare the key ignores
  it: `stat` and `log` keep their tokens.

### Dependencies

- **chore(url-shortener): the `stat` component moves to OpenTelemetry
  instrumentation 2.31.1.** OpenTelemetry's OkHttp library dropped
  `OkHttpTelemetry.newInterceptor`; its only entry point is now
  `createCallFactory`, which returns a `Call.Factory` where the Connect Kotlin
  client wants an `OkHttpClient`. `stat` wraps the finished client (identity
  socket factory and trust manager included) and routes `newCall` through the
  instrumented factory, so the spans, metrics and trace propagation are
  unchanged and a test now proves an outgoing Connect call carries a
  `traceparent` and a client span. `opentelemetry.version` is pinned to 1.65.0
  next to the other Spring BOM overrides: without it the BOM resolves the
  OpenTelemetry API and SDK down to 1.49.0 under an instrumentation built on
  1.65.0.

### Fixes

- **A peer certificate must be a single-identity leaf.** The transport
  packages (Go, Python, and the Kotlin example's trust manager) now hold a
  peer to two rules of the SPIFFE X509-SVID specification they did not
  check: the leaf is not a certificate authority and may not sign
  certificates or revocation lists, and it carries exactly one URI name, of
  any scheme (before, a second URI of another scheme was skipped and the
  first `spiffe` one read). A certificate that fails either is refused, on
  the server side and the client side alike. In Python, pass
  `getpeercert(binary_form=True)` as `der=` to `verify_peer` so the
  authority check can run; the URI rule needs nothing new.

## v1.31.0 — 2026-09-29

### Behaviour change

- **feat(url-shortener): every component runs as its own ServiceAccount,
  always.** The shared application account is gone and there is no toggle
  back. `redirect`, `urls`, `web`, `stat` and `log` each run as
  `<release>-<component>` (renamable under
  `serviceAccount.components.<component>.name`; annotations under
  `.annotations`), and this chart now creates those five accounts plus the
  migration's, so rendering changes for everyone, goldens included. The
  chart's own grants follow its call graph: `urls` admits exactly `web`'s
  and `stat`'s accounts, `redirect` admits nobody internally, and `web` and
  `stat` accept an answer only from `urls`' own account; external
  `tls.peers` grants are unchanged.
  **`log` keeps the cloud binding:** its account is
  `serviceAccount.app.name` when that is set (with `app.annotations`, on
  that account only), else `<release>-log`, so a platform that bound a cloud
  role to the app account for the archive bucket changes nothing. Nothing
  else runs as that account any more. A platform that bound anything ELSE to
  the old shared name (for example broker permissions for `redirect` or
  `stat`) must bind the new names, or set
  `serviceAccount.components.<component>.name` to the old one for at most one
  component. Two components on one name, or one on the migration's, is
  refused at render. The e2e prober's and Job's `tls.peers` must name
  `<release>-urls` and `<release>-redirect`.
- **docs(contract): C14, each component runs as its own ServiceAccount.**
  A workload identity is namespace plus account, so a shared account makes
  components indistinguishable to an allow-list. Checked by the chart's own
  render test.

## v1.30.2 — 2026-09-29

### Fixes

- **fix(url-shortener): stat's peer check always failed after a successful
  call, so every click was counted up to maxDeliver times.** The Kotlin
  component checked the answering workload's identity in an OkHttp
  application interceptor, which has no access to the connection, so the
  check refused every answer, including from the right peer. The request
  had already been served by then: the click was counted, the message was
  not acknowledged, and the stream redelivered it until `maxDeliver` (five
  times), over-counting each click. The peer is now verified in the
  handshake, by a trust manager that checks the chain and then the
  workload identity against the configured peers, so a peer that is not
  admitted is refused before any request bytes are sent. Tests run a real
  server that requires a client certificate: an admitted peer is called
  exactly once, and a peer with another identity sees no request. Anyone who
  copied the interceptor-based check needs the same change. The Go and
  Python packages already verify in the handshake and are unaffected.
- **The e2e prober and suite now fail on over-counting.** Both waited for the
  click count to read the expected number and passed at the first look, which
  is why a click counted five times went unnoticed. The `stat` journey and
  the suite's stat test now require the count to stay at the expected number
  for a hold afterwards, long enough to outlast a redelivery (the consumer's
  ack wait is 30s). In the e2e chart the prober's hold is
  `prober.statSettle`, default `60s`, `0s` to turn it off; a pass therefore
  takes about that much longer, and `prober.interval` is the pause between
  passes.

## v1.30.1 — 2026-09-29

### Fixes

- **fix(url-shortener): stat crashes with NoSuchMethodError (kotlinx-coroutines
  ABI).** v1.30.0 moved the Connect Kotlin client to 0.9.0, which is built
  against kotlinx-coroutines 1.11.0 and OkHttp 5.4.0, while the Spring Boot
  BOM in the stat build silently kept coroutines at 1.8.1. The first call to
  the urls service died with `Job.cancel$default` missing and never
  completed. Both are now pinned to what the client declares, and a test
  makes a real call through the client so a bump of one without the other
  fails the build. Anyone who copied the stat build's Gradle setup with
  connect-kotlin 0.9.0 needs the same two pins.

## v1.30.0 — 2026-09-29

### Contracts

- **The platform contract names four more values the explicit chart
  interface can hand an application chart.** §10 adds
  `identityProviders.<name>.issuer_url`/`.client_id_list` (the workforce
  issuer and audience for a chart that verifies bearer tokens itself),
  `access.issuer`/`.audience`/`.signOutUrl` (for a chart behind a gateway
  that signs the browser in and forwards a bearer — the platform names
  the audience from its own client registration, never from a naming
  convention the chart could derive), and `route.surfaces[].name`/
  `.hostname`/`.parentRef` (additional named routes, on a separate
  hostname or the primary's). The existing `postgres.serverTLS` row now
  says the platform creates the server certificate and the CA secret
  itself — the chart only ever receives the two Secret names and must
  not create either object. A new non-normative note documents `product`
  as an escape hatch for values no platform is better placed to name than
  the product's own configuration, and says a chart must not rely on it
  for anything this contract should name instead.

### Example

- **The url-shortener chart takes a transport mode per serving component, so
  the URL service can be `strict` while the redirect service stays
  `permissive`.** `tls.components.urls.mode` and
  `tls.components.redirect.mode` (`off | permissive | strict`, unset means
  `tls.mode`) override the release-wide default for the two components that
  serve an authenticated boundary; `web` and `stat` only call out and have no
  mode of their own (they present an identity whenever the URL service
  authenticates, and dial its port for its effective mode). The schema
  refuses `strict` for `redirect` and a key for any other component, and the
  render refuses a `strict` redirect that is only inherited. Default renders
  are byte-identical.
- **Behaviour change: `tls.mode: strict` on the url-shortener chart is now
  refused unless `tls.components.redirect.mode` is set.** The redirect
  service is fronted by a gateway that terminates TLS and forwards
  cleartext, so a strict redirect refuses its only caller; the render says
  so and names the fix. To make only the URL service strict, set
  `tls.mode: permissive` and `tls.components.urls.mode: strict`. The same
  rule applies to the e2e chart's `tls` block, which gains the same
  `tls.components` (so the prober dials `urls` and `redirect` each on its own
  port) and refuses a `strict` redirect target, written or inherited.
  `hack/identity-smoke.sh` now proves the counter over `strict` for the URL
  service alone.
- **The url-shortener-e2e suite Job can present a workload identity.**
  `job.tls.enabled` (off by default; byte-identical when off) mounts the CSI
  identity into the Job, requests it as the Job's own ServiceAccount (with a
  Role to ask for it, unless `tls.grantRequest` is false) and hands the suite
  `E2E_URLS_TLS`, `E2E_REDIRECT_TLS` and `E2E_TLS_*`, which the suite reads
  through the new `e2e/tlsenv` package so every call it makes presents the
  certificate and dials the target's port for its mode. It reads the same
  `tls` block as the prober. As with the prober, the consumer adds the Job's
  ServiceAccount to the application chart's `tls.peers.urls` and
  `tls.peers.redirect` before making `urls` strict; see
  `docs/guides/testing.md`.

### Documentation

- **New: `docs/landscape.md`, one page for the 20 public repositories the
  component contract applies to.** A table grouped by layer (identity and
  secrets, edge, data, observability, CI, cluster add-ons, developer
  tooling, doctrine) names each repository's purpose, what it ships and its
  latest tag; a "How they fit" section draws the boundary between
  neighbouring layers from each repository's own `Neighbours` section. The
  table is generated, never hand-maintained — `just landscape`
  (`hack/landscape.sh`) re-fetches it from the GitHub API — so it is linked
  from both `README.md` and `docs/README.md` rather than restated in
  either.

## v1.29.1 — 2026-09-29

### Contracts

- **The component contract names three exceptions and how a repository
  declares one.** C2 exempts a `type: library` chart (it renders no
  values.yaml surface of its own); C9 exempts a fork of a non-MIT
  upstream (a derivative work cannot relicense itself); C11 clarifies
  that a component named after its own repository is only wrong when it
  is the sole image published under that prefix. A repository declares an
  exception in `.github/policy-conformance.yaml`'s new `exempt:` map — see
  the contract's new [Exemptions](docs/contracts/component.md#exemptions)
  section — which `truvity/ci-actions`' `policy-conformance` action now
  reads.


### Security

- **[`web`](https://github.com/truvity/url-shortener/tree/master/web)'s `@opentelemetry/exporter-metrics-otlp-http`
  and `@opentelemetry/exporter-trace-otlp-http` bumped to v0.222.0**
  (from v0.205.0), which pulls `@opentelemetry/core` to v2.11.0. The
  version in use resolved `@opentelemetry/core` v2.1.0, affected by
  GHSA-8988-4f7v-96qf (unbounded memory allocation parsing an inbound W3C
  `baggage` header); fixed upstream in v2.8.0.

### Changes

- **New: `lint/biome.base.jsonc` and `lint/.editorconfig`, beside the
  existing `lint/golangci-depguard.yaml`.** A repository's own
  `biome.jsonc` extends the Biome base — indent, quotes and line width
  chosen to match code nobody wrote against this file, and Biome's
  `recommended` lint preset with nothing added, since the canon
  ([node.md](docs/canon/node.md)) names no TypeScript rule of its own.
  `.editorconfig` is copy-only, like the depguard block: EditorConfig has
  no `extends`. This repository dogfoods both — `ts/biome.jsonc` and
  [`web/biome.jsonc`](https://github.com/truvity/url-shortener/blob/master/web/biome.jsonc) extend the base, and the root
  `.editorconfig` is the copy — and `just lint` runs `biome check` and
  `editorconfig-checker` (the universal checks only; indentation WIDTH
  stays each language's own formatter's job). See
  [lint/README.md](lint/README.md).
- **`charts/url-shortener-e2e` can give its prober a workload identity.**
  A new top-level `tls` block (off by default, byte-identical render
  unless turned on) mounts a CSI identity and presents it when the prober
  calls `urls` and `redirect`, on the same terms
  `charts/url-shortener`'s own client-only components (`stat`, `web`)
  already use. This is what lets the application chart's `urls` component
  move to `tls.mode: strict` without leaving the prober calling cleartext
  against a listener that no longer serves it — see
  [`docs/guides/testing.md`](docs/guides/testing.md#the-prober) for how to
  turn it on and what the application chart's own `tls.peers` needs.

### Documentation

- **New guide: `docs/guides/private-consumer.md`.** What a private
  repository keeps identical to a public consumer (the service contract,
  the chart interface, the telemetry variables, the depguard copy, the test
  chart and prober shape), what it replaces (the PR gate moves to the
  shared development cluster per 0005; the release goes to a private
  registry; Go/npm/pip package access each work differently), and the order
  to migrate an existing service onto the shape.

## v1.29.0 — 2026-09-29

### Contracts

- **New: the component contract,
  [`docs/contracts/component.md`](docs/contracts/component.md).** The
  rules C1–C13 every public repository that ships charts, images, Go
  libraries, Pulumi components, CLIs or actions is held to. It replaces
  the two doctrines that used to live beside the shared CI
  (`ci-workflows/docs/component-contract.md` and
  `ci-plane/docs/normalization.md`); where they disagreed, it decides:
  a committed chart version is `0.0.0` (`0.0.0-dev` is retired), and the
  CHANGELOG has one `## vX.Y.Z` heading per tag (grouped headings are
  retired).
- **New: [`docs/glossary.md`](docs/glossary.md)** — estate, platform,
  ring, tier, lane, component, service, consumer and the environment
  names, as these documents use them.
- **Every contract carries a version header** (`Version: 1.0 ·
  Effective: 2026-09-29`). A change to a contract is an entry under this
  sub-heading; [`release.md`](docs/contracts/release.md) §3 says so.
- **`repository.md` §2 names what `check` actually runs** — `build`,
  `test`, `lint`, `drift` and `leak-canary` — and says it needs no
  credentials and no cluster, rather than no network: a first build
  downloads modules. `vuln` is its own scheduled workflow, never part of
  the gate (component contract C10).
- **`release.md` §7 cites the right rule** for the kind install:
  [decision 0005](docs/decisions/0005-kind-is-the-gate.md) and rule 2 of
  the repository contract, not rule 6 (which is dependency bumps).

### Changes

- **The example's Go services log to stderr, not stdout.** The service
  contract (§4) has always said stderr; `internal/runtime/runtime.go` wrote
  to stdout. A collector that reads both streams sees no difference; one
  that reads only stdout stops seeing the Go components' logs, as it
  already did not see the Kotlin, TypeScript and Python components'.
- **Every image base is pinned by digest.** The four Dockerfiles, the
  release's `kos:` block (which never read `.ko.yaml`, so the Go images
  were built on whatever `latest` was) and `.ko.yaml` name
  `cgr.dev/chainguard/<image>:latest@sha256:…`; renovate moves the pins.
- **`just check` no longer runs `vuln`.** Vulnerability scanning is its own
  workflow, `security.yaml`, on push, pull request and a daily schedule —
  a new advisory no longer turns every pull request red. Every
  `devbox.json` entry names a version, and the toolchain lint refuses
  `latest`.

### Documentation

- **The README answers a newcomer's questions in the component contract's
  order**, with an install section pinned to a tag, `Consumers` and
  `Neighbours` sections, and a `Status` that is true: the repository has
  been tagged since v0.1.0, the Kotlin loader is not published, and two
  guides remain. The Python wheel and the Kotlin loader join the "What
  ships" table.
- **Stale claims removed**: a `just cluster-smoke` recipe that no longer
  exists, an `infra.enabled` flag replaced by the two-chart split, guides
  listed as "still to come" that shipped, a counter described as Go that is
  Kotlin, and `just ts-schemas` (the recipe is `just schemas`).
- **This file has one heading per tag.** It stopped at v0.4.6 behind three
  `Unreleased` sections while v0.4.7 to v1.28.7 shipped. Each of those
  sections' bullets now sits under the first tag that contained it, and
  every tag lists its GitHub Release's commit subjects.

## v1.28.7 — 2026-09-29

- fix(url-shortener-e2e): skip the archive check's S3 lookup in-cluster before it shells out

## v1.28.6 — 2026-09-28

- **The `url-shortener-infra` chart tags every AWS resource it creates
  with `project`, not just `cluster`.** Found on an install whose
  platform's permissions boundary denied `iam:CreateRole` outright
  because the Role's request carried `cluster` but not `project` — a
  boundary that requires both, common enough to be worth the chart
  carrying by default rather than every consumer discovering it the same
  way. The Role, the Policy, the Bucket's own `tagging.tagSet` and the
  PodIdentityAssociation all get both tags now. New, optional
  `cloud.project` value: unset (the default), it is this release's own
  namespace, which is what "the project" already means on the platforms
  this chart targets; set, it wins. Also new: `cloud.tags`, a map of
  extra tags folded into every one of those resources, which can never
  override `cluster` or `project`.

Commits in this release:

- fix(url-shortener-infra): tag every AWS resource with cluster AND project

## v1.28.5 — 2026-09-28

- fix(url-shortener e2e): wait for the PROMOTED rollout, not whatever generation was already live

## v1.28.4 — 2026-09-28

- **The url-shortener example's `urls` service no longer extends its
  span-attribute allow-list with `error`.** `urls` serves only Connect
  RPC through otelconnect and never imports `internal/api`, so nothing in
  it ever set that attribute — `redirect` is the one that does, through
  `internal/api.Tracing`, and keeps the extension.

Commits in this release:

- Wire the stat client's outbound span through the filtered OpenTelemetry SDK
- url-shortener: drop urls' unused error span-attribute extension

## v1.28.3 — 2026-09-28

- Assert no span attribute escapes its service's own allow-list on a live trace

## v1.28.2 — 2026-09-28

- **REMOVAL: the `url-shortener` application chart no longer has an
  `images.e2e` value.** Left over from the in-chart verification hook
  removed earlier in this file, it was unread by every template in the
  chart — the suite's image is stamped into the separate
  `url-shortener-e2e` TEST CHART's own `images.e2e` instead (see
  `docs/guides/testing.md`). `helmctl package` already narrows a
  release's image manifest to what each chart declares
  (`RestrictImagesToDeclared`), so dropping the key here only stops this
  chart from being stamped with a digest it never used; a chart install
  refuses an `images.e2e` value now (`additionalProperties: false`).

Commits in this release:

- Drop the unused images.e2e value from the url-shortener app chart
- Fix TestRedirectTraceCrossesEveryComponent to seed a real redirect

## v1.28.1 — 2026-09-28

- **The `url-shortener-e2e` chart has a new, optional `job.annotations`
  value** (empty by default), rendered on the Job's own metadata only,
  never the pod template's. A Job's spec is immutable, so a GitOps
  controller applying this chart with a values change at an already
  deployed version — turning on `traces.tokenExchange`, say — fails to
  patch it; `job.annotations` lets a platform put its own
  force/replace-on-change annotation there for a controller that reads
  one to decide it may delete and recreate the Job instead.

Commits in this release:

- Let a platform set annotations on the url-shortener-e2e Job; fix a flaky transport test

## v1.28.0 — 2026-09-28

- **The `url-shortener-e2e` chart's `traces.url` can now be an
  authenticated trace store.** New, optional values:
  `traces.tokenExchange.{tokenURL,client,audience,expirationSeconds}` and
  `traces.caConfigMap`/`traces.caConfigMapKey`. Set, the Job projects a
  ServiceAccount token and trades it at `tokenURL` for a bearer token
  scoped to `client` (RFC 8693 token exchange), which
  [`e2e/suite`](https://github.com/truvity/url-shortener/tree/master/e2e/suite)'s `TestRedirectTraceCrossesEveryComponent`
  now sends as `Authorization: Bearer` when it queries the trace store —
  optionally verified against a CA bundle from `caConfigMap`, independent
  of the trust store the token exchange itself is verified against (the
  new [`e2e/traceauth`](https://github.com/truvity/url-shortener/tree/master/e2e/traceauth) package doc comment explains
  why the two are never the same). Unset (the default, and the only shape
  the kind tier ever renders), nothing changes: the chart wires no auth
  and the suite sends no Authorization header, exactly as before.

Commits in this release:

- Let the e2e trace test authenticate to a private trace store

## v1.27.0 — 2026-09-28

- **REMOVAL: the `url-shortener` application chart no longer has a
  `verification` block, and no longer renders a post-install/post-upgrade
  hook Job (nor the ServiceAccount/Role/RoleBinding it ran under).** The
  hook duplicated what the separate `url-shortener-e2e` TEST CHART now
  does as a plain Job — see `docs/guides/testing.md`'s "The suite, as a
  released test chart" — with none of a hook's own sharp edges: a GitOps
  controller maps every `post-install`/`post-upgrade` hook to one phase
  and runs it on **every** sync, not only the first install or a version
  change, which a plain Job does not. This is a **breaking values
  change**: `verification.*` is refused by the chart's schema now
  (`additionalProperties: false`), not silently ignored. Run the e2e suite
  with the `url-shortener-e2e` test chart instead. The e2e suite itself
  keeps exactly two ways to run — outside-in
  (`e2e/fixture.Resolve`, the kind/local loop) and as the test chart's Job
  (`E2E_NAMES_FROM_ENV=1`) — the hook was a third, and is gone from
  [`e2e/suite`](https://github.com/truvity/url-shortener/tree/master/e2e/suite) along with it.

Commits in this release:

- Remove the url-shortener app chart's verification hook

## v1.26.3 — 2026-09-28

- **The `url-shortener-e2e` chart's prober Deployment now sets
  `strategy: {type: Recreate}`.** With one replica, RollingUpdate's default
  `maxUnavailable` of 25% rounds down to 0, so a new prober version that
  cannot start (bad image, crash) left the OLD pod running indefinitely —
  still producing synthetic traffic, which hides a broken prober from any
  monitoring gate reading its metrics. Recreate stops the old pod first, so
  a broken rollout shows up as missing traffic instead. Not configurable —
  see `templates/prober.yaml`'s own comment.

Commits in this release:

- Recreate the url-shortener-e2e prober Deployment instead of rolling

## v1.26.2 — 2026-09-28

- **The `url-shortener-infra` chart's database and its two role names can
  now be derived from the tenant's namespace and installName, opt-in via a
  new `postgres.tenantScopedNames` (default `false`), instead of always
  being a fixed `url_shortener` / `_owner` / `_app`.** The chart's local
  Postgres server is shared by every install the same way its NATS broker
  already is, and only the stream was scoped to the tenant before this — a
  `primary` install's own dedicated CNPG Cluster never noticed, but two
  installs on a box with one shared Postgres (the kind lane's own fixture,
  standing in for that Cluster) collided on all three names, and the second
  install's fixture run reset the credentials the first one was already
  connected with. The default stays exactly what it always was — every
  existing consumer keeps its fixed names unchanged — and an explicit
  `postgres.database`/`ownerRole`/`runtimeRole` always wins over the derived
  name regardless of the flag. Kind/fixture installs opt in
  (`e2e/fixture/names.go`); nothing else needs to. See
  `templates/_helpers.tpl`'s `url-shortener-infra.postgresBase` for the
  exact derivation (a valid Postgres identifier, truncated with a hash
  suffix past 57 bytes so two tenants never collide even there) and
  `docs/guides/testing.md`.

Commits in this release:

- Scope the kind fixture's Postgres database and roles to the tenant

## v1.26.1 — 2026-09-27

- **The `url-shortener-e2e` chart's Job no longer sets
  `ttlSecondsAfterFinished` by default.** It is now optional, and UNSET
  unless a deployment sets it (still floored at 120s by the schema when
  it does). A GitOps controller applying this chart with self-heal on
  treats a Job that deleted itself as missing from the live state and
  recreates it — running the whole suite, including its DDL case, again
  on a loop, forever, at a fixed version. The chart already names the Job
  after its own version so a plain `apply` converges at every version;
  the previous version's Job is left for the next version's apply to
  prune, or for `helm uninstall`, never a TTL. See
  `docs/guides/conformance.md`, and a new conformance check
  ([`charts/conformance_test.go`](https://github.com/truvity/url-shortener/blob/master/charts/conformance_test.go)) that fails on any
  plain (non-hook) Job a chart renders that still sets
  `ttlSecondsAfterFinished`.

Commits in this release:

- Stop the url-shortener-e2e Job from setting ttlSecondsAfterFinished by default

## v1.26.0 — 2026-09-27

- **The `url-shortener-e2e` chart can now run an always-on prober beside
  its e2e Job.** `prober.enabled` (default `false`) turns on a Deployment
  that walks the same three journeys the e2e suite proves once — create a
  short link, resolve it, watch its counter move — in a loop, against a
  release nobody is otherwise calling: a fresh install with no traffic
  always looks healthy, and a bake window needs steady signal to read
  before, during and after a rollout. It is a SEPARATE workload from the
  suite's Job on purpose (one proves a release IS healthy, once; the other
  proves it STAYS healthy) and shares its request-making code with the
  suite through a new package, [`e2e/journey`](https://github.com/truvity/url-shortener/tree/master/e2e/journey), so the
  two can never drift on what a journey even is. Metrics are OpenTelemetry
  (`probe_journey_total{journey,result}`, `probe_journey_duration_seconds{journey}`),
  wired the same way as every other component here (decision 0006): no
  endpoint configured, no export. A new image, `url-shortener/prober`,
  ships alongside the others from the same `.goreleaser.yaml`. See
  `docs/guides/testing.md`.

- **A third chart, `url-shortener-e2e`, ships alongside `url-shortener` and
  `url-shortener-infra`.** It renders a plain Job that runs the example's
  own e2e suite — the same `e2e` image the outside-in loop already runs —
  against an application release already installed in the same namespace,
  reading every name the suite needs (the database, its two roles, the
  runtime role's password Secret, the stream and its subjects and durable
  consumers, the archive bucket) as values rather than by rendering another
  chart. `mode: full | tenant` picks whether the one case that issues DDL
  directly at the database runs. Released, versioned and packaged the same
  way as the other two, by the same `.goreleaser.yaml` + `helmctl` flow.
  See `docs/guides/testing.md`, "The suite, as a released test chart".

Commits in this release:

- Add an always-on synthetic-traffic prober to url-shortener-e2e
- Add url-shortener-e2e test chart: run the suite as a Job after deploy

## v1.25.0 — 2026-09-27

- **This repository's own tag line now starts at v1.25.0, not v1.0.0.** The
  url-shortener chart continues a line that used to be published from
  another repository, whose last release was in the 1.22.x series; see
  `docs/contracts/release.md`.

- **A repository-wide chart test now enforces the rules a chart needs to
  behave the same whether it is installed with `helm install`/`upgrade` or
  rendered with `helm template` and applied directly, with no Helm release
  record at all — the shape a GitOps controller uses.** It statically scans
  every chart's templates for `lookup`, `.Release.IsUpgrade`/`.IsInstall`/
  `.Revision`, a value generated once in a template (`randAlphaNum` and
  friends, `genPrivateKey`, `genCA`, `genSelfSignedCert`,
  `derivePassword`), and a template selecting an object by the
  `meta.helm.sh/release-name` annotation — and asserts every rendered
  workload and Service carries the `app.kubernetes.io/instance` label
  instead. See `docs/guides/conformance.md` and
  `docs/guides/testing.md#two-install-paths-and-why-both-must-render-the-same`.

Commits in this release:

- Add render-and-apply chart conformance rules; set the next tag to v1.25.0

## v0.9.3 — 2026-09-27

- **The url-shortener example's e2e readiness check now finds a release's
  Deployments when the chart was rendered by a GitOps controller rather
  than installed by helm.** `TestDeploymentsAreReady` reaches
  `github.com/truvity/gemaal/pkg/harness`'s `ReleaseDeployments` and
  `WaitForDeployments`, which used to decide a Deployment's release only
  by the `meta.helm.sh/release-name` annotation `helm install/upgrade`
  stamps. A release deployed with `helm template` and applied directly
  never gets that annotation, only the standard `app.kubernetes.io/instance`
  label every chart carries — bumped to gemaal v0.24.1, which falls back
  to that label when the annotation is absent.

Commits in this release:

- fix(url-shortener): bump gemaal to v0.24.1 for the instance-label fallback

## v0.9.2 — 2026-09-26

- fix(url-shortener): verification hook no longer needs helm

## v0.9.1 — 2026-09-26

- **The url-shortener example's `log` archiver no longer crash-loops when its
  broker credential is rotated.** The credential is a short-lived file the
  platform replaces in place, and the archiver already re-read it on every
  reconnect — but `nats-py` treats a server closing the connection over an
  expired credential as fatal rather than retryable: it closes the client
  outright instead of handing the error to its own reconnect logic (unlike
  the Go and Kotlin clients against the same broker), so every fetch after
  that raised the same error forever. The archiver now dials again itself
  the one time this happens, which reads the credential file fresh, and
  only lets a second failure in a row surface. See
  [`log/src/url_shortener_log/pull.py`](https://github.com/truvity/url-shortener/blob/master/log/src/url_shortener_log/pull.py).

Commits in this release:

- Fix log archiver crash loop on NATS credential rotation

## v0.9.0 — 2026-09-26

- **Every exported span now passes through an attribute allow-list.** Each
  language's telemetry starter (`telemetry.Start` in Go, `telemetry.start()`
  in Python, `start()` in TypeScript) drops any span attribute that is not
  on a short default list of OpenTelemetry semantic-convention keys before
  the span leaves the process — an attribute nobody thought about is now
  ABSENT, not exported because some instrumentation library happened to add
  it. A service extends the list in code, as an argument to the starter;
  there is no configuration key or environment variable for it. The example
  service wires its own additions the same way (see the diff for exactly
  which keys). Kotlin's example wires the same rule through the
  OpenTelemetry Spring Boot starter's own extension point, needing no
  additions of its own. See `docs/guides/logging-and-telemetry.md`.

- **The cluster lane is now a required check for merges.** All tests, including
  the end-to-end suite, must be green before a pull request can merge. Run
  `just cluster-all` locally to verify before pushing.

Commits in this release:

- Drop span attributes not on an allow-list before export
- feat(url-shortener): optional post-sync verification hook
- feat(url-shortener): publish the e2e suite as a verification image

## v0.8.1 — 2026-09-26

- **The url-shortener example's cluster suite is now one Go program, not a
  shell script.** `just example-smoke` runs
  [`e2e/suite`](https://github.com/truvity/url-shortener/tree/master/e2e/suite) in place of the retired
  `hack/smoke.sh`. It reaches every Service through
  `github.com/truvity/gemaal/pkg/harness` (>=0.24.0, which added a kind
  tier: a port-forward to the exact Pod behind a Service stands in for the
  direct ClusterIP a shared cluster reaches), asserts through Service
  endpoints only — never `kubectl exec` — and is meant to run unchanged
  wherever this example is next installed: a private repository's shared
  cluster, or a cluster after a promotion. See `docs/guides/testing.md`.
  Readiness is asserted directly — every Deployment of the release is
  Available with every replica ready, read through the harness's kubectl
  runner — rather than by probing `/health/live`/`/health/ready` through a
  Service: a Pod is only Ready once the kubelet has already run that exact
  probe, so a Service would only widen who can reach the probe listener
  without proving anything new. This also covers `stat` and `log`, which
  carry no Service of their own.

- **The kind lane now tests the release's own artifacts.** `just
  example-snapshot` runs `.goreleaser.yaml` itself — one architecture,
  pushed into the box's own registry — and packages the chart from what it
  pushed with `helmctl`, the same tool a release uses. `example-install`
  installs that packaged `.tgz`, never the chart's source directory. The
  old `example-images` recipe (`ko build` + `docker build` + `kind load`, a
  second, independent build path) is gone, and with it every `kind load`
  and every override that existed only for it — a packaging bug can no
  longer ship while this lane stays green, which happened once. See
  `docs/guides/testing.md` and `hack/kind/README.md`.

Commits in this release:

- feat(kind): install the release's own artifacts, not a second build
- feat(url-shortener): replace hack/smoke.sh with a Go e2e suite
- fix(ci): fetch full history for the cluster job's release build
- fix(ci): one devbox run for cluster+snapshot, and wait for the registry
- fix(kind): exec into nats-box for the NATS check, not run --rm -i
- fix(kind): make the NATS round trip race-free, not merely pod-ready
- fix(url-shortener): readiness via Deployments, not a widened Service

## v0.8.0 — 2026-09-26

- **The local cluster (`hack/kind`) installs no infra-shaped chart.** It now
  carries servers only — a plain Postgres, NATS with JetStream, an S3
  stand-in, a local registry — and no operator: no CloudNativePG, no NATS
  controller, no cert-manager. `url-shortener-infra` still renders, still
  has goldens, and is still validated against the Kubernetes API's own
  schemas; it is simply never installed here, because doing so proved one
  example's platform choices on infrastructure meant to outlive any one
  example. What it would have provisioned is now the worked example's own
  fixture ([`e2e/fixture`](https://github.com/truvity/url-shortener/tree/master/e2e/fixture)), which reads the names it
  needs off the charts rather than repeating them. Workload-identity testing
  (`example-identity`) is removed from this box for the same reason and
  moves to another tier; `identity-smoke.sh` is unchanged and not yet run
  anywhere.

- **The url-shortener example's JetStream stream, its subjects and its
  durable consumer names are now tenant-scoped, not global.** They used to
  be a fixed name (`URL_SHORTENER`, `url-shortener.redirect`), which is
  harmless on a disposable cluster and a silent collision on a shared one:
  two installs that agreed on that name — two CI runs in one namespace, or
  two engineers who each called their copy by the project's own name —
  found each other's stream, and neither install failed. Both charts now
  compute every one of those names from one formula, `installName`
  (defaulting to the release name) plus the release's namespace, so that
  sharing either alone no longer collides. A chart test renders two
  installs, varied one way and then the other, and asserts neither shares
  a name with the other. `docs/guides/events.md` has the rule and the
  trap; `docs/contracts/platform.md` rule 6 has the naming half of "found,
  not made".

- **A log line can be followed to its trace, and a trace to its log lines.**
  Every JSON log record written while a span is current now carries
  `trace_id` and `span_id` — lower-case hex, the W3C forms, the names the
  OpenTelemetry specification recommends outside OTLP — as top-level
  fields, in all four languages. The fields are absent, not empty, when no
  span is current. Go reads the span from the record's own context, so
  `log.InfoContext(ctx, ...)` carries it and a call with no context carries
  nothing; Python and TypeScript read the active OpenTelemetry context, and
  stay optional extras — the fields are simply absent where the SDK was
  never installed; Kotlin wires the OpenTelemetry Logback MDC
  instrumentation, which the Spring Boot starter does not bring in on its
  own. No configuration key and no enable flag: the correlation follows
  whether a span happens to be current, the same way the trace itself does.
  `logging-and-telemetry.md` gains a section naming the fields and the
  degradation.

Commits in this release:

- Fix kubeadmConfigPatches to use v1beta3 extraArgs format
- Slim the kind box to servers only; give url-shortener its own e2e fixture
- Turn off leader election on the single-node box
- feat(logs): carry trace context (trace_id/span_id) onto every log line
- fix(url-shortener): pair the two releases' installName on the local box
- fix(url-shortener): scope JetStream names to namespace and install

## v0.7.6 — 2026-09-25

- **The archiver no longer crashes when the stream is quiet.** An empty
  fetch is reported by the client as the standard `TimeoutError`, and the
  archiver caught only the client's own subclass of it, so the first quiet
  second killed the process and the pod restarted in a loop whenever there
  was no traffic (5-8 restarts in an hour on a quiet cluster, shown as a
  "flaky" pod). It now catches the base class, in one small function with
  a test that fails on the old handler.

- **The redirect service's request spans are named for the route that served
  them.** Every span read `GET /`: the tracing middleware named it at the
  start, when the only route the router has matched is the middleware's own.
  It is now named after the handler has run, so a trace says which handler a
  request reached. Still the route, never the path.

Commits in this release:

- fix(log): a quiet stream is an empty batch, not a crash
- fix(redirect): name request spans for the route that served them

## v0.7.5 — 2026-09-25

- **The archiver's write now shows inside each request's trace.** The write
  and its S3 call are one span in one trace (a batch cannot be any single
  request's child), so a trace opened on a redirect ended at "received" and
  gave no sign the event had been archived. Each message now also gets a
  short `archive.write` child, timed to the flush and linked to it. The
  guide says why the S3 call itself stays under the flush.

- **`logging-and-telemetry.md` gains "A trace that stays whole"**, with
  pointers from the events, RPC and object-storage guides and a new item in
  the conformance review. Spans that exist per service but do not connect
  pass every exporter's health check, so the guide names the five places
  context is dropped (an RPC, a broker, a database, an object store, a
  thread hand-off), the two decisions that are not configuration (trust the
  caller or link to it; parent a single message but *link* a batch), the
  lower-case `traceparent` header NATS needs, and the check that proves it:
  fetch one trace by id and read its tree.

Commits in this release:

- fix(log): show the archive write inside each request's trace

## v0.7.4 — 2026-09-25

- **The example's traces are one graph, not one fragment per service.**
  Every service was exporting spans and no request could be followed
  across them, because each hop began a trace of its own. Five joins,
  each a place context was being dropped:

  - **web to urls**: the web server's client now makes a client span per
    call and puts the trace context on the request. urls **trusts** the
    incoming parent (`otelconnect.WithTrustRemote()`); the default is to
    only *link* to an untrusted caller, which is right for a service
    facing the internet and wrong for one whose callers are its own
    platform.
  - **redirect to the broker to stat and log**: the publisher writes
    `traceparent` into the message in lower case (NATS header names are
    case-sensitive, and an HTTP-style carrier would have written
    `Traceparent` where no other language looks). The Kotlin consumer
    continues the trace; the Python archiver records a span per message
    and one flush span that *links* to them, because a write of hundreds
    of records cannot be the child of any one.
  - **stat to urls**: the outbound call runs on another thread, and the
    current span lives in a thread-local, so the client span had no
    parent. The HTTP client's executor now captures the context where the
    call is enqueued.
  - **database and object store**: every query is a span under its
    request (values are not recorded: they are the URLs people
    shorten), and every S3 call is a span under the flush.

  The header case and the thread hand-off are each covered by a test that
  fails without the change.

Commits in this release:

- Connect the example's traces across services, the broker, the database and the store

## v0.7.3 — 2026-09-25

- fix(migrate): the migration Job spans its run, the fourth service to need it

## v0.7.2 — 2026-09-25

- fix(stat): the service publishes the SDK itself; the chart stays generic
- fix(ts): import the module under test the way this library does
- fix(ts): the Node SDK ignored OTEL_SERVICE_NAME, so the service was filed as a stranger
- fix(urls): shortening a URL twice is the same link, not a panic

## v0.7.1 — 2026-09-25

- fix(urls): Create generates a key when none is given, as advertised

## v0.7.0 — 2026-09-25

- feat(charts): the chart can mint the runtime role's credential
- fix(charts): the generated secret uses the given name, not a derived one
- fix(log): the archiver spans its flush, the same gap as the other two
- fix(stat): the counter was completely dark, not just missing a span
- fix(telemetry): installing exporters is not instrumenting

## v0.6.0 — 2026-09-25

- feat(web): the front end is a front end again
- fix(events): read the broker token on every connect, and resubscribe

## v0.5.0 — 2026-09-24

- **The infrastructure chart provisions the objects an install owns**, and
  takes a `tier` that decides whether it provisions them at all. A `test`
  install mints nothing and runs as the namespace's standing identity; a
  `primary` install makes its own store and the identity that reaches it,
  from names it is given rather than names it derives.

  Those resources had been moved into a stack that runs per cluster. The
  reason that was wrong is scope: there is no "the install" at cluster
  scope, so it served the deployment and left every engineer's copy and
  every CI run with nothing.

- **`platform.md`'s credential advice is corrected.** It recommended "a
  credential the database operator issues for the role it already
  manages"; the operator issues no such thing, and its managed roles take
  a password or no password. The recommendation stands and now says what
  it costs: who owns the CA, why one arrangement makes you take over
  replication's identity, and why splitting the two CAs breaks verifying
  the server. The example still uses a password, because the issuer is a
  platform's to provide.

- **The default is unchanged and the default render is byte-identical.**
  `tier` defaults to `test`, so nothing here is reachable until a
  platform asks for it by name.

- **`platform.md` §11 no longer says a chart may not name a vendor.** The
  bar is that it RENDERS without that cloud, not that it installs on one,
  and the tier is what keeps that honest.

Commits in this release:

- feat(charts): ring2 owns the objects the install owns, credential included
- fix(charts): route the front end, and keep the resolver a separate rule
- fix(charts): withdraw the certificate mode, which nobody can turn on

## v0.4.8 — 2026-09-24

- fix(charts): the managed role declares what the API server defaults

## v0.4.7 — 2026-09-24

- **v0.4.6's `url-shortener-infra` chart cannot be installed. Use v0.4.7.**
  It reached the registry carrying a top-level `images:` map it never
  declares, and its schema sets `additionalProperties: false` — which
  Helm checks before any template runs. So the chart refuses *every*
  install, including one that passes no values at all:

  ```
  - at '': additional properties 'images' not allowed
  ```

  The chart source was never wrong. The packaging tool gave every chart
  in a release every image the build produced, which a repository
  publishing one chart never notices and this one, publishing two, did.
  Fixed upstream in the tool, so nothing here changed but the version of
  it that CI runs.

  Worth keeping as an example of the shape: the release packaged, pushed
  and went green, and the only signal was somebody trying to install the
  result. Rule 7 — *a published artifact is tested as published* — is in
  `contracts/release.md` because of this class, and the test that now
  guards it renders the **packaged** artifact, since rendering the
  source tree cannot see a defect that packaging introduces.

Commits in this release:

- chore(ci): ci-workflows v3.12.2, so the charts package correctly

## v0.4.6 — 2026-09-24

- **A client can authenticate to the broker.** The configuration contract
  has had `nats.tokenFile` all along, described as something the platform
  mounts — and nothing mounted it. Against a broker that authenticates
  its clients, every component that touches the stream failed at connect
  with `Authorization Violation`, which reads like a wrong password
  rather than a missing mount.

  `events.auth.audience` is an **audience**, not a credential: the chart
  projects a ServiceAccount token for it, the pod cannot forge one, and
  nothing here or in a values file is a secret. Empty renders no volume
  at all, which is a broker that admits anonymous clients — what a local
  one does.

- **The route declares the fields the API server defaults.** `group`,
  `kind` and `weight` on a backend reference are filled in if omitted, so
  a chart that leaves them out renders a route that never matches what is
  stored: a permanent difference, in every renderer that compares the
  two, for a route nobody changed.

  Declared rather than ignored. Telling a comparer to skip those fields
  silences the real changes underneath them, and declaring a default is
  not duplication — it is saying which value this chart wants, where a
  reader can see it.

## v0.4.5 — 2026-09-24

- **Every component exports telemetry**, in all four languages, read from
  OpenTelemetry's own environment (decision 0006). The chart carries an
  `otel` block in its values and renders `OTEL_*`; nothing reads
  telemetry from a configuration file and no schema changed.

  **No endpoint means export nothing** — not "export to localhost and
  retry forever", which is what an SDK left to its defaults does. The
  chart sets the exporters to `none`, so a laptop, a test and a cluster
  with no collector all do the same thing, and no component carries an
  enable flag. That flag is the failure 0006 records: a service that
  exported to a console in production because nothing set the
  environment name its code tested.

  **OTLP logs are off.** A node agent already collects stdout into the
  same store under the same namespace, so an exporter buys a second copy
  of what is there — and logs that exist only over OTLP vanish exactly
  when the exporter is what broke.

  In Python and TypeScript the starter is an **optional extra**: the
  loader is what every consumer takes, and a service reading a
  configuration file should not be made to carry an SDK it never starts.

  Go also exports **runtime metrics**, which cost nothing and make an
  empty store unambiguous — without a series that is always present,
  "nothing is arriving" and "this service is quiet" look identical.

## v0.4.4 — 2026-09-24

v0.4.4 was never tagged; what is listed here first shipped in v0.4.5.

- **A route can name its parent's KIND.** It could only ever attach to a
  Gateway, which is the API's default and silently wrong on a cluster
  that serves routes from something else. `route.parentRef.kind` and
  `.group` are the platform's to set, like the name and namespace beside
  them.

  Silently, because there is no good signal: a route whose parent does
  not exist is **Accepted** — the status says so and goes on saying so —
  and the service answers 404 with every pod healthy. The only other tell
  is the listener reporting zero attached routes, which nobody watches.
  Found in a cluster, by the 404.

## v0.4.3 — 2026-09-24

- **v0.4.2 did not publish.** Its Go images went to `ghcr.io/truvity`
  rather than to this example's repository, because `KO_DOCKER_REPO`
  silently overrides a `repositories:` named in the release
  configuration — and it failed only afterwards, on an SBOM written to a
  repository nobody meant to use. The images are built the way the old
  script built them now: the destination in `KO_DOCKER_REPO`, the
  command's own name appended.

  Neither `goreleaser check` nor a snapshot build can see this: a
  snapshot publishes those images to `ko.local` whatever repository is
  named. It is the rule in `release.md` §7 catching its own author.

## v0.4.2 — 2026-09-24

- **The release is two tools and no scripts of ours.** GoReleaser builds
  and pushes every image and records what it pushed; helmctl reads that
  and bakes the digests into the charts. `publish-images.sh` and
  `chart-manifest.py` are both gone — the second of them reproduced a
  schema ocictl owns, inside the repository other repositories copy.

  **One job**, so the ordering cannot be got wrong: the charts are
  packaged from a file that does not exist until the images are pushed.
  v0.4.1 fixed that ordering; this removes the possibility of it.

- **One configuration, three loops.** The image destination, the tag and
  the GitHub-release switch are taken from the environment, so a local
  loop, a CI loop and a release differ in three values and never in what
  is built. One destination per repository — public to a public registry,
  private to a private one, never both.

- **The multi-architecture rule is a test, not a shell assertion.** It was
  a check that inspected images after pushing them, which could only fail
  once a release had happened and could not see the likeliest mistake — a
  platform quietly dropped from the list. It now fails in the gate, and it
  is joined by two more: no Dockerfile may execute anything while the
  image is assembled (which is what makes cross-building a file copy), and
  no registry may be written into the release configuration.

  The build context is the repository root for every image, because the
  release stages files into the build tool's context keeping their paths
  and a Dockerfile can only be written for one context. One `COPY` line
  both builds agree on beats two that can drift.

## v0.4.1 — 2026-09-24

- **The release pins every image by digest, and refuses to publish a chart
  that is not.** The build writes down what it pushed, the chart is
  packaged from that file, and `--require-image-digests` rejects a chart
  with an entry left blank. The image values changed shape to
  `images.<component>.{registry,repository,tag,digest}` — the shape that
  check reads. A chart spelling them any other way passes the check with
  nothing to check, which is worse than not running it.

  The jobs are in the other order now: images first, then the charts
  packaged from their digests. A digest exists only once the image is
  built, so a release that published charts first was always going to
  publish empty ones.


- **The published chart could not render a single Deployment.** Its own
  values said *the release stamps a digest per component here*, and the
  release does not: it publishes the charts and the images in the same run,
  and a digest only exists once the image is built. So the chart reached the
  registry with `digests: {}` and `tag: ""`, and every install of it failed
  at the first `image:` with `no image for web`.

  Nothing in this repository could see it. Every chart test supplied a tag
  or a set of digests, so all of them passed against a chart no consumer
  could use. It was found by installing the published artifact, which is the
  only place the difference exists.

  A published chart now falls back to its own **appVersion** — the version
  its release stamped, and the one thing such a chart always knows about the
  images built beside it. `image.digests` remains, and a deployment that
  needs a rollback to reach an exact image still sets it; what changed is
  that a chart with neither installs instead of refusing.

  There is a test for the published case now, and it fails against the old
  helper with the same message the cluster produced.

- **`platform.md` §10 corrected on the same point.** It claimed a release
  stamps digests into the published chart. It does not, and saying so made
  a chart that cannot be installed look like the intended shape. A platform
  still fills neither field; a *deployment* may pin digests, and that is a
  different actor making a stronger promise about one install.

## v0.4.0 — 2026-09-24

- **`platform.md` §10: what a platform passes a chart, by name.** Rules 1 to
  9 say what a chart may ask for; nothing said what a platform hands it, and
  the gap between those two is where a repository ends up satisfying the
  whole service contract and still being undeployable.

  Found by taking these charts to a real delivery layer and discovering that
  the values it renders and the values these charts read have zero keys in
  common — not a spelling difference, two unrelated interfaces. One side
  passes addresses; the other derives them from a naming convention. The
  second renders perfectly and installs on exactly one platform, and nothing
  says so until the second platform tries.

  Two tables, one per chart, each row naming the decision it answers. The
  test is rule 1's: hand the table to a platform that shares no naming
  convention with the first, and a row it cannot fill is a convention
  wearing a value's clothes.

- **The infrastructure chart takes the platform's decisions.**
  `postgres.labels`, `postgres.scheduling`, `postgres.backup`,
  `postgres.serverTLS` and `events.account`, named for the decision rather
  than for the operator's field — so a platform running a different database
  operator can still say *these instances belong on that pool*. Every one
  defaults to nothing: installing this on an empty cluster renders exactly
  what it rendered before.

  Archiving is a **name**, not a description. The archive is a resource the
  platform made, with its own retention and credential model; a chart that
  described one would be describing the wrong one on every platform but the
  one it was written against, and the difference is only visible when
  somebody tries a restore.

  `events.account` and `events.url` are alternatives rather than a pair. An
  account carries both the broker and the identity, so a server list beside
  one is the chart arguing with the broker about an answer the broker
  already has — and that argument is resolved silently.

- **Rule 6 is checked by a test now, not by reading.** Both charts render in
  the suite and neither may produce the other's kinds: no workload from the
  chart with a separate lifetime, nothing the application chart should be
  finding rather than making. That ordering was discovered by building it
  the other way first, and nothing but a test would notice it being undone.

  Embedding the second chart paid immediately: the platform's labels were
  being written *above* the chart's own rather than merged, producing a
  duplicate `app.kubernetes.io/instance` line. Helm renders it, the API
  server keeps the last, and which one that is depends on the order a
  template happens to write them in.

## v0.3.0 — 2026-09-24

- **The charts are published.** The image repository has pointed at ghcr
  since the first commit and the images have been published since v0.2.0;
  the charts that install them were published nowhere, so nothing could
  install this. Both of them, because they are a pair: Helm runs every hook
  before anything else in the same release, so the chart that migrates a
  database cannot be the chart that creates it.

- **The chart check is called `charts`, which is what the repository
  contract says it is called.** It shipped as `kubeconform` — an accurate
  name for the tool and the wrong name for the recipe. The contract fixes
  these names precisely so that a person moving between repositories, and
  anything automating across them, does not have to read a recipe file to
  find out what the chart check is called here; a repository that has the
  job under another name has made every caller special.

  Found by reading the contract back against the repository that publishes
  it. The failure is invisible from the inside — everything runs, the gate
  is green, and only a caller from outside notices — so the conformance
  guide now says to list the fixed names against `just --list` rather than
  assume them.

## v0.2.0 — 2026-09-24

- **Which cluster a repository tests against is not a preference.** A public
  repository stands up a local one because it is forced to: a fork's pull
  request must never reach your infrastructure, and a contributor has none of
  it. A private repository has no such constraint, and taking the local
  cluster anyway costs it the thing it actually needs — its CI can reach a
  shared development cluster, which has the identity plane, the provisioning
  and the network policy a local one cannot. Standing up a throwaway cluster
  to avoid one that is already there trades a better test for a slower one.
  The suite does not change either way, which is the point of writing it
  against a chart and a set of probes rather than against an environment.

- **Chart goldens, and the second one is the one that earns its keep.** A
  `minimal` render records what the defaults produce, so a changed default is
  a diff in a review rather than a surprise in a cluster. An `everything`
  render sets every value to something other than its default, so a template
  that stopped READING one shows up — which nothing else in the package would
  catch, because a test that asserts a particular key says nothing about the
  other four hundred lines. The failure names the first line that moved,
  rather than printing a thousand.

- **The renders are validated against the Kubernetes API's own schemas.**
  That is a question the chart tests do not ask: they check that a rendered
  file is one the BINARY accepts, and would pass just as happily for a
  Deployment with a misspelled field — because the API server ignores one
  rather than refusing it. Proved by misspelling one. It reads the committed
  goldens, so what is validated is the render a reviewer actually read.

- **The example has a front end, and it is the fourth language.** It serves a
  page and asks the service that owns the tables; it writes nothing and holds
  no database credential, which is the ownership rule seen from the consuming
  side. Its deployment has no password block at all while the two Go services
  do — the difference is visible in the chart, which is where it should be.

- **One code generator for TypeScript, not two.** connect-es v2 builds a
  client from the service descriptor `protoc-gen-es` already emits, so the
  separate Connect plugin the earlier line needed is gone.

- **The runtime image carries no `node_modules`.** The server is bundled into
  one file, which is not only tidiness: the dependency on this repository's
  own loader is a symlink in a checkout, and a symlink is not a thing that
  can be copied into a container. Two things had to be got right for the
  bundle to run — a dependency reached through its CommonJS build calls
  `require` for a Node builtin and an ES module has none, so the bundle
  starts with one; and generated imports must end in `.ts`, because the
  server runs TypeScript directly and Node resolves the path it is given.

- **A fourth loader, in Kotlin**, read against the same fixtures as the other
  three. An empty file parses to a MISSING node on the JVM rather than a null
  one, and checking only the second let it reach the validator — which
  reported "unknown found, object expected". Accurate, and no help at all to
  somebody looking at a blank file.

- **The counter is a Spring Boot service now, and the Go one is deleted.**
  The example has four languages in it and the chart still does not know
  which is which: the same probes on the same paths, the same drain, the same
  account, the same configuration file validated against the same schema.
  Three things had to be got right for that to be true, and each was wrong
  first:

  A framework that serves no traffic still has to stay running. With the web
  application turned off entirely the process started, consumed once and
  exited — and the probe listener never started either, so the symptom was a
  pod reporting "drained" a second after it reported "consuming". The main
  listener is disabled and the management one is not.

  The configuration file is read ONCE, by the composition root. A bean that
  re-read it would have to rediscover the path, and the first version did
  exactly that and found nothing, because the path arrives as an argument
  and a bean has none.

  And the refusal happens before the framework starts. A configuration this
  service will not accept should be one line on stderr, not a framework
  stack trace about a bean that could not be created — which is the same
  refusal with the answer buried in it.

- **The JVM presents an identity as a client**, with TLS 1.3, a certificate
  reloaded when the platform replaces it, and the peer admitted by the
  ACCOUNT in its certificate rather than by the address that answered. Proved
  under strict mutual TLS on a cluster, in the same gate as the Go and
  Python components.

- **The Connect generator for Kotlin is a JAR, not a binary**, so the build
  writes a launcher around it. Every other generator here is a static binary
  the environment manifest pins; this one is a JVM artifact, and pinning it
  in the manifest would mean pinning a jar as if it were a binary while
  pretending the JVM is not already on the machine.

- **The example has an ownership boundary, and all three shapes are now in
  it on purpose.** A new service owns the URL tables; the counter asks it
  instead of writing them. The counter's configuration has no `database`
  block at all, and a test asserts that it does not — the ownership rule
  usually shows up as an absence rather than as a line of code. What used to
  be a database password with write rights on a table it did not own is now
  an address.

  The contrast is the interesting part and it is documented rather than
  tidied away: an RPC for a boundary of ownership, an event for fan-out, and
  a direct read on the redirect path because that is the hot path and a
  second network hop on it is not worth what it buys.

- **One handler serves Connect, gRPC and gRPC-Web on one port**, so the
  protocol is the caller's choice. The smoke test proves both ends of that:
  the counter's call arrives as gRPC, and the same boundary answers an
  ordinary `curl` POST with a JSON body. The second is worth a test because
  it is the difference between a boundary anyone can ask a question of and
  one that needs a generated client.

- **The schema is a file with a linter on it, and the generated code is
  committed.** A field renumbered by hand is a wire incompatibility that no
  compiler catches, because both sides are regenerated from the same file in
  the same commit and agree with each other perfectly. Generation at build
  time was the alternative, and its first casualty is the editor, which
  cannot resolve a symbol that does not exist yet.

- **`listen` leaves the shared envelope**, for the same reason the transport
  block never joined it: a job exits and a consumer answers nothing, so a
  listener is not something every component has. This was found rather than
  reasoned about — the counter had been carrying a `listen` it never read,
  purely so that a test comparing its type to its schema would pass. A field
  every component carries and only some can use is a field a deployment sets
  and watches do nothing, which is the third time this repository has met
  that shape.

- **A client presents an identity too, and the gate now proves it.** The
  counter is the example's first in-cluster RPC client, so it is the first
  component that needs a certificate without serving one. Three things came
  out of making that work on a cluster rather than on paper:

  A chart's own internal callers are the chart's to grant. The allow-list
  value is for callers from OUTSIDE the release — leaving the internal one
  to an operator means a chart whose default configuration cannot talk to
  itself, and the error names a certificate rather than a list nobody
  filled in.

  `permissive` is meaningless for a component that serves nothing. There is
  no second listener to put anywhere, and rendering that mode produced a
  crash loop complaining about a listener address on a component with none.
  A client either presents an identity or it does not.

  And the two allow-lists are different questions. "Who may call this
  service" and "whose answer will this client accept" look alike enough to
  share a value, and must not: a client that checked only the certificate
  chain would accept any workload in the trust domain that happened to
  answer on that address.

- **The example's cluster scripts name the cluster they talk to.** Not
  whatever context is current — `kind create cluster` points the current
  context at whatever it just made, so a second box created in another
  terminal silently moves every command in the script. The symptom is
  "namespace not found" for a namespace that is right there, in the cluster
  you thought you were talking to. It also means the scripts cannot be
  aimed at a real cluster by accident.

- **The deprecated `h2c` wrapper is gone.** Cleartext HTTP/2, which a gRPC
  client needs when there is no TLS to negotiate over, is `Protocols` on the
  standard library's server and transport since Go 1.24. One fewer dependency
  on each side.

## v0.1.0 — 2026-09-24

The first version. It carries:

- **The repository skeleton.** Devbox toolchain, the `just check` gate, the
  leak canary on every commit and in CI, and hosted-runner-only CI.
- **The service contract and the configuration contract**, with the three
  decisions they rest on: hand-wired composition roots, a configuration file
  with secrets in the environment, and a schema with a hand-written type
  rather than a code generator.
- **The canon**: the Go library list, the Node and TypeScript list, a Kotlin
  stub written from the first JVM service rather than before it, the pinned
  toolchain versions with the reason each is a pin, and the build tools.
- **The repository and release contracts**: one product per repository, a
  gate that needs nothing but the checkout, fixed documentation paths, and
  what a public repository is held to on top; one tag stamping every
  artifact, what a version means read from the consumer's side, and the rule
  that adoption is proved by a byte-identical render rather than asserted.
- **The configuration schemas and the Go loader.** Seven shared fragments and
  the service envelope, embedded in the module so that validation needs no
  network; `config.Load`, which validates before it decodes and names the key
  that failed rather than the file; `config.Secret`, which reads the variable
  a configuration names and never the value it carries; and `conformance`,
  which holds a configuration type and a rendered chart to the same schema.
- **The TypeScript loader**, `@truvity/policy`: the same three calls as the Go
  one, carrying the same schemas, tested against the same fixtures and
  wording its refusals the same way, so that a misconfiguration reads
  identically whichever runtime refused it.
- **The import ban**, as a block a repository copies into its own lint
  configuration: no dependency-injection container, no configuration-mapping
  library, and the libraries the canon retired. Each entry names what to use
  instead, because a lint error that only says "no" gets suppressed rather
  than fixed.
- **A conformance guide**: what CI checks for you, what a reviewer checks,
  and the two rules that are checked by eye.
- **The local cluster**: a recipe that stands up Kubernetes with the same
  operators a deployment carries, a check that asks whether each thing is
  usable rather than merely installed, and a smoke test that proves an
  operator ACTS — a database becomes a database, a stream becomes a stream,
  a bucket becomes a bucket. About two minutes from nothing.
- **The worked example**, first three components: a migration job, the
  redirect service and the click counter, hand-wired against the contracts
  with no framework behind them. Each binary has one configuration file, one
  schema, and a test that the two describe the same fields.
- **The example's chart**, and the test that makes the configuration contract
  real: what the chart renders is validated with the schema the BINARY
  validates against at start-up, so the two cannot drift in the direction
  that matters. Five negative fixtures, one per refusal, each failing for its
  own reason.
- **`AGENTS.md`**, the entry point for a reader with no other context:
  what to read first, the four gate checks that surprise people, the writing
  rules, and a second set of instructions for bringing another repository to
  this shape — the survey-before-you-change order, what a survey of real
  services usually finds, and what never to do. Mirrored under whatever
  filename a particular tool looks for.
- **A Python canon**, starting from nothing because there was nothing to
  inherit. Deliberately short: no web framework, no RPC row and no ORM until
  a component needs one, and one weakness written down in advance — a Python
  server cannot swap a certificate underneath a running listener, so it
  recycles its workers or takes the proxy.
- **The Kotlin canon is no longer a stub.** It inherits the JVM stack the
  adopting estate already runs rather than choosing a lighter one, because
  the alternative is two JVM stacks and the newer one wins every later
  argument. The Kubernetes shape is not inherited; it comes from the service
  contract.
- **TypeScript is two lines, split by job.** The 7.0 compiler type-checks
  several times faster and ships no programmatic API, so type checking is
  7.0 and anything that drives the compiler stays on 6.0. Emit was never the
  compiler's job anyway. The framework's build command and its
  code-generating plugins are out of the canon, with the workaround for the
  first and the reason there is none for the second.
- **Fixed recipe names** in the repository contract, so that moving between
  repositories does not mean reading a recipe file to find the linter, and
  **every toolchain entry names a version** — "latest" makes a reproducible
  build a coincidence.
- **The transport is provable on the cluster, both ways.** The chart takes a
  `tls` block: an ephemeral volume the platform mounts an identity into, the
  in-cluster permission a workload needs to ASK for its own certificate, and
  a second port under `permissive` because one listener cannot be both. With
  the default `off`, the render carries no trace of any of it, which a test
  asserts by name rather than by golden.

  A new cluster step proves what only a cluster can: a caller on the list is
  served, a caller holding a REAL identity that is not on the list is closed
  at the handshake, and the service says which account it refused. All three
  halves are asserted — the second alone would pass for a service that
  refuses everyone, and without the third a refusal is indistinguishable from
  a service that is simply broken.
- **Verification is by identity, not by name.** A platform's workload
  certificate carries an identity and usually no host name, so a client
  builds the chain against the trust bundle and reads the identity out of the
  leaf itself. That means turning the standard library's own verification
  off, which looks alarming and is not: the comment sits next to the flag,
  because the next reader's first instinct will be to delete it. Two tests
  hold the property the flag would otherwise destroy — a server outside the
  trust bundle is refused, and so is one that chains correctly but runs as an
  account the client was not told to trust.
- **A pod security context, and the group is the point.** A driver writes
  what it mounts owned by root, so a process running as anyone else cannot
  read its own certificate. It surfaces as a permission error on a
  certificate authority file, or a complaint that a certificate is malformed
  — neither of which mentions identity, and both only once the transport is
  on.
- **The leak canary no longer fires on Kubernetes' own secret path.** Its
  parameter-store pattern matched `/var/run/secrets/`, which is where a pod's
  own credentials are mounted and is therefore in any manifest that reads
  one. A pattern that fires on the most common path convention in the
  ecosystem makes nobody safer: it teaches the next person to rename their
  mount to get past it, and the one after that to stop reading the output. It
  still catches a real parameter path, which is proved rather than assumed.
- **The local cluster can issue workload identities**, and asserts the one
  thing that makes them mean anything. cert-manager, its identity driver and
  that driver's approver, over a self-signed authority.

  **cert-manager's own approver is turned off, deliberately**, and this is
  the finding the box was built to produce. It approves every request for an
  authority it knows, so with it on the driver's approver never gets a say
  and any account that may create a request receives ANY identity it asks
  for — including its neighbour's. Nothing fails: certificates mount,
  services connect, every log line says success, and the attestation is
  decoration.

  Measured, not reasoned about: an account called `alice` submitted a request
  naming another account by hand and was issued a certificate for it. With
  the approver off the same request sits inert and nothing is issued. The
  verification step now asserts the flag, because the two states are
  indistinguishable from every other angle, and the platform contract now
  asks a platform to demonstrate the REFUSAL rather than the issuance.

  The consequence, found by CI rather than by thinking: turning that approver
  off turns it off for **everything**, including the authority's own
  bootstrap. A self-signed root expressed as a certificate needs its request
  approved like any other, and nothing was left to approve it, so the box
  never finished standing up. The box's root is a generated fixture now. A
  real deployment answers this with a policy engine; a throwaway root does
  not need one.
- **Mutual TLS, with the identity the platform gives.** A new `tls` fragment
  and a `transport` package that does three things and no more: load the
  mounted certificate and reload it when it changes, present it as a server
  and as a client, and admit a peer by the ACCOUNT it runs as rather than by
  the address it calls from. It never fetches or mints a certificate, because
  a workload that did would be asserting an identity rather than presenting
  one it was given.

  Three modes. `off` is the default and always will be, so a chart stays
  installable by someone whose platform provides none of this. `permissive`
  serves both on two ports, so an edge migrates one side at a time. `strict`
  serves only the authenticated port.

  Eleven tests over real handshakes, including the two that matter: an
  unlisted peer is closed at the handshake with the reason on the SERVER and
  a bare refusal to the caller, and a rotated certificate is picked up
  without a restart. Both mutation-checked.
- **A guide per aspect**, each with the rule, why it is that way, a table of
  where to look per language, and the traps — the failures that look like
  something else. Configuration, identity and secrets, events, probes and
  rollout, logging and telemetry, exposure, releases and images, and testing,
  indexed by [`docs/guides/README.md`](docs/guides/README.md). The remaining
  five arrive with the components that prove them, and the index says which,
  because a guide written before the code is a description of nothing.
- **The example proves the rollout rule instead of violating it.** Two
  instances of everything routed, a disruption budget, `maxUnavailable: 0`,
  spread across machines, and ONE drain number used three times — the
  service's own timeout in its configuration file, the grace period
  Kubernetes grants, and a pre-stop delay. A new `drain` fragment carries
  the first of those, so the number the chart renders is the number the
  process uses.
- **The example names the account it runs as**, and names two: the migration
  creates tables and grants rights, the services read and write rows, and
  one account for both puts the migration's rights on the request path. The
  chart still grants nothing — it names accounts and leaves their
  annotations open, so a platform binds them by whichever mechanism that
  cluster uses.
- **The route's rule is named**, because a policy attaches to a rule by name
  and a policy whose target names no rule is not refused — it is simply not
  attached, and the route keeps serving without it.
- **Six new chart tests**, each mutation-checked: a rollout with no gap, a
  grace period that outlasts the drain, every route rule named, every
  workload naming an account, the migration and the services on different
  accounts, and — the third instance of one trap — everything a pre-install
  hook references being a hook itself. The first version of that last test
  passed while the install hung, because the account and the job share a
  name and it keyed on the name alone.
- **A platform contract**, `docs/contracts/platform.md`: the other side of
  the seam. What a service asks of whatever runs it — names never values, an
  account and its annotations rather than a grant mechanism, secrets as
  Kubernetes Secrets, a store as an endpoint, a key operation with more than
  one provider, streams it finds rather than makes, a route whose parent it
  is given and whose rules are named — and what a platform owes back. Written
  so that a second platform, run by someone else, can satisfy it without a
  patch to any chart.
- **Logs move to stderr.** stdout is the program's product and stderr its
  commentary, which is the same split for a service, a job and a
  command-line tool, so a binary that grows a subcommand does not have to
  move its logs. The rule that follows is that a service writes nothing to
  stdout, and that every library which logs is wired to the service's logger.
- **The RPC rule says which protocol, not just which library.** The server is
  one Connect handler serving all three protocols; a client in the cluster
  speaks gRPC over cleartext HTTP/2, and speaks Connect over HTTP/1.1 or
  gRPC-Web only where HTTP/2 trailers cannot survive the path. A schema with
  nothing configured to generate from it is a client somebody hand-wrote.
- **Two new rules in the service contract.** A rollout replaces instances
  without a gap — two instances, a disruption budget, no unavailable
  replicas, and one drain constant used by the code, the grace period and a
  pre-stop delay alike. And transport identity belongs to the platform: a
  service presents an identity it is given, reloads it, and checks its peers,
  while the probes listener is exempt and the chart's default is off.
- **Three decisions.** Telemetry is configured by OpenTelemetry's own
  environment, which is the one exception to "configuration is a file" and
  removes the `otel` fragment nothing ever read. There is no service mesh:
  identity is the account a workload runs as, attested by the runtime rather
  than asserted by the workload, and terminated in process. And the twelve
  factors are a map to read these contracts by rather than a label to claim,
  with the two deviations argued instead of footnoted.
- **`nats` takes a `tokenFile`, not a credentials file.** It is the
  workload's own account token, re-read on every reconnect so a rotation
  needs no restart, and the broker asks an authorisation service who the
  bearer is rather than trusting what the client claims.
- **`bucket` takes a `ca`**, because a store inside somebody's own network is
  the ordinary case and is not signed by a public root.
- **The example runs.** Two releases, because a migration hook cannot wait
  for a database its own release creates: one for the database and the
  stream, one for the application. Two database roles with two credentials,
  because the migration creates tables and the services must not be able
  to. And a smoke test that asks the only question rendering cannot: a
  redirect is served, an event crosses the broker, and a counter another
  service owns moves by exactly the number of requests made.
- **The cluster tier is now a pull-request gate**, which is what decision
  0005 said it would become once something consumed it. Five defects it
  caught while the example was built are listed there.
- **The `nats` fragment now describes a CONNECTION only**, and a new
  `nats-consumer` fragment describes what a consumer binds to. The first real
  consumer is what showed that a publisher carrying a `consumer` field it
  never reads is a field somebody will eventually set.
- **A third loader, in Python**, read against the SAME fixtures as the other
  two. That is the point rather than a detail: a contract with one
  implementation is a library, and a contract whose implementations are
  tested against different inputs is two contracts wearing one name — a key
  one loader refuses and another accepts is a configuration that passes a
  chart's test and crashes the service.
- **A Python transport helper**, and the difference it cannot hide. Python's
  `ssl` module has no verification callback, so a peer cannot be admitted or
  refused during the handshake the way the Go package does it: the chain is
  verified by the library and the ACCOUNT is checked immediately afterwards,
  by the caller. The failure that shape invites is invisible — a service
  that builds the context correctly and never makes that call verifies a
  certificate chain and admits anybody holding one, with every other test
  still passing. The test for it is a stranger holding a genuine certificate
  from the same authority, in the same trust domain, for an account nobody
  granted.
- **The example's fourth component is not written in Go**, and almost
  nothing changes. It consumes the request records the redirect service
  publishes and archives them as NDJSON in an object store, and its
  deployment is twenty lines that never mention the language: the same
  probes on the same port, the same drain, the same account, and its
  configuration file validated by the same chart test as the other three. A
  platform that had to know which language a workload was written in would
  be a platform every new language has to be added to.
- **The `bucket` fragment has a consumer**, so "a store is an endpoint, not
  a vendor" is exercised rather than stated: name, region, endpoint, path
  style, certificate authority, and credentials by NAME. The local cluster
  points it at its own object store and the component cannot tell.
- **A batch is named by its first stream sequence and nothing else.** A
  batch is acknowledged only after its object is written, so a failed write
  means the same records are redelivered — and a redelivery begins at the
  same sequence, so it overwrites its own partial attempt rather than
  leaving a second copy beside it. A failed write KEEPS the batch, because a
  consumer that acknowledged what it had not stored would lose it for good.
- **A runtime image with no build step, in a language that has no `ko`.**
  The dependency tree is resolved from the committed lock and installed
  OUTSIDE the image; the Dockerfile is a copy and an entry point. A
  multi-stage build is not the same thing — it still runs a package manager
  while the image is assembled, which is exactly what makes a
  cross-architecture build need emulation.
