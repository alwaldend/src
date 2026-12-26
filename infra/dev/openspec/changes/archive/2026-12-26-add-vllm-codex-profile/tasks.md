## 1. Profile

- [x] 1.1 Package a separate dev1 playbook and validate the profile offline.

## Verification

The packaged playbook installed the template in an isolated local home
against a loopback model fixture. The rendered TOML parsed successfully.
Fresh Codex CLI sessions completed a text response, ran a harmless printf
tool and returned the result, and sent an image attachment as input_image.
The fixture checked transport only. Live model inference remains unverified.

## Archive review

The separate vLLM play checks a single advertised model. Its loopback fixture
verified Responses, tool calls and image transport within the offline scope.
