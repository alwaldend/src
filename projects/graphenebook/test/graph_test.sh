#!/bin/bash
set -eu
for file in "$@"; do
    case "$file" in
    */combined-aosp_x86_64.ninja) combined="$PWD/$file" ;;
    */bin/ninja) ninja="$PWD/$file" ;;
    */lib64/libc++.so) export LD_LIBRARY_PATH="$PWD/${file%/*}" ;;
    esac
done
cd "${combined%/out/*}"
"$ninja" -o usesphonyoutputs=yes -f "out/${combined##*/}" -t query systemimage
