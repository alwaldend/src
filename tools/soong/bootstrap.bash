#!/bin/bash
set -eu

export TOP="$PWD"
source build/soong/scripts/microfactory.bash
while (($#)); do
    soong_build_go "$1" "$2"
    shift 2
done
