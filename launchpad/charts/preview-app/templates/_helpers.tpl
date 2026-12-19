{{- define "preview-app.name" -}}
{{- .Release.Name | trunc 40 | trimSuffix "-" -}}
{{- end -}}

{{- define "preview-app.selectorLabels" -}}
app.kubernetes.io/name: {{ include "preview-app.name" . }}
app.kubernetes.io/instance: {{ .Values.preview.name | default .Release.Name | quote }}
{{- end -}}

{{- define "preview-app.labels" -}}
{{ include "preview-app.selectorLabels" . }}
app.kubernetes.io/part-of: launchpad
app.kubernetes.io/managed-by: {{ .Release.Service }}
helm.sh/chart: {{ printf "%s-%s" .Chart.Name .Chart.Version }}
launchpad.dev/preview-name: {{ .Values.preview.name | default .Release.Name | quote }}
launchpad.dev/kind: {{ .Values.preview.kind | quote }}
{{- end -}}
