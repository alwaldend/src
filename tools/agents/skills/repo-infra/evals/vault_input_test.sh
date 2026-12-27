#!/usr/bin/env bash
set -euo pipefail

# Exercise the documented command in a clean shell with only the stub on PATH.
example=$(awk '
    /^## / {credential = ($0 == "## Set up a component credential")}
    credential && /^```bash$/ {inside = 1; next}
    inside && /^```$/ {exit}
    inside {print}
' "$1")
cd "${TEST_TMPDIR:?}"
mkdir bin
printf '#!%s\n' "$BASH" >bin/bazel
cat >>bin/bazel <<'EOF'
set -eu
IFS= read -r -d '' input || true
printf '%s' "$input" >"$HOME/received"
if [[ -v component_token ]]; then
    echo "Credential variable inherited by the consumer" >&2
    exit 90
fi
[[ $# == 5 && $* == 'run //infra/<component>:vault.kv_put -- <logical-path> <field>=-' ]]
exit "$CONSUMER_STATUS"
EOF
chmod +x bin/bazel

token='  dummy\input %s  '
check_input() {
    local name=$1 input=$2 expected=$3 status=0
    mkdir "$name"
    printf '%s' "$input" | env -i HOME="$PWD/$name" PATH="$PWD/bin" \
        component_token=previous CONSUMER_STATUS="${4:-0}" \
        "$BASH" --noprofile --norc -raxc "$example" >"$name/output" 2>&1 || status=$?
    if [[ $status != "$expected" ]] || grep -Fq 'dummy' "$name/output"; then
        echo "$name: unexpected output or status $status (expected $expected)" >&2
        exit 1
    fi
}

check_input literal "$token"$'\n' 0
cmp <(printf '%s' "$token") literal/received
check_input failure "$token"$'\n' 17 17
check_input empty $'\n' 1
check_input eof '' 1
# Bash assigns the partial line even though read returns failure at EOF.
check_input partial "$token" 1
[[ ! -e empty/received && ! -e eof/received && ! -e partial/received ]]
