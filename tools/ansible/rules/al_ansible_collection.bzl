"""Package Ansible collection sources and assemble a runtime search path."""

load("@rules_pkg//pkg:mappings.bzl", "pkg_filegroup", "pkg_files", "strip_prefix")
load("@rules_pkg//pkg:providers.bzl", "PackageFilegroupInfo", "PackageFilesInfo")

def _collection_files_impl(ctx):
    # Role globs and extracted Galaxy repositories both contain Bazel metadata.
    # Filter the mapped paths so renamed role assets retain their destinations.
    mapped = ctx.attr.src[PackageFilegroupInfo]
    groups = []
    files = []
    for info, origin in mapped.pkg_files:
        contents = {
            path: file
            for path, file in info.dest_src_map.items()
            if not path.endswith(("/BUILD.bazel", "/REPO.bazel"))
        }
        files.extend(contents.values())
        groups.append((PackageFilesInfo(
            attributes = info.attributes,
            dest_src_map = contents,
        ), origin))

    return [
        DefaultInfo(files = depset(files)),
        PackageFilegroupInfo(
            pkg_files = groups,
            pkg_dirs = mapped.pkg_dirs,
            pkg_symlinks = mapped.pkg_symlinks,
        ),
    ]

_collection_files = rule(
    implementation = _collection_files_impl,
    attrs = {"src": attr.label(mandatory = True, providers = [PackageFilegroupInfo])},
    provides = [PackageFilegroupInfo],
)

def _mapped_collection(name, srcs, prefix, visibility, **kwargs):
    pkg_filegroup(
        name = name + ".mapped",
        srcs = srcs,
        prefix = prefix,
        **kwargs
    )
    _collection_files(
        name = name,
        src = ":" + name + ".mapped",
        visibility = visibility,
        **kwargs
    )

def _valid_component(part):
    return part and not part[0].isdigit() and part.replace("_", "a").isalnum()

def al_ansible_collection(
        name,
        fqcn,
        srcs,
        galaxy = "galaxy.yml",
        readme = "README.md",
        visibility = None,
        **kwargs):
    """Map a local collection under its namespace and collection name.

    Args:
        name: Target exposing the collection as a package filegroup.
        fqcn: Fully qualified collection name, such as `example.main`.
        srcs: Package mappings relative to the collection root.
        galaxy: Galaxy metadata file, installed as `galaxy.yml`.
        readme: Package-relative README path named in the Galaxy metadata.
        visibility: Visibility of the collection target.
        **kwargs: Common attributes for the generated targets.
    """
    parts = fqcn.split(".")
    if len(parts) != 2 or not all([_valid_component(part) for part in parts]):
        fail("Expected a collection name of the form namespace.name, got '{}'".format(fqcn))

    pkg_files(
        name = name + ".metadata",
        srcs = [galaxy, readme],
        renames = {galaxy: "galaxy.yml"},
        strip_prefix = strip_prefix.from_pkg(),
        **kwargs
    )
    _mapped_collection(
        name = name,
        srcs = [":" + name + ".metadata"] + srcs,
        prefix = "/".join(parts),
        visibility = visibility,
        **kwargs
    )

def al_ansible_collections(name, srcs, deps = [], visibility = None, **kwargs):
    """Assemble collections for the data attribute of al_ansible_binary.

    Args:
        name: Target exposing the combined runtime package.
        srcs: Collections mapped under `namespace/name`.
        deps: Already assembled runtime packages, such as a Galaxy lock repository.
        visibility: Visibility of the combined runtime target.
        **kwargs: Common attributes for the generated targets.
    """
    _mapped_collection(
        name = name + ".sources" if deps else name,
        srcs = srcs,
        prefix = "collections/ansible_collections",
        visibility = None if deps else visibility,
        **kwargs
    )
    if deps:
        pkg_filegroup(
            name = name,
            srcs = [":" + name + ".sources"] + deps,
            visibility = visibility,
            **kwargs
        )
