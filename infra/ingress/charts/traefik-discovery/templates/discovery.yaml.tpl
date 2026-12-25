{{- $role := include "alwaldend.v1.fullname" . }}
{{- $labels := include "alwaldend.v1.labels" . }}
{{- $accounts := list }}
{{- range .Values.serviceAccounts }}
{{- $account := printf "%s-%s" $role . }}
{{- if gt (len $account) 253 }}
{{- fail (printf "ServiceAccount name exceeds 253 characters: %s" $account) }}
{{- end }}
{{- $accounts = append $accounts $account }}
---
apiVersion: v1
kind: ServiceAccount
metadata:
  name: {{ $account | quote }}
  namespace: {{ $.Release.Namespace | quote }}
  labels:
    {{- $labels | nindent 4 }}
automountServiceAccountToken: false
{{- end }}
---
apiVersion: rbac.authorization.k8s.io/v1
kind: Role
metadata:
  name: {{ $role | quote }}
  namespace: {{ .Release.Namespace | quote }}
  labels:
    {{- $labels | nindent 4 }}
rules:
  - apiGroups: [""]
    resources: ["services", "secrets"]
    verbs: ["get", "list", "watch"]
  - apiGroups: ["discovery.k8s.io"]
    resources: ["endpointslices"]
    verbs: ["get", "list", "watch"]
  - apiGroups: ["networking.k8s.io"]
    resources: ["ingresses"]
    verbs: ["get", "list", "watch"]
---
apiVersion: rbac.authorization.k8s.io/v1
kind: RoleBinding
metadata:
  name: {{ $role | quote }}
  namespace: {{ .Release.Namespace | quote }}
  labels:
    {{- $labels | nindent 4 }}
roleRef:
  apiGroup: rbac.authorization.k8s.io
  kind: Role
  name: {{ $role | quote }}
subjects:
  {{- range $accounts }}
  - kind: ServiceAccount
    name: {{ . | quote }}
    namespace: {{ $.Release.Namespace | quote }}
  {{- end }}
