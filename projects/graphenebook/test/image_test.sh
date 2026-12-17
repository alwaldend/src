#!/bin/bash
set -eu

# The ext4 magic is 56 bytes into the superblock at offset 1024.
[[ $(od -An -tx1 -j1080 -N2 "$1") == " 53 ef" ]]
[[ $(head -c4 "$2") == AVB0 ]]
