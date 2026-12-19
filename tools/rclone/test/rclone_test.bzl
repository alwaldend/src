"""Offline tests for named remotes and single-file transfers."""

load("@bazel_skylib//lib:unittest.bzl", "analysistest", "asserts", "unittest")
load("//tools/rclone:defs.bzl", "rclone_copy_args", "rclone_file_error", "repo_bucket_path")

_PATH = "releases/one file's $value.bin"

def _object_test(ctx):
    env = unittest.begin(ctx)
    asserts.equals(env, None, rclone_file_error("backup-1", _PATH))
    for path in ["", "/file", "folder/", "a/../b", "./file", "x//y", "two\nlines"]:
        asserts.true(env, rclone_file_error("backup", path) != None, path)
    for remote in ["", ":s3", "one/two", "remote:path", "foo,password=x", "--flag"]:
        asserts.true(env, rclone_file_error(remote, _PATH) != None, remote)
    return unittest.end(env)

def _repo_path_test(ctx):
    env = unittest.begin(ctx)
    for package, key in [
        ("projects/example", "src/projects/example/v1/example.txt"),
        ("infra/images/yc", "src/infra/images/yc/v1/example.txt"),
        ("", "src/v1/example.txt"),
    ]:
        asserts.equals(env, "com-alwaldend-src-infra-repo-bucket/" + key, repo_bucket_path(package, "v1/example.txt"))
    return unittest.end(env)

repo_path_test = unittest.make(_repo_path_test)

def _transfer_test(ctx):
    env = unittest.begin(ctx)
    remote = "archive:" + _PATH
    args = rclone_copy_args("archive", _PATH)
    asserts.equals(env, "copyto", args[0])
    upload = rclone_copy_args("archive", _PATH, content_addressed = True)
    asserts.true(env, "--header-upload=If-None-Match: *" in upload)
    for flag in ["--no-check-dest", "--s3-no-head", "--s3-no-check-bucket"]:
        asserts.true(env, flag in upload)
        asserts.false(env, flag in args)
    asserts.equals(env, ["--", "rclone_input", remote], args[-3:])
    return unittest.end(env)

object_test = unittest.make(_object_test)
transfer_test = unittest.make(_transfer_test)

def _upload_test(ctx):
    env = analysistest.begin(ctx)
    target = analysistest.target_under_test(env)
    inputs = target[DefaultInfo].default_runfiles.symlinks.to_list()
    asserts.equals(env, [("rclone_input", "payload.txt")], [(link.path, link.target_file.basename) for link in inputs])
    files = [file.short_path for file in target[DefaultInfo].default_runfiles.files.to_list()]
    asserts.equals(env, ["tools/rclone/test/publish.config_/al.json"], [path for path in files if path.endswith("/al.json")])
    asserts.true(env, "tools/rclone/test/publish.rclone" in files)
    return analysistest.end(env)

upload_test = analysistest.make(_upload_test)
