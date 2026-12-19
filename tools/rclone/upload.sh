#!/usr/bin/env bash
# The rule supplies the client, flags and destination. Only local mode accepts runtime arguments.
set -euo pipefail

usage() {
    echo 'Usage: bazel run //package:upload -- [--path relative/path] FILE' >&2
    exit 2
}

client=()
while [[ $1 != -- ]]; do
    client+=("$1")
    shift
done
input=$2
path=$3
shift 3
if [[ $input == --local ]]; then
    case $# in
    1)
        source_file=$1
        relative=${1##*/}
        ;;
    3)
        if [[ $1 == --path ]]; then
            relative=$2
            source_file=$3
        elif [[ $2 == --path ]]; then
            source_file=$1
            relative=$3
        else
            usage
        fi
        ;;
    *) usage ;;
    esac
    case "/$relative/" in
    *//* | */./* | */../* | *\\* | *[[:cntrl:]]*) usage ;;
    esac
    if [[ $source_file != /* ]]; then
        source_file="${BUILD_WORKING_DIRECTORY:?}/$source_file"
    fi
    if [[ ! -f $source_file ]]; then
        echo 'Upload requires one regular file' >&2
        exit 2
    fi
    # An editor may save again while rclone is reading the file.
    input=$(mktemp)
    trap 'rm -f -- "$input"' EXIT
    cp -- "$source_file" "$input"
    path="$path/$relative"
elif (($#)); then
    usage
fi

filename=${path##*/}
stem=$filename
suffix=
if [[ "$filename" == ?*.* ]]; then
    stem=${filename%.*}
    suffix=.${filename##*.}
fi
checksum=$(sha256sum <"$input")
checksum=${checksum%% *}
destination="$path/$stem.$checksum$suffix"
printf 'Publishing %s\n' "$destination" >&2
"${client[@]}" -- "$input" "$destination"

# Encode the key byte by byte for a file URL, preserving path separators.
export LC_ALL=C
key=${destination#*/}
url=file:///srv/repo-bucket/
for ((i = 0; i < ${#key}; i++)); do
    byte=${key:i:1}
    case "$byte" in
    [a-zA-Z0-9._~/-]) url+=$byte ;;
    *) printf -v url '%s%%%02X' "$url" "'$byte" ;;
    esac
done
printf '    sha256 = "%s",\n    urls = ["%s"],\n' "$checksum" "$url"
