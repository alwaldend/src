// UMO-UNO retains ordered subject references without USO's style branch.
local shared = import '../internal/flux1_reference.libsonnet';

function(models)
  local workflows = {
    ref: shared.reference(models, 1, 0, 25, 4.0, 'UMO-UNO', referenceSize=512),
    'ref-multi': shared.reference(models, 3, 0, 25, 4.0, 'UMO-UNO', referenceSize=512),
  };
  workflows {
    'prompt-seq-ref': shared.sequence(workflows.ref, 'UMO-UNO-subject'),
    'prompt-seq-ref-multi': shared.sequence(workflows['ref-multi'], 'UMO-UNO-multiple'),
  }
