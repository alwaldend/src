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
integrity="sha256-$(openssl dgst -sha256 -binary <"$input" | base64)"
directory=${integrity%=}
directory=${directory//+/-}
directory=${directory//\//_}
destination="$path/$directory/$filename"
printf 'Publishing %s\n' "$destination" >&2
"${client[@]}" -- "$input" "$destination"

# Print a Starlark string literal, preserving spaces and non-ASCII names.
logical=${path#*/src/}
logical=${logical//\"/\\\"}
printf '    path = "%s",\n    integrity = "%s",\n' "$logical" "$integrity"
