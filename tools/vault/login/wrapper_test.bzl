"""Verify the runtime inputs for certificate login."""

load("@bazel_skylib//lib:unittest.bzl", "analysistest", "asserts")

def _wrapper_test(ctx):
    env = analysistest.begin(ctx)
    target = analysistest.target_under_test(env)
    paths = [file.short_path for file in target[DefaultInfo].default_runfiles.files.to_list()]
    for required in [
        "data/ssl/alwaldend.com/pki_ca_servers.crt",
        "tools/al/vault_plugin",
        "tools/vault/login/vault_login",
    ]:
        asserts.true(env, required in paths, required)
    for plugin in ["forgejo_login", "harbor_login", "pve_login", "tf_backend"]:
        asserts.false(env, "tools/al/" + plugin + "_bin" in paths, plugin)
        for path in paths:
            asserts.false(env, path.startswith("tools/vault/" + plugin + "/"), path)
    return analysistest.end(env)

vault_login_wrapper_test = analysistest.make(_wrapper_test)
