{{- $name := include "alwaldend.v1.fullname" . -}}
{{- if or (eq $name .Release.Namespace) (eq $name "default") (hasPrefix "kube-" $name) -}}
{{- fail "fullnameOverride must name a dedicated workload namespace outside the release namespace" -}}
{{- end -}}
apiVersion: v1
kind: Namespace
metadata:
  name: {{ $name | quote }}
  annotations:
    helm.sh/resource-policy: keep
  labels:
    {{- include "alwaldend.v1.labels" . | nindent 4 }}
    pod-security.kubernetes.io/enforce: privileged
