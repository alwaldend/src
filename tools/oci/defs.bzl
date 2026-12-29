"""Package files into OCI layers using the repository's compression defaults."""

load("@rules_pkg//pkg:tar.bzl", "pkg_tar")

visibility(["//..."])

def oci_layer(name, compression = "zstd", **kwargs):
    """Create a tar layer for oci_image.

    Args:
        name: Layer target name.
        compression: "zstd" (default), "gzip", or "none".
        **kwargs: File selection, layout and other pkg_tar arguments.
    """
    for key in ["extension", "compressor", "compressor_args"]:
        if key in kwargs:
            fail("oci_layer sets %s from compression" % key, attr = key)

    if compression == "zstd":
        # A long window captures repeated data across large GPU libraries.
        pkg_tar(
            name = name,
            compressor = "//tools/oci:zstd",
            compressor_args = "-q -T3 -12 --long=27 -c",
            extension = "tar.zst",
            **kwargs
        )
    elif compression == "gzip":
        pkg_tar(name = name, extension = "tar.gz", **kwargs)
    elif compression == "none":
        pkg_tar(name = name, extension = "tar", **kwargs)
    else:
        fail("expected zstd, gzip or none, got %r" % compression, attr = "compression")
