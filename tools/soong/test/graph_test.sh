#!/bin/bash
set -eu
cd "$TEST_SRCDIR/$TEST_WORKSPACE/tools/soong/test/graph_fixture"
grep -Fxq 'builddir = out' out/combined-probe.ninja
grep -Fxq 'subninja out/soong/build.probe.ninja' out/combined-probe.ninja
grep -Fxq 'subninja out/soong/build.probe.9.ninja' out/soong/build.probe.ninja
grep -Fxq 'build module9: phony' out/soong/build.probe.9.ninja
grep -Fxq 'build package: phony systemimage' out/build-probe-package.ninja
