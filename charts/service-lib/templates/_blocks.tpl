{{/*
Optional blocks a chart may render beside its components: a NetworkPolicy, a
scrape object and alert rules. None is part of "service-lib.component"; a
chart that does not include one renders as before.

Each takes the component spec plus the block it reads, which the chart usually
passes from its own values:

    (dict "context" $ "name" "<component>" "networkPolicy" .Values.networkPolicy)

The spec may also carry `objectName` (default "<release>-<component>") and
`selector` (a map of pod or Service labels, default the component's own), for
a chart whose objects and labels are named differently. Each renders nothing
unless the block says `enabled: true`.
*/}}

{{- define "service-lib.blockName" -}}
{{- .objectName | default (include "service-lib.fullname" .) -}}
{{- end -}}

{{/* The component's labels with the block's own merged over them. */}}
{{- define "service-lib.blockMetadata" -}}
{{- $block := .block -}}
{{- $labels := mergeOverwrite (include "service-lib.componentLabels" .spec | fromYaml) (deepCopy ($block.labels | default dict)) -}}
name: {{ include "service-lib.blockName" .spec }}
labels: {{- toYaml $labels | nindent 2 }}
{{- with $block.annotations }}
annotations: {{- include "service-lib.annotations" . | nindent 2 }}
{{- end }}
{{- end -}}

{{- define "service-lib.blockSelector" -}}
{{- if .selector -}}
{{- toYaml .selector -}}
{{- else -}}
{{- include "service-lib.selectorLabels" . -}}
{{- end -}}
{{- end -}}

{{/*
A NetworkPolicy for the component's pods. A direction is restricted only when
the block has a rule for it: Ingress with `extraIngress`, Egress with
`apiServer`, `dns` or `extraEgress`. `apiServer` and `dns` are rules a chart
asks for by carrying the key, so a carried key with nothing to name is refused.

`apiServer.ciliumEntity` also renders a CiliumNetworkPolicy that admits the
`kube-apiserver` entity: Cilium's `ipBlock` does not by default match the API
server or the nodes. The two objects' allows add up.
*/}}
{{- define "service-lib.networkPolicy" -}}
{{- $np := .networkPolicy | default dict -}}
{{- if $np.enabled -}}
{{- $api := $np.apiServer -}}
{{- $dns := $np.dns -}}
{{- $hasAPI := kindIs "map" $api -}}
{{- $hasDNS := kindIs "map" $dns -}}
{{- if $hasAPI -}}
{{- if not (or $api.cidrs $api.ciliumEntity) -}}
{{- fail (printf "component %s: networkPolicy.apiServer.cidrs is empty: name the API server's address ranges, set networkPolicy.apiServer.ciliumEntity on Cilium, or remove networkPolicy.apiServer" .name) -}}
{{- end -}}
{{- end -}}
{{- if $hasDNS -}}
{{- if not $dns.to -}}
{{- fail (printf "component %s: networkPolicy.dns.to is empty: name the cluster resolver's peers, or remove networkPolicy.dns" .name) -}}
{{- end -}}
{{- end -}}
{{- $ingress := $np.extraIngress | default list -}}
{{- $egress := or $hasAPI $hasDNS (not (empty $np.extraEgress)) -}}
{{- if not (or $ingress $egress) -}}
{{- fail (printf "component %s: networkPolicy.enabled is true but there is no rule: set networkPolicy.apiServer, networkPolicy.dns, networkPolicy.extraIngress or networkPolicy.extraEgress, or set networkPolicy.enabled to false" .name) -}}
{{- end -}}
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata: {{- include "service-lib.blockMetadata" (dict "spec" . "block" $np) | nindent 2 }}
spec:
  podSelector:
    matchLabels: {{- include "service-lib.blockSelector" . | nindent 6 }}
  policyTypes:
    {{- if $ingress }}
    - Ingress
    {{- end }}
    {{- if $egress }}
    - Egress
    {{- end }}
  {{- with $ingress }}
  ingress: {{- toYaml . | nindent 4 }}
  {{- end }}
  {{- if $egress }}
  {{- if or (and $hasAPI $api.cidrs) $hasDNS $np.extraEgress }}
  egress:
    {{- if and $hasAPI $api.cidrs }}
    - to:
        {{- range $api.cidrs }}
        - ipBlock:
            cidr: {{ . | quote }}
        {{- end }}
      ports:
        - port: {{ $api.port | default 443 }}
          protocol: TCP
    {{- end }}
    {{- if $hasDNS }}
    - to: {{- toYaml $dns.to | nindent 8 }}
      ports:
        - port: 53
          protocol: UDP
        - port: 53
          protocol: TCP
    {{- end }}
    {{- with $np.extraEgress }}
    {{- toYaml . | nindent 4 }}
    {{- end }}
  {{- else }}
  egress: []
  {{- end }}
  {{- end }}
{{- if and $hasAPI $api.ciliumEntity }}
---
apiVersion: cilium.io/v2
kind: CiliumNetworkPolicy
metadata: {{- include "service-lib.blockMetadata" (dict "spec" . "block" $np) | nindent 2 }}
spec:
  endpointSelector:
    matchLabels: {{- include "service-lib.blockSelector" . | nindent 6 }}
  egress:
    - toEntities:
        - kube-apiserver
      toPorts:
        - ports:
            - port: {{ $api.port | default 443 | quote }}
              protocol: TCP
{{- end }}
{{- end -}}
{{- end -}}

{{/*
A PodMonitor or a ServiceMonitor, the Prometheus Operator's kinds, which the
VictoriaMetrics operator converts. `monitoring.port` is the NAME of the port
to scrape. A ServiceMonitor selects Services, and the library's Service
carries the release's labels and no component label, so its default selector
is the chart's name and the release.
*/}}
{{- define "service-lib.monitoring" -}}
{{- $m := .monitoring | default dict -}}
{{- if $m.enabled -}}
{{- $kind := $m.kind | default "PodMonitor" -}}
{{- if not (has $kind (list "PodMonitor" "ServiceMonitor")) -}}
{{- fail (printf "component %s: monitoring.kind must be PodMonitor or ServiceMonitor, not %q" .name $kind) -}}
{{- end -}}
{{- if not $m.port -}}
{{- fail (printf "component %s: monitoring.port is empty: name the port that serves the metrics" .name) -}}
{{- end -}}
apiVersion: monitoring.coreos.com/v1
kind: {{ $kind }}
metadata: {{- include "service-lib.blockMetadata" (dict "spec" . "block" $m) | nindent 2 }}
spec:
  selector:
    matchLabels:
      {{- if or .selector (eq $kind "PodMonitor") }}
      {{- include "service-lib.blockSelector" . | nindent 6 }}
      {{- else }}
      app.kubernetes.io/name: {{ .context.Chart.Name }}
      app.kubernetes.io/instance: {{ .context.Release.Name }}
      {{- end }}
  {{ ternary "podMetricsEndpoints" "endpoints" (eq $kind "PodMonitor") }}:
    - port: {{ $m.port }}
      path: {{ $m.path | default "/metrics" }}
      {{- with $m.interval }}
      interval: {{ . }}
      {{- end }}
{{- end -}}
{{- end -}}

{{/*
A PrometheusRule or a VMRule. The rules are the chart's: the spec's `groups`,
rendered as given, so the chart builds them from its own thresholds and the
values only say whether, as which kind and with which labels.
*/}}
{{- define "service-lib.alerts" -}}
{{- $a := .alerts | default dict -}}
{{- if $a.enabled -}}
{{- $kind := $a.kind | default "PrometheusRule" -}}
{{- if not (has $kind (list "PrometheusRule" "VMRule")) -}}
{{- fail (printf "component %s: alerts.kind must be PrometheusRule or VMRule, not %q" .name $kind) -}}
{{- end -}}
{{- if not .groups -}}
{{- fail (printf "component %s: alerts.enabled is true but the chart hands no rule group: turn on at least one rule, or set alerts.enabled to false" .name) -}}
{{- end -}}
apiVersion: {{ ternary "operator.victoriametrics.com/v1beta1" "monitoring.coreos.com/v1" (eq $kind "VMRule") }}
kind: {{ $kind }}
metadata: {{- include "service-lib.blockMetadata" (dict "spec" . "block" $a) | nindent 2 }}
spec:
  groups: {{- toYaml .groups | nindent 4 }}
{{- end -}}
{{- end -}}
