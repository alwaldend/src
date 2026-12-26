# ming-image Specification

## Purpose

Ming-Image graphs and ComfyUI Apps support generation, reference editing,
layer decomposition and batch workflows.

## Requirements

### Requirement: Native Ming-Image workflows and Apps

The workflow catalog SHALL publish paired editable graphs and ComfyUI Apps for
Ming text-to-image, reference editing, layer decomposition, and supported
prompt and directory sequences.

#### Scenario: Edit from references

- **WHEN** a user supplies an edit prompt and the workflow's reference images
- **THEN** the graph encodes the references with Ming's native edit conditioning
  and sizes the generated canvas from the first reference.

#### Scenario: Generate a prompt sequence

- **WHEN** a user supplies multiple prompts to a Ming prompt-sequence App
- **THEN** the graph produces a sequence with one result per prompt.
