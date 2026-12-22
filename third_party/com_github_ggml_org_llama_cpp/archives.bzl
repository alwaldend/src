"""Expose one verified llama.cpp release to the worker image and local inference."""

load("@bazel_tools//tools/build_defs/repo:http.bzl", "http_file")

def _archives(ctx):
    release = json.decode(ctx.read(Label(":release.json")))["llama_release"]
    repos = []
    for key in ["linux_x86_64", "cuda_linux_x86_64", "ui"]:
        artifact = release[key]
        name = "com_github_ggml_org_llama_cpp_" + key
        url = artifact["url"]
        if "/{}/".format(release["version"]) not in url:
            fail("Mismatched llama.cpp release: " + url)
        http_file(
            name = name,
            downloaded_file_path = url.split("/")[-1],
            integrity = artifact["integrity"],
            urls = [url],
        )
        repos.append(name)
    return ctx.extension_metadata(
        root_module_direct_deps = repos,
        root_module_direct_dev_deps = [],
        reproducible = True,
    )

archives = module_extension(implementation = _archives)
