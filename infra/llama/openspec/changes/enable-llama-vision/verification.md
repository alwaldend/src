## Live verification

On Vast instance `65058400`, the Ansible context rollout installed the pinned
projector, restarted llama.cpp, and confirmed the 262,144-token context and
vision modality. Through the authenticated HTTPS API, `/props` reported
`modalities.vision: true`. A chat completion with a synthetic solid red PNG
and a prompt asking for the dominant color returned red.

To repeat the check, send a solid red PNG as a data URL in an `image_url`
content part to `/v1/chat/completions`, with a text part asking for the dominant
color. The response should identify red.
