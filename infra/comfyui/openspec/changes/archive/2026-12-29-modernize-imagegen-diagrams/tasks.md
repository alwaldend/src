## 1. ImageGen diagrams

- [x] 1.1 Separate the request, setup and build paths. Check the diagrams against the worker, Terraform and image definitions.
- [x] 1.2 Verify the shared theme, light and dark SVG links and full-size views in the built docs. Inspect readability at article and phone widths.

## Verification

The four pages previously failed the check for linked SVG pairs. The Hugo build now links each diagram to a full-size view and includes the light and dark SVGs. All eight assets and four Mermaid sources matched their inputs byte for byte. Checked both themes at full, article and phone widths. The request, build and provisioning paths agree with the worker, image and Terraform definitions.
