# Guides

Not normative. The contracts say what must be true; these say how, and point
at the file in the worked example where it is done.

The worked example is the [url-shortener repository](https://github.com/truvity/url-shortener), which moved out of
this one on 2026-10-22 ([0014](../decisions/0014-the-worked-example-lives-in-its-own-repository.md)).
Where a guide names a file, a `just` recipe or `.goreleaser.yaml` of the
example, it means that repository's; the links are absolute for that reason.

Each guide has the same shape: the rule in a paragraph, why it is that way in
another, a table of where to look per language, and the traps — the failures
that look like something else.

## By aspect

| Guide | Covers |
|---|---|
| [configuration.md](configuration.md) | one file, one schema, secrets by name |
| [charts.md](charts.md) | writing a service chart: `platform` and `config`, the library chart, the composed schema |
| [pkl-shadow.md](pkl-shadow.md) | the url-shortener's contracts written in Pkl and generated beside the hand-written ones: the shadow phase of 0010, and how to read its report |
| [rpc.md](rpc.md) | which boundary is an RPC, one handler for three protocols |
| [object-storage.md](object-storage.md) | a store as an endpoint, and naming an object so a retry is safe |
| [identity-and-secrets.md](identity-and-secrets.md) | the account a workload runs as, and how a secret reaches it |
| [events.md](events.md) | publishing and consuming, and how a client authenticates |
| [probes-and-rollout.md](probes-and-rollout.md) | the two endpoints, and replacing an instance without a gap |
| [logging-and-telemetry.md](logging-and-telemetry.md) | one stream, one level, where traces go, and how they stay whole |
| [exposure.md](exposure.md) | the route, its parent, and why its rules are named |
| [releases-and-images.md](releases-and-images.md) | one tag, every platform, no build step in the image |
| [source-maps.md](source-maps.md) | keeping a page's source maps out of the image, and pushing them with the release |
| [testing.md](testing.md) | what the gate proves, and what only a cluster can |
| [ui.md](ui.md) | the token table and a neutral theme, the page frame, the states of a view, words |
| [transport-security.md](transport-security.md) | mutual TLS, whose identity, and the three modes |
| [mtls-workload-prerequisites.md](mtls-workload-prerequisites.md) | what a workload needs per mTLS level (off, identity, enforced), and how to verify each |
| [twelve-factor.md](twelve-factor.md) | the factors mapped, and the two deviations argued |
| [conformance.md](conformance.md) | the checklist, and what CI checks for you |
| [private-consumer.md](private-consumer.md) | what a private repository keeps, what it replaces, and the order to migrate an existing service |

## Arriving with their components

The example is built one component per language, and a guide lands when the
component that proves it does. Writing one earlier would mean describing code
nobody has run.

| Guide | Arrives with |
|---|---|
| keys and signing | the first component that signs something |
| migrating from a framework | written from the change that removes one |

## The languages

| Language | Canon | In the example |
|---|---|---|
| Go | [canon/go.md](../canon/go.md) | the [loader](../../config/), the migration, the URL service and the redirect service |
| TypeScript | [canon/node.md](../canon/node.md) | the [loader](https://github.com/truvity/url-shortener/tree/master/ts) and the [front end](https://github.com/truvity/url-shortener/tree/master/web) |
| Kotlin | [canon/kotlin.md](../canon/kotlin.md) | the [loader](https://github.com/truvity/url-shortener/tree/master/kotlin) and the [counter](https://github.com/truvity/url-shortener/tree/master/stat) |
| Python | [canon/python.md](../canon/python.md) | the [loader](https://github.com/truvity/url-shortener/tree/master/python) and the [archiver](https://github.com/truvity/url-shortener/tree/master/log) |
