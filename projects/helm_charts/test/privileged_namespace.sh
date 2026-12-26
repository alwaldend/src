#!/usr/bin/env bash
set -euo pipefail

helm="$PWD/$1"
chart="$PWD/$2"
export HELM_CACHE_HOME="$TEST_TMPDIR/cache" HELM_CONFIG_HOME="$TEST_TMPDIR/config" HELM_DATA_HOME="$TEST_TMPDIR/data"

"$helm" lint "$chart" --namespace kube-system --set-string fullnameOverride=traefik

for target in traefik metallb-system; do
    manifest="$TEST_TMPDIR/$target.yaml"
    "$helm" template "$target-namespace" "$chart" -n kube-system --set-string "fullnameOverride=$target" >"$manifest"
    test "$(grep -c '^kind:' "$manifest")" = 1
    grep -Fxq 'kind: Namespace' "$manifest"
    grep -Fxq "  name: \"$target\"" "$manifest"
    grep -Fxq "    app.kubernetes.io/instance: \"$target-namespace\"" "$manifest"
    grep -Fxq '    helm.sh/resource-policy: keep' "$manifest"
    test "$(grep -c 'pod-security.kubernetes.io/' "$manifest")" = 1
    grep -Fxq '    pod-security.kubernetes.io/enforce: privileged' "$manifest"
done

reject_target() {
    if "$helm" template invalid "$chart" -n management "$@" >"$TEST_TMPDIR/error" 2>&1; then
        echo "Accepted unsafe namespace $*" >&2
        exit 1
    fi
    grep -Fq 'fullnameOverride' "$TEST_TMPDIR/error"
}

reject_target
for target in '' default kube-system kube-public management app.example INVALID -invalid invalid- "$(printf '%064d' 1)"; do
    reject_target --set-string "fullnameOverride=$target"
done
