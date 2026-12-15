#!/usr/bin/env bash
# Package the pinned Nanos release in the Bazel action's scratch directory.
set -euo pipefail

ops=$(realpath "$1")
binary=$(realpath "$2")
profile=$(realpath "$3")
nanos=$(realpath "$4")
common=$(realpath "$5")
disk="$PWD/$6"
version=$(basename "$nanos" .tar.gz)

work=$(mktemp -d "$(dirname "$disk")/ops.XXXXXXXX")
trap 'rm -rf "$work"' EXIT
cd "$work"
export OPS_HOME="$work/home" TMPDIR="$work"
mkdir -p "home/.ops/$version"
tar -xzf "$nanos" -C "home/.ops/$version"
# OPS reads the local version when its startup update check is offline.
printf '%s' "$version" >home/.ops/latest.txt
cp "$common" home/.ops/common.tar.gz

env -i HOME="$OPS_HOME" OPS_HOME="$OPS_HOME" TMPDIR="$TMPDIR" PATH="$PATH" \
    "$ops" build --nanos-version "$version" --config "$profile" --imagename guest "$binary"
qemu-img convert -f raw -O qcow2 -o cluster_size=2M -c home/.ops/images/guest "$disk"
qemu-img check "$disk"

cd "$(dirname "$disk")"
sha256sum "$(basename "$disk")" >"$disk.sha256"
