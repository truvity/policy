# policy

The engineering contracts a service is held to: how it is configured, how it
starts and stops, how it is built and released — and one worked example that
runs them, in its own repository ([truvity/url-shortener](https://github.com/truvity/url-shortener)).

A contract here is short, normative and testable. The reasoning lives beside
it as a decision record, the allowed libraries as a canon, and the whole
thing is proven by an example service, kept in its own repository, rather
than by assertion.

## What ships

| Artifact | Where | Published as |
|---|---|---|
| the contracts, canons, guides, decisions and [glossary](docs/glossary.md) | [`docs/`](docs/README.md) | the tagged source |
| configuration schemas (JSON Schema) | [`schemas/`](schemas/README.md) | the tagged source, and inside every loader |
| the Go configuration loader, conformance helpers and chart schema composer | `config/`, `conformance/`, `chartschema/` | Go module `github.com/truvity/policy` |
| the Go packages for telemetry start-up, transport security, the mutual-TLS who-calls-whom catalog and a company's configuration bundle | `telemetry/`, `transport/`, `transport/catalog/`, `tenant/` | Go module `github.com/truvity/policy` |
| the bundle checker command | `cmd/tenant-validate` | `go run github.com/truvity/policy/cmd/tenant-validate@<version>` |
| the TypeScript, Python and Kotlin loaders | [`ts/`](https://github.com/truvity/url-shortener/tree/master/ts), [`python/`](https://github.com/truvity/url-shortener/tree/master/python), [`kotlin/`](https://github.com/truvity/url-shortener/tree/master/kotlin) in the url-shortener repository | moved there on 2026-10-22; this repository no longer publishes `@truvity/policy` or the wheel (versions up to v1.54.2 stay where they were published) |
| the shared lint configuration | [`lint/`](lint/README.md) | the tagged source, copied into a repository |
| the local cluster the example is tested on | [`hack/kind/`](hack/kind/README.md) | the tagged source, fetched at a pinned tag |
| the library chart service charts render with | [`charts/service-lib`](charts/service-lib/Chart.yaml) | chart `service-lib` under `oci://ghcr.io/truvity/charts`; embedded for tests by the Go package `charts/` |
| the worked example, a URL shortener | [truvity/url-shortener](https://github.com/truvity/url-shortener/blob/master/README.md) | moved there on 2026-10-22: charts `url-shortener` and `url-shortener-infra` under `oci://ghcr.io/truvity/charts`, released from that repository's own tags (up to v1.54.2 they were released from here, images under `ghcr.io/truvity/policy/url-shortener/`) |

One tag stamps the documents, the schemas, the Go module and the library
chart: `vX.Y.Z` releases them together. A consumer pins one version of them.
The worked example has its own tags.

## Who it is for

A team running services on Kubernetes that wants the same shape in every
repository and every language, without a framework in the way. The contracts
bind at the process boundary — a configuration file, a set of probe
endpoints, a log format, a signal — so a Go service, a Node service and a JVM
service satisfy them the same way and share no code.

The [component contract](docs/contracts/component.md) extends the same idea
to the repositories that ship mechanism rather than services — charts,
images, Go libraries, CLIs, actions — so that every public repository an
estate consumes looks the same from the outside.

It deliberately does not ship a framework, a dependency-injection container,
a code generator or a base image. The example is the reference
implementation; there is nothing to import in order to conform.

This repository is itself public, for the reasons in
[0004](docs/decisions/0004-policy-is-public.md); a private repository
consumes the same contracts and the same libraries, with a different gate
and a different release destination — see
[docs/guides/private-consumer.md](docs/guides/private-consumer.md).

## The model

Three things, in order of how much they bind:

- **Contracts** (`docs/contracts/`) are normative. Each one is short enough
  to read in a sitting, carries a version, and has a conformance section
  saying how it is checked mechanically.
- **Canons** (`docs/canon/`) are the allowed lists: which libraries, which
  toolchain versions, which build tools, and the scope they apply to.
- **Guides** (`docs/guides/`) are how to satisfy the contracts, walking the
  example.

Decisions (`docs/decisions/`) record why a contract reads the way it does.
They are never edited after acceptance; they are superseded by a later one
that links back. [The glossary](docs/glossary.md) pins down the words the
documents use narrowly — estate, platform, ring, tier, lane.

## Install and a worked example

Pin one version of this repository; the documents, the schemas, the Go module
and the library chart carry the same one. The
[releases page](https://github.com/truvity/policy/releases) lists every one.
The example's charts are versioned by the
[url-shortener releases](https://github.com/truvity/url-shortener/releases).

```sh
go get github.com/truvity/policy@v1.61.2
```

The TypeScript, Python and Kotlin loaders are not installed from here any
more: they moved to the [url-shortener repository](https://github.com/truvity/url-shortener) together with the
example that consumes them.

A Go service loads its configuration in three lines, and a misconfiguration is
refused before anything is constructed:

```go
var cfg Config
if err := config.Load(path, schemaBytes, &cfg); err != nil {
    return err // names the file and every failing key
}
```

The [worked example](https://github.com/truvity/url-shortener) runs every contract end to end, and its application
chart renders from its release with only the names it refuses to guess —
the database's host, the root its certificate chains to and the two Secrets
holding its credentials, the broker, the bucket:

```yaml
# values.yaml
database:
  host: pg
  tls:
    rootCA:
      configMapName: pg-root-ca
  migration:
    passwordSecret: owner
  app:
    passwordSecret: app
events:
  url: nats://nats:4222
archive:
  bucket:
    name: archive
```

```sh
helm template example oci://ghcr.io/truvity/charts/url-shortener --version 1.68.3 -f values.yaml
```

What provides those names is the infrastructure chart's job, installed per
install beside it ([platform.md §11](docs/contracts/platform.md));
[the example's README](https://github.com/truvity/url-shortener/blob/master/README.md) walks what each
component proves.

## Platform part and company part

**Platform part.** None is applied from this repository: it installs nothing
on a cluster. The `tenant` package of the Go module and the `tenant-validate`
command check a company's configuration bundle, and no platform component
reads one yet ([tenant.md](docs/contracts/tenant.md)).

**Company part.** A company's services follow the contracts here, and their
charts render the library chart `service-lib`
([the chart guide](docs/guides/charts.md)). The company writes nothing into
its box for this repository. The tenant bundle contract is released and no
company publishes a bundle yet.

## Consumers

The repositories that consume a release, and through which surface. No
versions: each consumer's own pin is the record of that.

| Consumer | Surface |
|---|---|
| `truvity/ci-actions` | the `cluster` action fetches `hack/kind/` at a pinned release tag |
| 14 repositories | copy [`lint/golangci-depguard.yaml`](lint/golangci-depguard.yaml) into their `.golangci.yaml` |
| the maintainers' platform repository | requires the Go module, and deploys the url-shortener example's charts (released from the url-shortener repository) |
| every public component repository | is held to [the component contract](docs/contracts/component.md) |

## Neighbours

- **[ci-workflows](https://github.com/truvity/ci-workflows)** runs this
  repository's gate (`check.yaml`), its release (`release-public.yaml`) and
  the cluster lane of any repository that calls it (`integration.yaml`, whose
  kind tier stands up `hack/kind/` at the `policy-version` it is given).
- **[ci-actions](https://github.com/truvity/ci-actions)** holds the `cluster`
  action that fetches `hack/kind/` from a policy release; the box is defined
  here and nowhere else.
- **[ocictl](https://github.com/truvity/ocictl)** provides `helmctl`, which
  bakes image digests into the url-shortener example's charts at its release.
- Every other public component repository is held to the contracts here;
  [component.md](docs/contracts/component.md#applies-to) lists them.

## Documentation

[`docs/`](docs/README.md) is the index, by audience: authoring a service,
authoring a component, reviewing one, operating one.
[`docs/landscape.md`](docs/landscape.md) is the other direction: one page
naming every public repository the contracts below apply to today, and how
they fit together. [`docs/delegation-model.md`](docs/delegation-model.md) is
the short page on who runs what when a company shares a platform, and
[`docs/working-agreement.md`](docs/working-agreement.md) is how people and
agents work on one. The contracts:

- [repository](docs/contracts/repository.md) — layout, toolchain, the gate
- [service](docs/contracts/service.md) — the process boundary
- [config](docs/contracts/config.md) — one typed configuration per binary
- [platform](docs/contracts/platform.md) — what a service asks of what runs it
- [delivery interface](docs/contracts/delivery-interface.md) — the one number a
  chart declares so a platform hands it only what it can take
- [tenant bundle](docs/contracts/tenant.md) — what a company hands a shared
  platform as its configuration, and what the platform checks before it
  accepts it
- [box](docs/contracts/box.md) — proposed: what a shared platform publishes
  about a company's box, and where the company writes inside it
- [release](docs/contracts/release.md) — one tag, what a version means
- [component](docs/contracts/component.md) — the rules C1–C18 for every
  public repository that ships charts, images, libraries, CLIs or actions
- [UI](docs/contracts/ui.md) — what a web application's pages do, in design
  tokens, layout and behaviour; binding only on a repository that adopts it

## The rule that makes this repository public

Mechanism only. Nothing here names an organisation, an account, a cluster, a
hostname, an environment, a team, a person, an internal repository or a
ticket. Every such thing is an input with a neutral default, supplied by the
consuming estate from its own private repository. `hack/leak-canary.sh`
enforces the mechanical part of that rule on every commit and in CI; the rest
is a review rule.

The one exception is [Consumers](#consumers): it names a consuming
repository and the surface it uses, and never a version, an environment or
a cluster ([component.md C8](docs/contracts/component.md)).

## Status

Used in production by its maintainers. Released from `v0.1.0`; tags follow
semver from `v1.25.0` ([release.md §2](docs/contracts/release.md)). Each
contract states its own version and effective date at its head; the
[box contract](docs/contracts/box.md) is a proposal.

In progress: the url-shortener's data contracts are also written in Pkl and
generated beside the hand-written schemas, which stay authoritative
([guides/pkl-shadow.md](docs/guides/pkl-shadow.md): the shadow phase of
[decision 0010](docs/decisions/0010-data-contracts-are-written-in-pkl.md)),
in the url-shortener repository.

What is not done: two guides — keys and signing, and migrating off a framework — arrive
with the component that proves them
([guides/README.md](docs/guides/README.md)).

## Development

```sh
devbox shell   # or direnv, which does it on cd
just check     # the gate: exactly what CI runs
just example-canary   # build and test the url-shortener example against this checkout
```

`just check` needs no credentials, no container runtime and no cluster.
The cluster tier needs a container runtime, stands up a local cluster
([`hack/kind/`](hack/kind/README.md)); the example installs onto it from the
same artifacts a release publishes, from its own repository:

```sh
just cluster          # the box: about a minute from nothing
just cluster-verify   # ask each server a real question
just cluster-down     # remove it
```

[AGENTS.md](AGENTS.md) is the entry point for anyone — or anything —
arriving without context: what to read first, what the gate checks that
surprises people, and the separate set of rules for bringing another
repository to this shape.

## Releasing

A first release is a tag pushed by a person after the CHANGELOG heading for
that version has merged. A minor or major is a person's `chore: release
vX.Y.Z` pull request: it writes `## vX.Y.Z — <date>` at the top of the
CHANGELOG, and the bot tags that merge at once
([release.md §4](docs/contracts/release.md)). Automatic patch releases are
cut by a bot and need no CHANGELOG heading: their notes are the GitHub
release's, and the next release heading covers them.

## Licence

MIT. See [LICENSE](LICENSE).
