{{- $name := include "alwaldend.v1.fullname" . -}}
{{- $labels := include "alwaldend.v1.labels" . -}}
apiVersion: metallb.io/v1beta1
kind: IPAddressPool
metadata:
  name: {{ $name | quote }}
  namespace: {{ .Release.Namespace | quote }}
  labels:
    {{- $labels | nindent 4 }}
spec:
  addresses:
    {{- toYaml (required "addresses are required" .Values.addresses) | nindent 4 }}
  autoAssign: false
  serviceAllocation:
    namespaces:
      {{- toYaml (required "namespaces are required" .Values.namespaces) | nindent 6 }}
---
apiVersion: metallb.io/v1beta1
kind: L2Advertisement
metadata:
  name: {{ $name | quote }}
  namespace: {{ .Release.Namespace | quote }}
  labels:
    {{- $labels | nindent 4 }}
spec:
  ipAddressPools:
    - {{ $name | quote }}
