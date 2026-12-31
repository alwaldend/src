"""Bzlmod integration for a remote Repo submanifest and its source lock."""

load("//tools/repo/pkg/bzl:repo_repository.bzl", "repo_lock_repository", "repo_repository")

def _impl(ctx):
    for mod in ctx.modules:
        for tag in mod.tags.from_file:
            generated = tag.name + "_lock"
            repo_lock_repository(
                name = generated,
                manifest = tag.manifest,
            )
            repo_repository(
                name = tag.name,
                manifest_lock = tag.lock,
                generated_lock = "@{}//:repo.lock.xml".format(generated),
                build_file = tag.build_file,
                build_file_project = tag.build_file_project,
                jobs = tag.jobs,
                patches = tag.patches,
                shallow = tag.shallow,
                timeout = tag.timeout,
            )
    return ctx.extension_metadata(reproducible = True)

repo = module_extension(
    implementation = _impl,
    doc = "Expose a generated Repo lock and a checkout guarded by the committed lock.",
    tag_classes = {
        "from_file": tag_class(attrs = {
            "build_file": attr.label(),
            "build_file_project": attr.string(),
            "jobs": attr.int(default = 8),
            "lock": attr.label(mandatory = True),
            "manifest": attr.label(mandatory = True),
            "name": attr.string(mandatory = True),
            "patches": attr.label_list(),
            "shallow": attr.bool(),
            "timeout": attr.int(default = 7200),
        }),
    },
)
