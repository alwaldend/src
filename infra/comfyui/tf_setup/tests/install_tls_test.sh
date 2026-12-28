#!/usr/bin/env bash
set -euo pipefail

export PATH="$TEST_TMPDIR:$PATH"
export RENTAL_HOST=203.0.113.1 RENTAL_PORT=22001
export TLS_BUNDLE="{\"private_key\":\"fixture\\nkey\",\"login\":\"fixture:\$2a\$hash\"}"
cat >"$TEST_TMPDIR/ssh" <<'SH'
#!/usr/bin/env bash
set -euo pipefail
[[ ! -v TLS_BUNDLE && $* != *fixture* ]]
[[ $* == *StrictHostKeyChecking=yes* && $* == *BatchMode=yes* && $* == *ForwardAgent=no* ]]
[[ $* == *"-p 22001 root@203.0.113.1 /opt/imagegen/worker install-tls" ]]
cat >"$TEST_TMPDIR/received"
exit "${SSH_STATUS:-0}"
SH
chmod +x "$TEST_TMPDIR/ssh"
bash "$1"
cmp "$TEST_TMPDIR/received" <(printf '%s\n' "$TLS_BUNDLE")
if SSH_STATUS=255 bash "$1"; then exit 1; fi
if RENTAL_HOST=-invalid bash "$1"; then exit 1; fi
if RENTAL_PORT=65536 bash "$1"; then exit 1; fi
