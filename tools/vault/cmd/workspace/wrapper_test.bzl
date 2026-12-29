"""Verify runtime dependencies without opening a Vault session."""

load("@bazel_skylib//lib:unittest.bzl", "analysistest", "asserts")

def _wrapper_test(ctx):
    env = analysistest.begin(ctx)
    target = analysistest.target_under_test(env)
    paths = [file.short_path for file in target[DefaultInfo].default_runfiles.files.to_list()]
    for required in [
        "data/ssl/alwaldend.com/pki_ca_servers.crt",
        "tools/al/al",
        "tools/al/vault_plugin",
        "tools/al/forgejo_login_bin",
        "tools/al/harbor_login_bin",
        "tools/al/pve_login_bin",
        "tools/al/tf_backend_bin",
    ]:
        asserts.true(env, required in paths, required)
    asserts.false(env, "tools/vault/login/vault_login" in paths)
    return analysistest.end(env)

vault_workspace_wrapper_test = analysistest.make(_wrapper_test)
