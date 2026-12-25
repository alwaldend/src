## 1. Naming

- [x] 1.1 Verify the shared chart package and its ingress consumer.

Both packaged chart render tests passed. The ingress archive embeds the
same library archive that Bazel built. Only the chart label changed
in rendered discovery resources.

The two Flux charts rendered identical resources before and after the rename.
