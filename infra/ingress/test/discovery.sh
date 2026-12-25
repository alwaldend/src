#!/usr/bin/env bash
set -euo pipefail

helm="$PWD/$1"
chart="$PWD/$2"
export HELM_CACHE_HOME="$TEST_TMPDIR/cache" HELM_CONFIG_HOME="$TEST_TMPDIR/config" HELM_DATA_HOME="$TEST_TMPDIR/data"

"$helm" lint "$chart"
check_release() {
    local release="$1" name="$2" result="$TEST_TMPDIR/$1.yaml"
    shift 2
    "$helm" template "$release" "$chart" --namespace example "$@" | tr -d '"' >"$result"
    test "$(grep -c '^kind:' "$result")" = 4
    test "$(grep -c '^automountServiceAccountToken: false$' "$result")" = 2
    test "$(grep -c 'namespace: example$' "$result")" = 6
    test "$(grep -c "app.kubernetes.io/instance: $release$" "$result")" = 4
    test "$(grep -c "^  name: $name$" "$result")" = 3
    for suffix in public dc1; do
        grep -Fxq "  name: $name-$suffix" "$result"
        grep -Fxq "    name: $name-$suffix" "$result"
    done
    test "$(grep -Fc 'verbs: [get, list, watch]' "$result")" = 3
}
check_release discovery discovery
check_release second second-discovery
check_release custom chosen --set fullnameOverride=chosen

"$helm" template discovery "$chart" --set 'serviceAccounts={private}' | tr -d '"' >"$TEST_TMPDIR/override.yaml"
test "$(grep -c 'name: discovery-private$' "$TEST_TMPDIR/override.yaml")" = 2
test "$(grep -c '^kind: ServiceAccount$' "$TEST_TMPDIR/override.yaml")" = 1

for invalid in '[]' '["dup","dup"]' '[""]' "[\"$(printf 'a%.0s' {1..250})\"]"; do
    if "$helm" template discovery "$chart" --set-json "serviceAccounts=$invalid" >/dev/null 2>&1; then
        echo "accepted invalid account suffixes: $invalid" >&2
        exit 1
    fi
done
