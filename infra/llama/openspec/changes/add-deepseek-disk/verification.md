## DeepSeek rental verification, 2026-12-16 UTC

The active server used llama.cpp b13019, one 48 GB RTX PRO 5000 and
the seven AtomicChat IQ2_XXS shards. The container allowed 15.36 CPUs
and about 128 GiB of RAM. The server selected 64 CPU threads by default.
The second baseline request hit CPU throttling in all 101 scheduling
periods. The same request with 12 threads hit none.

### Generation tests at 65536 tokens

Use an idle server and send the following JSON to `/completion` twice per
configuration. Record `timings.predicted_per_second` and check that the
sequence continues correctly. Both runs process the prompt. The model
and filesystem caches can still benefit from repetition.

```json
{
  "prompt": "List the first 25 positive integers in ascending order, separated by commas. 1, 2,",
  "temperature": 0,
  "n_predict": 40,
  "cache_prompt": false
}
```

| CPU threads | GPU expert cache | First run (tokens/s) | Repeat (tokens/s) |
| ----------- | ---------------- | -------------------- | ----------------- |
| 64          | Disabled         | 3.58                 | 4.76              |
| 12          | Disabled         | 11.23                | 14.35             |
| 12          | 32 GiB           | 57.27                | 75.47             |

For a less repetitive comparison, submit this user message to
`/v1/chat/completions` with temperature zero, 128 output tokens, prompt
caching off and both `thinking` and `enable_thinking` false in
`chat_template_kwargs`.

> Write a brief technical explanation for a junior engineer of how a hash table deals with collisions. Compare open addressing to chaining. Give one Python example and explain the time complexity in a paragraph.

At 12 threads, generation rose from 9.83 to 46.86 tokens/s with caching.
Wall time fell from 17.21 to 3.49 seconds. The GPU averaged 10% and 84%
utilization respectively, sampled every 400 ms. These are single-request
observations. The second launch logged host mapping warnings and took
about 161 seconds to become ready. No out-of-memory kills occurred.

### Initial public API check

The authenticated endpoint returned HTML. The server reported one 65536-token
slot for the expected model. A fresh report with 200 rows used 2454 prompt
tokens. For entry i, assign (67i + 29) mod 991 units. Entries 5, 107 and 198
returned 364, 261 and 412 units, correctly totaling 1037. Generation of
384 tokens took place at 48.05 tokens/s, with 6.74 seconds of prompt
processing and 14.99 seconds total. This checks allocation and short-form
inference. It does not exercise a full 65536-token prompt.

Repeating the context play reported zero changes and preserved the server
PID. On future rentals compare the startup thread count with the container
CPU quota and measure generation alongside readiness. A two-token health
probe missed the original throttling.

### Single-slot tests at 262144 tokens

With 12 threads and a 2048-token physical batch, repeat the hash table
test above twice per setting. The second runs with 32 and 30 GiB requested
for experts produced 14.47 and 14.63 tokens/s. GPU memory use stayed near
13.5 GiB. With 28 GiB requested, the second run reached 42.30 tokens/s
and a repeat after restart reached 42.20. The same 10359-token Codex
prompt took 22.9 seconds to process, down from 86.8 seconds at 32 GiB.

### Host memory during compaction

The server released a 223187-token slot without truncation. When the next
request selected it for replacement, the container recorded an out-of-memory
kill. Supervisor relaunched llama.cpp and the client received HTTP 503.
The host prompt cache can save another copy of a slot during this transition.
Disable it independently of the GPU expert cache.

For a local test, use a mock model endpoint reporting one DeepSeek slot
with 262144 tokens, a temporary launcher file and a no-op restart command.
The packaged context play initially left out `--cache-ram 0` even with the
requested limit in the profile. After the change, the bootstrap launch,
the thread and expert settings alone, the tuned launch and a nonzero RAM
cache all converged to one copy of each requested flag. Reapplying made
zero changes. The Qwen fixture retained two slots and no expert or RAM
cache flags. A negative RAM limit failed validation before any change.

The first live restart with `--cache-ram 0` reported the correct slot
but used only 13.3 GiB of VRAM and generated 14.75 tokens/s on the second
hash table test. An explicit reload with the same arguments restored
generation to 42.17 tokens/s. The local fixture confirmed one restart
when requested, zero changes on a normal repeat, and zero changes for
the same reload request on a nonmatching profile.

The original compaction retry also exposed an idle stream timeout after
five minutes of prompt processing. The packaged dev1 template rendered a
1200000 ms timeout for the llama provider and preserved the 262144-token
window and 222822-token compaction threshold.

### Codex compaction test

Use the isolated llama launcher and an ephemeral read-only Codex app-server
session. Record the server process ID and container `oom_kill` counter.
Start with 2600 synthetic words, then send batches of up to 39000 words
until reported usage reaches the compaction threshold. Include a reference
code in each message and ask for a one-word acknowledgement. Wait for
automatic compaction or request `thread/compact/start` if needed. Require a
completed compaction event, a much smaller follow-up context, correct
recall of the reference code, and unchanged process and kill count.

The installed profile reached 223286 tokens in seven turns. Codex started
automatic compaction on the next turn. The server logged an untruncated
223285-token slot, selected it for replacement and began processing the
compaction request without a restart.

The compaction processed 222416 prompt tokens in 265.8 seconds and
generated 242 tokens in 5.9 seconds. Codex emitted a completed compaction
event. The follow-up correctly recalled the code at 21816 tokens of
context. The process ID and out-of-memory kill count did not change.
This run finished inside five minutes. It verifies the installed timeout
setting and compaction path without testing a full 20-minute pause.
