#!/usr/bin/env bash
set -euo pipefail

[[ $RENTAL_HOST =~ ^[a-zA-Z0-9][a-zA-Z0-9.-]*$ ]]
[[ $RENTAL_PORT =~ ^[1-9][0-9]{0,4}$ && $RENTAL_PORT -le 65535 ]]
bundle=${TLS_BUNDLE:?missing Traefik configuration}
unset TLS_BUNDLE

# A single JSON line lets read reject a truncated transfer before touching the file.
printf '%s\n' "$bundle" | timeout 180 ssh -o BatchMode=yes -o StrictHostKeyChecking=yes -o ForwardAgent=no \
    -o ClearAllForwardings=yes -o ConnectionAttempts=30 -o ConnectTimeout=5 \
    -p "$RENTAL_PORT" "root@$RENTAL_HOST" '
    set -eu
    IFS= read -r config
    umask 077
    mkdir -p /etc/traefik/dynamic
    cd /etc/traefik/dynamic
    tmp=$(mktemp .incoming.XXXXXXXX)
    trap "rm -f -- $tmp" EXIT
    printf "%s\n" "$config" >"$tmp"
    mv -f "$tmp" llama.yaml
'
