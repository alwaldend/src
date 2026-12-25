{{/* Use the consuming chart's context, as in helm create. */}}
{{- define "alwaldend.v1.name" -}}
{{- default .Chart.Name .Values.nameOverride | trunc 63 | trimSuffix "-" -}}
{{- end -}}

{{- define "alwaldend.v1.fullname" -}}
{{- $name := default .Chart.Name .Values.nameOverride -}}
{{- $full := .Release.Name -}}
{{- if not (contains $name $full) -}}
{{- $full = printf "%s-%s" $full $name -}}
{{- end -}}
{{- default $full .Values.fullnameOverride | trunc 63 | trimSuffix "-" -}}
{{- end -}}

{{- define "alwaldend.v1.chart" -}}
{{- printf "%s-%s" .Chart.Name .Chart.Version | replace "+" "_" | trunc 63 | trimSuffix "-" -}}
{{- end -}}

{{- define "alwaldend.v1.selectorLabels" -}}
app.kubernetes.io/name: {{ include "alwaldend.v1.name" . | quote }}
app.kubernetes.io/instance: {{ .Release.Name | quote }}
{{- end -}}

{{- define "alwaldend.v1.labels" -}}
helm.sh/chart: {{ include "alwaldend.v1.chart" . | quote }}
{{ include "alwaldend.v1.selectorLabels" . }}
{{- with .Chart.AppVersion }}
app.kubernetes.io/version: {{ . | quote }}
{{- end }}
app.kubernetes.io/managed-by: {{ .Release.Service | quote }}
{{- end -}}

{{- define "alwaldend.v1.serviceAccountName" -}}
{{- $account := default dict .Values.serviceAccount -}}
{{- if $account.create -}}
{{- default (include "alwaldend.v1.fullname" .) $account.name -}}
{{- else -}}
{{- default "default" $account.name -}}
{{- end -}}
{{- end -}}
