## Decisions

Follow the Flux Operator vendoring pattern. Pin the native manifest and Apache license for the existing MetalLB version with http_file. The upstream release has no checksum assets. Compare the files with the tagged source archive and use write_source_files for freshness.

## Evidence

At base b3324e5fa the chart and image pins select 0.16.2. The downloaded files match the tag archive. Register the fragment and verify both outputs and consumers.
