local g = import '../internal/graph.libsonnet';
local n = import '../internal/nodes.libsonnet';

function(models)
  local prompt = 'A greenhouse on a rocky coastline at dusk, warm light spilling from between rows of plants, low clouds over the water, and foreground grasses bending in the sea wind.';
  local dimensions = [
    { name: name, type: 'INT', widget: { name: name } }
    for name in ['width', 'height']
  ];
  {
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
        n.node(4, 'CLIPTextEncode', [prompt], [380, 140], [420, 195], title='Prompt'),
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
    'text-to-image.app': g.app(self['text-to-image'], [
      [4, 'text', { height: 180, description: 'Describe the image you want to generate.' }],
      [6, 'width'],
      [6, 'height'],
      [7, 'seed'],
    ], 9),
    'style-reference': g.variant(self['text-to-image'], {
      metadata: { last_node_id: 15, last_link_id: 18 },
      removeNodes: [4],
      removeLinks: [2, 3, 4],
      updates: {
        '6': { inputs: dimensions, pos: [920, 470] },
        '9': { widgets_values: ['Krea2/StyleReference'] },
      },
      nodes: [
        n.node(4, 'TextEncodeQwenImageEditPlus', [prompt], [380, 140], [420, 195], title='Prompt and style conditioning'),
        n.node(10, 'LoadImage', ['style-reference.png', 'image'], [0, 430], [330, 320], title='Style reference'),
        n.node(11, 'FluxKontextMultiReferenceLatentMethod', ['index_timestep_zero'], [890, 140], [350, 80]),
        n.node(12, 'LoraLoaderModelOnly', [models.lora, 1], [380, 0], [420, 95], title='Krea 2 style reference LoRA'),
        n.node(13, 'ModelSamplingFlux', [1.15, 0.5, 1024, 1024], [890, 0], [350, 110]),
        n.node(14, 'PrimitiveInt', [1024, 'fixed'], [420, 490], [320, 85], title='Output width'),
        n.node(15, 'PrimitiveInt', [1024, 'fixed'], [420, 610], [320, 85], title='Output height'),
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
  }
