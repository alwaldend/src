#!/bin/bash
set -eu

# The ext4 magic is 56 bytes into the superblock at offset 1024.
[[ $(od -An -tx1 -j1080 -N2 "$1") == " 53 ef" ]]
[[ $(head -c4 "$2") == AVB0 ]]

# Verify the system key and hash tree against the chained partition descriptor.
lock=$(readlink -f "$3")
"${lock%/*}/checkout/external/avb/avbtool.py" verify_image --image "$2" --follow_chain_partitions
