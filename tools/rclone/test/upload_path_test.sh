#!/usr/bin/env bash
set -euo pipefail

uploader="$PWD/tools/rclone/upload.sh"
cd "$TEST_TMPDIR"
printf 'abc' >rclone_input
integrity=sha256-ungWv48Bz+pBQUDeXa4iI7ADYaOWF3qctBD/YfIAFa0=
directory=sha256-ungWv48Bz-pBQUDeXa4iI7ADYaOWF3qctBD_YfIAFa0
# Compare the uploader's actual destination with the extension's key.
(($# > 0))
for key in "$@"; do
    path=${key%/*/*}
    path=${path#src/}
    actual=$("$uploader" /usr/bin/echo copyto -- rclone_input "remote:bucket/src/$path")
    [[ "${actual%%$'\n'*}" == "copyto -- rclone_input remote:bucket/$key" ]]
    [[ "$actual" == *"path = \"$path\""* ]]
done

mkdir -p work
export BUILD_WORKING_DIRECTORY="$PWD/work"
printf 'abc' >"work/local file.blend"
cat >client <<'CLIENT'
#!/usr/bin/env bash
set -eu
[[ "$1" == copyto && "$2" == -- ]]
cmp "$3" "$BUILD_WORKING_DIRECTORY/local file.blend"
printf '%s' "$4" >destination
CLIENT
chmod +x client
upload() {
    "$uploader" ./client copyto -- --local remote:bucket/src/data/blender "$@"
}
pin=$(upload "local file.blend")
[[ $(cat destination) == "remote:bucket/src/data/blender/local file.blend/$directory/local file.blend" ]]
[[ "$pin" == *'path = "data/blender/local file.blend"'* ]]
pin=$(upload --path assets/test.rgba.gz "$PWD/work/local file.blend")
[[ $(cat destination) == "remote:bucket/src/data/blender/assets/test.rgba.gz/$directory/test.rgba.gz" ]]
[[ "$pin" == *"integrity = \"$integrity\""* ]]
[[ "$pin" == *'path = "data/blender/assets/test.rgba.gz"'* ]]
[[ "$pin" != *"src/"* && "$pin" != *"key ="* ]]
printf untouched >destination
for bad in '' '/absolute' 'a/../b' 'a/./b' 'a//b' 'a/' 'a\b' $'a\nb'; do
    if upload "local file.blend" --path "$bad"; then exit 1; fi
done
[[ $(cat destination) == untouched ]]
if "$uploader" /usr/bin/false copyto -- --local remote:bucket/src/data/blender "local file.blend" >pin; then exit 1; fi
[[ ! -s pin ]]
