#!/usr/bin/env bash
# Check the two standalone OCI layouts before converting them for Talos.
set -euo pipefail

layout_manifest() {
    local layout=$1 digest
    digest=$("$jq" -er 'select(.manifests | length == 1) | .manifests[0].digest' "$layout/index.json") || return 1
    printf '%s/blobs/sha256/%s' "$layout" "${digest#sha256:}"
}

jq=$1
runtime=$(layout_manifest "$2")
shift 2
for layout in "$@"; do
    manifest=$(layout_manifest "$layout")
    "$jq" -e --slurp '
        .[1].schemaVersion == 2 and
        ((.[1].layers | length) > (.[0].layers | length)) and
        (.[1].layers[:(.[0].layers | length)] == .[0].layers)
    ' "$runtime" "$manifest" >/dev/null
    while read -r digest; do
        test -s "$layout/blobs/sha256/${digest#sha256:}"
    done < <("$jq" -r '.config.digest, .layers[].digest' "$manifest")
done
