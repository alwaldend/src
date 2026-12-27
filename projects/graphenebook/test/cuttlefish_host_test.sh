#!/bin/bash
set -euo pipefail

tar -xzf "$1" -C "$TEST_TMPDIR"
cd "$TEST_TMPDIR"

for tool in bin/launch_cvd bin/assemble_cvd bin/run_cvd; do
    if [[ ! -f "$tool" || ! -x "$tool" ]]; then
        echo "Missing executable $tool" >&2
        exit 1
    fi
done

for config in \
    etc/cvd_config/cvd_config_desktop.json \
    etc/virtio_input_configs/desktop_keyboard.json \
    etc/domkey_mapping_configs/domkey_mapping.json; do
    if [[ ! -s "$config" ]]; then
        echo "Missing desktop configuration $config" >&2
        exit 1
    fi
done

bin/crosvm version | grep -F 'crosvm '
bin/adb version | grep -F 'Android Debug Bridge version'
