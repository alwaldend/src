#!/bin/bash
set -eu
[[ "$SOONG_NINJA" == ninja && "$GOTOOLCHAIN" == local && "$GOWORK" == off && "$GO111MODULE" == off ]]
[[ "$#" == 5 || ("$#" == 6 && "$6" =~ ^-j[1-9][0-9]*$) ]]
[[ "$1" == --build-mode && "$2" == --all-modules && "$3" == "--dir=$PWD" ]]
[[ -d "$HOME" && -d "$TMPDIR" && -d "$OUT_DIR" && "$OUT_DIR" != "$PWD/out" ]]
[[ -z "${USER+x}" && -z "${ANDROID_BUILD_TOP+x}" ]]
if command -v git >/dev/null; then exit 1; fi
chrt -bp 0 "$$"
[[ $(uname -s) == Linux && $(dirname build/soong) == build ]]
[[ $(date +%s%N) =~ ^[0-9]+$ ]]
mkdir -p "$TMPDIR/src"
sed 's/source/edited/' <<<'source content' >"$TMPDIR/src/input.txt"
[[ $(cat "$TMPDIR/src/input.txt") == "edited content" ]]
rm -f "$TMPDIR/src/input.txt"
if [[ -f "$OUT_DIR/intermediate" ]]; then
    echo "Soong fixture reused intermediate" >&2
else
    echo "Soong fixture fresh output" >&2
fi
printf 'scratch\n' >"$OUT_DIR/intermediate"
{
    printf '%s-%s-%s %s %s\n' "$TARGET_PRODUCT" "$TARGET_RELEASE" "$TARGET_BUILD_VARIANT" "$4" "$5"
    printf '%s %s %s %s\n' "$BUILD_NUMBER" "$BUILD_DATETIME" "$BUILD_USERNAME" "$BUILD_HOSTNAME"
    probe.sh
    read -r message <input.txt
    printf '%s\n' "$message"
} >"$OUT_DIR/result.txt"
