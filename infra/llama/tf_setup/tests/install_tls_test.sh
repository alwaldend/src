#!/usr/bin/env bash
set -euo pipefail

export PATH="$TEST_TMPDIR:$PATH"
export RENTAL_HOST=203.0.113.1 RENTAL_PORT=22001
export TLS_BUNDLE="{\"key\":\"fixture\\nkey\",\"login\":\"\$2a\$fixture\"}"
cat >"$TEST_TMPDIR/ssh" <<'SH'
#!/usr/bin/env bash
set -euo pipefail
[[ ! -v TLS_BUNDLE && $* != *fixture* ]]
[[ $* == *StrictHostKeyChecking=yes* && $* == *BatchMode=yes* && $* == *ConnectionAttempts=* ]]
[[ $* == *"-p 22001 root@203.0.113.1 "* ]]
script=${!#}
script=${script//\/etc\/traefik\/dynamic/$TEST_TMPDIR/dynamic}
if [[ -n ${TRUNCATE:-} ]]; then
    head -c 10 | sh -c "$script"
else
    sh -c "$script"
fi
SH
chmod +x "$TEST_TMPDIR/ssh"
bash "$1"
file=$TEST_TMPDIR/dynamic/llama.yaml
[[ $(stat -c %a "$file") == 600 ]]
if TRUNCATE=1 bash "$1"; then exit 1; fi
cmp "$file" <(printf '%s\n' "$TLS_BUNDLE")
TLS_BUNDLE='{"key":"rotated"}' bash "$1"
grep -Fx '{"key":"rotated"}' "$file"
if RENTAL_HOST=-invalid bash "$1"; then exit 1; fi
