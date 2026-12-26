#!/usr/bin/env bash
set -euo pipefail

helm="$PWD/$1"
chart="$PWD/$2"
export HELM_CACHE_HOME="$TEST_TMPDIR/cache" HELM_CONFIG_HOME="$TEST_TMPDIR/config" HELM_DATA_HOME="$TEST_TMPDIR/data"

addresses='addresses=["192.0.2.50/32","192.0.2.60-192.0.2.69"]'
namespaces='namespaces=["traefik","private-apps"]'
"$helm" lint --strict "$chart" --set-json "$addresses" --set-json "$namespaces"

for release in primary secondary; do
    pool="$release-alwaldend-metallb-l2"
    manifest="$TEST_TMPDIR/$release.yaml"
    "$helm" template "$release" "$chart" -n metallb-system --set-json "$addresses" --set-json "$namespaces" >"$manifest"
    test "$(grep -c '^kind:' "$manifest")" = 2
    grep -Fxq 'kind: IPAddressPool' "$manifest"
    grep -Fxq 'kind: L2Advertisement' "$manifest"
    test "$(grep -Fxc '  namespace: "metallb-system"' "$manifest")" = 2
    test "$(grep -Fxc "  name: \"$pool\"" "$manifest")" = 2
    grep -Fxq '  autoAssign: false' "$manifest"
    grep -Fxq '    - 192.0.2.50/32' "$manifest"
    grep -Fxq '    - 192.0.2.60-192.0.2.69' "$manifest"
    grep -Fxq '  serviceAllocation:' "$manifest"
    grep -Fxq '    namespaces:' "$manifest"
    test "$(grep -c '^      - ' "$manifest")" = 2
    grep -Fxq '      - traefik' "$manifest"
    grep -Fxq '      - private-apps' "$manifest"
    test "$(sed -n '/^  ipAddressPools:/,$p' "$manifest")" = "$(printf '  ipAddressPools:\n    - "%s"' "$pool")"
done

reject_values() {
    local field="$1"
    shift
    if "$helm" template invalid "$chart" "$@" >"$TEST_TMPDIR/error" 2>&1; then
        echo "Accepted invalid $field" >&2
        exit 1
    fi
    grep -Fq "$field" "$TEST_TMPDIR/error"
}

reject_values addresses --set-json "$namespaces"
reject_values namespaces --set-json "$addresses"
for invalid in '[]' '[""]' '[" "]' '[123]'; do
    reject_values addresses --set-json "$namespaces" --set-json "addresses=$invalid"
    reject_values namespaces --set-json "$addresses" --set-json "namespaces=$invalid"
done
reject_values addresses --set-json "$namespaces" --set-json 'addresses=["192.0.2.50/32","192.0.2.50/32"]'
reject_values addresses --set-json "$namespaces" --set-json 'addresses=["192.0.2.50"]'
reject_values namespaces --set-json "$addresses" --set-json 'namespaces=["bad.namespace"]'
