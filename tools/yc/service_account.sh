#!/usr/bin/env bash
set -euo pipefail

binary=$1
shift
: "${YC_SERVICE_ACCOUNT_KEY_FILE:?}" "${YC_CLOUD_ID:?}" "${YC_FOLDER_ID:?}"
umask 077
profile_home=$(mktemp -d)
trap 'rm -rf -- "$profile_home"' EXIT

# Keep credentials, logs and command history separate from the caller's profile.
run_yc() {
    env -i PATH="$PATH" HOME="$profile_home" RUNFILES_DIR="${RUNFILES_DIR:-}" "$binary" "$@"
}
run_yc config profile create component >/dev/null
run_yc config set service-account-key "$YC_SERVICE_ACCOUNT_KEY_FILE"
run_yc config set cloud-id "$YC_CLOUD_ID"
run_yc config set folder-id "$YC_FOLDER_ID"
run_yc "$@"
