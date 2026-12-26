{{- if .Values.deploymentTargets }}
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRoleBinding
metadata:
  name: {{ printf "%s-%s-issuer-discovery" .Release.Namespace .Release.Name }}
roleRef:
  apiGroup: rbac.authorization.k8s.io
  kind: ClusterRole
  name: system:service-account-issuer-discovery
subjects:
  - apiGroup: rbac.authorization.k8s.io
    kind: User
    name: system:anonymous
{{- end }}
{{- range $target := .Values.deploymentTargets }}
{{- if eq $target $.Release.Namespace }}
{{- fail "deployment targets must use a separate namespace from Flux" }}
{{- end }}
---
apiVersion: v1
kind: Namespace
metadata:
  name: {{ $target | quote }}
  annotations:
    helm.sh/resource-policy: keep
---
apiVersion: v1
kind: ServiceAccount
metadata:
  name: {{ printf "%s-deployer" $target | quote }}
  namespace: {{ $target | quote }}
automountServiceAccountToken: false
{{- end }}
