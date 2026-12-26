## 1. Generate pose-guided workflows

- [x] 1.1 Add the two profile-specific graphs, Apps and component declarations.
- [x] 1.2 Document the inputs and model coverage.
- [x] 1.3 Verify generated node connections and the default pose image path.

## 2. Combine a pose and a character reference

- [x] 2.1 Add Anima and MOSS-Image workflows and Apps with separate skeleton and character image inputs.
- [x] 2.2 Register the graphs for deployment and document the controls in the user guide.
- [x] 2.3 Verify both generated catalogs and exercise the Anima App's graph on the rental.

## 3. Guide an image generation session

- [x] 3.1 Rename the ComfyUI experiment skill to `repo-image-gen` and update its discovery and callers.
- [x] 3.2 Cover rental, application deployment, rendering with pose and character inputs, and result retrieval while preserving the experiment procedures.
- [x] 3.3 Validate the renamed skill, discovery links and offline evaluation configuration.

## Archive review

Anima and MOSS have pose and pose-ref variants. Design records Anima runtime
evidence and the MOSS two-stage graph check (9a405f607).
