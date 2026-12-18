#!/bin/bash
set -eu
for file in "$@"; do
    case "$file" in
    */combined-aosp_x86_64.ninja) combined="$PWD/$file" ;;
    */checkout.lock)
        lock=$(readlink -f "$file")
        ninja="${lock%/*}/checkout/prebuilts/build-tools/linux-x86/bin/ninja"
        ;;
    esac
done
cd "${combined%/out/*}"
"$ninja" -o usesphonyoutputs=yes -f "out/${combined##*/}" -t query systemimage
