// Package transport turns the `tls` fragment of a service's configuration
// into the two TLS configurations a service needs: one for the listener it
// serves, one for the connections it makes.
//
// It does three things, and deliberately no more:
//
//  1. loads the certificate the platform mounted, and RELOADS it when the
//     platform replaces it;
//  2. presents it, as a server and as a client;
//  3. admits a peer by the ACCOUNT it runs as, read from the identity in its
//     certificate, against a list the configuration gives.
//
// It does not fetch a certificate, mint one, or talk to an authority. That is
// the platform's job, and a service that did it would be asserting an identity
// rather than presenting one it was given.
package transport

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"log/slog"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"
)

// Mode says which listeners a service serves.
type Mode string

const (
	// Off is cleartext only. It is the default, and it is what a service
	// installed on a platform that provides no identity must fall back to.
	Off Mode = "off"

	// Permissive serves both, on two ports, so one edge can migrate at a
	// time. It is a migration state and should carry a date.
	Permissive Mode = "permissive"

	// Strict serves only the authenticated listener.
	Strict Mode = "strict"
)

// Peer is an account that may call this service.
type Peer struct {
	Namespace      string `json:"namespace"`
	ServiceAccount string `json:"serviceAccount"`
}

// Config is the `tls` fragment, decoded.
type Config struct {
	Mode        Mode   `json:"mode"`
	Address     string `json:"address"`
	CertFile    string `json:"certFile"`
	KeyFile     string `json:"keyFile"`
	CAFile      string `json:"caFile"`
	TrustDomain string `json:"trustDomain"`
	Peers       []Peer `json:"peers"`
	// GatewayFronted says an edge terminates TLS and forwards cleartext to this
	// workload, so it can never run strict: see CheckMode.
	GatewayFronted bool `json:"gatewayFronted"`
}

// SpiffeID is the identity string a workload's certificate carries for the
// account it runs as: spiffe://<trust domain>/ns/<namespace>/sa/<account>. It
// is the shape this package emits, and reads a peer's certificate by (see
// identityOf), so what a platform grants and what a service admits cannot be
// spelled two ways. The trust domain is the caller's: this package knows no
// organisation.
//
// This is the form every platform issues today. The reader also accepts the
// cluster-qualified form (see [SpiffeIDK8s]), so that a consumer can take it
// before anything emits it; this function keeps emitting the short form until
// every consumer does.
func SpiffeID(trustDomain, namespace, serviceAccount string) string {
	return fmt.Sprintf("spiffe://%s/ns/%s/sa/%s", trustDomain, namespace, serviceAccount)
}

// SpiffeIDK8s is the cluster-qualified form of [SpiffeID]:
// spiffe://<trust domain>/k8s/<cluster>/ns/<namespace>/sa/<account>. It names
// the cluster the account runs in, so two clusters under one trust domain can
// each have a namespace and account of the same name without being the same
// identity. Nothing in this repository emits it yet: a platform switches to it
// only after every consumer reads both forms (see [ParseSpiffeID]).
func SpiffeIDK8s(trustDomain, cluster, namespace, serviceAccount string) string {
	return fmt.Sprintf("spiffe://%s/k8s/%s/ns/%s/sa/%s", trustDomain, cluster, namespace, serviceAccount)
}

// SpiffeParts is what a SPIFFE ID of either form names.
type SpiffeParts struct {
	TrustDomain string
	// Cluster is empty for the short form, which names none.
	Cluster        string
	Namespace      string
	ServiceAccount string
}

// Peer is the account the identity names. The cluster is not part of it: an
// allow-list grants an account, and admits it from whichever cluster the
// platform's trust domain covers, as it did before the cluster-qualified form
// existed.
func (p SpiffeParts) Peer() Peer {
	return Peer{Namespace: p.Namespace, ServiceAccount: p.ServiceAccount}
}

// ParseSpiffeID reads a SPIFFE ID of either form:
//
//	spiffe://<trust domain>/ns/<namespace>/sa/<account>
//	spiffe://<trust domain>/k8s/<cluster>/ns/<namespace>/sa/<account>
//
// Anything else is refused rather than guessed at: other segment names, a
// missing or extra part, an empty name, a query, a fragment or a port.
func ParseSpiffeID(id string) (SpiffeParts, error) {
	u, err := url.Parse(id)
	if err != nil {
		return SpiffeParts{}, fmt.Errorf("%q is not a URI: %w", id, err)
	}

	if u.Scheme != "spiffe" {
		return SpiffeParts{}, fmt.Errorf("%q is not a spiffe URI", id)
	}

	if u.Host == "" || u.Port() != "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || u.ForceQuery {
		return SpiffeParts{}, fmt.Errorf("%q is not a spiffe ID: it needs a trust domain and a path, and nothing else", id)
	}

	parts, err := parsePathParts(u)
	if err != nil {
		return SpiffeParts{}, err
	}

	parts.TrustDomain = u.Host

	return parts, nil
}

// CheckMode refuses a mode a workload cannot run: strict on a workload an edge
// fronts. The edge terminates TLS and forwards cleartext, so a strict workload
// refuses its only caller. The `tls` fragment's schema says the same.
func CheckMode(mode Mode, gatewayFronted bool) error {
	if mode == Strict && gatewayFronted {
		return fmt.Errorf("strict on a gateway-fronted workload: the edge terminates TLS and forwards cleartext, so a strict workload refuses its only caller")
	}

	return nil
}

// Identity is a loaded workload identity.
type Identity struct {
	cfg   Config
	roots *x509.CertPool
	log   *slog.Logger

	// The certificate, and what it was loaded from. A rotation replaces the
	// files in place, so the modification time is what says it is stale.
	mu       sync.RWMutex
	cert     *tls.Certificate
	loadedAt time.Time
}

// Load reads the mounted identity. It returns nil when the mode is off,
// which callers treat as "serve cleartext" rather than as an error: a chart
// whose default is off must produce a service that runs.
//
// The logger is where REFUSALS go, and passing one is not optional in
// spirit. A caller is told only that it was refused — telling it which rule
// rejected it describes the allow-list to whoever is probing — so the
// server's log is the only place the reason exists. A service that refuses
// everyone for an unrelated reason and a service that is working look
// identical without it. A nil logger is accepted for a test and discards
// them.
func Load(cfg Config, log *slog.Logger) (*Identity, error) {
	if cfg.Mode == "" {
		cfg.Mode = Off
	}

	switch cfg.Mode {
	case Off:
		return nil, nil
	case Permissive, Strict:
	default:
		return nil, fmt.Errorf("transport mode %q is not off, permissive or strict", cfg.Mode)
	}

	if err := CheckMode(cfg.Mode, cfg.GatewayFronted); err != nil {
		return nil, err
	}

	if cfg.Mode == Permissive && cfg.Address == "" {
		return nil, fmt.Errorf("permissive needs an address for the authenticated listener: one listener cannot be both")
	}

	if cfg.TrustDomain == "" {
		return nil, fmt.Errorf("no trust domain, so every peer's identity would be admitted from anywhere")
	}

	pem, err := os.ReadFile(cfg.CAFile)
	if err != nil {
		return nil, fmt.Errorf("read the trust bundle: %w", err)
	}

	roots := x509.NewCertPool()
	if !roots.AppendCertsFromPEM(pem) {
		return nil, fmt.Errorf("the trust bundle at %s holds no certificate", cfg.CAFile)
	}

	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}

	id := &Identity{cfg: cfg, roots: roots, log: log}
	if _, err := id.certificate(); err != nil {
		return nil, err
	}

	return id, nil
}

// Mode is what the configuration asked for; Off when nothing was loaded.
func (i *Identity) Mode() Mode {
	if i == nil {
		return Off
	}

	return i.cfg.Mode
}

// certificate returns the current certificate, re-reading it when the files
// on disk have changed.
//
// Re-reading rather than holding what start-up loaded is the whole point. A
// platform rotates these on an hour or less; a process that cached the first
// one authenticates fine until that expires and then fails everywhere at
// once, with an error about an expired certificate and nothing pointing at
// the line that read it.
func (i *Identity) certificate() (*tls.Certificate, error) {
	info, err := os.Stat(i.cfg.CertFile)
	if err != nil {
		return nil, fmt.Errorf("stat the certificate: %w", err)
	}

	i.mu.RLock()
	cached, at := i.cert, i.loadedAt
	i.mu.RUnlock()

	if cached != nil && !info.ModTime().After(at) {
		return cached, nil
	}

	pair, err := tls.LoadX509KeyPair(i.cfg.CertFile, i.cfg.KeyFile)
	if err != nil {
		// A rotation is not atomic across two files, so a read that
		// catches it half-done fails here. The previous certificate is
		// still valid, so serving it beats refusing the connection.
		if cached != nil {
			return cached, nil
		}

		return nil, fmt.Errorf("load the certificate and its key: %w", err)
	}

	i.mu.Lock()
	i.cert, i.loadedAt = &pair, info.ModTime()
	i.mu.Unlock()

	return &pair, nil
}

// Server is the configuration for this service's own listener: it presents
// the mounted certificate, requires one from every caller, and admits only
// the accounts the configuration named.
func (i *Identity) Server() *tls.Config {
	if i == nil {
		return nil
	}

	return &tls.Config{
		MinVersion: tls.VersionTLS13,
		GetCertificate: func(*tls.ClientHelloInfo) (*tls.Certificate, error) {
			return i.certificate()
		},
		// The chain is verified by the library against the trust bundle;
		// WHO the verified peer is, is this package's question.
		ClientAuth:            tls.RequireAndVerifyClientCert,
		ClientCAs:             i.roots,
		VerifyPeerCertificate: i.verifyPeer,
	}
}

// Client is the configuration for connections this service makes: it
// presents the same certificate and checks the server's IDENTITY.
//
// It does not check the server's name, and `InsecureSkipVerify` is how that
// is expressed — which reads alarming and is not, because the chain and the
// identity are both verified below instead. The name is skipped because a
// platform's workload certificates carry no name: they carry an identity,
// which is a stronger statement. "I reached the address I meant to" is a
// weaker question than "the thing answering is the account I was told to
// trust", and the second one is the one being asked.
//
// The library's own verification has to be turned off to ask it, because it
// insists on the name. So this does the library's job by hand: build the
// chain against the trust bundle, then read the identity out of the leaf.
// Skipping either half would be the mistake the flag's name warns about.
func (i *Identity) Client() *tls.Config {
	if i == nil {
		return nil
	}

	return &tls.Config{
		MinVersion: tls.VersionTLS13,
		GetClientCertificate: func(*tls.CertificateRequestInfo) (*tls.Certificate, error) {
			return i.certificate()
		},
		// codeql[go/disabled-certificate-check] The certificate IS checked,
		// by verifyChainAndPeer below: it builds the chain against the trust
		// bundle and then reads the peer's identity. Only the NAME check is
		// skipped, because a platform's workload certificates carry no name.
		// Two tests hold the property this flag would otherwise destroy:
		// TestAClientRefusesAServerOutsideItsTrustBundle and
		// TestAClientRefusesAServerItWasNotToldToTrust.
		//nolint:gosec // see above
		InsecureSkipVerify:    true,
		VerifyPeerCertificate: i.verifyChainAndPeer,
	}
}

// ClientTo is the configuration for a connection to a server that is NOT a
// workload of the same platform identity scheme: a broker or a database
// whose certificate carries a NAME and comes from a different chain than the
// workload identities do. It presents this service's identity as the client
// certificate — re-read on every handshake, so a rotation is picked up at the
// next connect and never drops a connection already made — and verifies the
// server the ordinary way: its chain against `roots`, its name against
// `serverName`.
//
// The two are separate on purpose. Client() above checks a server's IDENTITY
// because a peer workload has one and no name; a broker has a name and no
// identity, and reading an identity out of its certificate would ask a
// question it cannot answer. `serverName` is what the certificate was issued
// for, which need not be the address dialled: an empty one leaves it to the
// dialler, which then verifies the host it dialled.
//
// A nil Identity has nothing to present and returns nil, so a caller cannot
// build "TLS to the broker, no client certificate" by accident: it must check
// for nil, and a broker that verifies clients would refuse it anyway.
func (i *Identity) ClientTo(roots *x509.CertPool, serverName string) *tls.Config {
	if i == nil {
		return nil
	}

	return &tls.Config{
		MinVersion: tls.VersionTLS13,
		GetClientCertificate: func(*tls.CertificateRequestInfo) (*tls.Certificate, error) {
			return i.certificate()
		},
		RootCAs:    roots,
		ServerName: serverName,
	}
}

// verifyChainAndPeer does what the library would have done, plus the part it
// cannot: verify the chain against the trust bundle, then check the peer's
// identity. It is used where the name check had to be turned off.
func (i *Identity) verifyChainAndPeer(rawCerts [][]byte, _ [][]*x509.Certificate) error {
	if len(rawCerts) == 0 {
		return fmt.Errorf("the peer presented no certificate")
	}

	certs := make([]*x509.Certificate, 0, len(rawCerts))

	for _, raw := range rawCerts {
		cert, err := x509.ParseCertificate(raw)
		if err != nil {
			return fmt.Errorf("parse the peer's certificate: %w", err)
		}

		certs = append(certs, cert)
	}

	intermediates := x509.NewCertPool()
	for _, cert := range certs[1:] {
		intermediates.AddCert(cert)
	}

	chains, err := certs[0].Verify(x509.VerifyOptions{
		Roots:         i.roots,
		Intermediates: intermediates,
		KeyUsages:     []x509.ExtKeyUsage{x509.ExtKeyUsageAny},
	})
	if err != nil {
		return fmt.Errorf("the peer's certificate does not chain to the trust bundle: %w", err)
	}

	return i.verifyPeer(nil, chains)
}

// verifyPeer runs after the library has verified the chain. It reads the
// peer's identity out of the leaf and checks it against the allow-list.
func (i *Identity) verifyPeer(_ [][]byte, chains [][]*x509.Certificate) error {
	if len(chains) == 0 || len(chains[0]) == 0 {
		return fmt.Errorf("the peer presented no verified certificate")
	}

	peer, err := i.identityOf(chains[0][0])
	if err != nil {
		return err
	}

	for _, allowed := range i.cfg.Peers {
		if allowed == peer {
			return nil
		}
	}

	// Said HERE, because the caller will not be told. The refusal it
	// receives is a bare alert; this line is the only record that the
	// service made a decision rather than breaking.
	// Background, because there is none: this runs inside a TLS handshake,
	// before any request exists to carry one.
	i.log.WarnContext(context.Background(), "refused a peer",
		slog.String("namespace", peer.Namespace),
		slog.String("serviceAccount", peer.ServiceAccount))

	return fmt.Errorf("%s/%s is not a peer this service admits", peer.Namespace, peer.ServiceAccount)
}

// identityOf reads the account out of a certificate's identity URI.
//
// The shape is the SPIFFE one, in either form:
// spiffe://<trust domain>/ns/<namespace>/sa/<account> or
// spiffe://<trust domain>/k8s/<cluster>/ns/<namespace>/sa/<account>. The
// account is what is admitted; the cluster, when there is one, is not
// compared. Anything else is refused rather than guessed at, because a partial match
// here is an identity nobody meant to grant.
//
// Two rules of the X509-SVID specification come first. A leaf is not a
// certificate authority, and may not sign certificates or revocation lists:
// one that could would let any admitted peer mint further identities. And a
// leaf carries exactly one URI name, of any scheme: with two, "which one is
// the identity" would be a guess, and a guess is a grant.
func (i *Identity) identityOf(leaf *x509.Certificate) (Peer, error) {
	if leaf.IsCA {
		return Peer{}, fmt.Errorf("the peer's certificate is a certificate authority, not a workload identity")
	}

	if leaf.KeyUsage&(x509.KeyUsageCertSign|x509.KeyUsageCRLSign) != 0 {
		return Peer{}, fmt.Errorf("the peer's certificate may sign certificates, which a workload identity may not")
	}

	switch len(leaf.URIs) {
	case 0:
		return Peer{}, fmt.Errorf("the peer's certificate carries no identity")
	case 1:
	default:
		return Peer{}, fmt.Errorf("the peer's certificate carries %d URI names, and an identity is exactly one", len(leaf.URIs))
	}

	u := leaf.URIs[0]
	if u.Scheme != "spiffe" {
		return Peer{}, fmt.Errorf("the peer's certificate carries no identity: %q is not a spiffe URI", u.String())
	}

	if u.Host != i.cfg.TrustDomain {
		return Peer{}, fmt.Errorf("the peer's identity belongs to trust domain %q, not %q", u.Host, i.cfg.TrustDomain)
	}

	return parsePath(u)
}

// parsePath reads the path of an identity URI into the account it names, in
// either form. The cluster of the long form is dropped here (see
// [SpiffeParts.Peer]); [ParseSpiffeID] keeps it.
func parsePath(u *url.URL) (Peer, error) {
	parts, err := parsePathParts(u)
	if err != nil {
		return Peer{}, err
	}

	return parts.Peer(), nil
}

// parsePathParts accepts exactly two shapes, /ns/<namespace>/sa/<account> and
// /k8s/<cluster>/ns/<namespace>/sa/<account>, with no empty segment.
func parsePathParts(u *url.URL) (SpiffeParts, error) {
	segments := strings.Split(strings.TrimPrefix(u.Path, "/"), "/")

	var cluster string

	if len(segments) > 0 && segments[0] == "k8s" {
		if len(segments) != 6 {
			return SpiffeParts{}, fmt.Errorf("the peer's identity %q does not name a cluster, a namespace and an account", u.String())
		}

		if segments[1] == "" {
			return SpiffeParts{}, fmt.Errorf("the peer's identity %q names an empty cluster", u.String())
		}

		cluster, segments = segments[1], segments[2:]
	}

	if len(segments) != 4 || segments[0] != "ns" || segments[2] != "sa" {
		return SpiffeParts{}, fmt.Errorf("the peer's identity %q does not name a namespace and an account", u.String())
	}

	if segments[1] == "" || segments[3] == "" {
		return SpiffeParts{}, fmt.Errorf("the peer's identity %q names an empty namespace or account", u.String())
	}

	return SpiffeParts{Cluster: cluster, Namespace: segments[1], ServiceAccount: segments[3]}, nil
}
