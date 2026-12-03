local g = import '../internal/graph.libsonnet';
local n = import '../internal/nodes.libsonnet';

function(models)
  local prompt = 'A greenhouse on a rocky coastline at dusk, warm light spilling from between rows of plants, low clouds over the water, and foreground grasses bending in the sea wind.';
  local dimensions = [
    { name: name, type: 'INT', widget: { name: name } }
    for name in ['width', 'height']
  ];
  local promptInput = [4, 'text', { height: 180, description: 'Describe the image you want to generate.' }];
  local canvas = [[6, 'width'], [6, 'height']];
  local seed = [[7, 'seed']];
  local styleCanvas = [[14, 'value'], [15, 'value']];
  local styleControls = [[12, 'strength_model']] + styleCanvas + seed;
  local panelPrompts = [
    [20, 'prompts', { height: 180, description: 'Enter one prompt per nonempty line.' }],
    [20, 'context', { height: 100, description: 'Add details shared by every panel.' }],
  ];
  local sequence(base, prefix, styled=false) = g.sequence(
    base,
    n.node(20, 'ImagegenPromptSequence', [
      'A greenhouse perched on the cliff.\nA rowboat tied up in a small cove.\nA lighthouse shining over the water.',
      'A rocky coastline at dusk, low clouds, warm lights against a cool sky.',
      'line',
      prefix,
    ], [380, 820], [680, 360], title='Panel prompts and shared context'),
    4,
    null,
    9,
    [base.last_link_id + 1, base.last_link_id + 2],
    textInput=if styled then 'prompt' else 'text'
  );
  // The sequence exporter expects one image per prompt, including when a
  // saved empty-latent widget contains a larger batch size.
  local onePerPanel(base, canvasInputs=[]) = g.variant(base, {
    updates: {
      '6': { inputs: canvasInputs + [{ name: 'batch_size', type: 'INT', widget: { name: 'batch_size' } }] },
    },
    nodes: [n.node(21, 'PrimitiveInt', [1, 'fixed'], [890, 650], [280, 85], title='Images per panel')],
    links: [[base.last_link_id + 1, 21, 0, 6, std.length(canvasInputs)]],
    metadata: { last_node_id: 21, last_link_id: base.last_link_id + 1 },
  });
  {
    local generation = self['text-to-image'],
    local image = g.referenceSequence(g.variant(generation, { updates: { '9': { widgets_values: ['Krea2/ImageToImage'] } } }),
                                      6,
                                      3,
                                      0,
                                      7,
                                      seed,
                                      [promptInput],
                                      9),
    local panels = sequence(generation, 'krea-2-sequence'),
    local sourcePanels = g.referenceSequence(panels, 6, 3, 0, 7, seed, panelPrompts, 9),
    local blendedPanels = g.referenceSequence(panels, 6, 3, 0, 7, seed, panelPrompts, 9, multiple=true),
    local chainedPanels = g.chainedSequence(self['prompt-sequence'], 7, 8, 9, panelPrompts + canvas + seed),
    'text-to-image': {
      config: {},
      extra: { ds: { offset: [40, 40], scale: 0.65 } },
      groups: [],
      last_node_id: 9,
      last_link_id: 9,
      version: 0.4,
      nodes: [
        n.node(1, 'UNETLoader', [models.checkpoint, 'default'], [0, 0], [330, 100]),
        n.node(2, 'CLIPLoader', [models.text_encoder, 'krea2', 'default'], [0, 140], [330, 120]),
        n.node(3, 'VAELoader', [models.vae], [0, 300], [330, 75]),
        n.node(4, 'CLIPTextEncode', [prompt], [380, 140], [420, 195], title='Prompt', bindings=['prompt']),
        n.node(5, 'ConditioningZeroOut', [], [420, 370], [300, 65]),
        n.node(6, 'EmptyLatentImage', [1024, 1024, 1], [420, 470], [320, 110], title='Output size'),
        n.node(7, 'KSampler', [0, 'randomize', 8, 1, 'euler', 'simple', 1], [1280, 140], [320, 285]),
        n.node(8, 'VAEDecode', [], [1640, 140], [200, 80]),
        n.node(9, 'SaveImage', ['Krea2/Turbo'], [1880, 140], [440, 475]),
      ],
      links: [
        [1, 2, 0, 4, 0],
        [2, 4, 0, 5, 0],
        [3, 1, 0, 7, 0],
        [4, 4, 0, 7, 1],
        [5, 5, 0, 7, 2],
        [6, 6, 0, 7, 3],
        [7, 7, 0, 8, 0],
        [8, 3, 0, 8, 1],
        [9, 8, 0, 9, 0],
      ],
    },
    'text-to-image.app': g.app(generation, [promptInput] + canvas + seed, 9),
    'image-to-image': image.workflow,
    'image-to-image.app': image.app,
    'style-reference': g.variant(self['text-to-image'], {
      metadata: { last_node_id: 15, last_link_id: 18 },
      removeNodes: [4],
      removeLinks: [2, 3, 4],
      updates: {
        '6': { inputs: dimensions, pos: [920, 470] },
        '9': { widgets_values: ['Krea2/StyleReference'] },
      },
      nodes: [
        n.node(4, 'TextEncodeQwenImageEditPlus', [prompt], [380, 140], [420, 195], title='Prompt and style conditioning', bindings=['prompt']),
        n.node(10, 'LoadImage', ['style-reference.png', 'image'], [0, 430], [330, 320], title='Style reference', bindings=['reference_1']),
        n.node(11, 'FluxKontextMultiReferenceLatentMethod', ['index_timestep_zero'], [890, 140], [350, 80]),
        n.node(12, 'LoraLoaderModelOnly', [models.lora, 1], [380, 0], [420, 95], title='Krea 2 style reference LoRA', bindings=['', 'style_weight']),
        n.node(13, 'ModelSamplingFlux', [1.15, 0.5, 1024, 1024], [890, 0], [350, 110]),
        n.node(14, 'PrimitiveInt', [1024, 'fixed'], [420, 490], [320, 85], title='Output width', bindings=['width']),
        n.node(15, 'PrimitiveInt', [1024, 'fixed'], [420, 610], [320, 85], title='Output height', bindings=['height']),
      ],
      links: [
        [2, 11, 0, 5, 0],
        [3, 13, 0, 7, 0],
        [4, 11, 0, 7, 1],
        [10, 3, 0, 4, 1],
        [11, 10, 0, 4, 2],
        [12, 4, 0, 11, 0],
        [13, 1, 0, 12, 0],
        [14, 12, 0, 13, 0],
        [15, 14, 0, 13, 1],
        [16, 15, 0, 13, 2],
        [17, 14, 0, 6, 0],
        [18, 15, 0, 6, 1],
      ],
    }),
    'style-reference.app': g.app(self['style-reference'], [[10, 'image'], [4, 'prompt']] + styleControls, 9),
    'two-style-reference': g.variant(self['style-reference'], {
      updates: {
        '9': { widgets_values: ['Krea2/TwoStyleReferences'] },
        '10': { title: 'Style reference 1' },
      },
      nodes: [n.node(16, 'LoadImage', ['style-reference-2.png', 'image'], [0, 815], [330, 320], title='Style reference 2', bindings=['reference_2'])],
      links: [[19, 16, 0, 4, 3]],
      metadata: { last_node_id: 16, last_link_id: 19 },
    }),
    'two-style-reference.app': g.app(self['two-style-reference'], [[10, 'image'], [16, 'image'], [4, 'prompt']] + styleControls, 9),
    'prompt-sequence': onePerPanel(panels),
    'prompt-sequence.app': g.app(self['prompt-sequence'], panelPrompts + canvas + seed, 9),
    'style-prompt-sequence': onePerPanel(sequence(self['style-reference'], 'krea-2-style-sequence', styled=true), dimensions),
    'style-prompt-sequence.app': g.app(self['style-prompt-sequence'], [[10, 'image']] + panelPrompts + styleControls, 9),
    'two-style-reference-prompt-sequence': onePerPanel(sequence(self['two-style-reference'], 'krea-2-two-style-sequence', styled=true), dimensions),
    'two-style-reference-prompt-sequence.app': g.app(self['two-style-reference-prompt-sequence'], [[10, 'image'], [16, 'image']] + panelPrompts + styleControls, 9),
    'image-to-image-prompt-sequence': sourcePanels.workflow,
    'image-to-image-prompt-sequence.app': sourcePanels.app,
    'multi-reference-prompt-sequence': blendedPanels.workflow,
    'multi-reference-prompt-sequence.app': blendedPanels.app,
    'chained-image-to-image-prompt-sequence': chainedPanels.workflow,
    'chained-image-to-image-prompt-sequence.app': chainedPanels.app,
  }
