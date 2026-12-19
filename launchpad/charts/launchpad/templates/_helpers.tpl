{{- define "launchpad.labels" -}}
app.kubernetes.io/name: launchpad
app.kubernetes.io/part-of: launchpad
app.kubernetes.io/managed-by: {{ .Release.Service }}
helm.sh/chart: {{ printf "%s-%s" .Chart.Name .Chart.Version }}
{{- end -}}

{{- define "launchpad.selectorLabels" -}}
app.kubernetes.io/name: launchpad
app.kubernetes.io/component: portal
{{- end -}}

{{- define "launchpad.repoURL" -}}
{{- printf "https://github.com/%s/%s.git" .Values.repo.owner .Values.repo.name -}}
{{- end -}}

{{/* toolURL: "http://<host>.<baseDomain>[:port]" for the dict {root, host}. */}}
{{- define "launchpad.toolURL" -}}
{{- $v := .root.Values -}}
{{- if eq (int $v.publicPort) 80 -}}
{{- printf "http://%s.%s" .host $v.baseDomain -}}
{{- else -}}
{{- printf "http://%s.%s:%d" .host $v.baseDomain (int $v.publicPort) -}}
{{- end -}}
{{- end -}}
