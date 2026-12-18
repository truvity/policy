// Package catalog is the who-calls-whom catalog for workload mutual TLS: for
// each callee (a component of a project's chart that exposes
// `tls.peers.<component>`, see the `tls` fragment) the identities outside its
// own release that may call it, per environment.
//
// It is grants only. A chart grants its own release's account to itself,
// because it wired the call; duplicating that here could only drift.
//
// The package owns the file format (schemas/calls.json), the rules a catalog
// must satisfy on its own, the derivation of each release's `tls.peers`
// values, and the cross-checks against an estate's projects. It knows no
// estate: the trust domain is a parameter, and the estate is an [Estate] the
// caller implements.
package catalog

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net/url"
	"regexp"
	"sort"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/truvity/policy"
	"github.com/truvity/policy/config"
	"github.com/truvity/policy/transport"
)

type (
	// Catalog is the whole file.
	Catalog struct {
		// Services is keyed "<project>/<component>".
		Services map[string]Service `yaml:"services"`
	}

	// Service is one callee.
	Service struct {
		// Environments is keyed by environment name.
		Environments map[string]ServiceEnvironment `yaml:"environments"`
		// GatewayFronted marks a component an edge terminates TLS for: it
		// can never be strict, because a strict one refuses its only caller.
		GatewayFronted bool `yaml:"gateway_fronted,omitempty"`
	}

	// ServiceEnvironment is one environment's grant for one service. Peers
	// is never nil after Parse, so an omitted list and an empty one render
	// alike (an omitted list renders null, which a service reading
	// `tls.peers` refuses).
	ServiceEnvironment struct {
		Peers []Peer `yaml:"peers"`
		// Strict marks the component to run tls strict. Whether it takes
		// effect is the estate's call: see [Estate.Enforced].
		Strict bool `yaml:"strict,omitempty"`
		// Audience is the callee's own audience in this environment, per
		// cloud. It is the callee's and not each caller's: a callee has one
		// audience for each cloud, and a token has exactly one. Optional.
		Audience Audience `yaml:"audience,omitempty"`
	}

	// Peer is one identity allowed to call a service from outside its release.
	// It has one of three forms. A token-only peer ([Peer.IsTokenOnly]) is a
	// caller with no Kubernetes identity: it states Name, Issuer, Subject and
	// Why and nothing else, and is never a certificate identity, so
	// [Catalog.TLSPeers] and [Peer.Resolve] pass over it. Otherwise exactly
	// one of Project or Platform is set. A Project peer's namespace is
	// the project's own name, so it states none; a Platform peer, which has no
	// project to resolve from, states its Namespace.
	Peer struct {
		Project        string `yaml:"project,omitempty"`
		Platform       string `yaml:"platform,omitempty"`
		Namespace      string `yaml:"namespace,omitempty"`
		ServiceAccount string `yaml:"serviceAccount"`
		// Why is required: a grant with no reason is the shape a stale
		// grant takes ten months later.
		Why string `yaml:"why"`

		// The three fields below are optional and say how a caller that
		// presents a workload TOKEN, rather than a certificate, is
		// recognised. They never change the grant itself: who may call is
		// still the project or platform, namespace and serviceAccount
		// above, and [Catalog.TLSPeers] ignores them. The audience is not
		// here: it is the callee's ([ServiceEnvironment.Audience]).

		// Name is the caller's canonical name.
		Name string `yaml:"name,omitempty"`
		// Issuer is the URL of the cloud token issuer. It comes with
		// Subject: the pair is the token identity.
		Issuer string `yaml:"issuer,omitempty"`
		// Subject is the token subject the caller presents. It comes with
		// Issuer.
		Subject string `yaml:"subject,omitempty"`
	}

	// Audience is the audience a callee takes tokens for, per cloud. A cloud
	// left empty means the callee takes no token from it.
	Audience struct {
		// EKS is the audience a token from EKS must carry. By convention
		// "<service>.<namespace>.svc".
		EKS string `yaml:"eks,omitempty"`
		// AWS is the audience a token minted by AWS outbound identity
		// federation (sts:GetWebIdentityToken) must carry. When it is absent
		// a consumer may fall back to EKS.
		AWS string `yaml:"aws,omitempty"`
		// Azure is the audience a token from Azure must carry: the client
		// id of the callee's Entra application, which differs per
		// environment.
		Azure string `yaml:"azure,omitempty"`
	}

	// WorkloadTokenPeer is a grant together with how its caller's workload
	// token is recognised: [Catalog.WorkloadTokenPeers] derives it. The
	// audience is the callee's: read it with [Catalog.AudienceFor].
	WorkloadTokenPeer struct {
		// Namespace and ServiceAccount are the account the grant resolves to,
		// as in [transport.Peer].
		Namespace      string
		ServiceAccount string
		Name           string
		Issuer         string
		Subject        string
	}

	// Estate is what the catalog is checked against. The caller implements it
	// over whatever it keeps its projects in.
	Estate interface {
		HasProject(project string) bool
		HasEnvironment(environment string) bool
		// HasIdentity says the project mints workload identities in the
		// environment: certificates, the identity `tls.peers` admits by. A
		// grant naming a project that cannot present one, or a callee that
		// never renders `tls.peers` there, is refused, unless the grant is
		// admitted by workload token alone (see [Catalog.ValidateEstate]).
		HasIdentity(project, environment string) bool
		// Enforced says the project's `strict` marks take effect there.
		Enforced(project, environment string) bool
	}
)

// nameRE is what a namespace, account, project or platform name may look
// like: one name, never a glob.
var nameRE = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]*[a-z0-9])?$`)

// Parse reads a catalog: the document is checked against schemas/calls.json,
// decoded strictly, normalised and validated with [Catalog.Validate].
func Parse(data []byte) (*Catalog, error) {
	var doc any
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("catalog: %w", err)
	}

	schema, err := policy.Schemas.ReadFile("schemas/calls.json")
	if err != nil {
		return nil, err
	}

	if err := config.Validate(doc, schema); err != nil {
		return nil, fmt.Errorf("catalog: %w", err)
	}

	var c Catalog

	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)

	if err := dec.Decode(&c); err != nil && !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("catalog: %w", err)
	}

	c.normalize()

	if err := c.Validate(); err != nil {
		return nil, err
	}

	return &c, nil
}

func (c *Catalog) normalize() {
	for _, svc := range c.Services {
		for name, e := range svc.Environments {
			if e.Peers == nil {
				e.Peers = []Peer{}
				svc.Environments[name] = e
			}
		}
	}
}

// Validate checks everything that can be checked without an estate: the keys,
// every peer, and that no gateway-fronted component is strict.
func (c *Catalog) Validate() error {
	for _, key := range c.keys() {
		project, component, err := splitKey(key)
		if err != nil {
			return err
		}

		for _, name := range []string{project, component} {
			if !nameRE.MatchString(name) {
				return fmt.Errorf("catalog: services key %q: %q is not a bare name", key, name)
			}
		}

		svc := c.Services[key]

		for _, environment := range sortedKeys(svc.Environments) {
			env := svc.Environments[environment]

			mode := transport.Permissive
			if env.Strict {
				mode = transport.Strict
			}

			if err := transport.CheckMode(mode, svc.GatewayFronted); err != nil {
				return fmt.Errorf("catalog: %s/%s: %w", key, environment, err)
			}

			if err := env.Audience.validate(); err != nil {
				return fmt.Errorf("catalog: %s/%s: %w", key, environment, err)
			}

			seen := map[string]bool{}

			for i := range env.Peers {
				peer := &env.Peers[i]
				if err := peer.validate(); err != nil {
					return fmt.Errorf("catalog: %s/%s: %w", key, environment, err)
				}

				id := peer.account()
				if seen[id] {
					return fmt.Errorf("catalog: %s/%s: peer %s is granted twice", key, environment, id)
				}

				seen[id] = true
			}
		}
	}

	return nil
}

func (p *Peer) validate() error {
	if p.IsTokenOnly() {
		return p.validateTokenOnly()
	}

	if (p.Project == "") == (p.Platform == "") {
		return errors.New("peer must name exactly one of project or platform")
	}

	label := p.label()

	if p.Why == "" {
		return fmt.Errorf("peer %s: why is required", label)
	}

	if p.ServiceAccount == "" {
		return fmt.Errorf("peer %s: serviceAccount is required", label)
	}

	if !nameRE.MatchString(p.ServiceAccount) {
		return fmt.Errorf("peer %s: serviceAccount %q is not a bare name", label, p.ServiceAccount)
	}

	if err := p.validateTokenIdentity(label); err != nil {
		return err
	}

	if p.Project != "" {
		if !nameRE.MatchString(p.Project) {
			return fmt.Errorf("peer project %q is not a bare name", p.Project)
		}

		if p.Namespace != "" {
			return fmt.Errorf("peer %s: namespace is set on a project peer — a project's namespace is derived, never stated", label)
		}

		return nil
	}

	if !nameRE.MatchString(p.Platform) {
		return fmt.Errorf("peer platform %q is not a bare name", p.Platform)
	}

	if p.Namespace == "" {
		return fmt.Errorf("peer %s: namespace is required for a platform peer", label)
	}

	if !nameRE.MatchString(p.Namespace) {
		return fmt.Errorf("peer %s: namespace %q is not a bare name", label, p.Namespace)
	}

	return nil
}

// IsTokenOnly says the peer is a caller with no Kubernetes identity: it names
// no project, platform, namespace or serviceAccount, and states a token
// identity instead. It is a certificate identity of nobody, so what renders
// `tls.peers` must not read it as one.
func (p *Peer) IsTokenOnly() bool {
	return p.Project == "" && p.Platform == "" && p.Namespace == "" && p.ServiceAccount == "" &&
		(p.Name != "" || p.Issuer != "" || p.Subject != "")
}

// validateTokenOnly checks a token-only peer: name, issuer, subject and why,
// all four required.
func (p *Peer) validateTokenOnly() error {
	label := p.label()

	for _, f := range []struct{ field, value string }{{"name", p.Name}, {"issuer", p.Issuer}, {"subject", p.Subject}, {"why", p.Why}} {
		if f.value == "" {
			return fmt.Errorf("peer %s: %s is required on a peer with no project or platform (a token-only peer)", label, f.field)
		}
	}

	return p.validateTokenIdentity(label)
}

// tokenKey is what a token-only peer is granted by: the token identity.
func (p *Peer) tokenKey() string { return "token:" + p.Issuer + " " + p.Subject }

// validateTokenIdentity checks the optional workload-token fields. All of them
// may be absent; one that is present must be well-formed, so that a typo is
// refused here and not discovered as a caller that never matches. Issuer and
// subject come together: the pair is the token identity, and half of it
// matches nothing.
func (p *Peer) validateTokenIdentity(label string) error {
	if (p.Issuer == "") != (p.Subject == "") {
		return fmt.Errorf("peer %s: issuer and subject come together: the pair is the token identity", label)
	}

	if p.Issuer != "" {
		u, err := url.Parse(p.Issuer)
		if err != nil || u.Scheme != "https" || u.Host == "" || u.RawQuery != "" || u.Fragment != "" {
			return fmt.Errorf("peer %s: issuer %q is not an https URL without a query or fragment", label, p.Issuer)
		}
	}

	for _, f := range []struct{ field, value string }{{"name", p.Name}, {"subject", p.Subject}} {
		if strings.ContainsAny(f.value, " \t\r\n") {
			return fmt.Errorf("peer %s: %s %q holds whitespace", label, f.field, f.value)
		}
	}

	return nil
}

func (a Audience) validate() error {
	for _, f := range []struct{ field, value string }{{"audience.eks", a.EKS}, {"audience.azure", a.Azure}, {"audience.aws", a.AWS}} {
		if strings.ContainsAny(f.value, " \t\r\n") {
			return fmt.Errorf("%s %q holds whitespace", f.field, f.value)
		}
	}

	return nil
}

// HasTokenIdentity says the peer states any of the workload-token fields.
func (p *Peer) HasTokenIdentity() bool {
	return p.Name != "" || p.Issuer != "" || p.Subject != ""
}

func (p *Peer) label() string {
	if p.IsTokenOnly() {
		return "token:" + p.Name
	}

	if p.Project != "" {
		return "project:" + p.Project
	}

	return "platform:" + p.Platform
}

// account is the "<namespace>/<serviceAccount>" the peer resolves to; a
// token-only peer has none, and is keyed by its token identity instead.
func (p *Peer) account() string {
	if p.IsTokenOnly() {
		return p.tokenKey()
	}

	ns, sa, _ := p.Resolve("")

	return ns + "/" + sa
}

// Resolve returns the namespace and account the peer renders as, and its
// SPIFFE identity in the given trust domain. A project peer's namespace is the
// project's own name. A token-only peer resolves to nothing, three empty
// strings, and not to a SPIFFE ID with empty parts: check [Peer.IsTokenOnly]
// before using the result as an identity.
func (p *Peer) Resolve(trustDomain string) (namespace, serviceAccount, spiffeID string) {
	if p.IsTokenOnly() {
		return "", "", ""
	}

	namespace = p.Namespace
	if p.Project != "" {
		namespace = p.Project
	}

	return namespace, p.ServiceAccount, transport.SpiffeID(trustDomain, namespace, p.ServiceAccount)
}

// ValidateEstate binds the catalog to an estate: every service's project and
// environment must exist and mint identities there, every project peer must
// exist and mint identities in that environment, and where a project is
// enforced every strict component must grant every caller the catalog knows
// for that project there — a caller granted on one component but not on a
// strict sibling is refused at its handshake once strict takes effect.
//
// A grant admitted by workload token alone is the one exception to "mints
// identities". A service whose project mints none in an environment may still
// have a row there when the row is token-admitted: it grants at least one
// peer, every peer states a workload-token identity ([Peer.HasTokenIdentity]),
// and it is not strict, since strict is a certificate handshake. Such a row
// never renders `tls.peers`, and its callers are read through
// [Catalog.WorkloadTokenPeers]. In the same way, a project peer whose project
// mints no identity is accepted when it states a workload-token identity: it
// presents a token, not a certificate. Anything else is refused as before,
// because it is a grant that nothing can act on.
func (c *Catalog) ValidateEstate(estate Estate) error {
	if estate == nil {
		return errors.New("catalog: an estate is required for cross-validation")
	}

	for _, key := range c.keys() {
		project, component, err := splitKey(key)
		if err != nil {
			return err
		}

		if !estate.HasProject(project) {
			return fmt.Errorf("catalog: %s: the estate has no project %q", key, project)
		}

		svc := c.Services[key]

		for _, environment := range sortedKeys(svc.Environments) {
			if !estate.HasEnvironment(environment) {
				return fmt.Errorf("catalog: %s: names unknown environment %q", key, environment)
			}

			if !estate.HasIdentity(project, environment) {
				if why := tokenAdmittedOnly(svc.Environments[environment]); why != "" {
					return fmt.Errorf("catalog: %s: project %q has no workload identity in %q, so tls.peers.%s never renders there, and the row is not admitted by workload token alone: %s",
						key, project, environment, component, why)
				}
			}

			for _, peer := range svc.Environments[environment].Peers {
				if peer.Project == "" {
					continue // not a project: nothing to look up
				}

				if !estate.HasProject(peer.Project) {
					return fmt.Errorf("catalog: %s/%s: peer names project %q, which the estate does not have", key, environment, peer.Project)
				}

				if !estate.HasIdentity(peer.Project, environment) && !peer.HasTokenIdentity() {
					return fmt.Errorf("catalog: %s/%s: peer project %q has no workload identity in %q, so it can never present a certificate, and the peer states no workload-token identity",
						key, environment, peer.Project, environment)
				}
			}
		}
	}

	return c.checkEnforced(estate)
}

// tokenAdmittedOnly says why a row cannot be admitted by workload token alone,
// or "" when it can: it grants at least one peer, every peer states a
// workload-token identity, and it is not strict.
func tokenAdmittedOnly(env ServiceEnvironment) string {
	if env.Strict {
		return "it is strict, and strict needs a certificate"
	}

	if len(env.Peers) == 0 {
		return "it grants no peer"
	}

	for i := range env.Peers {
		if !env.Peers[i].HasTokenIdentity() {
			return fmt.Sprintf("peer %s states no workload-token identity", env.Peers[i].label())
		}
	}

	return ""
}

func (c *Catalog) checkEnforced(estate Estate) error {
	for _, key := range c.keys() {
		project, component, _ := splitKey(key)

		for _, environment := range sortedKeys(c.Services[key].Environments) {
			if !c.Services[key].Environments[environment].Strict || !estate.Enforced(project, environment) {
				continue
			}

			granted := map[string]bool{}
			for _, peer := range c.PeersFor(project, component, environment) {
				if !peer.IsTokenOnly() {
					granted[peer.account()] = true
				}
			}

			for _, caller := range c.callers(project, environment) {
				if !granted[caller.account] {
					return fmt.Errorf("catalog: %s/%s: strict and enforced, but caller %s (granted on %s) has no grant on %s — it would be refused at the handshake",
						key, environment, caller.account, caller.where, key)
				}
			}
		}
	}

	return nil
}

type caller struct{ account, where string }

// callers lists every distinct caller of a project in an environment — the
// union of the peers on all of its rows there — sorted, with the first row
// naming each.
func (c *Catalog) callers(project, environment string) []caller {
	first := map[string]string{}

	for _, key := range c.keys() {
		p, component, err := splitKey(key)
		if err != nil || p != project {
			continue
		}

		for _, peer := range c.PeersFor(project, component, environment) {
			if peer.IsTokenOnly() {
				continue // a certificate handshake never sees it
			}

			if _, ok := first[peer.account()]; !ok {
				first[peer.account()] = key
			}
		}
	}

	out := make([]caller, 0, len(first))
	for _, account := range sortedKeys(first) {
		out = append(out, caller{account: account, where: first[account]})
	}

	return out
}

// PeersFor returns the peers declared for one service in one environment, or
// nil when the catalog never mentions the pair — the signal to render nothing
// and leave the chart's own default in force. A declared-but-empty
// environment returns a non-nil empty slice.
func (c *Catalog) PeersFor(project, component, environment string) []Peer {
	env, ok := c.Services[project+"/"+component].Environments[environment]
	if !ok {
		return nil
	}

	return env.Peers
}

// TLSPeers derives a release's `tls.peers.<component>` values for one
// environment: component → the accounts granted. A component the catalog does
// not mention in the environment has no key; nil when none has. A token-only
// peer is skipped: it has no namespace or account, and an entry for it would
// be empty.
func (c *Catalog) TLSPeers(project, environment string) map[string][]transport.Peer {
	var out map[string][]transport.Peer

	for _, key := range c.keys() {
		p, component, err := splitKey(key)
		if err != nil || p != project {
			continue
		}

		peers := c.PeersFor(project, component, environment)
		if peers == nil {
			continue
		}

		if out == nil {
			out = map[string][]transport.Peer{}
		}

		resolved := make([]transport.Peer, 0, len(peers))
		for i := range peers {
			if peers[i].IsTokenOnly() {
				continue // not a certificate identity: an empty entry would break or widen tls.peers
			}

			ns, sa, _ := peers[i].Resolve("")
			resolved = append(resolved, transport.Peer{Namespace: ns, ServiceAccount: sa})
		}

		out[component] = resolved
	}

	return out
}

// AudienceFor returns the audience a callee takes tokens for in one
// environment, per cloud: the zero [Audience] when the catalog states none or
// never mentions the pair. The callee is the "<project>/<component>" of
// [Catalog.PeersFor], and the audience is the callee's, so it is read here and
// not off any caller.
func (c *Catalog) AudienceFor(project, component, environment string) Audience {
	return c.Services[project+"/"+component].Environments[environment].Audience
}

// WorkloadTokenPeers derives, for one project in one environment, the peers
// that state a workload-token identity: component → those peers, with the
// account each resolves to. A peer that states none is left out, and a
// component with none has no key; nil when no component has one. It is the
// companion of [Catalog.TLSPeers], whose output it does not touch: a consumer
// that admits callers by token reads this, one that admits them by certificate
// reads that.
func (c *Catalog) WorkloadTokenPeers(project, environment string) map[string][]WorkloadTokenPeer {
	var out map[string][]WorkloadTokenPeer

	for _, key := range c.keys() {
		p, component, err := splitKey(key)
		if err != nil || p != project {
			continue
		}

		for _, peer := range c.PeersFor(p, component, environment) {
			if !peer.HasTokenIdentity() {
				continue
			}

			if out == nil {
				out = map[string][]WorkloadTokenPeer{}
			}

			ns, sa, _ := peer.Resolve("")
			out[component] = append(out[component], WorkloadTokenPeer{
				Namespace:      ns,
				ServiceAccount: sa,
				Name:           peer.Name,
				Issuer:         peer.Issuer,
				Subject:        peer.Subject,
			})
		}
	}

	return out
}

// StrictComponents lists, sorted, the components marked strict for a project in
// an environment. It does not ask whether strict takes effect; that is
// [Estate.Enforced].
func (c *Catalog) StrictComponents(project, environment string) []string {
	var out []string

	for _, key := range c.keys() {
		p, component, err := splitKey(key)
		if err == nil && p == project && c.Services[key].Environments[environment].Strict {
			out = append(out, component)
		}
	}

	return out
}

func splitKey(key string) (project, component string, err error) {
	project, component, ok := strings.Cut(key, "/")
	if !ok {
		return "", "", fmt.Errorf("catalog: services key %q must be \"<project>/<component>\"", key)
	}

	return project, component, nil
}

func (c *Catalog) keys() []string { return sortedKeys(c.Services) }

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}

	sort.Strings(keys)

	return keys
}
