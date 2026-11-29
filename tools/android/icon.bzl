"""Render a scalable source as an Android launcher icon."""

load("@bazel_skylib//rules:run_binary.bzl", "run_binary")

def android_launcher_icon(name, src, visibility = None):
    """Render the icon at the Android xxxhdpi launcher size."""
    output = "mipmap-xxxhdpi/ic_launcher.png"
    run_binary(
        name = name,
        srcs = [src],
        outs = [output],
        args = [
            "--no-sandbox",
            "--disable-dev-shm-usage",
            "--no-proxy-server",
            "--hide-scrollbars",
            "--default-background-color=00000000",
            "--window-size=192,192",
            "--screenshot=$(execpath :{})".format(output),
            "$(execpath {})".format(src),
        ],
        tool = "@com_google_chrome_headless_shell//:chrome_headless_shell_binary",
        visibility = visibility,
    )
