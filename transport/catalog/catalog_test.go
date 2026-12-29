package catalog_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.yaml.in/yaml/v3"

	"github.com/truvity/policy"
	"github.com/truvity/policy/config"
	"github.com/truvity/policy/transport"
	"github.com/truvity/policy/transport/catalog"
)

const sample = `
services:
  shop/api:
    environments:
      dev:
        peers:
          - project: shop
            serviceAccount: shop-prober
            why: the prober calls the API
      prod:
        peers: []
  shop/web:
    gateway_fronted: true
    environments:
      dev: {}
`

func single(peer catalog.Peer) *catalog.Catalog {
	return &catalog.Catalog{Services: map[string]catalog.Service{
		"shop/api": {Environments: map[string]catalog.ServiceEnvironment{
			"dev": {Peers: []catalog.Peer{peer}},
		}},
	}}
}

func TestParseNormalisesAndResolves(t *testing.T) {
	c, err := catalog.Parse([]byte(sample))
	require.NoError(t, err)

	assert.Empty(t, c.PeersFor("shop", "api", "prod"))
	assert.NotNil(t, c.PeersFor("shop", "api", "prod"), "declared and empty is not unmentioned")
	assert.NotNil(t, c.PeersFor("shop", "web", "dev"), "an omitted peers list is an empty one")
	assert.Nil(t, c.PeersFor("shop", "api", "stage"), "unmentioned environment")
	assert.Nil(t, c.PeersFor("shop", "worker", "dev"), "unmentioned service")

	peers := c.PeersFor("shop", "api", "dev")
	require.Len(t, peers, 1)

	ns, sa, id := peers[0].Resolve("dev.example.internal")
	assert.Equal(t, "shop", ns)
	assert.Equal(t, "shop-prober", sa)
	assert.Equal(t, "spiffe://dev.example.internal/ns/shop/sa/shop-prober", id)
}

func TestParseRefusesWhatTheSchemaRefuses(t *testing.T) {
	for name, doc := range map[string]string{
		"unknown key":  "services: {}\nextra: 1\n",
		"no services":  "{}\n",
		"bad key":      "services:\n  shop:\n    environments: {}\n",
		"missing why":  "services:\n  shop/api:\n    environments:\n      dev:\n        peers:\n          - {project: shop, serviceAccount: x}\n",
		"glob account": "services:\n  shop/api:\n    environments:\n      dev:\n        peers:\n          - {project: shop, serviceAccount: '*', why: w}\n",
		"both kinds":   "services:\n  shop/api:\n    environments:\n      dev:\n        peers:\n          - {project: shop, platform: gw, namespace: n, serviceAccount: x, why: w}\n",
	} {
		t.Run(name, func(t *testing.T) {
			_, err := catalog.Parse([]byte(doc))
			assert.Error(t, err)
		})
	}
}

func TestTLSPeersIsTheReleasesValues(t *testing.T) {
	c, err := catalog.Parse([]byte(sample))
	require.NoError(t, err)

	assert.Equal(t, map[string][]transport.Peer{
		"api": {{Namespace: "shop", ServiceAccount: "shop-prober"}},
		"web": {},
	}, c.TLSPeers("shop", "dev"))
	assert.Equal(t, map[string][]transport.Peer{"api": {}}, c.TLSPeers("shop", "prod"))
	assert.Nil(t, c.TLSPeers("shop", "stage"))
	assert.Nil(t, c.TLSPeers("other", "dev"))
}

func TestValidateKeys(t *testing.T) {
	for _, tc := range []struct{ name, key string }{
		{"no slash", "shop"},
		{"empty component", "shop/"},
		{"empty project", "/api"},
		{"glob", "sh*p/api"},
		{"upper case", "Shop/api"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := &catalog.Catalog{Services: map[string]catalog.Service{
				tc.key: {Environments: map[string]catalog.ServiceEnvironment{"dev": {Peers: []catalog.Peer{}}}},
			}}
			assert.Error(t, c.Validate())
		})
	}
}

func TestValidatePeers(t *testing.T) {
	ok := catalog.Peer{Project: "shop", ServiceAccount: "x", Why: "w"}
	platform := catalog.Peer{Platform: "gateway", Namespace: "edge", ServiceAccount: "gw", Why: "w"}

	assert.NoError(t, single(ok).Validate())
	assert.NoError(t, single(platform).Validate())

	for name, peer := range map[string]catalog.Peer{
		"neither project nor platform": {ServiceAccount: "x", Why: "w"},
		"both":                         {Project: "shop", Platform: "gw", Namespace: "n", ServiceAccount: "x", Why: "w"},
		"no why":                       {Project: "shop", ServiceAccount: "x"},
		"no account":                   {Project: "shop", Why: "w"},
		"platform without namespace":   {Platform: "gw", ServiceAccount: "x", Why: "w"},
		"project with namespace":       {Project: "shop", Namespace: "shop", ServiceAccount: "x", Why: "w"},
		"glob in account":              {Project: "shop", ServiceAccount: "*", Why: "w"},
		"glob in project":              {Project: "sh*", ServiceAccount: "x", Why: "w"},
		"glob in platform":             {Platform: "g*", Namespace: "n", ServiceAccount: "x", Why: "w"},
		"glob in namespace":            {Platform: "gw", Namespace: "n*", ServiceAccount: "x", Why: "w"},
	} {
		t.Run(name, func(t *testing.T) {
			assert.Error(t, single(peer).Validate())
		})
	}
}

func TestValidateRefusesADuplicateGrant(t *testing.T) {
	p := catalog.Peer{Project: "shop", ServiceAccount: "x", Why: "w"}
	c := single(p)
	env := c.Services["shop/api"].Environments["dev"]
	env.Peers = append(env.Peers, p)
	c.Services["shop/api"].Environments["dev"] = env

	assert.ErrorContains(t, c.Validate(), "twice")
}

func TestStrictNeverOnAGatewayFrontedComponent(t *testing.T) {
	c := &catalog.Catalog{Services: map[string]catalog.Service{
		"shop/web": {GatewayFronted: true, Environments: map[string]catalog.ServiceEnvironment{
			"dev": {Peers: []catalog.Peer{}, Strict: true},
		}},
	}}

	assert.ErrorContains(t, c.Validate(), "gateway-fronted")
}

// estate is a map of project → environment → state.
type estate map[string]map[string]string

func (e estate) HasProject(p string) bool { _, ok := e[p]; return ok }
func (e estate) HasEnvironment(env string) bool {
	return env == "dev" || env == "prod"
}
func (e estate) HasIdentity(p, env string) bool { return e[p][env] != "" }
func (e estate) Enforced(p, env string) bool    { return e[p][env] == "enforced" }

func TestValidateEstate(t *testing.T) {
	good := estate{"shop": {"dev": "identity", "prod": "identity"}, "legacy": {}}
	prober := catalog.Peer{Project: "shop", ServiceAccount: "shop-prober", Why: "w"}

	c := single(prober)
	assert.NoError(t, c.ValidateEstate(good))
	assert.Error(t, c.ValidateEstate(nil))

	t.Run("unknown project", func(t *testing.T) {
		assert.ErrorContains(t, c.ValidateEstate(estate{}), "no project")
	})
	t.Run("unknown environment", func(t *testing.T) {
		bad := &catalog.Catalog{Services: map[string]catalog.Service{
			"shop/api": {Environments: map[string]catalog.ServiceEnvironment{"moon": {Peers: []catalog.Peer{}}}},
		}}
		assert.ErrorContains(t, bad.ValidateEstate(good), "unknown environment")
	})
	t.Run("callee without identity", func(t *testing.T) {
		assert.ErrorContains(t, c.ValidateEstate(estate{"shop": {"prod": "identity"}}), "no workload identity")
	})
	t.Run("peer project unknown", func(t *testing.T) {
		assert.ErrorContains(t, single(catalog.Peer{Project: "ghost", ServiceAccount: "x", Why: "w"}).ValidateEstate(good), "does not have")
	})
	t.Run("peer project without identity", func(t *testing.T) {
		assert.ErrorContains(t, single(catalog.Peer{Project: "legacy", ServiceAccount: "x", Why: "w"}).ValidateEstate(good), "no workload identity")
	})
	t.Run("platform peer needs no project", func(t *testing.T) {
		assert.NoError(t, single(catalog.Peer{Platform: "gateway", Namespace: "edge", ServiceAccount: "gw", Why: "w"}).ValidateEstate(good))
	})
}

// A project that mints no certificate identity in an environment may still
// carry a row there when the row is admitted by workload token alone: at least
// one peer, every peer stating a token identity, and not strict. Anything else
// stays refused, because nothing could act on it.
func TestValidateEstateAdmitsATokenOnlyRowWhereNoIdentityIsMinted(t *testing.T) {
	// shop mints no identity in dev; legacy mints none anywhere.
	noIdentity := estate{"shop": {"prod": "identity"}, "legacy": {}}

	named := catalog.Peer{Project: "shop", ServiceAccount: "shop-prober", Name: "shop-prober", Why: "w"}
	paired := catalog.Peer{
		Project: "shop", ServiceAccount: "shop-batch", Issuer: "https://issuer.example.com", Subject: "system:serviceaccount:shop:shop-batch", Why: "w",
	}
	tokenOnly := catalog.Peer{Name: "ledger-lambda", Issuer: "https://sts.example.com/aws-federation", Subject: "role-arn-of-ledger-lambda", Why: "w"}
	certOnly := catalog.Peer{Project: "shop", ServiceAccount: "shop-prober", Why: "w"}

	row := func(strict bool, peers ...catalog.Peer) *catalog.Catalog {
		return &catalog.Catalog{Services: map[string]catalog.Service{
			"shop/api": {Environments: map[string]catalog.ServiceEnvironment{
				"dev": {Peers: peers, Strict: strict},
			}},
		}}
	}

	t.Run("every peer states a token identity", func(t *testing.T) {
		assert.NoError(t, row(false, named, paired, tokenOnly).ValidateEstate(noIdentity))
	})
	t.Run("a certificate-only peer", func(t *testing.T) {
		err := row(false, named, certOnly).ValidateEstate(noIdentity)
		assert.ErrorContains(t, err, "no workload identity")
		assert.ErrorContains(t, err, "states no workload-token identity")
	})
	t.Run("strict", func(t *testing.T) {
		err := row(true, named).ValidateEstate(noIdentity)
		assert.ErrorContains(t, err, "no workload identity")
		assert.ErrorContains(t, err, "strict")
	})
	t.Run("no peer", func(t *testing.T) {
		err := row(false).ValidateEstate(noIdentity)
		assert.ErrorContains(t, err, "no workload identity")
		assert.ErrorContains(t, err, "grants no peer")
	})
	t.Run("a peer project without identity that states a token identity", func(t *testing.T) {
		legacy := catalog.Peer{Project: "legacy", ServiceAccount: "x", Name: "legacy-x", Why: "w"}
		assert.NoError(t, single(legacy).ValidateEstate(estate{"shop": {"dev": "identity"}, "legacy": {}}))
	})
	t.Run("a peer project without identity that states none", func(t *testing.T) {
		legacy := catalog.Peer{Project: "legacy", ServiceAccount: "x", Why: "w"}
		err := single(legacy).ValidateEstate(estate{"shop": {"dev": "identity"}, "legacy": {}})
		assert.ErrorContains(t, err, "no workload identity")
		assert.ErrorContains(t, err, "states no workload-token identity")
	})
	t.Run("a malformed token identity is refused at parse, before the estate check", func(t *testing.T) {
		doc := "services:\n  shop/api:\n    environments:\n      dev:\n        peers:\n" +
			"          - {project: legacy, serviceAccount: x, issuer: \"https://issuer.example.com\", why: w}\n"
		_, err := catalog.Parse([]byte(doc))
		assert.Error(t, err, "an issuer without its subject")
	})
	t.Run("the row renders no tls.peers entry a consumer could act on", func(t *testing.T) {
		// TLSPeers is unchanged: it is the consumer that renders nothing where
		// the project mints no identity. WorkloadTokenPeers carries the callers.
		c := row(false, named, tokenOnly)
		require.NoError(t, c.ValidateEstate(noIdentity))
		assert.Len(t, c.WorkloadTokenPeers("shop", "dev")["api"], 2)
	})
}

func TestEnforcedStrictNeedsEveryKnownCallerGranted(t *testing.T) {
	prober := catalog.Peer{Project: "shop", ServiceAccount: "shop-prober", Why: "w"}
	c := &catalog.Catalog{Services: map[string]catalog.Service{
		"shop/api": {Environments: map[string]catalog.ServiceEnvironment{"dev": {Peers: []catalog.Peer{}, Strict: true}}},
		"shop/web": {Environments: map[string]catalog.ServiceEnvironment{"dev": {Peers: []catalog.Peer{prober}}}},
	}}

	below := estate{"shop": {"dev": "identity"}}
	enforced := estate{"shop": {"dev": "enforced"}}

	assert.NoError(t, c.ValidateEstate(below), "strict is inert below enforced")

	err := c.ValidateEstate(enforced)
	require.Error(t, err)
	assert.ErrorContains(t, err, "shop/shop-prober")
	assert.ErrorContains(t, err, "no grant on shop/api")

	c.Services["shop/api"] = catalog.Service{Environments: map[string]catalog.ServiceEnvironment{
		"dev": {Peers: []catalog.Peer{prober}, Strict: true},
	}}
	assert.NoError(t, c.ValidateEstate(enforced))
	assert.Equal(t, []string{"api"}, c.StrictComponents("shop", "dev"))
	assert.Empty(t, c.StrictComponents("shop", "prod"))
}

// An EKS caller and an Azure caller, as a catalog states them. The values are
// placeholders in the shape each cloud's tokens have. The audience is the
// callee's, so it sits on the environment and not on any peer.
const tokenSample = `
services:
  shop/api:
    environments:
      dev:
        audience:
          eks: api.shop.svc
          azure: api-app-client-id
        peers:
          - project: shop
            serviceAccount: shop-prober
            why: the prober calls the API
          - project: shop
            serviceAccount: shop-worker
            name: shop-worker
            issuer: https://oidc.eks.eu-west-1.example.com/id/EXAMPLEOIDCID
            subject: system:serviceaccount:shop:shop-worker
            why: the worker calls the API from EKS
          - platform: gateway
            namespace: edge
            serviceAccount: gw
            name: edge-gateway
            issuer: https://login.microsoftonline.com/tenant-id/v2.0
            subject: caller-object-id
            why: the gateway calls the API from Azure
      prod:
        peers: []
`

func TestExistingCatalogsParseUnchanged(t *testing.T) {
	c, err := catalog.Parse([]byte(sample))
	require.NoError(t, err)

	for _, peer := range c.PeersFor("shop", "api", "dev") {
		assert.False(t, peer.HasTokenIdentity())
		assert.Equal(t, catalog.Peer{Project: "shop", ServiceAccount: "shop-prober", Why: "the prober calls the API"}, peer)
	}

	assert.Nil(t, c.WorkloadTokenPeers("shop", "dev"), "no peer states a token identity")
	assert.Equal(t, catalog.Audience{}, c.AudienceFor("shop", "api", "dev"), "no audience stated")
}

func TestWorkloadTokenFieldsParseForEKSAndAzure(t *testing.T) {
	c, err := catalog.Parse([]byte(tokenSample))
	require.NoError(t, err)

	peers := c.PeersFor("shop", "api", "dev")
	require.Len(t, peers, 3)

	assert.False(t, peers[0].HasTokenIdentity())

	eks := peers[1]
	assert.Equal(t, "shop-worker", eks.Name)
	assert.Equal(t, "https://oidc.eks.eu-west-1.example.com/id/EXAMPLEOIDCID", eks.Issuer)
	assert.Equal(t, "system:serviceaccount:shop:shop-worker", eks.Subject)

	azure := peers[2]
	assert.Equal(t, "edge-gateway", azure.Name)
	assert.Equal(t, "https://login.microsoftonline.com/tenant-id/v2.0", azure.Issuer)
	assert.Equal(t, "caller-object-id", azure.Subject)

	// One audience per cloud, on the callee, for every caller of it.
	assert.Equal(t, catalog.Audience{EKS: "api.shop.svc", Azure: "api-app-client-id"}, c.AudienceFor("shop", "api", "dev"))
	assert.Equal(t, catalog.Audience{}, c.AudienceFor("shop", "api", "prod"), "stated per environment")
	assert.Equal(t, catalog.Audience{}, c.AudienceFor("shop", "api", "stage"), "unmentioned environment")
	assert.Equal(t, catalog.Audience{}, c.AudienceFor("shop", "web", "dev"), "unmentioned service")
}

// The grant is the account; the token fields do not change what TLSPeers
// renders, and WorkloadTokenPeers is the separate way to read them.
func TestTLSPeersIgnoresTheTokenFieldsAndWorkloadTokenPeersReadsThem(t *testing.T) {
	c, err := catalog.Parse([]byte(tokenSample))
	require.NoError(t, err)

	assert.Equal(t, map[string][]transport.Peer{
		"api": {
			{Namespace: "shop", ServiceAccount: "shop-prober"},
			{Namespace: "shop", ServiceAccount: "shop-worker"},
			{Namespace: "edge", ServiceAccount: "gw"},
		},
	}, c.TLSPeers("shop", "dev"))

	assert.Equal(t, map[string][]catalog.WorkloadTokenPeer{
		"api": {
			{
				Namespace: "shop", ServiceAccount: "shop-worker", Name: "shop-worker",
				Issuer:  "https://oidc.eks.eu-west-1.example.com/id/EXAMPLEOIDCID",
				Subject: "system:serviceaccount:shop:shop-worker",
			},
			{
				Namespace: "edge", ServiceAccount: "gw", Name: "edge-gateway",
				Issuer:  "https://login.microsoftonline.com/tenant-id/v2.0",
				Subject: "caller-object-id",
			},
		},
	}, c.WorkloadTokenPeers("shop", "dev"))
	assert.Nil(t, c.WorkloadTokenPeers("shop", "stage"))
	assert.Nil(t, c.WorkloadTokenPeers("other", "dev"))
}

func tokenDocs() map[string]string {
	peer := func(fields string) string {
		return "services:\n  shop/api:\n    environments:\n      dev:\n        peers:\n          - {project: shop, serviceAccount: x, why: w, " + fields + "}\n"
	}
	env := func(fields string) string {
		return "services:\n  shop/api:\n    environments:\n      dev:\n        " + fields + "\n"
	}

	return map[string]string{
		"audience on a peer":           peer("audience: {eks: x}"),
		"unknown audience cloud":       env("audience: {gcp: x}"),
		"unknown audience cloud too":   env("audience: {eks: x, gcp: y}"),
		"empty audience":               env("audience: {}"),
		"audience as a string":         env("audience: x"),
		"empty azure audience":         env("audience: {azure: ''}"),
		"audience with a space":        env("audience: {eks: 'a b'}"),
		"audience on the service":      "services:\n  shop/api:\n    audience: {eks: x}\n    environments: {}\n",
		"issuer without subject":       peer("issuer: 'https://issuer.example.com'"),
		"subject without issuer":       peer("subject: s"),
		"issuer over http":             peer("issuer: 'http://issuer.example.com', subject: s"),
		"issuer without a scheme":      peer("issuer: issuer.example.com, subject: s"),
		"issuer with a query":          peer("issuer: 'https://issuer.example.com/?a=1', subject: s"),
		"issuer as a list":             peer("issuer: [x], subject: s"),
		"subject with a space":         peer("issuer: 'https://issuer.example.com', subject: 'a b'"),
		"empty subject":                peer("issuer: 'https://issuer.example.com', subject: ''"),
		"empty name":                   peer("name: ''"),
		"unknown peer field":           peer("tokenIssuer: https://issuer.example.com"),
		"unknown field next to a pair": peer("issuer: 'https://issuer.example.com', subject: s, extra: 1"),
	}
}

func TestParseRefusesWhatTheTokenFieldsDoNotAllow(t *testing.T) {
	for name, doc := range tokenDocs() {
		t.Run(name, func(t *testing.T) {
			_, err := catalog.Parse([]byte(doc))
			assert.Error(t, err)
		})
	}

	// What is allowed: the pair, a name alone, and an audience on the callee.
	for name, doc := range map[string]string{
		"the pair":       "services:\n  shop/api:\n    environments:\n      dev:\n        peers:\n          - {project: shop, serviceAccount: x, why: w, issuer: 'https://issuer.example.com', subject: s}\n",
		"a name alone":   "services:\n  shop/api:\n    environments:\n      dev:\n        peers:\n          - {project: shop, serviceAccount: x, why: w, name: n}\n",
		"one cloud only": "services:\n  shop/api:\n    environments:\n      dev:\n        audience: {azure: b}\n",
	} {
		t.Run("accepts "+name, func(t *testing.T) {
			_, err := catalog.Parse([]byte(doc))
			assert.NoError(t, err)
		})
	}
}

func TestValidatePeerTokenFields(t *testing.T) {
	base := catalog.Peer{Project: "shop", ServiceAccount: "x", Why: "w"}

	with := func(f func(*catalog.Peer)) catalog.Peer {
		p := base
		f(&p)

		return p
	}

	assert.NoError(t, single(with(func(p *catalog.Peer) {
		p.Issuer = "https://issuer.example.com/a"
		p.Subject, p.Name = "s", "n"
	})).Validate())
	assert.NoError(t, single(with(func(p *catalog.Peer) { p.Name = "n" })).Validate(), "name stands alone")

	for name, peer := range map[string]catalog.Peer{
		"issuer without subject": with(func(p *catalog.Peer) { p.Issuer = "https://issuer.example.com" }),
		"subject without issuer": with(func(p *catalog.Peer) { p.Subject = "s" }),
		"issuer over http":       with(func(p *catalog.Peer) { p.Issuer, p.Subject = "http://issuer.example.com", "s" }),
		"issuer without a host":  with(func(p *catalog.Peer) { p.Issuer, p.Subject = "https://", "s" }),
		"issuer with a fragment": with(func(p *catalog.Peer) { p.Issuer, p.Subject = "https://issuer.example.com/#x", "s" }),
		"name with a space":      with(func(p *catalog.Peer) { p.Name = "a b" }),
		"subject with a space":   with(func(p *catalog.Peer) { p.Issuer, p.Subject = "https://issuer.example.com", "a b" }),
	} {
		t.Run(name, func(t *testing.T) {
			assert.Error(t, single(peer).Validate())
		})
	}
}

func TestValidateCalleeAudience(t *testing.T) {
	with := func(a catalog.Audience) *catalog.Catalog {
		return &catalog.Catalog{Services: map[string]catalog.Service{
			"shop/api": {Environments: map[string]catalog.ServiceEnvironment{"dev": {Peers: []catalog.Peer{}, Audience: a}}},
		}}
	}

	assert.NoError(t, with(catalog.Audience{EKS: "api.shop.svc", Azure: "client-id"}).Validate())
	assert.NoError(t, with(catalog.Audience{}).Validate())
	assert.Error(t, with(catalog.Audience{EKS: "a b"}).Validate())
	assert.Error(t, with(catalog.Audience{Azure: "a\tb"}).Validate())
}

// The schema holds these on its own, before the Go checks run: a tool that
// reads schemas/calls.json without this package gets the same answers.
func TestTheSchemaAloneRefusesWhatTheTokenFieldsDoNotAllow(t *testing.T) {
	schema, err := policy.Schemas.ReadFile("schemas/calls.json")
	require.NoError(t, err)

	check := func(doc string) error {
		var v any
		require.NoError(t, yaml.Unmarshal([]byte(doc), &v))

		return config.Validate(v, schema)
	}

	assert.NoError(t, check(tokenSample))

	// Whatever Go would also refuse, the schema refuses first. The two the
	// Go checks cannot stand in for are the pair and the audience's shape.
	for _, name := range []string{
		"audience on a peer", "unknown audience cloud", "empty audience", "audience as a string",
		"issuer without subject", "subject without issuer", "issuer over http",
		"subject with a space", "unknown peer field", "audience on the service",
	} {
		t.Run(name, func(t *testing.T) {
			assert.Error(t, check(tokenDocs()[name]))
		})
	}
}

// A caller with no Kubernetes identity: an AWS role (the subject is its ARN)
// and an Azure Container Apps managed identity (the subject is its object id).
const tokenOnlyPeers = `
          - name: ledger-lambda
            issuer: https://sts.example.com/aws-federation
            subject: role-arn-of-ledger-lambda
            why: the ledger lambda calls the API
          - name: batch-app
            issuer: https://login.microsoftonline.com/tenant-id/v2.0
            subject: managed-identity-object-id
            why: the batch container app calls the API
`

const withTokenOnly = `
services:
  shop/api:
    environments:
      dev:
        audience:
          eks: api.shop.svc
          aws: api.shop.aws
        peers:
          - project: shop
            serviceAccount: shop-prober
            why: the prober calls the API
` + tokenOnlyPeers

const withoutTokenOnly = `
services:
  shop/api:
    environments:
      dev:
        audience:
          eks: api.shop.svc
          aws: api.shop.aws
        peers:
          - project: shop
            serviceAccount: shop-prober
            why: the prober calls the API
`

// THE property: a token-only peer is not a certificate identity, so it never
// reaches what renders `tls.peers`. An entry with an empty namespace or
// account would break that list or widen it.
func TestTLSPeersSkipsTokenOnlyPeers(t *testing.T) {
	with, err := catalog.Parse([]byte(withTokenOnly))
	require.NoError(t, err)

	without, err := catalog.Parse([]byte(withoutTokenOnly))
	require.NoError(t, err)

	assert.Equal(t, without.TLSPeers("shop", "dev"), with.TLSPeers("shop", "dev"))
	assert.Equal(t, map[string][]transport.Peer{
		"api": {{Namespace: "shop", ServiceAccount: "shop-prober"}},
	}, with.TLSPeers("shop", "dev"))

	for _, peers := range with.TLSPeers("shop", "dev") {
		for _, p := range peers {
			assert.NotEmpty(t, p.Namespace)
			assert.NotEmpty(t, p.ServiceAccount)
		}
	}

	// A callee whose only callers are token-only gets the empty list, as one
	// that declares none does, and not a list holding an empty entry.
	only, err := catalog.Parse([]byte("services:\n  shop/api:\n    environments:\n      dev:\n        peers:" + tokenOnlyPeers))
	require.NoError(t, err)
	assert.Equal(t, map[string][]transport.Peer{"api": {}}, only.TLSPeers("shop", "dev"))
}

func TestResolveGivesNothingForATokenOnlyPeer(t *testing.T) {
	c, err := catalog.Parse([]byte(withTokenOnly))
	require.NoError(t, err)

	peers := c.PeersFor("shop", "api", "dev")
	require.Len(t, peers, 3)

	assert.False(t, peers[0].IsTokenOnly())

	for _, p := range peers[1:] {
		assert.True(t, p.IsTokenOnly())
		assert.True(t, p.HasTokenIdentity())

		ns, sa, id := p.Resolve("dev.example.internal")
		assert.Empty(t, ns)
		assert.Empty(t, sa)
		assert.Empty(t, id, "no spiffe ID with empty parts")
	}
}

func TestWorkloadTokenPeersReturnsTokenOnlyPeersWithNoAccount(t *testing.T) {
	c, err := catalog.Parse([]byte(withTokenOnly))
	require.NoError(t, err)

	assert.Equal(t, map[string][]catalog.WorkloadTokenPeer{
		"api": {
			{
				Name: "ledger-lambda", Issuer: "https://sts.example.com/aws-federation",
				Subject: "role-arn-of-ledger-lambda",
			},
			{
				Name: "batch-app", Issuer: "https://login.microsoftonline.com/tenant-id/v2.0",
				Subject: "managed-identity-object-id",
			},
		},
	}, c.WorkloadTokenPeers("shop", "dev"))

	assert.Equal(t, catalog.Audience{EKS: "api.shop.svc", AWS: "api.shop.aws"}, c.AudienceFor("shop", "api", "dev"))
}

// A token-only peer names no project, so the estate has nothing to look up,
// and it is nobody's certificate, so a strict component is not refused for
// leaving it out.
func TestTokenOnlyPeersDoNotTroubleTheEstateChecks(t *testing.T) {
	c, err := catalog.Parse([]byte(withTokenOnly))
	require.NoError(t, err)

	assert.NoError(t, c.ValidateEstate(estate{"shop": {"dev": "identity"}}))

	// Strict and enforced on the callee; a sibling's only caller is token-only.
	doc := `
services:
  shop/api:
    environments:
      dev:
        strict: true
        peers:
          - project: shop
            serviceAccount: shop-prober
            why: w
  shop/web:
    environments:
      dev:
        peers:
          - project: shop
            serviceAccount: shop-prober
            why: w
` + tokenOnlyPeers
	strict, err := catalog.Parse([]byte(doc))
	require.NoError(t, err)
	assert.NoError(t, strict.ValidateEstate(estate{"shop": {"dev": "enforced"}}))
}

func TestTokenOnlyPeerNeedsAllFourFieldsAndNothingElse(t *testing.T) {
	peer := func(fields string) string {
		return "services:\n  shop/api:\n    environments:\n      dev:\n        peers:\n          - {" + fields + "}\n"
	}

	const (
		name    = "name: n"
		issuer  = "issuer: 'https://issuer.example.com'"
		subject = "subject: s"
		why     = "why: w"
	)

	assert.NotNil(t, parseOK(t, peer(name+", "+issuer+", "+subject+", "+why)))

	// With a project it is a project peer that also states its token identity,
	// and is not token-only.
	withProject := parseOK(t, peer(name+", "+issuer+", "+subject+", "+why+", project: shop, serviceAccount: x"))
	require.Len(t, withProject.PeersFor("shop", "api", "dev"), 1)
	assert.False(t, withProject.PeersFor("shop", "api", "dev")[0].IsTokenOnly())
	assert.Equal(t, map[string][]transport.Peer{"api": {{Namespace: "shop", ServiceAccount: "x"}}}, withProject.TLSPeers("shop", "dev"))

	for label, fields := range map[string]string{
		"no name":                issuer + ", " + subject + ", " + why,
		"no issuer":              name + ", " + subject + ", " + why,
		"no subject":             name + ", " + issuer + ", " + why,
		"no why":                 name + ", " + issuer + ", " + subject,
		"only a name":            name + ", " + why,
		"nothing but a reason":   why,
		"with a serviceAccount":  name + ", " + issuer + ", " + subject + ", " + why + ", serviceAccount: x",
		"with a namespace":       name + ", " + issuer + ", " + subject + ", " + why + ", namespace: n",
		"a serviceAccount alone": "serviceAccount: x, " + why,
		"issuer over http":       name + ", issuer: 'http://issuer.example.com', " + subject + ", " + why,
		"name with a space":      "name: 'a b', " + issuer + ", " + subject + ", " + why,
		"unknown field":          name + ", " + issuer + ", " + subject + ", " + why + ", extra: 1",
	} {
		t.Run(label, func(t *testing.T) {
			_, err := catalog.Parse([]byte(peer(fields)))
			assert.Error(t, err)
		})
	}

	t.Run("granted twice", func(t *testing.T) {
		doc := "services:\n  shop/api:\n    environments:\n      dev:\n        peers:" + tokenOnlyPeers + tokenOnlyPeers
		_, err := catalog.Parse([]byte(doc))
		assert.ErrorContains(t, err, "granted twice")
	})
}

func parseOK(t *testing.T, doc string) *catalog.Catalog {
	t.Helper()

	c, err := catalog.Parse([]byte(doc))
	require.NoError(t, err)

	return c
}

// The existing two forms are untouched by the third: the schema alone still
// takes them, and still refuses what it refused.
func TestTheSchemaAloneHoldsTheThreePeerForms(t *testing.T) {
	schema, err := policy.Schemas.ReadFile("schemas/calls.json")
	require.NoError(t, err)

	check := func(fields string) error {
		var v any

		doc := "services:\n  shop/api:\n    environments:\n      dev:\n        peers:\n          - {" + fields + "}\n"
		require.NoError(t, yaml.Unmarshal([]byte(doc), &v))

		return config.Validate(v, schema)
	}

	const token = "name: n, issuer: 'https://issuer.example.com', subject: s, why: w"

	assert.NoError(t, check("project: shop, serviceAccount: x, why: w"))
	assert.NoError(t, check("platform: gw, namespace: edge, serviceAccount: gw, why: w"))
	assert.NoError(t, check(token))
	// With a project or a platform it is not token-only: it is a peer of the
	// first or second form that also states how its token is recognised.
	assert.NoError(t, check(token+", project: shop, serviceAccount: x"))
	assert.NoError(t, check(token+", platform: gw, namespace: edge, serviceAccount: x"))

	for label, fields := range map[string]string{
		"project without serviceAccount": "project: shop, why: w",
		"platform without namespace":     "platform: gw, serviceAccount: x, why: w",
		"project with a namespace":       "project: shop, namespace: n, serviceAccount: x, why: w",
		"token-only with serviceAccount": token + ", serviceAccount: x",
		"token-only with a namespace":    token + ", namespace: n",
		"token-only without a name":      "issuer: 'https://issuer.example.com', subject: s, why: w",
		"token-only without an issuer":   "name: n, subject: s, why: w",
		"token-only without a subject":   "name: n, issuer: 'https://issuer.example.com', why: w",
		"token-only without a reason":    "name: n, issuer: 'https://issuer.example.com', subject: s",
		"a reason alone":                 "why: w",
	} {
		t.Run(label, func(t *testing.T) {
			assert.Error(t, check(fields))
		})
	}
}

func TestAWSAudienceIsOptionalBesideEKSAndAzure(t *testing.T) {
	env := func(audience string) string {
		return "services:\n  shop/api:\n    environments:\n      dev:\n        audience: " + audience + "\n"
	}

	c := parseOK(t, env("{eks: api.shop.svc, azure: client-id, aws: api.shop.aws}"))
	assert.Equal(t, catalog.Audience{EKS: "api.shop.svc", Azure: "client-id", AWS: "api.shop.aws"}, c.AudienceFor("shop", "api", "dev"))

	// aws absent: the type says nothing, and a consumer may fall back to eks.
	c = parseOK(t, env("{eks: api.shop.svc}"))
	assert.Empty(t, c.AudienceFor("shop", "api", "dev").AWS)

	parseOK(t, env("{aws: api.shop.aws}"))

	for _, bad := range []string{"{aws: ''}", "{aws: 'a b'}", "{aws: x, gcp: y}"} {
		_, err := catalog.Parse([]byte(env(bad)))
		assert.Error(t, err, bad)
	}
}

// The opt-in and the consumer's derivation for a project peer are written in
// the schema, where the catalog's authors read it.
func TestTheSchemaStatesHowAProjectPeerOptsIntoWorkloadTokenAdmission(t *testing.T) {
	schema, err := policy.Schemas.ReadFile("schemas/calls.json")
	require.NoError(t, err)

	assert.Contains(t, string(schema), "A project or platform peer is admitted by workload token only when it states name, or issuer and subject; a peer that states none is certificate-only and is not returned by WorkloadTokenPeers. A project peer that states name but not issuer and subject is derived by the consumer as the EKS issuer of the cluster the callee runs on in that environment, with subject `system:serviceaccount:<ns>:<sa>`. A peer on another cluster (cross_cluster) MUST state issuer and subject explicitly.")
	assert.Contains(t, string(schema), "Stating it (or the issuer and subject pair) is what opts this grant into workload-token admission; without any of them the grant is certificate-only.")
	assert.Contains(t, string(schema), "When `aws` is absent, a consumer may fall back to `eks`.")
}
