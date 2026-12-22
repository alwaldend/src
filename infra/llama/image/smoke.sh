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
