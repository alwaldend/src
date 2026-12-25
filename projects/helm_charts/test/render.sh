#!/usr/bin/env bash
set -euo pipefail

helm="$PWD/$1"
chart="$TEST_TMPDIR/consumer"
export HELM_CACHE_HOME="$TEST_TMPDIR/cache" HELM_CONFIG_HOME="$TEST_TMPDIR/config" HELM_DATA_HOME="$TEST_TMPDIR/data"

# Compare the packaged library with the scaffold from the same pinned Helm binary.
"$helm" create "$TEST_TMPDIR/reference"
mkdir -p "$chart/charts" "$chart/templates"
cp "$2" "$chart/charts/default.tgz"
cp "$TEST_TMPDIR/reference/templates/_helpers.tpl" "$chart/templates/"
cat >"$chart/Chart.yaml" <<'YAML'
apiVersion: v2
name: consumer
version: 1.0.0+build
appVersion: "1.2.3"
dependencies:
  - name: projects-helm-charts-charts-default
    version: 0.2.0
YAML
cat >"$chart/templates/example.yaml" <<'YAML'
{{- range $helper := list "name" "fullname" "chart" "serviceAccountName" "labels" "selectorLabels" }}
{{- $expected := include (printf "reference.%s" $helper) $ }}
{{- $actual := include (printf "alwaldend.v1.%s" $helper) $ }}
{{- if has $helper (list "labels" "selectorLabels") }}
{{- $expected = $expected | fromYaml | toJson }}
{{- $actual = $actual | fromYaml | toJson }}
{{- end }}
{{- if ne $actual $expected }}
{{- fail (printf "%s: expected %q, got %q" $helper $expected $actual) }}
{{- end }}
{{- end }}
apiVersion: v1
kind: ConfigMap
metadata:
  name: {{ include "alwaldend.v1.fullname" . | quote }}
  labels:
    {{- include "alwaldend.v1.labels" . | nindent 4 }}
data:
  account: {{ include "alwaldend.v1.serviceAccountName" . | quote }}
YAML

printf 'serviceAccount:\n  create: true\n' >"$chart/values.yaml"
"$helm" lint "$chart"
render() {
    local release="$1"
    shift
    "$helm" template "$release" "$chart" "$@"
}
render first
render second-consumer
render first --set nameOverride=worker
render first --set fullnameOverride=custom,serviceAccount.name=reader
render first --set serviceAccount.create=false
render first --set serviceAccount.create=false,serviceAccount.name=existing
render first --set-string "nameOverride=$(printf 'x%.0s' {1..70})"
render first --set-string "fullnameOverride=$(printf 'y%.0s' {1..62})-long"
sed -i '/^appVersion:/d' "$chart/Chart.yaml"
render first

# A library consumer can omit the serviceAccount block supplied by helm create.
cat >"$chart/templates/example.yaml" <<'YAML'
apiVersion: v1
kind: ConfigMap
metadata:
  name: example
data:
  account: {{ include "alwaldend.v1.serviceAccountName" . | quote }}
YAML
render first --set serviceAccount=null >"$TEST_TMPDIR/no-account.yaml"
grep -Fxq '  account: "default"' "$TEST_TMPDIR/no-account.yaml"
