## Why

Make AtomicChat Muse Glimmer 1.5 30B available on the llama rental.

## What Changes

Add a selectable Muse profile and deploy it using the existing model override.
Enable image input on the running rental through Ansible.
Use the same llama.cpp release for all models, local inference and the UI.

## Impact

The rental uses the standard disk and price limits. Other profiles and the
default selection remain available.
