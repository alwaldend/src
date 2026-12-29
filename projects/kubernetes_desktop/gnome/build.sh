#!/usr/bin/env bash
# Build the system image and export the flat cache consumed by talosctl.
set -euo pipefail

cache="$PWD/$1"
base=$(podman pull --quiet "oci:$PWD/$2")
reference=$(cat "$3")
shift 3
[[ "$reference" =~ ^([a-z0-9.-]+/[a-z0-9._-]+):([a-zA-Z0-9._-]+)$ ]]
repo="${BASH_REMATCH[1]}"
tag="${BASH_REMATCH[2]}"

# Use a private context containing only the declared image inputs.
mkdir -p "$cache"
work=$(mktemp -d "$cache/work.XXXXXXXX")
trap 'rm -rf -- "$work"' EXIT
mkdir "$work/context"
cp -L "$@" "$work/context/"
podman build --pull=never --layers --iidfile "$work/id" \
    --build-arg "BASE=$base" "$work/context"
podman push --format oci --compress "$(cat "$work/id")" "dir:$work/export"

# Talos serves manifests by tag and digest. Layer and config blobs are
# shared by all references and use a dash as their digest separator.
manifests="$cache/manifests/$repo"
mkdir -p "$cache/blob" "$manifests"/{digest,reference}
for file in "$work"/export/*; do
    name=${file##*/}
    if [[ "$name" =~ ^[0-9a-f]{64}$ ]]; then
        mv "$file" "$cache/blob/sha256-$name"
    fi
done
manifest="$work/export/manifest.json"
digest=$(sha256sum "$manifest")
cp "$manifest" "$manifests/reference/$tag"
mv "$manifest" "$manifests/digest/sha256-${digest%% *}"

# A new image changes the pod template. Reapplying the same digest leaves
# the current desktop alone.
cat >"$cache/kustomization.yaml" <<EOF
apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
resources: [dev]
images:
  - name: $repo
    digest: sha256:${digest%% *}
EOF
