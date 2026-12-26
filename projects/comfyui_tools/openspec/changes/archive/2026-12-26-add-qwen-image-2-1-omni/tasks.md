## 1. Register the model and workflows

- [x] 1.1 Pin the Omni checkpoint and add the profile. Verify the generated installer configuration resolves the checkpoint, encoder, and VAE.
- [x] 1.2 Generate the Omni workflows and Apps from the Qwen-Image 2.1 family. Verify the generated model and sampler inputs and document the profile selector.

## 2. Verify the packaged profile

- [x] 2.1 Run the packaged Ansible workflow installation test and inspect its receipt for the Omni profile.

## Archive review

The shared Qwen family selects the FP8 Omni model with 35 steps, CFG 5, er_sde
and simple scheduling (211c657a6).
