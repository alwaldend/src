#!/usr/bin/env bash
# Inspect every layer before starting the packaged backend without a network or GPU.
set -euo pipefail

layout="$1"
manifest() {
    local digest
    digest=$(jq -er '.manifests[0].digest | split(":")[1]' "$1/index.json")
    jq -r '.layers[].digest | split(":")[1]' "$1/blobs/sha256/$digest"
}

mapfile -t layers < <(manifest "$layout")
mapfile -t base < <(manifest "$2")
[[ ${#base[@]} -gt 0 && ${layers[*]:0:${#base[@]}} == "${base[*]}" ]] || {
    echo "Expected the shared Ubuntu base" >&2
    exit 1
}
digest=$(jq -er '.manifests[0].digest | split(":")[1]' "$layout/index.json")
jq -e --argjson count "$3" '.layers[-$count:] | length == $count and
    all(.mediaType == "application/vnd.oci.image.layer.v1.tar+zstd")' \
    "$layout/blobs/sha256/$digest" >/dev/null || {
    echo "Expected Zstandard compression for all worker file layers" >&2
    exit 1
}
for digest in "${layers[@]}"; do
    tar -tf "$layout/blobs/sha256/$digest" | awk '
        /[.](safetensors|ckpt|gguf)$/ || /\/(nvcc|jupyter-notebook|jupyter-lab)$/ || /\/(site|dist)-packages\/(notebook|jupyterlab|comfyui_workflow_templates_media_[^/]+)\// {
            if (!found++) print "Unwanted worker payload:", $0
        }
        END { exit found > 0 ? 1 : 0 }
    '
done

podman run --rm --network=none --http-proxy=false --entrypoint /bin/bash "oci:$(realpath "$layout")" -euc '
    test -s "$SSL_CERT_FILE"
    command -v sshd
    command -v traefik
    ssh-keygen -q -t ed25519 -N "" -f /tmp/client
    export SSH_PUBLIC_KEY="$(cat /tmp/client.pub)"
    IMAGEGEN_PROFILE=flux /opt/imagegen/worker &
    worker=$!
    trap "kill $worker" EXIT
    for attempt in {1..50}; do
        test -s /etc/ssh/ssh_host_ed25519_key.pub && break
        sleep 0.1
    done
    echo "127.0.0.1 $(cat /etc/ssh/ssh_host_ed25519_key.pub)" >/tmp/known_hosts
    ssh -i /tmp/client -o BatchMode=yes -o ConnectionAttempts=5 -o StrictHostKeyChecking=yes \
        -o UserKnownHostsFile=/tmp/known_hosts root@127.0.0.1 "test -x /opt/imagegen/worker"
    cd /opt/ComfyUI
    python3 -c "import torch, torchvision, av, sqlite3; assert torch.version.cuda == \"13.0\"; assert torchvision.version.cuda == 13000"
    packages=/usr/local/lib/python3.12/dist-packages
    test -x "$packages/torch/bin/torch_shm_manager"
    "$packages/torch/bin/ptxas" --version
    "$packages/triton/backends/nvidia/bin/ptxas" --version
    python3 -c "import importlib.util; assert importlib.util.find_spec(\"matplotlib\") is None"
    PYTHONPATH=/opt/imagegen/python python3 -c "
import matplotlib, numpy, pywt
assert all(m.__file__.startswith(\"/opt/imagegen/python/\") for m in (matplotlib, numpy, pywt))
"
    port=$(python3 -c "import json; print(json.load(open(\"/opt/imagegen/config.json\"))[\"port\"])")
    python3 main.py --cpu --offline --disable-all-custom-nodes --port "$port" >/tmp/comfy.log 2>&1 &
    backend=$!
    trap "kill $worker $backend 2>/dev/null || true" EXIT
    for attempt in {1..120}; do
        if ! kill -0 "$backend"; then
            cat /tmp/comfy.log >&2
            exit 1
        fi
        if (echo >/dev/tcp/127.0.0.1/"$port") 2>/dev/null; then
            break
        fi
        sleep 1
    done
    cat /tmp/comfy.log
    if grep -Fq "[ERROR]" /tmp/comfy.log; then
        exit 1
    fi
    python3 -c "
import json
from urllib.request import build_opener, ProxyHandler
urlopen = build_opener(ProxyHandler({})).open
with urlopen(\"http://127.0.0.1:$port/\", timeout=10) as page:
    assert b\"<html\" in page.read().lower()
with urlopen(\"http://127.0.0.1:$port/object_info\", timeout=30) as reply:
    nodes = json.load(reply)
    assert {\"KSampler\", \"CLIPTextEncode\", \"VAEDecode\"} <= nodes.keys()
    print(len(nodes), \"ComfyUI nodes available\")
"
'
