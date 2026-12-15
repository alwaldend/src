#!/usr/bin/env bash
# Verify the declared image without modifying it or contacting cloud services.
set -euo pipefail

cd "$(dirname "$1")"
disk=$(basename "$1")
sha256sum --check "$disk.sha256"
log="$TEST_UNDECLARED_OUTPUTS_DIR/boot.log"
export TMPDIR="$TEST_TMPDIR"

# A restricted network has no metadata service. The server must wait for config.
status=0
timeout 35 qemu-system-x86_64 -accel tcg -cpu max -m 1024 -smp 2 \
    -display none -serial stdio -monitor none -no-reboot -snapshot \
    -drive "file=$disk,format=qcow2,if=virtio" \
    -nic user,model=virtio-net-pci,restrict=on >"$log" 2>&1 || status=$?
if [[ "$status" != 124 ]] || ! grep -q 'static-site: configuration unavailable' "$log"; then
    echo "Static site boot failed. Inspect boot.log in the test outputs." >&2
    tail -n 15 "$log" >&2
    exit 1
fi
