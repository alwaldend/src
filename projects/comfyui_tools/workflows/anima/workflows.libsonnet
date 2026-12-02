local g = import '../internal/graph.libsonnet';
local n = import '../internal/nodes.libsonnet';

function(models)
  local quality = 'masterpiece, best quality, score_7, safe';
  local prompt = quality + ', anime illustration of a blue mail robot crossing a stone bridge above a mountain stream, soft morning light and clear silhouettes';
  local negative = 'worst quality, low quality, score_1, score_2, blurry, jpeg artifacts, watermark';
  local sampler = [0, 'randomize', 30, 4, 'euler', 'simple'];
  local poseSampler = [0, 'randomize', 30, 4, 'er_sde', 'simple'];
  local poseDimensions = [{ name: field, type: 'INT', widget: { name: field } } for field in ['width', 'height']];
  local samplingInputs = [[7, 'seed'], [7, 'steps'], [7, 'cfg']];
  local sequenceInputs = [
    [10, 'prompts', { height: 180, description: 'Enter one prompt per nonempty line.' }],
    [10, 'context', { height: 100, description: 'Add details shared by every panel.' }],
    [10, 'negative_prompt', { height: 100, description: 'Describe what to avoid in every panel.' }],
  ];
  local textSequenceInputs = sequenceInputs + [[6, 'width'], [6, 'height']] + samplingInputs;
  {
    local imageSequence = g.referenceSequence(self['prompt-sequence'], 6, 3, 0, 7, samplingInputs, sequenceInputs, 9),
    local referenceSequence = g.referenceSequence(self['prompt-sequence'], 6, 3, 0, 7, samplingInputs, sequenceInputs, 9, multiple=true),
    local chainedSequence = g.chainedSequence(self['prompt-sequence'], 7, 8, 9, textSequenceInputs),
    'text-to-image': {
      config: {},
      extra: { ds: { offset: [40, 40], scale: 0.65 } },
      groups: [],
      last_node_id: 9,
      last_link_id: 9,
      version: 0.4,
      nodes: [
        n.node(1, 'UNETLoader', [models.checkpoint, 'default'], [0, 0], [330, 100]),
        n.node(2, 'CLIPLoader', [models.text_encoder, 'stable_diffusion', 'default'], [0, 140], [330, 120]),
        n.node(3, 'VAELoader', [models.vae], [0, 300], [330, 75]),
        n.node(4, 'CLIPTextEncode', [prompt], [380, 0], [420, 180], title='Prompt', bindings=['prompt']),
        n.node(5, 'CLIPTextEncode', [negative], [380, 220], [420, 140], title='Negative prompt', bindings=['negative_prompt']),
        n.node(6, 'EmptyLatentImage', [1024, 1024, 1], [380, 400], [320, 110], title='Output size'),
        n.node(7, 'KSampler', sampler + [1], [850, 0], [320, 285]),
        n.node(8, 'VAEDecode', [], [1220, 0], [200, 80]),
        n.node(9, 'SaveImage', ['Anima/TextToImage'], [1460, 0], [440, 475]),
      ],
      links: [
        [1, 2, 0, 4, 0],
        [2, 2, 0, 5, 0],
        [3, 1, 0, 7, 0],
        [4, 4, 0, 7, 1],
        [5, 5, 0, 7, 2],
        [6, 6, 0, 7, 3],
        [7, 7, 0, 8, 0],
        [8, 3, 0, 8, 1],
        [9, 8, 0, 9, 0],
      ],
    },
    'text-to-image.app': g.textToImageApp(self['text-to-image'], 4, 5, 6, 7, 9),
    'pose-guided': g.variant(self['text-to-image'], {
      updates: {
        '4': { widgets_values: [quality + ', full-body anime illustration of a dancer wearing a blue jacket and white sneakers on a sunlit stage'] },
        '6': {
          title: 'Output size from pose map',
          inputs: poseDimensions,
        },
        '7': { widgets_values: poseSampler + [1] },
        '9': { widgets_values: ['Anima/PoseGuided'] },
      },
      nodes: [
        n.node(10, 'LoadImage', ['openposes_dance_01.png', 'image'], [0, 660], [330, 330], title='OpenPose skeleton', bindings=['reference_1']),
        n.node(11, 'ImageScaleToTotalPixels', ['nearest-exact', 1, 16], [380, 660], [320, 120], title='Scale pose map to one megapixel'),
        n.node(12, 'GetImageSize', [], [760, 660], [250, 100]),
        n.node(13, 'VAEEncode', [], [760, 860], [250, 80], title='Encode pose map'),
        n.node(14, 'LoraLoaderModelOnly', [models.pose_lora, 1], [0, -180], [330, 100]),
        n.node(15, 'AnimaControlApply', [models.pose_lora, 1], [380, -180], [370, 120]),
        n.node(16, 'CFGZeroStar', [], [820, -180], [250, 75]),
      ],
      removeLinks: [3],
      links: [
        [10, 10, 0, 11, 0],
        [11, 11, 0, 12, 0],
        [12, 12, 0, 6, 0],
        [13, 12, 1, 6, 1],
        [14, 11, 0, 13, 0],
        [15, 3, 0, 13, 1],
        [16, 1, 0, 14, 0],
        [17, 14, 0, 15, 0],
        [18, 13, 0, 15, 1],
        [19, 15, 0, 16, 0],
        [20, 16, 0, 7, 0],
      ],
      metadata: { last_node_id: 16, last_link_id: 20 },
    }),
    'pose-guided.app': g.app(self['pose-guided'], [
      [10, 'image'],
      [4, 'text', { height: 180, description: 'Describe the character, clothing, and scene.' }],
      [15, 'strength'],
    ], 9),
    'pose-and-reference': g.variant(self['pose-guided'], {
      removeNodes: [6],
      removeLinks: [12, 13],
      updates: {
        '4': { widgets_values: [quality + ', full-body anime illustration of the character in the reference image, soft daylight'] },
        '7': { widgets_values: poseSampler + [0.65] },
        '9': { widgets_values: ['Anima/PoseAndReference'] },
        '10': { title: 'Target pose', widgets_values: ['openposes_tpose_01.png', 'image'] },
      },
      nodes: [
        n.node(17, 'LoadImage', ['anima-reference.png', 'image'], [0, 1070], [330, 330], title='Character reference', bindings=['reference_2']),
        n.node(18, 'ImageScale', ['lanczos', 1024, 1024, 'center'], [380, 1070], [330, 155], title='Fit character reference to pose canvas') {
          inputs+: poseDimensions,
        },
        n.node(6, 'VAEEncode', [], [760, 1070], [320, 80], title='Encode character reference as starting latent'),
      ],
      links: [
        [21, 17, 0, 18, 0],
        [22, 12, 0, 18, 1],
        [23, 12, 1, 18, 2],
        [24, 18, 0, 6, 0],
        [25, 3, 0, 6, 1],
      ],
      metadata: { last_node_id: 18, last_link_id: 25 },
    }),
    'pose-and-reference.app': g.app(self['pose-and-reference'], [
      [10, 'image', { description: 'Select the target skeleton PNG.' }],
      [17, 'image', { description: 'Upload or select the character image to start from.' }],
      [4, 'text', { height: 180, description: 'Describe the character, clothing, and scene.' }],
      [15, 'strength', { description: 'Set how strongly the skeleton guides the pose.' }],
      [7, 'denoise', { description: 'Lower values preserve more of the character image. Higher values allow larger pose changes.' }],
    ], 9),
    'image-to-image': g.variant(self['text-to-image'], {
      removeNodes: [6],
      updates: {
        '7': { widgets_values: sampler + [0.65] },
        '9': { widgets_values: ['Anima/ImageToImage'] },
      },
      nodes: [
        n.node(6, 'VAEEncode', [], [380, 610], [320, 75]),
        n.node(10, 'LoadImage', ['reference.png', 'image'], [0, 425], [330, 330], title='Source image', bindings=['reference_1']),
        n.node(11, 'ImageScale', ['lanczos', 1024, 1024, 'center'], [380, 400], [320, 155], title='Output size', bindings=['', 'width', 'height']),
      ],
      links: [
        [10, 10, 0, 11, 0],
        [11, 11, 0, 6, 0],
        [12, 3, 0, 6, 1],
      ],
      metadata: { last_node_id: 11, last_link_id: 12 },
    }),
    'image-to-image.app': g.app(self['image-to-image'], [
      [10, 'image'],
      [4, 'text', { height: 180, description: 'Describe the desired result.' }],
      [5, 'text', { height: 100, description: 'Describe what to avoid in the image.' }],
      [11, 'width'],
      [11, 'height'],
      [7, 'denoise', { description: 'Higher values allow more changes to the source image.' }],
    ] + samplingInputs, 9),
    'prompt-sequence': g.sequence(
      g.variant(self['text-to-image'], {
        updates: {
          '6': { inputs: [{ name: 'batch_size', type: 'INT', widget: { name: 'batch_size' } }] },
        },
        nodes: [
          n.node(11, 'PrimitiveInt', [1, 'fixed'], [0, 425], [330, 100], title='Images per panel'),
        ],
        links: [[13, 11, 0, 6, 0]],
        metadata: { last_node_id: 11 },
      }),
      n.node(10, 'ImagegenPromptSequence', [
        'The blue mail robot crosses a stone bridge.\n\nThe blue mail robot stops at a cottage gate.\n\nThe blue mail robot delivers a letter.',
        quality + ', anime illustration of a blue mail robot in a quiet mountain village, soft morning light',
        'line',
        'anima-sequence',
      ], [0, 575], [680, 360], title='Panel prompts and shared context'),
      4,
      5,
      9,
      [10, 11, 12]
    ),
    'prompt-sequence.app': g.app(self['prompt-sequence'], textSequenceInputs, 9),
    'multi-reference-prompt-sequence': referenceSequence.workflow,
    'multi-reference-prompt-sequence.app': referenceSequence.app,
    'image-to-image-prompt-sequence': imageSequence.workflow,
    'image-to-image-prompt-sequence.app': imageSequence.app,
    'chained-image-to-image-prompt-sequence': chainedSequence.workflow,
    'chained-image-to-image-prompt-sequence.app': chainedSequence.app,
  }
