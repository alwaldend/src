#!/bin/bash
set -euo pipefail
product=$1
shift
targets=()
for file in "$@"; do
    case "$file" in
    */combined-"$product".ninja) combined="$PWD/$file" ;;
    *.ninja) ;;
    */checkout.lock)
        lock=$(readlink -f "$file")
        ninja="${lock%/*}/checkout/prebuilts/build-tools/linux-x86/bin/ninja"
        ;;
    *) targets+=("$file") ;;
    esac
done
cd "${combined%/out/*}"
# Ninja also accepts queries for files referenced only as inputs.
"$ninja" -o usesphonyoutputs=yes -f "out/${combined##*/}" -t query "${targets[@]}" |
    awk '
        /^[^ ]/ { target = $0 }
        /^  input:/ { target = "" }
        /^  outputs:/ && target { print target, "no build rule"; failed = 1 }
        END { exit failed }
    '
