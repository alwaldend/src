{{- $gitCA := printf "%s-forgejo-ca" .Release.Name -}}
apiVersion: v1
kind: Secret
metadata:
  name: {{ $gitCA }}
  namespace: {{ .Release.Namespace }}
type: Opaque
data:
  ca.crt: {{ required "forgejoCA is required for Git sync" .Values.forgejoCA | b64enc | quote }}
---
apiVersion: fluxcd.controlplane.io/v1
kind: FluxInstance
metadata:
  name: flux
  namespace: {{ .Release.Namespace }}
spec:
  sync:
    kind: GitRepository
    url: {{ required "sync.url is required" .Values.sync.url | quote }}
    ref: {{ required "sync.ref is required" .Values.sync.ref | quote }}
    path: {{ required "sync.path is required" .Values.sync.path | quote }}
    pullSecret: {{ $gitCA }}
  distribution:
    version: {{ required "distribution.version is required" .Values.distribution.version | quote }}
    registry: {{ required "distribution.registry is required" .Values.distribution.registry | quote }}
    variant: {{ required "distribution.variant is required" .Values.distribution.variant | quote }}
  components:
    - source-controller
    - source-watcher
    - kustomize-controller
    - helm-controller
    - notification-controller
    - image-reflector-controller
    - image-automation-controller
  cluster:
    type: kubernetes
    networkPolicy: true
  kustomize:
    patches:
      - target:
          kind: Deployment
          name: kustomize-controller
        patch: |
          - op: add
            path: /spec/template/spec/containers/0/args/-
            value: --no-remote-bases=true
      - target:
          kind: Deployment
          name: helm-controller
        patch: |
          - op: add
            path: /spec/template/spec/containers/0/args/-
            value: --feature-gates=ObjectLevelWorkloadIdentity=true
