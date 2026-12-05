"""Run the host SCP client through AL's injection lifecycle."""

load("//projects/al:defs.bzl", "al_binary_run")

def scp_binary(name, args = [], **kwargs):
    """Create an AL command that resolves scp from the host PATH.

    Args:
        name: Target name.
        args: Fixed SCP arguments. Invocation arguments are appended.
        **kwargs: Additional al_binary_run attributes.
    """
    al_binary_run(
        name = name,
        args = ["scp"] + args,
        **kwargs
    )
