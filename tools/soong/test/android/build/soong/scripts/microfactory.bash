# The bootstrap receives a source root and output directory without a product.
soong_build_go() {
    [[ "$TOP" == "$PWD" && -d "$OUT_DIR" && -z "${TARGET_PRODUCT+x}" ]]
    printf '%s\n' "$2" >"$OUT_DIR/$1"
}
