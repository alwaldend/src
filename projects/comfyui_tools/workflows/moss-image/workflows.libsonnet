// Native MOSS examples adapted from Comfy-Org/workflow_templates at
// 36ecd0663961c5e1e83f7c0ea521658b33b36bbc; see the project README.
local g = import '../internal/graph.libsonnet';
local n = import '../internal/nodes.libsonnet';
local caption = 'A small blue robot reading a book on a wooden bench in a snowy park, watercolor illustration, clear silhouettes, soft winter light.';
local negative = 'worst quality, bad anatomy, watermark, jpeg artifact';
local boxes = [
  { x: 200, y: 160, width: 620, height: 720, metadata: { type: 'obj', text: '', desc: 'A small blue robot reading a book on a wooden bench', palette: [] } },
];
local panels = 'A small blue robot reads a book on a snowy park bench at dawn.\n\nA small blue robot reads a book on a snowy park bench at noon.\n\nA small blue robot reads a book on a snowy park bench at sunset.';
local sequenceNode(id, prefix, prompts=panels, context='Watercolor illustration, clear silhouettes, soft light.') =
  n.node(id, 'ImagegenPromptSequence', [prompts, context, 'line', prefix], [0, 1640], [680, 380], title='Panel prompts and shared negative text');
local station = 'Delicate ink and watercolor illustration. A traveler with an auburn bob, round glasses, turquoise cap, yellow duffel coat, dark trousers and red boots. A red suitcase with a white star rests by her feet. A wooden bench at a snowy alpine railway station, red station house to the right, fir trees and mountains in pale morning light.';
local appearance = 'Use the character design and clothing from Image 2, the drawing style and palette from Image 3, and the recurring details from Image 4.';
local referenceControls(offset) = [
  [offset + 15, 'image', { description: 'Image 2: character and outfit.' }],
  [offset + 17, 'image', { description: 'Image 3: illustration style and colors.' }],
  [offset + 19, 'image', { description: 'Image 4: approved panel or detail to repeat.' }],
  [offset + 1, 'unet_name', { description: 'Select the MOSS checkpoint for the edit pass.' }],
];

// Keep the first two references and append two more to each encoder's autogrow group.
local storyboardEdit(dual, referenceMP=1) =
  local additional = ['Illustration style', 'Continuity reference'];
  local scale = ['lanczos', referenceMP, 16];
  local encoders = [node for node in dual.nodes if node.type == 'TextEncodeMOSSImageEdit'];
  g.variant(dual, {
    nodes: std.flattenArrays(std.mapWithIndex(function(i, title) [
      n.node(17 + 2 * i, 'LoadImage', ['reference-' + (i + 3) + '.png', 'image'], [1700 + 800 * i, 850], [340, 320], title=title, bindings=['reference_' + (i + 3)]),
      n.node(18 + 2 * i, 'ImageScaleToTotalPixels', scale, [2100 + 800 * i, 850], [320, 120], title='Scale ' + title),
    ], additional)),
    updates: {
      [std.toString(node.id)]: {
        inputs: node.inputs[:3] + [
          { name: 'images.image_' + index, type: 'IMAGE', shape: 7 }
          for index in [2, 3]
        ] + node.inputs[3:],
      }
      for node in encoders
    } + {
      '1': { title: 'MOSS edit checkpoint' },
      '15': { title: 'Image 2: Character reference' },
      '16': { widgets_values: scale },
    },
    // The VAE follows the variable-length image group.
    removeLinks: [19, 20],
    links: [
      [19, 3, 0, 4, 5],
      [20, 3, 0, 5, 5],
      [24, 17, 0, 18, 0],
      [25, 18, 0, 4, 3],
      [26, 18, 0, 5, 3],
      [27, 19, 0, 20, 0],
      [28, 20, 0, 4, 4],
      [29, 20, 0, 5, 4],
    ],
    metadata: { last_node_id: 20, last_link_id: 29 },
  });

// The pose pass supplies image 1 and the canvas. A separate edit loader allows
// switching checkpoints without changing the model used by the SFT pose LoRA.
local poseEdit(pose, edit, separateModel=false) =
  local shared = { '2': 2, '3': 3, '6': 6, '12': 9 } + (if separateModel then {} else { '1': 1 });
  local editId(id) = std.get(shared, std.toString(id), 16 + id);
  local retained(id) = !std.objectHas(shared, std.toString(id)) && !std.member([11, 13], id);
  g.variant(pose, {
    removeNodes: [10],
    removeLinks: [10],
    updates: { '4': { title: 'Pose and scene prompt' }, '11': { title: 'Pose skeleton' } },
    nodes: [
      node { id: editId(node.id), pos: [node.pos[0] + 2160, node.pos[1]], order: node.order + 16 }
      for node in edit.nodes
      if retained(node.id)
    ],
    links: [
      [pose.last_link_id + link[0], editId(link[1]), link[2], editId(link[3]), link[4]]
      for link in edit.links
      if retained(link[3])
    ],
    metadata: { last_node_id: editId(edit.last_node_id), last_link_id: pose.last_link_id + edit.last_link_id },
  });

function(models, generation={ title: 'MOSS-Image SFT INT8', image_prefix: 'MOSS-Image', sequence_prefix: 'moss-image' }) {
  txt2img: {
    config: {},
    extra: { ds: { offset: [60, 60], scale: 0.6 } },
    groups: [],
    last_link_id: 10,
    last_node_id: 10,
    version: 0.4,
    nodes: [
      n.node(1, 'UNETLoader', [models.checkpoint, 'default'], [0, 0], [340, 120], title=generation.title),
      n.node(2, 'CLIPLoader', [models.text_encoder, 'moss_image', 'default'], [0, 200], [340, 140]),
      n.node(3, 'VAELoader', [models.vae], [0, 420], [340, 100]),
      n.node(4, 'CLIPTextEncode', [caption], [420, 0], [420, 260], title='Example scene', bindings=['prompt']),
      n.node(5, 'CLIPTextEncode', [negative], [420, 340], [420, 180], bindings=['negative_prompt']),
      n.node(6, 'EmptyFlux2LatentImage', [1024, 1024, 1], [420, 620], [320, 140]),
      n.node(7, 'SkipLayerGuidanceDiTSimple', ['', '22', 0, 0.5], [900, 0], [340, 160]),
      n.node(8, 'KSampler', [42, 'fixed', 25, 2.5, 'er_sde', 'simple', 1], [1300, 0], [340, 300]),
      n.node(9, 'VAEDecode', [], [1700, 0], [320, 100]),
      n.node(10, 'SaveImage', [generation.image_prefix + '-example'], [2080, 0], [360, 360]),
    ],
    links: [
      [1, 1, 0, 7, 0],
      [2, 2, 0, 4, 0],
      [3, 2, 0, 5, 0],
      [4, 7, 0, 8, 0],
      [5, 4, 0, 8, 1],
      [6, 5, 0, 8, 2],
      [7, 6, 0, 8, 3],
      [8, 8, 0, 9, 0],
      [9, 3, 0, 9, 1],
      [10, 9, 0, 10, 0],
    ],
  },
  'txt2img.app': g.textToImageApp(self.txt2img, 4, 5, 6, 8, 10),
  'txt2img-base': g.variant(self.txt2img, {
    updates: {
      '1': { widgets_values: [models.base_checkpoint, 'default'], title: 'MOSS-Image Base INT8' },
      '10': { widgets_values: ['MOSS-Image-Base-example'] },
    },
  }),
  'txt2img-base.app': g.textToImageApp(self['txt2img-base'], 4, 5, 6, 8, 10),
  'txt2img-base-euler-50': g.variant(self['txt2img-base'], {
    updates: { '8': { widgets_values: [42, 'fixed', 50, 3, 'euler', 'simple', 1] } },
  }),
  layout: g.variant(self.txt2img, {
    nodes: [
      n.node(11, 'CreateBoundingBoxes', [1024, 1024, boxes, boxes], [0, 850], [600, 650], title='Example layout: edit the object box', bindings=['width', 'height']),
      n.node(12, 'MOSSImageLayoutPrompt', [caption, 1024, 1024, '1'], [750, 850], [440, 280], bindings=['prompt']),
      n.node(13, 'GetImageSize', [], [750, 1240], [320, 100]),
    ],
    updates: {
      '4': { inputs: [{ name: 'clip', type: 'CLIP' }, { name: 'text', type: 'STRING', widget: { name: 'text' } }] },
      '10': { widgets_values: [generation.image_prefix + '-layout-example'] },
    },
    links: [
      [11, 11, 2, 12, 0],
      [12, 12, 0, 4, 1],
      [13, 11, 0, 13, 0],
      [14, 13, 0, 6, 0],
      [15, 13, 1, 6, 1],
      [16, 13, 0, 12, 1],
      [17, 13, 1, 12, 2],
    ],
    metadata: { last_node_id: 13, last_link_id: 17 },
  }),
  'layout-base': g.variant(self.layout, {
    updates: {
      '1': { widgets_values: [models.base_checkpoint, 'default'], title: 'MOSS-Image Base INT8' },
      '10': { widgets_values: ['MOSS-Image-Base-layout-example'] },
    },
  }),
  edit: g.variant(self.txt2img, {
    nodes: [
      n.node(11, 'LoadImage', ['reference.png', 'image'], [0, 850], [340, 320], title='Select the image to edit', bindings=['reference_1']),
      n.node(12, 'ImageScaleToTotalPixels', ['lanczos', 1, 16], [420, 850], [320, 120]),
      n.node(13, 'GetImageSize', [], [800, 850], [320, 100]),
      n.node(14, 'LoraLoaderModelOnly', [models.edit_lora, 1], [0, -200], [400, 120]),
    ],
    updates: {
      '4': n.node(4, 'TextEncodeMOSSImageEdit', ['Change the robot to red. Keep the scene, pose and illustration style unchanged.', 'Moss-Image-Edit', 1], [420, 0], [420, 260]),
      '5': n.node(5, 'TextEncodeMOSSImageEdit', [negative, 'Moss-Image-Edit', 1], [420, 340], [420, 180]),
      '7': { widgets_values: ['', '22', 0, 1] },
      '8': { widgets_values: [42, 'fixed', 30, 4, 'euler', 'normal', 1] },
      '10': { widgets_values: [generation.image_prefix + '-edit-example'] },
    },
    removeLinks: [1],
    links: [
      [11, 1, 0, 14, 0],
      [12, 14, 0, 7, 0],
      [13, 11, 0, 12, 0],
      [14, 12, 0, 13, 0],
      [15, 13, 0, 6, 0],
      [16, 13, 1, 6, 1],
      [17, 12, 0, 4, 1],
      [18, 12, 0, 5, 1],
      [19, 3, 0, 4, 3],
      [20, 3, 0, 5, 3],
    ],
    metadata: { last_node_id: 14, last_link_id: 20 },
  }),
  'edit-ref-dual': g.variant(self.edit, {
    nodes: [
      n.node(15, 'LoadImage', ['donor.png', 'image'], [0, 1220], [340, 320], title='Image 2: Donor reference', bindings=['reference_2']),
      n.node(16, 'ImageScaleToTotalPixels', ['lanczos', 1, 16], [420, 1220], [320, 120], title='Scale donor reference'),
    ],
    updates: {
      '4': {
        widgets_values: ['Edit Image 1. Replace its main object with the corresponding object from Image 2. Match Image 1’s lighting, scale, and perspective. Keep the surrounding scene unchanged.', 'Moss-Image-Edit', 1],
      },
      '11': { title: 'Image 1: Base image' },
    },
    links: [
      [21, 15, 0, 16, 0],
      [22, 16, 0, 4, 2],
      [23, 16, 0, 5, 2],
    ],
    metadata: { last_node_id: 16, last_link_id: 23 },
  }),
  pose: g.variant(self.edit, {
    removeNodes: [7],
    removeLinks: [4, 12],
    links: [[21, 14, 0, 8, 0]],
    updates: (if std.objectHas(models, 'sft_checkpoint') then {
                '1': { widgets_values: [models.sft_checkpoint, 'default'], title: 'MOSS-Image SFT INT8' },
              } else {}) + {
      '4': {
        title: 'Prompt',
        widgets_values: ['A full-body watercolor illustration of a dancer in a green coat on a sunlit stage.', 'ai-toolkit', 1],
        properties: { evaluation: ['prompt'] },
      },
      '5': { widgets_values: [negative, 'ai-toolkit', 1], properties: { evaluation: ['negative_prompt'] } },
      '8': { widgets_values: [42, 'fixed', 30, 4, 'euler', 'simple', 1] },
      '10': { widgets_values: ['MOSS-Image/PoseGuided'] },
      '11': { title: 'Pose skeleton PNG', widgets_values: ['openposes_dance_01.png', 'image'] },
      '12': { widgets_values: ['nearest-exact', 1, 16] },
      '14': { title: 'MOSS-Image SFT pose LoRA', widgets_values: [models.pose_lora, 1] },
    },
    metadata: { last_link_id: 21 },
  }),
  'pose.app': g.app(self.pose, [
    [11, 'image'],
    [4, 'prompt', { height: 180, description: 'Describe the subject and scene.' }],
  ], 10),
  'pose-ref':
    local edit = g.variant(self['edit-ref-dual'], {
      updates: {
        '4': {
          title: 'Character edit instruction',
          widgets_values: ['Give the subject in Image 1 the face, hair and outfit from Image 2. Keep the body pose, framing, lighting and background of Image 1.', 'Moss-Image-Edit', 1],
        },
        '10': { widgets_values: ['MOSS-Image/PoseAndReference'] },
        '15': { title: 'Character reference' },
      },
    });
    poseEdit(self.pose, edit),
  'pose-ref.app': g.app(self['pose-ref'], [
    [11, 'image', { description: 'Choose a skeleton for the body pose and framing.' }],
    [31, 'image', { description: 'Upload the character whose appearance you want to use.' }],
    [4, 'prompt', { height: 180, description: 'Describe the posed subject and scene in Image 1.' }],
    [20, 'prompt', { height: 180, description: 'Describe which details to copy from the character reference in Image 2.' }],
  ], 26),
  'pose-ref-multi':
    local edit = g.variant(storyboardEdit(self['edit-ref-dual']), {
      updates: {
        '4': {
          title: 'Reference transfer instruction',
          widgets_values: ['Keep the body pose, framing and background of Image 1. ' + appearance, 'Moss-Image-Edit', 1],
        },
        '10': { widgets_values: [generation.image_prefix + '/PoseStoryboard'] },
      },
    });
    local pose = g.variant(self.pose, {
      updates: {
        '4': { widgets_values: [station + ' Full body, standing with crossed legs and her right arm extended to the side.', 'ai-toolkit', 1] },
      },
    });
    poseEdit(pose, edit, separateModel=true),
  'pose-ref-multi.app': g.app(self['pose-ref-multi'], [
    [11, 'image', { description: 'OpenPose skeleton for the first pass.' }],
    [4, 'prompt', { height: 180, description: 'Describe the subject, clothes, action, setting and recurring objects.' }],
  ] + referenceControls(16) + [
    [20, 'prompt', { height: 180, description: 'Image 1 is the posed scene. Describe the details to take from Images 2–4.' }],
  ], 26),
  'control-color-depth': g.variant(self.txt2img, {
    nodes: [
      n.node(11, 'LoadImage', ['color-map.png', 'image'], [0, 850], [340, 320], title='Prepared flat region colors, 1024 square', bindings=['reference_1']),
      n.node(12, 'LoadImage', ['depth-map.png', 'image'], [420, 850], [340, 320], title='Prepared depth: near is white, 1024 square', bindings=['reference_2']),
      n.node(13, 'LoraLoaderModelOnly', [models.control_lora, 1], [0, -200], [420, 120]),
      n.node(14, 'MOSSImageControl', [1, 0, 0.6], [900, 850], [340, 180]),
      n.node(15, 'TemporalScoreRescaling', [0.95, 1], [900, -400], [340, 120]),
      n.node(16, 'ModelSamplingAuraFlow', [5, 'flow'], [900, -200], [340, 120]),
      n.node(17, 'SamplerER_SDE', ['ER-SDE', 3, 1, 1.05], [900, 300], [340, 160]),
      n.node(18, 'BasicScheduler', ['simple', 25, 1], [900, 550], [340, 160]),
    ],
    updates: {
      '7': { widgets_values: ['', '24', 0, 1] },
      '8': n.node(8, 'SamplerCustom', [true, 42, 'fixed', 3], [1300, 0], [340, 300]),
      '10': { widgets_values: ['MOSS-Image-control-example'] },
    },
    removeLinks: [1, 4, 5, 6, 7],
    links: [
      [11, 1, 0, 7, 0],
      [12, 7, 0, 15, 0],
      [13, 15, 0, 16, 0],
      [14, 16, 0, 13, 0],
      [15, 13, 0, 8, 0],
      [16, 13, 0, 18, 0],
      [17, 4, 0, 14, 0],
      [18, 5, 0, 14, 1],
      [19, 3, 0, 14, 2],
      [20, 11, 0, 14, 3],
      [21, 12, 0, 14, 4],
      [22, 14, 0, 8, 1],
      [23, 14, 1, 8, 2],
      [24, 17, 0, 8, 3],
      [25, 18, 0, 8, 4],
      [26, 6, 0, 8, 5],
    ],
    metadata: { last_node_id: 18, last_link_id: 26 },
  }),
  'prompt-seq': g.sequence(self.txt2img, sequenceNode(11, generation.sequence_prefix), 4, 5, 10, [11, 12, 13]),
  'prompt-seq-base': g.sequence(self['txt2img-base'], sequenceNode(11, 'moss-image-base'), 4, 5, 10, [11, 12, 13]),
  'prompt-seq-layout': g.sequence(self.layout, sequenceNode(14, 'moss-image-layout'), 12, 5, 10, [18, 19, 20], textInput='prompt', negativeTextInput='text'),
  'prompt-seq-layout-base': g.sequence(self['layout-base'], sequenceNode(14, 'moss-image-base-layout'), 12, 5, 10, [18, 19, 20], textInput='prompt', negativeTextInput='text'),
  'prompt-seq-edit': g.sequence(self.edit, sequenceNode(15, generation.sequence_prefix + '-edit', prompts='Change the robot to red. Keep the scene, pose and illustration style unchanged.\n\nChange the robot to green. Keep the scene, pose and illustration style unchanged.\n\nChange the robot to yellow. Keep the scene, pose and illustration style unchanged.', context=''), 4, 5, 10, [21, 22, 23], textInput='prompt'),
  'prompt-seq-edit-multi': g.sequence(
    storyboardEdit(self['edit-ref-dual'], referenceMP=0.25),
    sequenceNode(21,
                 generation.sequence_prefix + '-storyboard',
                 prompts='The traveler stands beside the bench, waving with one hand.\nThe traveler sits on the bench and reads a book.',
                 context=station + ' Keep the location from Image 1. ' + appearance),
    4,
    5,
    10,
    [30, 31, 32],
    textInput='prompt'
  ),
  'prompt-seq-edit-multi.app': g.app(self['prompt-seq-edit-multi'], [
    [11, 'image', { description: 'Image 1: setting and output aspect ratio.' }],
  ] + referenceControls(0) + [
    [21, 'context', { height: 140, description: 'Name the details to preserve and explain the role of each image.' }],
    [21, 'prompts', { height: 180, description: 'One scene per line. Include the action, pose and framing.' }],
    [21, 'negative_prompt', { height: 100, description: 'What to avoid in every panel.' }],
  ], 10),
  'prompt-seq-color-depth': g.sequence(self['control-color-depth'], sequenceNode(19, 'moss-image-control'), 4, 5, 10, [27, 28, 29]),
}
