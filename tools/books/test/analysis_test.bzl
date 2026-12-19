"""Check that invalid editions fail at analysis time."""

load("@bazel_skylib//lib:unittest.bzl", "analysistest", "asserts")

def _book_failure_impl(ctx):
    env = analysistest.begin(ctx)
    asserts.expect_failure(env, ctx.attr.expected)
    return analysistest.end(env)

book_failure_test = analysistest.make(
    _book_failure_impl,
    attrs = {"expected": attr.string(mandatory = True)},
    expect_failure = True,
)
