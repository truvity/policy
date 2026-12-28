package charts_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/truvity/policy"
	"github.com/truvity/policy/config"
	"github.com/truvity/policy/conformance"
)

// The optional blocks are included by a chart beside its components, so the
// cases here add to the throwaway chart of render_test.go the one template
// such a chart would write.

const blocksTemplate = `{{- $spec := dict "context" $ "name" "web" "networkPolicy" .Values.networkPolicy "monitoring" .Values.monitoring "alerts" .Values.alerts "groups" .Values.groups "selector" .Values.selector "objectName" .Values.objectName }}
{{- range $t := list "service-lib.networkPolicy" "service-lib.monitoring" "service-lib.alerts" }}
{{- with include $t $spec }}
---
{{ . }}
{{- end }}
{{- end }}
`

func renderBlocks(t *testing.T, values string) ([]byte, error) {
	t.Helper()

	return renderTemplate(t, blocksTemplate, values)
}

// objects returns the rendered objects of the blocks, by kind.
func objects(t *testing.T, values string) map[string]map[string]any {
	t.Helper()
	out, err := renderBlocks(t, values)
	if err != nil {
		t.Fatalf("render: %v\n%s", err, out)
	}
	byKind := map[string]map[string]any{}
	for _, m := range conformance.Manifests(t, out) {
		kind, _ := m["kind"].(string)
		byKind[kind] = m
	}

	return byKind
}

func spec(o map[string]any) map[string]any {
	s, _ := o["spec"].(map[string]any)

	return s
}

func TestBlocksRenderNothingUnlessEnabled(t *testing.T) {
	for name, values := range map[string]string{
		"no blocks": "",
		"disabled": `networkPolicy: {enabled: false, apiServer: {cidrs: []}, dns: {to: []}}
monitoring: {enabled: false}
alerts: {enabled: false}
`,
	} {
		t.Run(name, func(t *testing.T) {
			got := objects(t, values)
			for _, kind := range []string{"NetworkPolicy", "CiliumNetworkPolicy", "PodMonitor", "ServiceMonitor", "PrometheusRule", "VMRule"} {
				if _, ok := got[kind]; ok {
					t.Errorf("%s rendered", kind)
				}
			}
		})
	}
}

func TestNetworkPolicyRestrictsOnlyTheDirectionsItHasRulesFor(t *testing.T) {
	egress := objects(t, `networkPolicy:
  enabled: true
  apiServer: {cidrs: [192.0.2.0/24], port: 6443}
  dns: {to: [{namespaceSelector: {}}]}
  extraEgress: [{ports: [{port: 4222}]}]
`)["NetworkPolicy"]
	if got := strs(spec(egress)["policyTypes"]); !reflect.DeepEqual(got, []string{"Egress"}) {
		t.Errorf("policyTypes = %v, want Egress alone", got)
	}
	rules := list(spec(egress)["egress"])
	if len(rules) != 3 {
		t.Fatalf("egress has %d rules, want the API server, DNS and the extra one", len(rules))
	}
	if p := list(rules[0]["ports"]); len(p) != 1 || p[0]["port"] != 6443 {
		t.Errorf("API server ports = %v, want 6443", p)
	}

	ingress := objects(t, `networkPolicy:
  enabled: true
  extraIngress: [{ports: [{port: 8000}]}]
`)["NetworkPolicy"]
	if got := strs(spec(ingress)["policyTypes"]); !reflect.DeepEqual(got, []string{"Ingress"}) {
		t.Errorf("policyTypes = %v, want Ingress alone", got)
	}
	if _, ok := spec(ingress)["egress"]; ok {
		t.Error("egress rendered with no egress rule")
	}
}

func TestTheAPIServerPortDefaultsTo443(t *testing.T) {
	np := objects(t, `networkPolicy: {enabled: true, apiServer: {cidrs: [192.0.2.1/32]}}
`)["NetworkPolicy"]
	if p := list(list(spec(np)["egress"])[0]["ports"]); p[0]["port"] != 443 {
		t.Errorf("port = %v, want 443", p[0]["port"])
	}
}

func TestTheCiliumEntityIsAdmittedByAPolicyOfItsOwn(t *testing.T) {
	got := objects(t, `networkPolicy: {enabled: true, apiServer: {ciliumEntity: true, port: 6443}}
`)
	rule := list(spec(got["CiliumNetworkPolicy"])["egress"])[0]
	if e := strs(rule["toEntities"]); !reflect.DeepEqual(e, []string{"kube-apiserver"}) {
		t.Errorf("toEntities = %v", e)
	}
	if p := list(list(rule["toPorts"])[0]["ports"]); p[0]["port"] != "6443" {
		t.Errorf("port = %#v, want the string Cilium takes", p[0]["port"])
	}
	// The NetworkPolicy still restricts egress: nothing else is admitted.
	np := spec(got["NetworkPolicy"])
	if e := strs(np["policyTypes"]); !reflect.DeepEqual(e, []string{"Egress"}) {
		t.Errorf("policyTypes = %v", e)
	}
	if e := list(np["egress"]); len(e) != 0 {
		t.Errorf("egress = %v, want no rule", e)
	}
}

func TestBlocksAreRefusedByTheNameOfTheValue(t *testing.T) {
	for name, c := range map[string]struct{ values, want string }{
		"no rule":         {`networkPolicy: {enabled: true}`, "networkPolicy.enabled is true but there is no rule"},
		"no API ranges":   {`networkPolicy: {enabled: true, apiServer: {cidrs: []}}`, "networkPolicy.apiServer.cidrs is empty"},
		"no resolver":     {`networkPolicy: {enabled: true, dns: {to: []}}`, "networkPolicy.dns.to is empty"},
		"no metrics port": {`monitoring: {enabled: true}`, "monitoring.port is empty"},
		"monitoring kind": {`monitoring: {enabled: true, kind: Probe, port: probes}`, "monitoring.kind must be PodMonitor or ServiceMonitor"},
		"no alert rule":   {`alerts: {enabled: true}`, "alerts.enabled is true but the chart hands no rule group"},
		"alerts kind":     {`alerts: {enabled: true, kind: Rule}`, "alerts.kind must be PrometheusRule or VMRule"},
	} {
		t.Run(name, func(t *testing.T) {
			out, err := renderBlocks(t, c.values)
			if err == nil {
				t.Fatalf("rendered, and should have been refused:\n%s", out)
			}
			if !strings.Contains(string(out), c.want) {
				t.Errorf("refused, but without %q:\n%s", c.want, out)
			}
		})
	}
}

func TestAMonitorSelectsThePodsOrTheService(t *testing.T) {
	pm := objects(t, `monitoring: {enabled: true, port: probes, interval: 30s, labels: {release: stack}}
`)["PodMonitor"]
	sel, _ := spec(pm)["selector"].(map[string]any)
	want := map[string]any{"app.kubernetes.io/name": "demo", "app.kubernetes.io/instance": "r", "app.kubernetes.io/component": "web"}
	if !reflect.DeepEqual(sel["matchLabels"], want) {
		t.Errorf("selector = %v, want the component's", sel["matchLabels"])
	}
	if e := list(spec(pm)["podMetricsEndpoints"]); e[0]["port"] != "probes" || e[0]["path"] != "/metrics" || e[0]["interval"] != "30s" {
		t.Errorf("endpoint = %v", e[0])
	}
	meta, _ := pm["metadata"].(map[string]any)
	if labels, _ := meta["labels"].(map[string]any); labels["release"] != "stack" || labels["app.kubernetes.io/component"] != "web" {
		t.Errorf("labels = %v", labels)
	}

	sm := objects(t, `monitoring: {enabled: true, kind: ServiceMonitor, port: http}
`)["ServiceMonitor"]
	sel, _ = spec(sm)["selector"].(map[string]any)
	delete(want, "app.kubernetes.io/component")
	if !reflect.DeepEqual(sel["matchLabels"], want) {
		t.Errorf("selector = %v, want the Service's labels", sel["matchLabels"])
	}
	if e := list(spec(sm)["endpoints"]); e[0]["port"] != "http" {
		t.Errorf("endpoint = %v", e[0])
	}
}

func TestTheChartsRulesAreRenderedAsGiven(t *testing.T) {
	values := `objectName: baseline
alerts: {enabled: true, kind: VMRule, labels: {app.kubernetes.io/name: other}}
groups:
  - name: baseline
    rules:
      - {alert: Down, expr: "up == 0", for: 5m, annotations: {summary: "{{ $labels.pod }} is down"}}
`
	rule := objects(t, values)["VMRule"]
	if rule["apiVersion"] != "operator.victoriametrics.com/v1beta1" {
		t.Errorf("apiVersion = %v", rule["apiVersion"])
	}
	meta, _ := rule["metadata"].(map[string]any)
	if meta["name"] != "baseline" {
		t.Errorf("name = %v", meta["name"])
	}
	// A label of the block wins over the component's, once, not twice.
	if labels, _ := meta["labels"].(map[string]any); labels["app.kubernetes.io/name"] != "other" {
		t.Errorf("labels = %v", labels)
	}
	r := list(list(spec(rule)["groups"])[0]["rules"])[0]
	if a, _ := r["annotations"].(map[string]any); a["summary"] != "{{ $labels.pod }} is down" {
		t.Errorf("summary = %v", a["summary"])
	}

	if _, ok := objects(t, strings.Replace(values, "kind: VMRule, ", "", 1))["PrometheusRule"]; !ok {
		t.Error("no kind: want a PrometheusRule")
	}
}

func TestASelectorOfTheChartsOwnReplacesTheComponents(t *testing.T) {
	got := objects(t, `selector: {app: responder}
networkPolicy: {enabled: true, apiServer: {ciliumEntity: true}}
monitoring: {enabled: true, kind: ServiceMonitor, port: metrics}
`)
	want := map[string]any{"app": "responder"}
	for kind, field := range map[string]string{"NetworkPolicy": "podSelector", "CiliumNetworkPolicy": "endpointSelector", "ServiceMonitor": "selector"} {
		sel, _ := spec(got[kind])[field].(map[string]any)
		if !reflect.DeepEqual(sel["matchLabels"], want) {
			t.Errorf("%s: selector = %v", kind, sel["matchLabels"])
		}
	}
}

func TestAChartsOwnImageBlockIsRead(t *testing.T) {
	const tmpl = `image: {{ include "service-lib.image" (dict "context" $ "name" "web" "image" .Values.image) | quote }}
`
	const digest = "sha256:0000000000000000000000000000000000000000000000000000000000000000"
	for name, c := range map[string]struct{ values, want string }{
		"a digest wins":  {"image: {repository: example/app, tag: v1, digest: \"" + digest + "\"}", "example/app@" + digest},
		"a tag":          {"image: {repository: example/app, tag: v1, digest: \"\"}", "example/app:v1"},
		"the appVersion": {"image: {repository: example/app, tag: \"\"}", "example/app:1.0.0"},
	} {
		t.Run(name, func(t *testing.T) {
			out, err := renderTemplate(t, tmpl, c.values)
			if err != nil {
				t.Fatalf("render: %v\n%s", err, out)
			}
			if !strings.Contains(string(out), `image: "`+c.want+`"`) {
				t.Errorf("want %s:\n%s", c.want, out)
			}
		})
	}
	out, err := renderTemplate(t, tmpl, "image: {}")
	if err == nil || !strings.Contains(string(out), "set image.repository") {
		t.Errorf("an empty block: %v\n%s", err, out)
	}
}

// The fragments accept the blocks the cases above render, and refuse a typo.
func TestTheBlockFragmentsAreStrict(t *testing.T) {
	for file, c := range map[string]struct{ good, bad map[string]any }{
		"network-policy.json": {
			good: map[string]any{"enabled": true, "apiServer": map[string]any{"cidrs": []any{"192.0.2.0/24"}, "port": 6443, "ciliumEntity": true}, "dns": map[string]any{"to": []any{}}},
			bad:  map[string]any{"apiServer": map[string]any{"cidr": "192.0.2.0/24"}},
		},
		"monitoring.json": {
			good: map[string]any{"enabled": true, "kind": "ServiceMonitor", "port": "http", "labels": map[string]any{"a": "b"}},
			bad:  map[string]any{"kind": "VMServiceScrape"},
		},
		"alerts.json": {
			good: map[string]any{"enabled": true, "kind": "VMRule"},
			bad:  map[string]any{"enable": true},
		},
	} {
		t.Run(file, func(t *testing.T) {
			schema, err := policy.Schemas.ReadFile("schemas/fragments/" + file)
			if err != nil {
				t.Fatal(err)
			}
			if err := config.Validate(c.good, schema); err != nil {
				t.Errorf("refused: %v", err)
			}
			if err := config.Validate(c.bad, schema); err == nil {
				t.Errorf("accepted %v", c.bad)
			}
		})
	}
}
