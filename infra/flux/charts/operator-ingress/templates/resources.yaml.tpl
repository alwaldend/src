{{- $vaultRole := required "vaultRole is required" .Values.vaultRole -}}
{{- $name := include "alwaldend.v1.fullname" . -}}
{{- $labels := include "alwaldend.v1.labels" . -}}
{{- if and (not .Values.serviceAccount.create) (empty .Values.serviceAccount.name) -}}
{{- fail "serviceAccount.name is required when using an existing account" -}}
{{- end -}}
{{- $account := include "alwaldend.v1.serviceAccountName" . -}}
{{- $clusterName := printf "%s-%s" .Release.Namespace $name -}}
{{- $review := printf "%s-token-review" $clusterName -}}
{{- $ca := required "vaultCA is required" .Values.vaultCA -}}
apiVersion: v1
kind: ConfigMap
metadata:
  labels:
    {{- $labels | nindent 4 }}
  name: {{ $name | quote }}
  namespace: {{ .Release.Namespace | quote }}
data:
  ca.crt: |-
    {{- $ca | nindent 4 }}
{{- if .Values.serviceAccount.create }}
---
apiVersion: v1
kind: ServiceAccount
metadata:
  labels:
    {{- $labels | nindent 4 }}
  name: {{ $account | quote }}
  namespace: {{ .Release.Namespace | quote }}
automountServiceAccountToken: false
{{- end }}
---
apiVersion: rbac.authorization.k8s.io/v1
kind: Role
metadata:
  labels:
    {{- $labels | nindent 4 }}
  name: {{ $name | quote }}
  namespace: {{ .Release.Namespace | quote }}
rules:
  - apiGroups: [""]
    resources: ["serviceaccounts/token"]
    resourceNames: [{{ $account | quote }}]
    verbs: ["create"]
---
apiVersion: rbac.authorization.k8s.io/v1
kind: RoleBinding
metadata:
  labels:
    {{- $labels | nindent 4 }}
  name: {{ $name | quote }}
  namespace: {{ .Release.Namespace | quote }}
roleRef:
  apiGroup: rbac.authorization.k8s.io
  kind: Role
  name: {{ $name | quote }}
subjects:
  - kind: ServiceAccount
    name: {{ required "certManagerName is required" .Values.certManagerName | quote }}
    namespace: {{ required "certManagerNamespace is required" .Values.certManagerNamespace | quote }}
---
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRole
metadata:
  labels:
    {{- $labels | nindent 4 }}
  name: {{ $review | quote }}
rules:
  - apiGroups: ["authentication.k8s.io"]
    resources: ["tokenreviews"]
    verbs: ["create"]
---
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRoleBinding
metadata:
  labels:
    {{- $labels | nindent 4 }}
  name: {{ $review | quote }}
roleRef:
  apiGroup: rbac.authorization.k8s.io
  kind: ClusterRole
  name: {{ $review | quote }}
subjects:
  - kind: ServiceAccount
    name: {{ $account | quote }}
    namespace: {{ .Release.Namespace | quote }}
---
apiVersion: rbac.authorization.k8s.io/v1
kind: ClusterRoleBinding
metadata:
  labels:
    {{- $labels | nindent 4 }}
  name: {{ printf "%s-users" $clusterName | quote }}
roleRef:
  apiGroup: rbac.authorization.k8s.io
  kind: ClusterRole
  name: view
subjects:
  - apiGroup: rbac.authorization.k8s.io
    kind: Group
    name: {{ required "viewerGroup is required" .Values.viewerGroup | quote }}
---
apiVersion: cert-manager.io/v1
kind: Issuer
metadata:
  labels:
    {{- $labels | nindent 4 }}
  name: {{ $name | quote }}
  namespace: {{ .Release.Namespace | quote }}
spec:
  vault:
    server: {{ required "vaultURL is required" .Values.vaultURL | quote }}
    path: {{ printf "%s/issuer/default/sign/%s" (required "vaultPKI is required" .Values.vaultPKI) $vaultRole | quote }}
    caBundle: {{ $ca | b64enc | quote }}
    auth:
      kubernetes:
        mountPath: {{ printf "/v1/auth/%s" (required "vaultAuth is required" .Values.vaultAuth) | quote }}
        role: {{ $vaultRole | quote }}
        serviceAccountRef:
          name: {{ $account | quote }}
          audiences:
            - {{ required "kubernetesAudience is required" .Values.kubernetesAudience | quote }}
