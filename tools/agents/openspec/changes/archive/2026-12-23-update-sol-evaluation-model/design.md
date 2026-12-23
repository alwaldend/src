## Approach

Use one Promptfoo YAML file under tools/agents/evals. Promptfoo references share the
model, default reasoning effort, and common settings across profiles. The
profiles preserve the independent judge, streaming, labels, time limits, and
the ComfyUI suite's omitted reasoning effort. Bazel selects the profile and
case file for each run. Keep the skill and judge workspaces independent.
