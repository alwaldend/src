// USO separates subject latents and SigLIP/projector style references.
local shared = import '../internal/flux1_reference.libsonnet';

function(models)
  local workflows = {
    ref: shared.reference(models, 1, 0, 20, 3.5, 'USO'),
    'ref-style': shared.reference(models, 0, 1, 20, 3.5, 'USO'),
    'ref-character-style': shared.reference(models, 1, 2, 20, 3.5, 'USO'),
  };
  workflows {
    'prompt-seq-ref': shared.sequence(workflows.ref, 'USO-subject'),
    'prompt-seq-style': shared.sequence(workflows['ref-style'], 'USO-style'),
    'prompt-seq': shared.sequence(workflows['ref-character-style'], 'USO-combined'),
  }
