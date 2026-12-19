#!/usr/bin/env bash
set -euo pipefail

uploader="$PWD/tools/rclone/upload.sh"
cd "$TEST_TMPDIR"
printf 'abc' >rclone_input
digest=ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad
for path in 'a.b/nested/file.txt' 'dir with spaces/projection.rgba.gz' 'plain'; do
    filename=${path##*/}
    case "$filename" in
    file.txt) expected="file.$digest.txt" ;;
    projection.rgba.gz) expected="projection.rgba.$digest.gz" ;;
    plain) expected="plain.$digest" ;;
    esac
    actual=$("$uploader" /usr/bin/echo copyto -- rclone_input "remote:bucket/src/$path" | sed -n 1p)
    [[ "$actual" == "copyto -- rclone_input remote:bucket/src/$path/$expected" ]]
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
[[ $(cat destination) == "remote:bucket/src/data/blender/local file.blend/local file.$digest.blend" ]]
[[ "$pin" == *"local%20file.blend/local%20file.$digest.blend"* ]]
pin=$(upload --path assets/test.rgba.gz "$PWD/work/local file.blend")
[[ $(cat destination) == "remote:bucket/src/data/blender/assets/test.rgba.gz/test.rgba.$digest.gz" ]]
[[ "$pin" == *"sha256 = \"$digest\""* ]]
[[ "$pin" == *"file:///srv/repo-bucket/src/data/blender/assets/test.rgba.gz/test.rgba.$digest.gz"* ]]
printf untouched >destination
for bad in '' '/absolute' 'a/../b' 'a/./b' 'a//b' 'a/' 'a\b' $'a\nb'; do
    if upload "local file.blend" --path "$bad"; then exit 1; fi
done
[[ $(cat destination) == untouched ]]
if "$uploader" /usr/bin/false copyto -- --local remote:bucket/src/data/blender "local file.blend" >pin; then exit 1; fi
[[ ! -s pin ]]
