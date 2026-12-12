local g = import '../internal/graph.libsonnet';
local moss = import '../moss-image/workflows.libsonnet';

function(models)
  local generation = moss(models, {
    title: 'MOSS-Image-heal INT8',
    image_prefix: 'MOSS-Image-heal',
    sequence_prefix: 'moss-image-heal',
  });
  local sequenceInputs = [
    [11, 'prompts', { height: 180, description: 'Enter one panel prompt per nonempty line.' }],
    [11, 'context', { height: 100, description: 'Add details shared by every panel.' }],
    [11, 'negative_prompt', { height: 100, description: 'Describe what to avoid in every panel.' }],
  ];
  local samplingInputs = [[8, 'seed'], [8, 'steps'], [8, 'cfg']];
  local textSequenceInputs = sequenceInputs + [[6, 'width'], [6, 'height']] + samplingInputs;
  local imageSequence = g.referenceSequence(generation['prompt-seq'], 6, 3, 0, 8, samplingInputs, sequenceInputs, 10);
  local referenceSequence = g.referenceSequence(generation['prompt-seq'], 6, 3, 0, 8, samplingInputs, sequenceInputs, 10, multiple=true);
  local chainedSequence = g.chainedSequence(generation['prompt-seq'], 8, 9, 10, textSequenceInputs);
  {
    txt2img: generation.txt2img,
    'txt2img.app': generation['txt2img.app'],
    layout: generation.layout,
    edit: generation.edit,
    'edit-ref-dual': generation['edit-ref-dual'],
    'pose-ref-multi': generation['pose-ref-multi'],
    'pose-ref-multi.app': generation['pose-ref-multi.app'],
    'prompt-seq-edit': generation['prompt-seq-edit'],
    'prompt-seq-edit-multi': generation['prompt-seq-edit-multi'],
    'prompt-seq-edit-multi.app': generation['prompt-seq-edit-multi.app'],
    'prompt-seq': generation['prompt-seq'],
    'prompt-seq.app': g.app(self['prompt-seq'], textSequenceInputs, 10),
    'prompt-seq-ref-multi': referenceSequence.workflow,
    'prompt-seq-ref-multi.app': referenceSequence.app,
    'prompt-seq-img2img': imageSequence.workflow,
    'prompt-seq-img2img.app': imageSequence.app,
    'prompt-seq-img2img-chained': chainedSequence.workflow,
    'prompt-seq-img2img-chained.app': chainedSequence.app,
  }
