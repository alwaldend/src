# Helm evaluation coverage

The offline check validates the skill and Promptfoo configuration.
Live evaluation is omitted because the evaluation subject cannot inspect
Bazel runfiles or render packaged charts. The project's render test
exercises the packaged library separately.
