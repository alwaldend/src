"""Check which paths can be used or watched without reading a special file."""

load("@bazel_skylib//lib:unittest.bzl", "asserts", "unittest")
load(":extensions.bzl", "local_tools_find")

def _discovery_test(ctx):
    env = unittest.begin(ctx)
    for directory, kind, expected, watches in [
        (None, "binary", None, []),
        ("", "binary", None, []),
        ("relative", "binary", None, []),
        ("/bin", "missing", None, ["/bin/tool"]),
        ("/bin", "fifo", None, ["/bin", "/bin/.tool.repair"]),
        ("/bin", "unreadable", None, ["/bin", "/bin/.tool.repair"]),
        ("/bin", "data", None, ["/bin/tool"]),
        ("/bin", "binary", "/bin/tool", ["/bin/tool"]),
    ]:
        watched = []

        def execute(argv, timeout):
            checks = {"-f": kind != "fifo", "-r": kind != "unreadable", "-x": kind != "data"}
            return struct(return_code = 0 if argv[2] == "/bin/tool" and checks[argv[1]] else 1)

        def path(value):
            return struct(
                exists = value == "/bin/tool" and kind != "missing",
                readdir = lambda watch: watched.append(value),
            )

        repo = struct(
            getenv = ({"HOME": "/user"} if directory == None else {"LOCAL_TOOL_DIR": directory}).get,
            path = path,
            watch = watched.append,
            execute = execute,
        )
        asserts.equals(env, expected, local_tools_find(repo, "tool"), kind)
        asserts.equals(env, watches, watched, kind)
    return unittest.end(env)

local_tools_discovery_test = unittest.make(_discovery_test)
