## 1. Share the release

- [x] 1.1 Test the packaged chart with default, custom and invalid values.
- [x] 1.2 Move the workload defaults and pod admission resources into the chart.
- [x] 1.3 Document the package and verify its offline render.

The render test reproduced an unwanted HTTP entry point with no
dependency overrides. The chart now requires the caller's image and
rejects HTTP. The packaged chart passed lint and render checks across
two release names, two namespaces and two HTTPS port pairs.
