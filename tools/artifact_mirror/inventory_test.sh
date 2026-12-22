#!/usr/bin/env bash
# Exercise each transfer independently, with local stand-ins for the registries.
set -euo pipefail

mirror=$1
stage="${TEST_UNDECLARED_OUTPUTS_DIR:?}"
fixture="${TEST_TMPDIR:?}"
cat >"$fixture/helm" <<'EOF'
#!/usr/bin/env bash
set -euo pipefail
[[ "$1" == pull && "$3" == --destination ]]
printf abc >"$4/example-1.tgz"
EOF
cat >"$fixture/oras" <<'EOF'
#!/usr/bin/env bash
set -euo pipefail
if [[ "$1" == resolve && "$2" == --oci-layout ]]; then
    printf '%s' "$3" >"$TEST_UNDECLARED_OUTPUTS_DIR/resolved"
    printf '%s\n' sha256:mismatch
    exit 0
fi
[[ "$1" == cp && "$2" == --to-oci-layout && "$3" == example.org/agent@sha256:* ]]
printf '%s' "$3" >"$TEST_UNDECLARED_OUTPUTS_DIR/image-source"
EOF
chmod +x "$fixture/helm" "$fixture/oras"

digest=sha256:ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad
chart="\"charts\":[{\"name\":\"example\",\"version\":\"1\",\"source\":\"example.tgz\",\"digest\":\"$digest\"}]"
image="\"images\":[{\"repository\":\"example.org/agent\",\"tag\":\"1\",\"digest\":\"$digest\"}]"
function pull_inventory() {
    printf '%s' "$1" >"$fixture/pins.json"
    "$mirror" pull --inventory "$fixture/pins.json" --directory "$stage" --helm "$2" --oras "$3"
}

pull_inventory "{$image}" "$fixture/unused" "$fixture/oras"
[[ "$(cat "$stage/image-source")" == "example.org/agent@$digest" ]]
[[ ! -d "$stage/charts" ]]
pull_inventory "{$chart}" "$fixture/helm" "$fixture/unused"
[[ "$(cat "$stage/charts/example-1.tgz")" == abc ]]
pull_inventory "{$chart,$image}" "$fixture/helm" "$fixture/oras"

for invalid in '{}' '{"images":[{"repository":"../..","tag":"1"}]}' "{${chart/$digest/invalid}}"; do
    if pull_inventory "$invalid" "$fixture/helm" "$fixture/oras"; then
        echo "Unexpected success for invalid pins" >&2
        exit 1
    fi
done

# A single publication must fetch the pin and reject a corrupt layout before login.
printf '%s' "{$image}" >"$fixture/pins.json"
: >"$stage/image-source"
if FORGEJO_API_TOKEN=offline FORGEJO_HOST=https://127.0.0.1:1 \
    "$mirror" push --pull --owner example --inventory "$fixture/pins.json" \
    --oras "$fixture/oras" --directory "$stage" >"$fixture/result" 2>&1; then
    echo "Unexpected publication of a corrupt image" >&2
    exit 1
fi
[[ "$(cat "$stage/image-source")" == "example.org/agent@$digest" ]]
grep -q 'check staged image: digest mismatch' "$fixture/result"

# A local layout is checked without fetching its destination as an upstream.
: >"$stage/image-source"
if FORGEJO_API_TOKEN=offline FORGEJO_HOST=https://127.0.0.1:1 \
    "$mirror" push --layout "$stage/local" --owner example --inventory "$fixture/pins.json" \
    --oras "$fixture/oras" --directory "$stage" >"$fixture/result" 2>&1; then
    echo "Unexpected publication of a corrupt local image" >&2
    exit 1
fi
[[ ! -s "$stage/image-source" ]]
grep -q 'check staged image: digest mismatch' "$fixture/result"
[[ "$(cat "$stage/resolved")" == "$stage/local@$digest" ]]
