#!/bin/bash
set -eu
[[ "$*" == "--build-mode --all-modules --dir=$PWD --skip-ninja --no-soong-only --skip-soong-tests" ]]
[[ "$GOMEMLIMIT" == 32GiB ]]
[[ "$TARGET_PRODUCT-$TARGET_RELEASE-$TARGET_BUILD_VARIANT" == "probe-trunk_staging-eng" ]]
mkdir -p "$OUT_DIR/soong"
{
    echo "builddir = $OUT_DIR"
    echo "subninja $OUT_DIR/build-probe.ninja"
    echo "subninja $OUT_DIR/build-probe-package.ninja"
    echo "subninja $OUT_DIR/soong/build.probe.ninja"
} >"$OUT_DIR/combined-probe.ninja"
echo "build systemimage: phony base" >"$OUT_DIR/build-probe.ninja"
echo "build package: phony systemimage" >"$OUT_DIR/build-probe-package.ninja"
for i in {0..9}; do
    echo "subninja $OUT_DIR/soong/build.probe.$i.ninja"
    echo "build module$i: phony" >"$OUT_DIR/soong/build.probe.$i.ninja"
done >"$OUT_DIR/soong/build.probe.ninja"
