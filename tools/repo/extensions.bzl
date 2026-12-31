"""Bzlmod integration for a remote Repo submanifest and its source lock."""

load("//tools/repo/pkg/bzl:repo_repository.bzl", "repo_lock_repository", "repo_repository")

def _impl(ctx):
    for mod in ctx.modules:
        overlays = {}
        for tag in mod.tags.overlay:
            files = overlays.setdefault(tag.name, {})
            for path, integrity in tag.files.items():
                dest = tag.project + "/" + path
                if dest in files:
                    fail("duplicate overlay path: " + dest)
                files[dest] = [tag.project, tag.base_url.rstrip("/") + "/" + path, integrity]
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
                overlays = overlays.pop(tag.name, {}),
                patches = tag.patches,
                shallow = tag.shallow,
                timeout = tag.timeout,
            )
        if overlays:
            fail("no Repo checkout for overlays: " + ", ".join(overlays))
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
        "overlay": tag_class(attrs = {
            "base_url": attr.string(mandatory = True),
            "files": attr.string_dict(mandatory = True),
            "name": attr.string(mandatory = True),
            "project": attr.string(mandatory = True),
        }),
    },
)
