## 1. Android progress

- [x] 1.1 Cover the visible status during inference with animations disabled.
- [x] 1.2 Respect animation preferences in the editor and selection dialog.
- [x] 1.3 Verify both settings and progress removal after completion.

On Android 15 with Gemma 4 E2B, the original editor exposed only the
spinner description at animation scale zero. The updated editor showed
Checking… alongside the prior result and cleared the label on completion.
Changing the scale to one restored the spinner without restarting the app.
