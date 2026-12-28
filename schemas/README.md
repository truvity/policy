# Schemas

The shapes that mean the same thing in more than one service, so that every
tool which reads a configuration is not a special case.

| File | Shape |
|---|---|
| [service.json](service.json) | the envelope: listener, probes, logging, telemetry |
| [fragments/listen.json](fragments/listen.json) | a TCP listener |
| [fragments/probes.json](fragments/probes.json) | the health listener |
| [fragments/log.json](fragments/log.json) | one level for the whole service |
| [fragments/bucket.json](fragments/bucket.json) | an object store addressed by the S3 API |
| [fragments/postgres.json](fragments/postgres.json) | a PostgreSQL connection |
| [fragments/nats.json](fragments/nats.json) | a NATS connection |
| [fragments/nats-consumer.json](fragments/nats-consumer.json) | what a consumer binds to |
| [calls.json](calls.json) | the who-calls-whom catalog that renders as `tls.peers` (not a fragment: a platform file, read by [`transport/catalog`](../transport/catalog/)) |
| [fragments/platform.json](fragments/platform.json) | what the platform provides one component of a service chart (the `platform` block of its values; not part of a configuration file) |
| [fragments/network-policy.json](fragments/network-policy.json), [monitoring.json](fragments/monitoring.json), [alerts.json](fragments/alerts.json) | the library chart's optional blocks of a chart's values: `networkPolicy`, `monitoring`, `alerts` |
| [tenant.v1/](tenant.v1/) | a company's configuration bundle, one schema per section file (`manifest`, `projects`, `clients`, `access`, `alerts`, `status`, `ci`, `registry`, `github`) and the `defs` they share; the contract is `docs/contracts/tenant.md` |

**Telemetry is deliberately absent.** It is configured by OpenTelemetry's own
environment variables, in every language, which is the one exception to
"configuration is a file" — see
[decision 0006](../docs/decisions/0006-telemetry-is-the-sdk-environment.md).

## How a service uses them

A service ships its own schema, which references the envelope and adds its
own properties:

```json
{
  "$schema": "https://json-schema.org/draft/2020-12/schema",
  "$id": "https://example.com/schemas/shortener.json",
  "allOf": [{ "$ref": "https://github.com/truvity/policy/schemas/service.json" }],
  "type": "object",
  "unevaluatedProperties": false,
  "required": ["database"],
  "properties": {
    "database": { "$ref": "https://github.com/truvity/policy/schemas/fragments/postgres.json" }
  }
}
```

`unevaluatedProperties: false` rather than `additionalProperties: false`: the
latter does not see through `allOf`, so it would reject every property the
envelope contributes. This is the single most common way a strict schema with
a `$ref` in it goes wrong.

## The `$id`s are identifiers, not addresses

Nothing fetches them. The loader resolves every `$id` above from schemas
compiled into it, so validation needs no network, and a service pins the
shapes by pinning this repository's version.

## `format` is documentation, not validation

In draft 2020-12 `format` is an annotation unless a validator is told to
assert it, and no loader turns assertion on, whether the Go one here or the others in the
[url-shortener repository](https://github.com/truvity/url-shortener). A
`format` that bit in one runtime and not the other would mean a configuration
accepted by a chart's tests and refused by the service — the exact drift these
schemas exist to prevent.

So `format: uri` records what a value is for. Where a rule must actually bite,
the schema says `pattern`, as `postgres.url` and the listener addresses do.

## Rules

- Everything defined here is strict. A typo must fail.
- A fragment describes a *shape*, never a particular: a bucket's name is a
  value, its vendor is not a field.
- Secrets are named, never carried: a fragment holds the NAME of an
  environment variable, and the value never appears in a configuration file.
