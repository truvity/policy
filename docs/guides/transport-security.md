# Transport security

**The rule.** In-cluster traffic is mutually authenticated. A workload's
identity is **the account it runs as**, carried in a certificate the platform
mounts and rotates. A service presents it, reloads it, and admits peers by
identity rather than by address.
[service.md §10](../contracts/service.md) is normative;
[0007](../decisions/0007-no-mesh-identity-in-process.md) argues it and says
why there is no service mesh.

**Why not addresses.** A network policy answers "may this address reach that
one". An address resolves to whoever holds it today, and in a cluster that is
a moving target. An account is what authorisation, secrets and cloud roles
already key on, so identity here is the same notion as identity everywhere
else.

## Where to look

| Language | Package | Notes |
|---|---|---|
| Go | [`transport/`](../../transport/) | `Load`, then `Server()` and `Client()` give `*tls.Config` |
| TypeScript | follows | a secure context, replaced on rotation |
| Kotlin | follows, with the counter | the framework's SSL bundles, reload on update |
| Python | [`python/src/truvity_policy/transport.py`](https://github.com/truvity/url-shortener/blob/master/python/src/truvity_policy/transport.py) | `load`, then `client_context()` / `server_context()`. The account check is **`verify_peer` after the handshake**, because `ssl` has no verification callback |

The configuration is the [`tls`](../../schemas/fragments/tls.json) fragment.

Who may call whom, across releases, is kept in one catalog
([`calls.json`](../../schemas/calls.json)), read by
[`transport/catalog`](../../transport/catalog/): it validates the grants,
checks them against the platform's projects and renders each release's
`tls.peers`. A release's own internal calls are granted by its chart, not here.

A grant may also say how a caller that presents a **workload token** instead
of a certificate is recognised: optional `name` on the peer, and `issuer` with
`subject` (they come together: the pair is the token identity). The audience is
not the caller's but the callee's, so it is stated once on the environment of
the service, `audience: {eks: ..., azure: ...}`: a callee has one audience for
each cloud, and a token has exactly one. By convention the EKS value is
`<service>.<namespace>.svc`; the Azure value is the callee's Entra application
client id, which differs per environment. The peers are read through
`WorkloadTokenPeers` and the audience through `AudienceFor`; `TLSPeers` and the
grant itself ignore them, and a catalog without them is valid as it always was.

A grant is admitted by workload token only when its peer opts in: it states
`name`, or the `issuer` and `subject` pair, or it is token-only. A peer that
states none of these is certificate-only. It stays in `tls.peers`, and
`WorkloadTokenPeers` leaves it out. Adding `name` to a row is how that row
starts to admit its caller by workload token too, so a grant can be moved over
one row at a time.

For a project peer that states `name` but not the pair, the consumer derives the
issuer as the EKS issuer of the cluster the callee runs on in that environment,
and the subject as `system:serviceaccount:<ns>:<sa>`. A peer on another cluster
(cross_cluster) MUST state `issuer` and `subject` explicitly.

The audience also takes an `aws` key, for callers that use AWS outbound identity
federation (`sts:GetWebIdentityToken`). When `aws` is absent, a consumer may
fall back to `eks`.

**A token-only peer** is a caller with no Kubernetes identity: an AWS role
(the subject is the role ARN), or an Azure Container Apps managed identity (the
subject is its object id). It states exactly `name`, `issuer`, `subject` and
`why`, all four required, and no `project`, `platform`, `namespace` or
`serviceAccount`. It is not a certificate identity, so it never reaches
`tls.peers`: `TLSPeers` skips it, `Peer.Resolve` gives nothing for it, and the
estate checks have no project to look up for it. `WorkloadTokenPeers` returns
it with an empty namespace and account.

**A row admitted by token alone.** The estate check (`ValidateEstate`) refuses
a row for a project that mints no certificate identity in that environment:
its `tls.peers` never renders, so the grant reads as one nobody can act on.
The exception is a row that is admitted by workload token alone. It grants at
least one peer, every peer states a token identity (`name`, or `issuer` with
`subject`, or is token-only), and it is not `strict`, because strict is a
certificate handshake. Such a row is accepted, and a consumer that admits by
token reads its callers through `WorkloadTokenPeers`. A project peer whose own
project mints no certificate identity is accepted on the same terms: when it
states a token identity it presents a token, not a certificate. A row or peer
that meets neither condition is still refused, with the same message as
before. The catalog does not require such a row to state `audience`, but a
consumer that admits by token checks the audience and refuses to start
without one, so state the callee's `audience` on the row (`eks` for a callee
on EKS) or the consumer's render or start fails later. The token fields are
still checked when the catalog is parsed, so a malformed identity is refused
there, before the estate check is reached.

## The two forms of a SPIFFE ID

A peer's identity is read in either form: `spiffe://<trust domain>/ns/<namespace>/sa/<account>`,
or the same with the cluster it runs in,
`spiffe://<trust domain>/k8s/<cluster>/ns/<namespace>/sa/<account>`
(`transport.ParseSpiffeID`). Both name the same account, and an allow-list
admits by that account: the cluster is read and not compared. Anything else
(another segment name, a missing or extra part, an empty name) is refused.

`transport.SpiffeID` still emits the first form, and `transport.SpiffeIDK8s`
the second. A platform changes what it issues only after every consumer reads
both, so the reader comes first and the emitter later.

## What the platform must attest

**A certificate whose identity the workload asserts is worth nothing.** If a
pod can ask for a certificate naming a neighbour's account, the scheme is
decoration.

What makes it sound is that the *runtime* attests the identity: the node's
agent hands the requesting component the pod's **own** account token, the
request is made as that account, and an approver refuses any request whose
identity is not the one the requester holds. The workload is never asked what
it is. [platform.md §8](../contracts/platform.md) lists what a platform must
provide before any of this can be turned on.

## The identity is not a name

A platform's workload certificate carries an **identity** and usually no host
name at all. So service-to-service verification asks "is the thing answering
the account I was told to trust", and does not ask "did I reach the address I
meant to". The second is the weaker question: an address resolves to whoever
holds it today, and the first makes it redundant.

This has a consequence that looks alarming in code and is not. The standard
library insists on checking the name, so a client that verifies by identity
has to turn the library's verification **off** and do both halves by hand:
build the chain against the trust bundle, then read the identity out of the
leaf. Skipping either half would be the mistake the flag's name warns about;
skipping the name is the point.

The leaf is also held to the shape the SPIFFE X509-SVID specification gives
it, in every implementation and on both sides of a connection. It is **not a
certificate authority** (`CA` is false, and it may not sign certificates or
revocation lists): a workload certificate that could would let any admitted
peer mint further identities. And it carries **exactly one URI name**, of any
scheme: with two, which one is the identity would be a guess, and a guess is
a grant. A certificate that fails either is refused whole, before its account
is considered.

See `Client` in [`transport/`](../../transport/), where the comment says
exactly this next to the flag, because the next reader's first instinct will
be to delete it.

## The three modes

| Mode | Serves |
|---|---|
| `off` | cleartext only |
| `permissive` | both, on **two ports** |
| `strict` | the authenticated port only |

`permissive` is two ports because one listener cannot be both in every
runtime. An edge then migrates in three commits with no coordinated window:
the server adds its authenticated port, its clients move to it, the server
drops the cleartext one.

**A mode is per serving component, not per release.** The example chart takes
`tls.mode` as the default and `tls.components.<name>.mode` as an override for
the two components that serve (`urls`, `redirect`). It exists because the two
have different edges: a component that a gateway fronts terminates nothing
itself and forwards cleartext, so it may be `permissive` but never `strict`,
while a component only other workloads call in-cluster (the URL service here)
can be `strict` at once. The chart refuses the impossible combination
rather than rendering it. A component that only calls out has no mode of its
own: it presents an identity whenever what it calls authenticates.

**The chart's default is `off`, and stays that way.** A chart is installable
by someone whose platform provides none of this, and a default that assumes a
platform produces a pod waiting forever for a volume nobody serves. Turning
it on is a decision a platform makes for every service at once.

## Two exemptions, and they are narrow

**The probes listener.** Whatever probes it presents no identity, so a probe
port demanding one fails closed on every node. This is why
[service.md §3](../contracts/service.md) puts probes on a listener of their
own: the exemption is a port, not a path, and a port is easy to reason about.

**A database that already does this.** Where a database authenticates its
clients with certificates its own operator issues and maps to roles by a
different field, that is working mutual TLS. Replacing it with this scheme
buys nothing.

A third-party server that cannot do any of it takes a terminating proxy in
its pod, or a written exception naming the reason. Both are decisions, and
both are recorded where the conformance guide says exceptions go.

## Traps

**A certificate read once authenticates fine until it rotates.** These live
about an hour. A process that cached the first one works through a whole
afternoon of testing and fails everywhere at once, with an expiry error and
nothing pointing at the line that read it. Re-read when the file changes.

**A rotation is not atomic across two files.** A read that catches it
half-done must keep serving the previous certificate, which is still valid,
rather than refusing every connection for the moment it takes to finish.

**The group owns the mount, and forgetting it costs an afternoon.** A driver
writes what it mounts owned by root; a process running as anyone else cannot
read its own certificate. The symptom is a permission error on a certificate
authority file, or a complaint that a certificate is malformed — neither of
which mentions identity, and both of which appear only once the transport is
turned on. Set the pod's group to the user the image runs as.

**Refuse loudly on the server, quietly to the caller.** The caller is told
that it was refused and nothing more; telling it *which* rule rejected it
describes the allow-list to whoever is probing. The reason belongs in the
server's log, where an operator reads it — and a test should assert both
halves, or a service refusing everyone for an unrelated reason looks correct.

**An empty allow-list must admit nobody.** It is the right default for a
service nobody has been granted, and it is the one default that has to fail
closed.

**Prove the refusal, never the issuance.** The dangerous failure is a
platform where identities are issued correctly *and anyone can ask for
anyone's*. Certificate tooling commonly ships a component that approves every
request for an authority it knows; leave it beside an attesting approver and
it answers first. Everything works, and the identity means nothing.

This was measured rather than imagined. In the local cluster, before the
blanket approver was turned off, an account called `alice` submitted a
request naming another account's identity by hand and was issued a certificate for it,
with no error anywhere. With it off, the same request sits inert and no
certificate is produced. The box asserts the approver is off, because the
difference between the two is invisible from every other angle.

**The workload's own account needs permission to ask.** The request is made
*as* the workload's account — that is the attestation — so that account needs
whatever in-cluster permission creating the request requires. A pod that
cannot ask simply never starts, with the reason in an event nobody is
watching.

**Trust domain before account.** Two clusters can each have a `shop`
namespace and an `api` account. The account alone is not the identity; the
trust domain is what makes it one.
