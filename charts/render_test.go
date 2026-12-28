package charts_test

import (
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/truvity/policy/charts"
	"github.com/truvity/policy/conformance"
)

// The library renders only through a chart that includes it, so these tests
// build one: a throwaway chart whose single template is the one `include` a
// service chart writes, with this tree's library vendored beside it (no
// network, no `helm dependency build`). They hold what a component's
// `platform.command`, `platform.prepare` and the security defaults render to;
// the including charts' goldens hold the rest.

const chartYAML = `apiVersion: v2
name: demo
version: 0.0.0
appVersion: 1.0.0
dependencies:
  - name: service-lib
    version: 0.0.0
`

const componentTemplate = `{{ include "service-lib.component" (dict "context" $ "name" "web" "platform" .Values.platform "config" .Values.config) }}
`

// The values every case starts from: a component that listens, probes and
// reads a secret file, as a service chart's would.
const baseValues = `config:
  listen: {address: ":8000"}
  probes: {address: ":8081"}
  drain: {seconds: 20}
  secrets: {source: file, root: /var/run/secrets/web}
  apiKeySecret: api-key
platform:
  image: {registry: registry.example, repository: example/app, tag: "1.0.0"}
  secretFiles:
    api-key: {secretName: web-secrets, key: api-key}
  volumes:
    - {name: assets, emptyDir: {}}
  volumeMounts:
    - {name: assets, mountPath: /var/www/assets}
  env:
    - {name: PGHOST, value: db.example}
  resources:
    requests: {cpu: 100m, memory: 128Mi}
`

func renderChart(t *testing.T, values ...string) ([]byte, error) {
	t.Helper()

	return renderTemplate(t, componentTemplate, append([]string{baseValues}, values...)...)
}

// renderTemplate renders a throwaway chart whose single template is the one
// given, with the library beside it.
func renderTemplate(t *testing.T, template string, values ...string) ([]byte, error) {
	t.Helper()
	if _, err := exec.LookPath("helm"); err != nil {
		t.Skip("helm is not on PATH (devbox provides it)")
	}
	dir := t.TempDir()
	write := func(name, body string) {
		t.Helper()
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("Chart.yaml", chartYAML)
	write("templates/component.yaml", template)
	err := fs.WalkDir(charts.Library, "service-lib", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		raw, err := charts.Library.ReadFile(p)
		if err != nil {
			return err
		}
		write(filepath.Join("charts", p), string(raw))

		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	args := []string{"template", "r", dir}
	for i, v := range values {
		name := filepath.Join(dir, "values-"+string(rune('a'+i))+".yaml")
		if err := os.WriteFile(name, []byte(v), 0o600); err != nil {
			t.Fatal(err)
		}
		args = append(args, "-f", name)
	}

	return exec.Command("helm", args...).CombinedOutput() //nolint:gosec // a test's own arguments
}

func mustRender(t *testing.T, values ...string) []byte {
	t.Helper()
	out, err := renderChart(t, values...)
	if err != nil {
		t.Fatalf("render: %v\n%s", err, out)
	}

	return out
}

// podSpec returns the pod spec of the component's Deployment.
func podSpec(t *testing.T, rendered []byte) map[string]any {
	t.Helper()
	for _, m := range conformance.Manifests(t, rendered) {
		if m["kind"] != "Deployment" {
			continue
		}
		spec, _ := m["spec"].(map[string]any)
		tmpl, _ := spec["template"].(map[string]any)
		pod, _ := tmpl["spec"].(map[string]any)

		return pod
	}
	t.Fatal("the render has no Deployment")

	return nil
}

func list(v any) []map[string]any {
	items, _ := v.([]any)
	out := make([]map[string]any, 0, len(items))
	for _, i := range items {
		m, _ := i.(map[string]any)
		out = append(out, m)
	}

	return out
}

func strs(v any) []string {
	items, _ := v.([]any)
	out := make([]string, 0, len(items))
	for _, i := range items {
		s, _ := i.(string)
		out = append(out, s)
	}

	return out
}

func names(items []map[string]any) []string {
	out := make([]string, 0, len(items))
	for _, i := range items {
		s, _ := i["name"].(string)
		out = append(out, s)
	}

	return out
}

func TestWithoutACommandTheImagesEntryPointRuns(t *testing.T) {
	c := list(podSpec(t, mustRender(t))["containers"])[0]
	if _, ok := c["command"]; ok {
		t.Errorf("command rendered with no platform.command: %v", c["command"])
	}
	if got := strs(c["args"]); !reflect.DeepEqual(got, []string{"-config", "/etc/demo/web.yaml"}) {
		t.Errorf("args = %v, want the file's flag and path", got)
	}
	if _, ok := podSpec(t, mustRender(t))["initContainers"]; ok {
		t.Error("initContainers rendered with no platform.prepare")
	}
}

func TestACommandReplacesTheEntryPointAndTheFileStillArrives(t *testing.T) {
	cmd := `platform:
  command: [worker, --queue, io]
`
	c := list(podSpec(t, mustRender(t, cmd))["containers"])[0]
	if got := strs(c["command"]); !reflect.DeepEqual(got, []string{"worker", "--queue", "io"}) {
		t.Errorf("command = %v", got)
	}
	if got := strs(c["args"]); !reflect.DeepEqual(got, []string{"-config", "/etc/demo/web.yaml"}) {
		t.Errorf("args = %v: the path follows the command as the flag", got)
	}

	byEnv := mustRender(t, cmd, `platform:
  config: {pathEnv: APP_CONFIG}
`)
	c = list(podSpec(t, byEnv)["containers"])[0]
	if _, ok := c["args"]; ok {
		t.Errorf("args rendered when the path is in pathEnv: %v", c["args"])
	}
	conformance.EnvIsDeclared(t, byEnv, "r-web", "APP_CONFIG", "PGHOST")
}

func TestPrepareStepsSeeWhatTheProcessSees(t *testing.T) {
	rendered := mustRender(t, `platform:
  config: {pathEnv: APP_CONFIG}
  prepare:
    - {name: assets, command: [app, build-assets]}
    - {name: warm, command: [app, warm-cache]}
`)
	pod := podSpec(t, rendered)
	steps := list(pod["initContainers"])
	if got := names(steps); !reflect.DeepEqual(got, []string{"assets", "warm"}) {
		t.Fatalf("initContainers = %v, want the steps in order", got)
	}
	main := list(pod["containers"])[0]
	for _, s := range steps {
		if s["image"] != main["image"] {
			t.Errorf("step %s: image %v, the process runs %v", s["name"], s["image"], main["image"])
		}
		if _, ok := s["args"]; ok {
			t.Errorf("step %s has args %v: a step gets none", s["name"], s["args"])
		}
		for _, k := range []string{"env", "volumeMounts", "resources", "securityContext"} {
			if !reflect.DeepEqual(s[k], main[k]) {
				t.Errorf("step %s: %s differs from the process's:\n step: %v\n main: %v", s["name"], k, s[k], main[k])
			}
		}
		if _, ok := s["livenessProbe"]; ok {
			t.Errorf("step %s has a probe", s["name"])
		}
	}
	if got := strs(steps[0]["command"]); !reflect.DeepEqual(got, []string{"app", "build-assets"}) {
		t.Errorf("first step command = %v", got)
	}
	if !strings.Contains(strings.Join(names(list(steps[0]["volumeMounts"])), ","), "assets") {
		t.Error("a step does not mount the component's own volumes")
	}
	conformance.EnvIsDeclared(t, rendered, "r-web", "APP_CONFIG", "PGHOST")
	conformance.SecretsAreFiles(t, rendered, "r-web")
}

func TestAPrepareStepNamedLikeAnotherContainerIsRefused(t *testing.T) {
	for name, values := range map[string]string{
		"the component's own name": `platform:
  prepare: [{name: web, command: [app, x]}]
`,
		"a name used twice": `platform:
  prepare: [{name: step, command: [app, x]}, {name: step, command: [app, y]}]
`,
	} {
		t.Run(name, func(t *testing.T) {
			out, err := renderChart(t, values)
			if err == nil {
				t.Fatalf("rendered, and should have been refused:\n%s", out)
			}
			if !strings.Contains(string(out), "another container of the pod has that name") {
				t.Errorf("refused, but not for the name:\n%s", out)
			}
		})
	}
}

func TestTheRootFileSystemIsReadOnlyAndThePodHasNoAPIToken(t *testing.T) {
	pod := podSpec(t, mustRender(t, `platform:
  prepare: [{name: assets, command: [app, build-assets]}]
`))
	if got, ok := pod["automountServiceAccountToken"].(bool); !ok || got {
		t.Errorf("automountServiceAccountToken = %v, want false", pod["automountServiceAccountToken"])
	}
	for _, c := range append(list(pod["initContainers"]), list(pod["containers"])...) {
		sc, _ := c["securityContext"].(map[string]any)
		if got, ok := sc["readOnlyRootFilesystem"].(bool); !ok || !got {
			t.Errorf("container %s: readOnlyRootFilesystem = %v, want true", c["name"], sc["readOnlyRootFilesystem"])
		}
	}
}

func TestAComponentMayWriteItsRootOrHaveAnAPIToken(t *testing.T) {
	pod := podSpec(t, mustRender(t, `platform:
  podSecurity: {readOnlyRootFilesystem: false}
  serviceAccount: {automountToken: true}
`))
	if got, ok := pod["automountServiceAccountToken"].(bool); !ok || !got {
		t.Errorf("automountServiceAccountToken = %v, want true", pod["automountServiceAccountToken"])
	}
	sc, _ := list(pod["containers"])[0]["securityContext"].(map[string]any)
	if got, ok := sc["readOnlyRootFilesystem"].(bool); !ok || got {
		t.Errorf("readOnlyRootFilesystem = %v, want false", sc["readOnlyRootFilesystem"])
	}
}
