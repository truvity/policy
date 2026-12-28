# Writing a service chart

**The rule.** A service chart's values are two blocks: `config`, which is the
service's own configuration schema and is rendered into its file verbatim, and
`platform`, which is everything the platform provides. The Deployment, the
ServiceAccount, the Service and the ConfigMap come from the library chart,
`service-lib`; the chart's `values.schema.json` is composed from the two schemas
rather than written.
[contracts/component.md](../contracts/component.md) C15 to C17 are normative;
[0009](../decisions/0009-charts-pass-config-through-and-share-a-library.md)
argues it.

**Why.** A template that writes the configuration file is a second schema, and
a port written beside the file is a second number for one fact. Passing `config`
through and deriving the ports from it removes the places a chart can disagree
with its binary.

## The smallest chart

[`charts/testdata/service-example`](https://github.com/truvity/url-shortener/tree/master/charts/testdata/service-example)
is a whole service chart. Its template is one `include`:

```yaml
{{ include "service-lib.component" (dict "context" $ "name" "echo" "platform" .Values.platform "config" .Values.config) }}
```

and its values are the two blocks (plus the `images` map a release stamps):

```yaml
platform:
  replicas: 2
config:               # exactly echo.schema.json
  listen: {address: ":8080"}
  probes: {address: ":7070"}
  log: {level: info}
  drain: {seconds: 20}
  greeting: hello
```

That renders a ConfigMap holding `config` as it came, a ServiceAccount named
`<release>-echo`, a Deployment, and a Service on port 8080. Nothing in the chart
says 8080 or 7070 except the file.

## What the library derives, so you do not write it

| From | It renders |
|---|---|
| `config.listen.address` | the container's `http` port and the Service's |
| `config.probes.address` | the `probes` port, which the liveness, readiness and (optional) startup probes name, never a number; it is not in the Service |
| `config.tls.mode` | `permissive`: an `https` port from `config.tls.address`, in the container and the Service; `strict`: one listener, nothing added. Either mounts the identity |
| `config.tls.certFile` and the other two | checked to be under `platform.tls.mountPath`, and refused if not |
| `config.drain.seconds` | the grace period: that, plus `platform.drain.preStopSeconds`, plus a margin |
| the file itself | the `checksum/config` annotation, so a changed file restarts the pods |
| `platform.secretFiles` | one file per declared secret name, from a Secret and key, in one projected volume mounted at `config.secrets.root` (mode 0440); the configuration must say `secrets: {source: file, root: ...}`. A secret is never an environment variable |
| `platform.telemetry` | OpenTelemetry's own variables, and no endpoint means do not export |
| nothing | a read-only root file system for the process and its steps, and no token for the cluster's API in the pod; `platform.podSecurity.readOnlyRootFilesystem: false` and `platform.serviceAccount.automountToken: true` are the exceptions, each for a component that needs it |

A component with no `config.probes` is refused, and so is a Service for one
with no `config.listen`. The full list of what `platform` takes, with what each
defaults to, is its schema,
[`schemas/fragments/platform.json`](../../schemas/fragments/platform.json).

## The schema is composed

Commit a `values.schema.src.json` that says what the blocks are:

```json
{
  "type": "object",
  "additionalProperties": false,
  "required": ["config", "images"],
  "properties": {
    "service-lib": { "type": "object", "additionalProperties": false,
                     "properties": { "global": { "type": "object" } } },
    "platform": { "$ref": "https://github.com/truvity/policy/schemas/fragments/platform.json" },
    "config": { "$ref": "echo.schema.json" },
    "images": { "...": "one entry per component, as the release stamps them" }
  }
}
```

then run `just chart-schemas`, which writes `values.schema.json` beside it by
bundling every `$ref` under `$defs`, keyed by its own `$id`, so that Helm
validates offline and the `config` it checks is the very schema the binary
loads. Commit both files. Two things to know:

- Helm puts a key named for every sub-chart into the values it validates, so a
  chart that depends on the library allows an empty `service-lib`, as above.
- The source is not part of the chart: list it in `.helmignore`.

## The library is a dependency

The library lives at the repository root, [`charts/service-lib`](../../charts/service-lib).
A chart declares it by path and commits the lock:

```yaml
dependencies:
  - name: service-lib
    version: 0.0.0
    repository: file://../../../../charts/service-lib   # relative to the chart
```

`just chart-locks` runs `helm dependency update` for the charts that have one
and writes `Chart.lock`; commit it. What the lock resolves to, `charts/*.tgz`
inside the chart, is ignored by git. Nothing else is needed to publish:
`helmctl package` runs `helm dependency build` in the source chart when the
dependency is missing, from the committed lock, and refuses a stale one, so the
published chart carries the library. `just chart-deps` does the same locally
and fails on a stale lock (it is part of `drift`).

Tests render the chart where the repository does: they lay the chart and the
library out at their real relative paths and run `helm dependency build`
(see `chartDir` in the example's `chart_test.go`).

Release the library beside the charts that use it by listing it in the release
workflow's `charts` as a path from the repository root, `charts/service-lib`
(a plain entry is a name under `chart-root`); it is a `type: library` chart with
a `values.yaml` of `{}`, which the release tool needs in order to bake in a
manifest.

## The tests a chart owes

Call these from the chart's own tests, on a default render and one that sets
every value ([`conformance`](../../conformance/chart.go)):

| Helper | Fails when |
|---|---|
| `ConfigMapEqualsConfig` | the file in the ConfigMap is not `.Values.config`, parsed |
| `ChecksumFollowsConfig` | the pods would not restart when the file changes |
| `PortsEqualConfig` | a container or Service port is not what `config` binds, or a probe is not on the probes port |
| `EnvIsDeclared` | an environment variable is neither telemetry nor one the chart allows, or is read from a Secret |
| `SecretsAreFiles` | the secrets volume is not projected with mode 0440 and mounted read-only |
| `NoEnvSecretFields` | a configuration document has a key ending `Env` |
| `ChartSchemaIsComposed` | the committed schema is not what its source composes to |
| `ValidDocument` | the rendered file is refused by the service's own schema |

[`library_test.go`](https://github.com/truvity/url-shortener/blob/master/charts/library_test.go) does
all of them on the example, and also holds the refusals (an identity file
outside its mount, a secret with no key, the `default` account).

## One image, several processes

Some programs ship one image that runs as more than one process: a web server
and its background workers, a scheduler beside them. Each process is its own
component, with its own Deployment, file, account and probes, and names the
process it runs in `platform.command`:

```yaml
platform:
  command: [app, worker, --queue, io]
  config: {pathEnv: APP_CONFIG}
```

The command replaces the image's entry point; nothing else changes. The file
still reaches the process as `platform.config` says: in `pathEnv`, or as the
`pathFlag` argument after the command. A component whose image's entry point
is the process leaves `command` out. Each process still owes its own probes
listener (`config.probes`), workers included: a process nobody can ask whether
it is alive cannot be rolled out safely.

## Steps before the process

A process may need a file in the pod that the image cannot carry: generated
assets written where the root file system is read-only, for instance.
`platform.prepare` lists the steps that produce it, in order:

```yaml
platform:
  prepare:
    - {name: assets, command: [app, build-assets, --into, /var/www/assets]}
  volumes: [{name: assets, emptyDir: {}}]
  volumeMounts: [{name: assets, mountPath: /var/www/assets}]
```

Each step runs to completion before the process starts, in the component's
image, with its file, environment, secrets, mounts, resources and security
context, so a step sees exactly what the process will. A step gets no
argument: the file's path is in `pathEnv` when the component sets it, else at
its mount. A name another container of the pod has is refused.

A step is **not** for waiting on a dependency (readiness answers that, and a
pod that cannot start until a database answers is an outage that spreads), nor
for checking the pod's identity: a restart in the same pod never goes back
through admission ([0013](../decisions/0013-pods-are-admitted-with-their-identity.md)).
Work that can happen when the image is built belongs in the build.

## Optional blocks: network policy, scrape object, alert rules, image

`service-lib.component` renders none of these. A chart that wants one includes
it beside the component, with the component spec plus the block it reads, taken
from the chart's own values:

```yaml
{{- with include "service-lib.networkPolicy" (dict "context" $ "name" "web" "networkPolicy" .Values.networkPolicy) }}
---
{{ . }}
{{- end }}
```

`service-lib.monitoring` takes `"monitoring"` the same way, and
`service-lib.alerts` takes `"alerts"` and `"groups"`, the rule groups the chart
builds itself. Each renders nothing unless its block says `enabled: true`. A
chart whose objects or pods are named differently adds `objectName` (default
`<release>-<component>`) and `selector` (a map of labels, default the
component's) to the spec. Each block takes `labels` and `annotations`. A
chart's own schema can `$ref` the shapes:
[network-policy](../../schemas/fragments/network-policy.json),
[monitoring](../../schemas/fragments/monitoring.json) and
[alerts](../../schemas/fragments/alerts.json).

### `networkPolicy`

```yaml
networkPolicy:
  enabled: false
  apiServer:            # carry it when the component talks to the API
    cidrs: []
    port: 443
    ciliumEntity: false
  dns:                  # carry it when the chart names the resolver
    to: []              # NetworkPolicyPeer entries
  extraIngress: []      # NetworkPolicyIngressRule entries, verbatim
  extraEgress: []       # NetworkPolicyEgressRule entries, verbatim
```

A direction is restricted only when there is a rule for it: ingress by
`extraIngress`, egress by `apiServer`, `dns` or `extraEgress`. So the first
egress rule closes all other egress, DNS included. An enabled block with no
rule, and an `apiServer` or `dns` that is carried but names nothing, are
refused. A chart that does not need one of the two leaves the key out of its
values.

`apiServer.port` is the port the API server itself listens on wherever the
network implementation judges egress after Service translation, which on many
clusters is not 443.

On Cilium an `ipBlock` does not by default match the API server or the nodes.
`apiServer.ciliumEntity: true` renders, beside the NetworkPolicy, a
CiliumNetworkPolicy that admits `toEntities: [kube-apiserver]` on
`apiServer.port`; `cidrs` may then be empty. **This object has only been
rendered, not run on a cluster.**

### `monitoring` and `alerts`

```yaml
monitoring:
  enabled: false
  kind: PodMonitor      # or ServiceMonitor
  labels: {}
  port: probes          # the NAME of the port to scrape
  path: /metrics
  interval: ""
alerts:
  enabled: false
  kind: PrometheusRule  # or VMRule
  labels: {}
```

Scrape objects are the Prometheus Operator's kinds, which the VictoriaMetrics
operator converts. The library's Service has no probes port and no component
label, so its components are scraped with a PodMonitor unless the chart has a
Service of its own for the metrics; a ServiceMonitor's default selector is the
chart's name and the release.

### `image`

A chart whose values have their own `image.{repository,tag,digest}` block, not
`platform.image`, gets the same reference rule (a digest when set, else the
tag, else the appVersion) from:

```yaml
image: {{ include "service-lib.image" (dict "context" $ "name" "web" "image" .Values.image) | quote }}
```

## A product chart is the one exception

url-shortener is five components wired to each other, and what they must agree
on is derived from the release: the stream and subject names from the namespace
and the install name, each caller's account from the release name, the address
of `urls` from its transport mode. A literal in a values file cannot be computed
from the release it is installed into, so the chart builds each component's
`platform` and `config` from product-level values, in
[`templates/_components.tpl`](https://github.com/truvity/url-shortener/blob/master/charts/url-shortener/templates/_components.tpl)
and nowhere else, and hands the library the two dicts. The library does not
know the difference: it renders the `config` it was given verbatim and derives
the ports, the probes, the mounts and the checksum from it, and the same
helpers check them.

If your chart has one service, none of that applies: hand the library
`.Values.platform` and `.Values.config`.

## Traps

**A process writes to a volume, not beside itself.** The root file system is
read-only, so `/tmp`, a cache or generated assets need a volume the chart names
(`platform.volumes` and `platform.volumeMounts`, an `emptyDir` with a
`sizeLimit`). A process that fails at start with "read-only file system" is
missing one, not asking for `readOnlyRootFilesystem: false`.

**Do not give `config` a default in a template.** A `default` in a template is a
value nobody chose and no schema describes; put it in `values.yaml`, where the
schema and a reviewer both see it.

**`platform.env` is not for configuration.** It exists for the environment a
platform *client library* reads (a database client's connection variables). A
service takes no other structural input than its file
([0002](../decisions/0002-config-file-plus-env.md)); a variable that carries a
service setting is a second way to configure it, and `EnvIsDeclared` is how a
test notices.

**Zero is a value.** A pre-stop delay of `0`, no replicas and a surge of `0` are
each legitimate and each easy to turn into a default with Sprig's `default`.
The library checks for the key; a chart that does its own defaulting should too.

**A passing render is not the published chart.** The published chart is the
packaged one, with the library inside it and the images stamped; render that,
with nothing else supplied, before calling a release done
([release.md §7](../contracts/release.md)).

0010 ends the exception, and its first phase has begun: the product chart's
values, with the other charts', are also written in Pkl and generated beside
this chart's hand-written schema, which stays authoritative until the switch
([pkl-shadow.md](pkl-shadow.md)).
