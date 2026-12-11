#!/bin/sh
set -eu

for _ in $(seq 1 180); do
    if phase=$(timeout 8 ./talosctl --nodes "$TALOS_INSTALL_ADDRESS" --endpoints "$TALOS_INSTALL_ADDRESS" get UnattendedInstallStatuses.runtime.talos.dev unattended-install --insecure -o 'jsonpath={.spec.phase}' 2>/dev/null); then
        case "$phase" in
        installed) exit 0 ;;
        failed)
            printf '%s\n' 'Talos unattended installation failed' >&2
            exit 1
            ;;
        esac
    fi
    sleep 5
done
printf '%s\n' 'Talos installation did not reach the installed phase' >&2
exit 1
