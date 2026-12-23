## 1. Muse Glimmer

- [x] 1.1 Test and document the model selector.
- [x] 1.2 Deploy the rental and verify inference and the browser UI.

On 2026-12-20 the selector test failed before registration and passed
afterward. The rental playbook verified two 262144-token slots and the UI.
Over verified HTTPS, anonymous access returned 401. The authenticated UI
served HTML, the models endpoint reported the selected Q4_K_M identifier,
and a chat request returned the requested word.

## 2. Image input

- [x] 2.1 Enable the Muse projector and verify an authenticated image completion.

On 2026-12-20 the text-only server rejected an image request. The b13019
server then rejected the BF16 projector type. With b13528, the same
Q4_K_M model reported vision support and retained both 262144-token slots.

To repeat the check, send separate authenticated image chat requests with
a blue circle and a red triangle on white backgrounds. Ask for the color
and shape without naming either in the prompt. The API returned HTTP 200
and identified both images correctly. The browser UI returned HTML.

## 3. Shared release

- [x] 3.1 Replace the conditional server and align the local and Vast packages.
- [x] 3.2 Check installation, failure handling and packaging offline.
- [x] 3.3 Move installation and activation into Ansible and verify repeat runs and GPU failure offline.

The offline role test kept the original launcher on GPU detection failure,
activated the staged server on success and skipped restart on reapplication.
The native Ansible installation has not been applied to the live rental.
