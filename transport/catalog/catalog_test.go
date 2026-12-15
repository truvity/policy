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
// placeholders in the shape each cloud's tokens have.
const tokenSample = `
services:
  shop/api:
    environments:
      dev:
        peers:
          - project: shop
            serviceAccount: shop-prober
            why: the prober calls the API
          - project: shop
            serviceAccount: shop-worker
            name: shop-worker
            issuer: https://oidc.eks.eu-west-1.example.com/id/EXAMPLEOIDCID
            subject: system:serviceaccount:shop:shop-worker
            audience:
              eks: sts.example.com
            why: the worker calls the API from EKS
          - platform: gateway
            namespace: edge
            serviceAccount: gw
            name: edge-gateway
            issuer: https://login.microsoftonline.com/tenant-id/v2.0
            subject: caller-object-id
            audience:
              azure: app-client-id
              eks: sts.example.com
            why: the gateway calls the API from Azure
`

func TestExistingCatalogsParseUnchanged(t *testing.T) {
	c, err := catalog.Parse([]byte(sample))
	require.NoError(t, err)

	for _, peer := range c.PeersFor("shop", "api", "dev") {
		assert.False(t, peer.HasTokenIdentity())
		assert.Equal(t, catalog.Peer{Project: "shop", ServiceAccount: "shop-prober", Why: "the prober calls the API"}, peer)
	}

	assert.Nil(t, c.WorkloadTokenPeers("shop", "dev"), "no peer states a token identity")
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
	assert.Equal(t, catalog.Audience{EKS: "sts.example.com"}, eks.Audience)

	azure := peers[2]
	assert.Equal(t, "edge-gateway", azure.Name)
	assert.Equal(t, "https://login.microsoftonline.com/tenant-id/v2.0", azure.Issuer)
	assert.Equal(t, "caller-object-id", azure.Subject)
	assert.Equal(t, catalog.Audience{EKS: "sts.example.com", Azure: "app-client-id"}, azure.Audience)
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
				Issuer:   "https://oidc.eks.eu-west-1.example.com/id/EXAMPLEOIDCID",
				Subject:  "system:serviceaccount:shop:shop-worker",
				Audience: catalog.Audience{EKS: "sts.example.com"},
			},
			{
				Namespace: "edge", ServiceAccount: "gw", Name: "edge-gateway",
				Issuer:   "https://login.microsoftonline.com/tenant-id/v2.0",
				Subject:  "caller-object-id",
				Audience: catalog.Audience{EKS: "sts.example.com", Azure: "app-client-id"},
			},
		},
	}, c.WorkloadTokenPeers("shop", "dev"))
	assert.Nil(t, c.WorkloadTokenPeers("shop", "stage"))
	assert.Nil(t, c.WorkloadTokenPeers("other", "dev"))
}

func TestParseRefusesWhatTheTokenFieldsDoNotAllow(t *testing.T) {
	peer := func(fields string) string {
		return "services:\n  shop/api:\n    environments:\n      dev:\n        peers:\n          - {project: shop, serviceAccount: x, why: w, " + fields + "}\n"
	}

	for name, doc := range map[string]string{
		"unknown audience cloud":     peer("audience: {gcp: x}"),
		"unknown audience cloud too": peer("audience: {eks: x, gcp: y}"),
		"empty audience":             peer("audience: {}"),
		"audience as a string":       peer("audience: x"),
		"empty azure audience":       peer("audience: {azure: ''}"),
		"audience with a space":      peer("audience: {eks: 'a b'}"),
		"issuer over http":           peer("issuer: 'http://issuer.example.com'"),
		"issuer without a scheme":    peer("issuer: issuer.example.com"),
		"issuer with a query":        peer("issuer: 'https://issuer.example.com/?a=1'"),
		"issuer as a list":           peer("issuer: [x]"),
		"subject with a space":       peer("subject: 'a b'"),
		"empty subject":              peer("subject: ''"),
		"empty name":                 peer("name: ''"),
		"unknown peer field":         peer("tokenIssuer: https://issuer.example.com"),
		"unknown field next to ok":   peer("issuer: 'https://issuer.example.com', extra: 1"),
	} {
		t.Run(name, func(t *testing.T) {
			_, err := catalog.Parse([]byte(doc))
			assert.Error(t, err)
		})
	}

	// The same documents, minus the offending field, are fine.
	_, err := catalog.Parse([]byte(peer("issuer: 'https://issuer.example.com'")))
	assert.NoError(t, err)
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
		p.Audience = catalog.Audience{EKS: "a", Azure: "b"}
	})).Validate())

	for name, peer := range map[string]catalog.Peer{
		"issuer over http":       with(func(p *catalog.Peer) { p.Issuer = "http://issuer.example.com" }),
		"issuer without a host":  with(func(p *catalog.Peer) { p.Issuer = "https://" }),
		"issuer with a fragment": with(func(p *catalog.Peer) { p.Issuer = "https://issuer.example.com/#x" }),
		"name with a space":      with(func(p *catalog.Peer) { p.Name = "a b" }),
		"subject with a space":   with(func(p *catalog.Peer) { p.Subject = "a b" }),
		"eks audience, space":    with(func(p *catalog.Peer) { p.Audience.EKS = "a b" }),
		"azure audience, tab":    with(func(p *catalog.Peer) { p.Audience.Azure = "a\tb" }),
	} {
		t.Run(name, func(t *testing.T) {
			assert.Error(t, single(peer).Validate())
		})
	}
}

// The schema holds these on its own, before the Go checks run: a tool that
// reads schemas/calls.json without this package gets the same answers.
func TestTheSchemaAloneRefusesWhatTheTokenFieldsDoNotAllow(t *testing.T) {
	schema, err := policy.Schemas.ReadFile("schemas/calls.json")
	require.NoError(t, err)

	check := func(t *testing.T, doc string) error {
		t.Helper()

		var v any
		require.NoError(t, yaml.Unmarshal([]byte(doc), &v))

		return config.Validate(v, schema)
	}

	peer := func(fields string) string {
		return "services:\n  shop/api:\n    environments:\n      dev:\n        peers:\n          - {project: shop, serviceAccount: x, why: w, " + fields + "}\n"
	}

	assert.NoError(t, check(t, peer("issuer: 'https://issuer.example.com', subject: s, name: n, audience: {eks: a, azure: b}")))
	assert.NoError(t, check(t, peer("audience: {azure: b}")))

	for name, fields := range map[string]string{
		"unknown audience cloud": "audience: {gcp: x}",
		"empty audience":         "audience: {}",
		"issuer over http":       "issuer: 'http://issuer.example.com'",
		"subject with a space":   "subject: 'a b'",
		"unknown peer field":     "tokenIssuer: x",
	} {
		t.Run(name, func(t *testing.T) {
			assert.Error(t, check(t, peer(fields)))
		})
	}
}
