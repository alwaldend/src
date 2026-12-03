## Design

The existing profile selector consumes public, revision-pinned model downloads and packages the Krea 2 workflow family. Ansible reads the workflow names and first-party nodes from the shared model catalog. The expanded family reuses the four model files for text, image and style-reference inputs. The selected Turbo INT8 files total about 19.4 GB on disk and can use the existing 48 GB hardware option. GPU memory and performance require live measurement.

## Offline verification

The packaged Ansible installation fixture compares every installed workflow file with its catalog entry byte for byte. It stages the Krea 2 workflows without downloading the model weights or contacting a rental.
