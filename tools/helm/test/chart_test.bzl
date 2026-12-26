"""Analysis tests for Helm dependency mapping."""

load("@bazel_skylib//lib:unittest.bzl", "analysistest", "asserts")
load("//tools/helm/rules:al_helm_chart_info.bzl", "AlHelmChartInfo")

def _chart_dependencies_test_impl(ctx):
    env = analysistest.begin(ctx)
    target = analysistest.target_under_test(env)
    chart = target[AlHelmChartInfo]
    asserts.equals(env, None, chart.package)
    asserts.equals(env, ["charts/default.tgz"], chart.files_info.dest_src_map.keys())
    asserts.equals(env, target[DefaultInfo].files.to_list(), chart.files_info.dest_src_map.values())
    return analysistest.end(env)

chart_dependencies_test = analysistest.make(_chart_dependencies_test_impl)
