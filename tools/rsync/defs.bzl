"""Run the host rsync client through AL's injection lifecycle."""

load("//projects/al:defs.bzl", "al_binary_run")

def rsync_binary(name, args = [], **kwargs):
    """Create an AL command that resolves rsync from the host PATH.

    Args:
        name: Target name.
        args: Fixed rsync arguments. Invocation arguments are appended.
        **kwargs: Additional al_binary_run attributes.
    """
    al_binary_run(
        name = name,
        args = ["rsync"] + args,
        **kwargs
    )
