#!/usr/bin/env bash
# Build and boot the public guest with disposable storage before publication.
set -euo pipefail

ops=$(realpath "$1")
server=$(realpath "$2")
profile=$(realpath "$3")
name=$4
cd "$BUILD_WORKSPACE_DIRECTORY"
mkdir -p out
work=$(mktemp -d "$PWD/out/$name.XXXXXXXX")
cd "$work"
export OPS_HOME="$work/home" TMPDIR="$work"
mkdir home seed
printf 'alwaldend.com ACME state\n' >seed/website-acme-volume

# Without a matching local volume OPS rewrites the mount as a host share.
"$ops" volume create site-acme --nanos-version 0.1.56 -s 64m -d "$work/seed"
"$ops" build --config "$profile" "$server"
qemu-img convert -f raw -O qcow2 -c "home/.ops/images/$name" "$name.qcow2"
qemu-img convert -f raw -O qcow2 -c home/.ops/volumes/site-acme:*.raw site-acme.qcow2
qemu-img check "$name.qcow2"
qemu-img check site-acme.qcow2

# Keep the seed untouched and prevent the test guest from contacting public ACME.
status=0
timeout 40 qemu-system-x86_64 -accel tcg -cpu max -m 2048 -smp 2 \
    -display none -serial stdio -monitor none -no-reboot -snapshot \
    -drive file="$name.qcow2",format=qcow2,if=virtio \
    -drive file=site-acme.qcow2,format=qcow2,if=virtio \
    -nic user,model=virtio-net-pci,restrict=on >boot.log 2>&1 || status=$?
if [[ "$status" != 124 ]] || ! grep -q 'Listening on HTTPS port 443 .* with persistent ACME storage' boot.log; then
    echo "$name boot failed. Inspect $work/boot.log" >&2
    exit 1
fi
printf 'Verified %s images in %s\n' "$name" "$work"
