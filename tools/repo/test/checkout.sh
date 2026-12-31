#!/usr/bin/env bash
# Exercise repository fetching in a separate consumer workspace.
set -euo pipefail

root="${BUILD_WORKSPACE_DIRECTORY:?run with bazel run}"
mkdir -p "$root/out/repo"
work="$(mktemp -d "$root/out/repo/checkout.XXXXXXXX")"
echo "Test workspace: $work"
export GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null GIT_TERMINAL_PROMPT=0
mkdir -p "$work/consumer"
export GIT_AUTHOR_NAME=fixture GIT_AUTHOR_EMAIL=fixture@example.invalid
export GIT_COMMITTER_NAME="$GIT_AUTHOR_NAME" GIT_COMMITTER_EMAIL="$GIT_AUTHOR_EMAIL"

git init -q -b main "$work/project"
echo "synced" >"$work/project/message"
ln -s missing "$work/project/dangling"
echo 'fail("Upstream build rules require another toolchain")' >"$work/project/BUILD.bazel"
git -C "$work/project" add message dangling BUILD.bazel
git -C "$work/project" commit -qm fixture
revision="$(git -C "$work/project" rev-parse HEAD)"

mkdir "$work/upstream"
git -C "$work/upstream" init -q -b main
cd "$work/consumer"
ln -s "$root/.bazeliskrc" .
touch BUILD.bazel
mkdir -p tools/repo/pkg/bzl
ln -s "$root/tools/repo/extensions.bzl" .
ln -s "$root/tools/repo/pkg/bzl/repo_repository.bzl" tools/repo/pkg/bzl/
ln -s "$root/tools/repo/pkg/bzl/manifest.py" tools/repo/pkg/bzl/
touch tools/repo/pkg/bzl/BUILD.bazel
dep=third_party/com_googlesource_gerrit_git_repo
mkdir -p "$dep"
touch "$dep/BUILD.bazel"
ln -s "$root/$dep/archive.patch" "$dep/"
cp "$root/$dep/include.MODULE.bazel" MODULE.bazel
echo 'repo_repository = use_repo_rule("//tools/repo/pkg/bzl:repo_repository.bzl", "repo_repository")' >>MODULE.bazel
echo 'exports_files(["checkout/linked"])' >checkout.BUILD.bazel
cat >lock.xml <<XML
<manifest>
  <remote name="local" fetch="file://$work/" />
  <default remote="local" revision="refs/heads/main" />
  <project name="project" path="src" revision="$revision">
    <linkfile src="message" dest="linked" />
    <copyfile src="message" dest="copied" />
  </project>
</manifest>
XML
sed "s/$revision/refs\/heads\/main/" lock.xml >mutable.xml
sed 's/name="project"/name="missing"/' lock.xml >missing.xml
for name in mutable missing; do

    cat >>MODULE.bazel <<MODULE
repo_repository(
    name = "$name",
    manifest_lock = "//:$name.xml",
    jobs = 1,
    build_file = "//:checkout.BUILD.bazel",
)
MODULE
done

sed "/<\/manifest>/i\  <project name=\"unavailable\" revision=\"$revision\" />" lock.xml >"$work/upstream/release.xml"
git -C "$work/upstream" add release.xml
git -C "$work/upstream" commit -qm release
cat >default.xml <<XML
<manifest>
  <remote name="source" fetch="file://$work/" />
  <submanifest name="android" remote="source" project="upstream"
    manifest-name="release.xml" path="android" default-groups="name:project"
    revision="$(git -C "$work/upstream" rev-parse HEAD)" />
</manifest>
XML
echo 'repo = use_extension("//:extensions.bzl", "repo")' >>MODULE.bazel
for name in first second; do
    cat >>MODULE.bazel <<MODULE
repo.from_file(
    name = "$name",
    manifest = "//:default.xml",
    lock = "//:repo.lock.xml",
    jobs = 1,
    build_file = "//:checkout.BUILD.bazel",
)
use_repo(repo, "$name", "${name}_lock")
MODULE
done

fixture_bazel() {
    bazel --max_idle_secs=60 build --repo_contents_cache= "$@"
}
fetch_checkout() {
    fixture_bazel "@$1//:manifest.xml" "@$1//:checkout/linked"
}
external=$(bazel --max_idle_secs=60 info output_base)/external
fixture_bazel @first_lock//:repo.lock.xml
cp "$external"/*+first_lock/repo.lock.xml repo.lock.xml
if grep -q unavailable repo.lock.xml; then
    echo "Unselected project in generated lock" >&2
    exit 1
fi
fetch_checkout first
echo 'exports_files(["message"])' >project.BUILD.bazel
for project in src unknown; do
    cat >>MODULE.bazel <<MODULE
repo.from_file(
    name = "$project",
    manifest = "//:default.xml",
    lock = "//:repo.lock.xml",
    build_file = "//:project.BUILD.bazel",
    build_file_project = "$project",
)
use_repo(repo, "$project")
MODULE
done
fixture_bazel @src//checkout/src:message
selected=$(realpath "$external"/*+src)
cmp project.BUILD.bazel "$selected/checkout/src/BUILD.bazel"
cmp repo.lock.xml "$selected/manifest.xml"
if cmp -s "$external"/*+first/checkout.lock "$selected/checkout.lock"; then
    echo "Project BUILD overlay missing from checkout identity" >&2
    exit 1
fi
if fixture_bazel @unknown//:manifest.xml >"$work/unknown.log" 2>&1; then
    echo "Accepted an overlay outside the locked projects" >&2
    exit 1
fi
grep -Fq 'not a locked project' "$work/unknown.log"
mkdir "$work/overlay"
echo overlaid >"$work/overlay/message"
cp "$work/overlay/message" "$work/overlay/dangling"
digest="sha256-VDjMpqHa/x6PTrMvWk1ypFdToLlUAPwUgZxF4Z5X6vo="
for name in overlaid bad_digest bad_path bad_link; do
    file=message
    integrity="$digest"
    if [[ "$name" == bad_digest ]]; then integrity="sha256-AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA="; fi
    if [[ "$name" == bad_path ]]; then file=../message; fi
    if [[ "$name" == bad_link ]]; then file=dangling; fi
    cat >>MODULE.bazel <<MODULE
repo.from_file(
    name = "$name",
    manifest = "//:default.xml",
    lock = "//:repo.lock.xml",
    build_file = "//:checkout.BUILD.bazel",
)
repo.overlay(
    name = "$name",
    project = "src",
    base_url = "file://$work/overlay/",
    files = {"$file": "$integrity"},
)
use_repo(repo, "$name")
MODULE
done
fetch_checkout overlaid
overlay=$(realpath "$external"/*+overlaid)
grep -Fxq overlaid "$overlay/checkout/linked"
cmp repo.lock.xml "$overlay/manifest.xml"
grep -Fq "$digest" "$overlay/checkout.lock"
for name in bad_digest bad_path bad_link; do
    if fetch_checkout "$name" >"$work/$name.log" 2>&1; then
        echo "Unexpected overlay success for $name" >&2
        exit 1
    fi
done
grep -Eiq 'checksum|integrity' "$work/bad_digest.log"
grep -Fq 'invalid overlay path' "$work/bad_path.log"
grep -Fq 'invalid overlay path' "$work/bad_link.log"
cat >local.patch <<'PATCH'
--- a/checkout/src/message
+++ b/checkout/src/message
@@ -1 +1 @@
-overlaid
+patched
PATCH
cat >>MODULE.bazel <<MODULE
repo.from_file(
    name = "patched",
    manifest = "//:default.xml",
    lock = "//:repo.lock.xml",
    build_file = "//:checkout.BUILD.bazel",
    patches = ["//:local.patch"],
    shallow = True,
)
repo.overlay(
    name = "patched",
    project = "src",
    base_url = "file://$work/overlay/",
    files = {"message": "$digest"},
)
use_repo(repo, "patched")
MODULE
fetch_checkout patched
patched=$(realpath "$external"/*+patched)
grep -Fxq patched "$patched/checkout/linked"
cp "$patched/checkout.lock" before.lock
sed -i 's/^+patched$/+edited/' local.patch
fetch_checkout patched
grep -Fxq edited "$patched/checkout/linked"
cmp repo.lock.xml "$patched/manifest.xml"
if cmp -s before.lock "$patched/checkout.lock"; then exit 1; fi

echo changed >"$work/project/message"
git -C "$work/project" commit -qam advance
fetch_checkout second
first=$(realpath "$external"/*+first)
second=$(realpath "$external"/*+second)
diff -r --no-dereference "$first" "$second"
cmp repo.lock.xml "$first/manifest.xml"
test -L "$first/checkout/linked"
grep -Fxq synced "$first/checkout/linked"
grep -Fxq synced "$first/checkout/copied"
test -z "$(find "$first" -name .git -o -name .repo)"
for name in mutable missing; do
    if fetch_checkout "$name" >"$work/$name.log" 2>&1; then
        echo "Unexpected fetch success for $name" >&2
        exit 1
    fi
done
grep -Fq 'expected a full commit ID' "$work/mutable.log"
grep -Fq 'repo sync failed' "$work/missing.log"
grep -Fq "$work/missing" "$work/missing.log"

old=$(git -C "$work/upstream" rev-parse HEAD)
sed -i "s/$revision/$(git -C "$work/project" rev-parse HEAD)/" "$work/upstream/release.xml"
git -C "$work/upstream" commit -qam next
sed -i "s/$old/$(git -C "$work/upstream" rev-parse HEAD)/" default.xml
if fetch_checkout first >"$work/stale.log" 2>&1; then
    echo "Stale lock accepted" >&2
    exit 1
fi
grep -Fq "stale Repo lock" "$work/stale.log"
fixture_bazel @first_lock//:repo.lock.xml
cp "$external"/*+first_lock/repo.lock.xml repo.lock.xml
fetch_checkout first
grep -Fxq changed "$first/checkout/linked"
echo "Verified native submanifest updates, stale locks and independent fetches."
