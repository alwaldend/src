#!/usr/bin/env bash
set -euo pipefail

helm="$PWD/$1"
chart="$PWD/$2"
config="$PWD/$3"
export HELM_CACHE_HOME="$TEST_TMPDIR/cache" HELM_CONFIG_HOME="$TEST_TMPDIR/config" HELM_DATA_HOME="$TEST_TMPDIR/data"

template() {
    local release="$1" namespace="$2"
    shift 2
    "$helm" template "$release" "$chart" -n "$namespace" -f "$config" \
        --set vaultCA=fixture,vaultURL=https://example.org,kubernetesAudience=https://example.org:6443 \
        --set certManagerName=controller,certManagerNamespace=certificates,viewerGroup=example-readers "$@"
}

render() {
    local release="$1" namespace="$2" name="$3"
    local result="$TEST_TMPDIR/$release-$namespace.yaml"
    shift 3
    template "$release" "$namespace" "$@" >"$result"
    test "$(grep -Fc "app.kubernetes.io/instance: \"$release\"" "$result")" = 8
    test "$(grep -Fc "  name: \"$name\"" "$result")" = 8
    test "$(grep -Fc "  name: \"$namespace-$name-token-review\"" "$result")" = 3
    grep -Fq "name: \"$namespace-$name-users\"" "$result"
    grep -Fq "resourceNames: [\"$name\"]" "$result"
    grep -Fq 'name: "example-readers"' "$result"
    grep -Fq 'name: "controller"' "$result"
    grep -Fq 'namespace: "certificates"' "$result"
    grep -Fq 'automountServiceAccountToken: false' "$result"
}

render flux-operator-ingress flux-system flux-operator-ingress
render other flux-system other-operator-ingress
render flux-operator-ingress alternate flux-operator-ingress
render custom alternate chosen --set fullnameOverride=chosen

template custom alternate --set serviceAccount.create=false,serviceAccount.name=existing >"$TEST_TMPDIR/existing.yaml"
test "$(grep -Fc 'name: "existing"' "$TEST_TMPDIR/existing.yaml")" = 2
grep -Fq 'resourceNames: ["existing"]' "$TEST_TMPDIR/existing.yaml"
if grep -q '^kind: ServiceAccount$' "$TEST_TMPDIR/existing.yaml"; then
    exit 1
fi
if template custom alternate --set serviceAccount.create=false >"$TEST_TMPDIR/invalid" 2>&1; then
    exit 1
fi
grep -Fq 'serviceAccount.name is required' "$TEST_TMPDIR/invalid"
