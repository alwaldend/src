## 1. Tune the existing launcher

- [x] 1.1 Reproduce the CPU quota problem, add validated settings and preserve recovery.
- [x] 1.2 Verify the live settings and repeat application through the llama consumer.
- [x] 1.3 Support a tuned prompt microbatch and verify replacement of existing launch options.
- [x] 1.4 Validate and apply the host prompt cache limit only to the matching model. Test an upgrade and repeat run.
- [x] 1.5 Verify an explicit reload can recover an inactive GPU cache without changing the configured arguments.

See the [llama rental verification](../../../../../infra/llama/openspec/changes/add-deepseek-disk/verification.md) for the measured settings and repeat run.
