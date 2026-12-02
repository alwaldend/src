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
  local imageSequence = g.referenceSequence(generation['prompt-sequence'], 6, 3, 0, 8, samplingInputs, sequenceInputs, 10);
  local referenceSequence = g.referenceSequence(generation['prompt-sequence'], 6, 3, 0, 8, samplingInputs, sequenceInputs, 10, multiple=true);
  local chainedSequence = g.chainedSequence(generation['prompt-sequence'], 8, 9, 10, textSequenceInputs);
  {
    'text-to-image': generation['text-to-image'],
    'text-to-image.app': generation['text-to-image.app'],
    'layout-guided': generation['layout-guided'],
    'prompt-sequence': generation['prompt-sequence'],
    'prompt-sequence.app': g.app(self['prompt-sequence'], textSequenceInputs, 10),
    'multi-reference-prompt-sequence': referenceSequence.workflow,
    'multi-reference-prompt-sequence.app': referenceSequence.app,
    'image-to-image-prompt-sequence': imageSequence.workflow,
    'image-to-image-prompt-sequence.app': imageSequence.app,
    'chained-image-to-image-prompt-sequence': chainedSequence.workflow,
    'chained-image-to-image-prompt-sequence.app': chainedSequence.app,
  }
