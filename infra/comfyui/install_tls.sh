#!/usr/bin/env bash
set -euo pipefail

[[ $RENTAL_HOST =~ ^[0-9]+(\.[0-9]+){3}$ ]]
[[ $RENTAL_PORT =~ ^[1-9][0-9]{0,4}$ && $RENTAL_PORT -le 65535 ]]
bundle=${TLS_BUNDLE:?missing rental certificate}
unset TLS_BUNDLE

printf '%s\n' "$bundle" | timeout 180 ssh -o BatchMode=yes -o StrictHostKeyChecking=yes -o ForwardAgent=no \
    -o ClearAllForwardings=yes -o ConnectionAttempts=30 -o ConnectTimeout=5 \
    -p "$RENTAL_PORT" "root@$RENTAL_HOST" /opt/imagegen/worker install-tls
