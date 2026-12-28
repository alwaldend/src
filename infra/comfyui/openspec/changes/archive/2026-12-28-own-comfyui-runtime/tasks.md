## 1. Detach the static worker

- [x] 1.1 Point Jsonnet and the evaluator at the same local runtime file and compare both the generated configuration and fingerprint input with the previous build.
- [x] 1.2 Verify the Bazel dependency graph excludes every legacy instance module and run the offline rental and evaluation tests.

## Verification

The following query returned the ComfyUI runtime file at 78364738c and
returned no targets after the migration.

```sh
bazel query 'filter("^//projects/tf_modules/vastai_instance", deps(//infra/image_gen/...))'
```

The generated configuration for all 18 profiles and the evaluator's runtime
input matched the previous bytes. The evaluator runfiles resolved the local
file. All seven offline Terraform, TLS and evaluation tests passed.
