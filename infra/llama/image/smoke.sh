#!/usr/bin/env bash
set -euo pipefail

image="oci:$PWD/$1"
podman run --rm --network=none "$image" --version
podman run --rm --network=none --entrypoint /bin/bash "$image" -ec '
    for tool in base64 gzip mktemp nohup llama llama-server traefik llama-entrypoint; do
        command -v "$tool"
    done
    test -s "$LLAMA_ARG_STATIC_PATH/index.html"
    traefik version
    llama-server --version
    test "$SSL_CERT_FILE" = /etc/ssl/certs/ca-certificates.crt
    grep -q "BEGIN CERTIFICATE" "$SSL_CERT_FILE"
    if llama-entrypoint --offline --device CUDA0 -hf test/model >/tmp/worker.log 2>&1; then
        exit 1
    fi
    grep -F "invalid device: CUDA0" /tmp/worker.log
'

# Use loopback only. Hold the model process open while testing the real entrypoint.
podman run --rm --network=none --entrypoint /bin/bash "$image" -euc '
    ssh-keygen -q -t ed25519 -N "" -f /tmp/client
    export SSH_PUBLIC_KEY="$(cat /tmp/client.pub)"
    export LLAMA_BOOT="$(printf "{}" | base64 -w0)"
    printf "#!/bin/sh\nexec sleep 60\n" >/tmp/llama-server
    chmod +x /tmp/llama-server
    PATH=/tmp:$PATH llama-entrypoint &
    worker=$!
    trap "kill $worker" EXIT
    for attempt in {1..50}; do
        test -s /etc/ssh/ssh_host_ed25519_key.pub && break
        sleep 0.1
    done
    echo "127.0.0.1 $(cat /etc/ssh/ssh_host_ed25519_key.pub)" >/tmp/known_hosts
    ssh -i /tmp/client -o BatchMode=yes -o ConnectionAttempts=5 -o StrictHostKeyChecking=yes \
        -o UserKnownHostsFile=/tmp/known_hosts root@127.0.0.1 "test \"\$(id -u)\" = 0"
'
